package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/openaivideo"
	"github.com/tidwall/gjson"
)

const NativeAudioModel = "gpt-6.3-astra"
const NativeAudioExtraKey = "native_audio"

// NativeAudioState records the result of a controlled synthetic challenge.
// Never store media, free-form upstream messages or transcripts here.
type NativeAudioState struct {
	Status     string `json:"status"`
	CheckedAt  int64  `json:"checked_at"`
	ExpiresAt  int64  `json:"expires_at"`
	HTTPStatus int    `json:"http_status,omitempty"`
	LatencyMS  int64  `json:"latency_ms,omitempty"`
	Binding    string `json:"binding,omitempty"`
}

func NativeAudioProbeEligible(a *Account) bool {
	return a != nil && a.Platform == PlatformOpenAI && a.Type == AccountTypeOAuth &&
		!a.IsOpenAIPersonalAccessToken() && !a.IsOpenAIAgentIdentity() && !a.IsOpenAIPassthroughEnabled() &&
		!a.IsShadow() && strings.TrimSpace(a.GetChatGPTAccountID()) != "" && a.SupportsOpenAIEndpointCapability(OpenAIEndpointCapabilityResponses)
}

// Bind observations to the actual route, not a refreshable access token.
func audioBinding(a *Account) string {
	var proxy int64
	if a.ProxyID != nil {
		proxy = *a.ProxyID
	}
	v := fmt.Sprintf("%s:%d:%d:%s", NativeAudioModel, a.ID, proxy, a.GetChatGPTAccountID())
	sum := sha256.Sum256([]byte(v))
	return fmt.Sprintf("%x", sum[:16])
}

func NativeAudioStatus(a *Account) NativeAudioState {
	unknown := NativeAudioState{Status: "unknown"}
	if a == nil {
		return unknown
	}
	raw, ok := a.Extra[NativeAudioExtraKey]
	if !ok {
		return unknown
	}
	state, ok := raw.(NativeAudioState)
	if !ok {
		payload, err := json.Marshal(raw)
		if err != nil || len(payload) > 1024 || json.Unmarshal(payload, &state) != nil {
			return unknown
		}
	}
	if state.Binding != audioBinding(a) || state.CheckedAt <= 0 || state.ExpiresAt <= state.CheckedAt {
		return unknown
	}
	state.Binding = ""
	return state
}

func SaveNativeAudioState(ctx context.Context, repo AccountRepository, a *Account, state NativeAudioState) error {
	if repo == nil || !NativeAudioProbeEligible(a) || state.CheckedAt <= 0 || state.ExpiresAt <= state.CheckedAt || state.CheckedAt > time.Now().Unix()+5 {
		return fmt.Errorf("invalid native audio probe state or account")
	}
	if current := NativeAudioStatus(a); current.CheckedAt > state.CheckedAt {
		return nil
	}
	state.Binding = audioBinding(a)
	return repo.UpdateExtra(ctx, a.ID, map[string]any{NativeAudioExtraKey: state})
}

// Limit scanning to structured input parts. Never treat a quoted JSON sample,
// a tool declaration, or arbitrary tool argument text as user media.
func HasOpenAIInputAudio(body []byte) bool {
	if !bytes.Contains(body, []byte("input_audio")) && !bytes.Contains(body, []byte("audio_url")) && !bytes.Contains(body, []byte("\\u")) {
		return false
	}
	return audioPart(gjson.GetBytes(body, "input"), 0)
}

func audioPart(part gjson.Result, depth int) bool {
	if depth > 10 {
		return false
	}
	if part.IsArray() {
		found := false
		part.ForEach(func(_, child gjson.Result) bool { found = audioPart(child, depth+1); return !found })
		return found
	}
	if !part.IsObject() {
		return false
	}
	switch part.Get("type").String() {
	case "input_audio":
		return true
	case "video_read_call_output":
		if part.Get("output.audio.audio_url").String() != "" {
			return true
		}
	}
	return audioPart(part.Get("content"), depth+1) || audioPart(part.Get("output"), depth+1)
}

type nativeAudioKey struct{}
type nativeAudioRoute struct {
	service  *OpenAIGatewayService
	ttl      int64
	groupID  int64
	rejected *atomic.Bool
}

// A capability rejection is not a general account health failure.
func NativeAudioRejected(ctx context.Context) bool {
	route, ok := ctx.Value(nativeAudioKey{}).(nativeAudioRoute)
	return ok && route.rejected != nil && route.rejected.Load()
}

// WithNativeAudioRouting is deliberately opt-in and scoped to HTTP Responses
// and its matching WS input schema. Video still needs its own bridge gate.
func (s *OpenAIGatewayService) WithNativeAudioRouting(ctx context.Context, groupID *int64, platform string, body []byte, video bool) (context.Context, bool) {
	if s == nil || s.cfg == nil || platform != PlatformOpenAI {
		return ctx, false
	}
	opt := s.cfg.Gateway.NativeAudio
	if !opt.Includes(groupID) {
		return ctx, false
	}
	if video {
		// Preserve the existing frames-only bridge for other models. The
		// handler supplies the channel-mapped body before account selection.
		if !opt.VideoEnabled || NormalizeOpenAICompatRequestedModel(gjson.GetBytes(body, "model").String()) != NativeAudioModel ||
			!openaivideo.HasAudioTrack(openaivideo.File(ctx)) {
			return ctx, false
		}
		ctx = openaivideo.WithNativeAudio(ctx, opt.FFmpegPath)
	} else if !HasOpenAIInputAudio(body) {
		return ctx, false
	}
	return context.WithValue(ctx, nativeAudioKey{}, nativeAudioRoute{service: s, groupID: *groupID, rejected: new(atomic.Bool), ttl: int64(opt.TTLMinutes) * 60}), true
}

// Checked by both schedulers (including sticky hits) before ranking. The
// handler checks again after obtaining a slot, before sending any media.
func NativeAudioAccountAllowed(ctx context.Context, a *Account, requestedModel string, compact bool) bool {
	if ctx == nil {
		return true
	}
	route, active := ctx.Value(nativeAudioKey{}).(nativeAudioRoute)
	if !active {
		return true
	}
	if !NativeAudioProbeEligible(a) || route.service.IsOpenAIOAuthRoutedToPlugin(a) ||
		resolveOpenAIAccountUpstreamModelForRequest(a, requestedModel, compact) != NativeAudioModel {
		return false
	}
	state := NativeAudioStatus(a)
	now := time.Now().Unix()
	return state.Status == "supported" && state.HTTPStatus == http.StatusOK && state.CheckedAt <= now && now < state.ExpiresAt && now < state.CheckedAt+route.ttl
}

// Recheck after queueing to avoid sending media with a cached positive that
// expired or was invalidated by a concurrent request. Text never reads the DB.
func (s *OpenAIGatewayService) ConfirmNativeAudio(ctx context.Context, a *Account, model string, compact bool) bool {
	route, active := ctx.Value(nativeAudioKey{}).(nativeAudioRoute)
	if !active || s == nil || s.accountRepo == nil || !NativeAudioProbeEligible(a) ||
		s.IsOpenAIOAuthRoutedToPlugin(a) || resolveOpenAIAccountUpstreamModelForRequest(a, model, compact) != NativeAudioModel {
		return false
	}
	current, err := s.accountRepo.GetByID(ctx, a.ID)
	if err != nil || current == nil || !current.matchesSchedulingGroup(&route.groupID) || audioBinding(current) != audioBinding(a) {
		return false
	}
	if paused, _ := shouldAutoPauseOpenAIAccountByQuota(ctx, current); paused {
		return false
	}
	return current.IsSchedulableForModelWithContext(ctx, model) && NativeAudioAccountAllowed(ctx, current, model, compact)
}

const NativeAudioUnavailableMessage = "No recently verified native audio account is available for this model. Please retry later."

// Never infer a negative from quota errors, transport failures, arbitrary
// invalid audio files, or a model-generated message in a successful answer.
func (s *OpenAIGatewayService) ObserveNativeAudioError(ctx context.Context, a *Account, status int, message string) {
	if status != http.StatusBadRequest {
		return
	}
	s.observeNativeAudioRejection(ctx, a, status, message)
}

// WS can start with plain text. Inspect the failing turn, not the handshake.
func (s *OpenAIGatewayService) observeNativeAudioTurnFailure(ctx context.Context, a *Account, groupID int64, payload, failure []byte, status int) {
	if status != http.StatusBadRequest && status != http.StatusOK {
		return
	}
	if mediaCtx, ok := s.WithNativeAudioRouting(ctx, &groupID, PlatformOpenAI, payload, false); ok {
		s.observeNativeAudioRejection(mediaCtx, a, status, extractOpenAISSEErrorMessage(failure))
	}
}

// A response.failed SSE frame can report a rejection over a successful HTTP
// transport. Preserve the actual HTTP status in the diagnostic snapshot.
func (s *OpenAIGatewayService) observeNativeAudioRejection(ctx context.Context, a *Account, status int, message string) {
	if ctx == nil || s == nil || s.cfg == nil || nativeAudioProbeFailure(message) != "unsupported" {
		return
	}
	route, ok := ctx.Value(nativeAudioKey{}).(nativeAudioRoute)
	if !ok || !NativeAudioProbeEligible(a) || route.rejected == nil || route.rejected.Swap(true) {
		return
	}
	now := time.Now().Unix()
	updateCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
	defer cancel()
	state := NativeAudioState{Status: "unsupported", CheckedAt: now, ExpiresAt: now + int64(s.cfg.Gateway.NativeAudio.TTLMinutes)*60, HTTPStatus: status}
	if err := SaveNativeAudioState(updateCtx, s.accountRepo, a, state); err != nil {
		slog.Warn("native_audio_status_update_failed", "account_id", a.ID)
	}
}
