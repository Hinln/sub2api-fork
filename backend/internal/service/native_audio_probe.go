package service

import (
	"bufio"
	"bytes"
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/tidwall/gjson"
)

// Fixed synthetic Mandarin voice. Neither the expected answer nor user-provided
// data is ever part of the text prompt. Only a bounded verdict gets persisted.
//
//go:embed testdata/native_audio_probe.mp3
var nativeAudioProbeMP3 []byte

const (
	nativeAudioAnswer   = "69824"
	nativeAudioTimeout  = 20 * time.Second
	nativeAudioCooldown = 30 * time.Second
)

var (
	errNativeAudioBusy        = infraerrors.TooManyRequests("NATIVE_AUDIO_BUSY", "Native audio probe in progress or cooling down")
	errNativeAudioNotReady    = infraerrors.Conflict("NATIVE_AUDIO_NOT_READY", "Account is not ready for an audio probe")
	errNativeAudioUnavailable = infraerrors.ServiceUnavailable("NATIVE_AUDIO_UNAVAILABLE", "Native audio probe temporarily unavailable")
)

// GetNativeAudioStatus never sends an inference request.
func (s *AccountTestService) GetNativeAudioStatus(ctx context.Context, id int64) (NativeAudioState, error) {
	a, err := s.nativeAudioAccount(ctx, id)
	if err != nil {
		return NativeAudioState{}, err
	}
	return NativeAudioStatus(a), nil
}

func (s *AccountTestService) nativeAudioAccount(ctx context.Context, id int64) (*Account, error) {
	if s == nil || s.accountRepo == nil {
		return nil, errNativeAudioUnavailable
	}
	a, err := s.accountRepo.GetByID(ctx, id)
	if errors.Is(err, ErrAccountNotFound) || err == nil && a == nil {
		return nil, ErrAccountNotFound
	}
	if err != nil {
		return nil, errNativeAudioUnavailable
	}
	return a, nil
}

// ProbeNativeAudio is a manual admin action. Only the automated job is scoped
// by the group list; manual probes also work before the routing rollout.
func (s *AccountTestService) ProbeNativeAudio(ctx context.Context, id int64) (NativeAudioState, error) {
	return s.probeNativeAudio(ctx, id, false)
}

func (s *AccountTestService) nativeAudioReady(ctx context.Context, a *Account) error {
	if !NativeAudioProbeEligible(a) || a.IsSyntheticUITest() || s.pluginManager.ShouldRouteOpenAIOAuth(a) ||
		!a.IsModelSupported(NativeAudioModel) || normalizeOpenAIModelForUpstream(a, a.GetMappedModel(NativeAudioModel)) != NativeAudioModel {
		return infraerrors.BadRequest("NATIVE_AUDIO_INELIGIBLE", "Account is not eligible for the native audio probe")
	}
	if !a.IsSchedulableForModelWithContext(ctx, NativeAudioModel) || a.IsOpenAITokenExpired() || a.GetOpenAIAccessToken() == "" ||
		(a.ProxyID != nil && (a.Proxy == nil || !a.Proxy.IsActive() || a.Proxy.IsExpired(time.Now()))) {
		return errNativeAudioNotReady
	}
	// Do not trigger quota reset-credit redemption from a diagnostic.
	h, w := resolveOpenAIQuotaAutoPauseThresholds(ctx, a)
	for window, threshold := range map[string]float64{"5h": h, "7d": w} {
		ratio, ok := resolveOpenAIQuotaUtilization(a.Extra, window, time.Now())
		if ok && (ratio >= 1 || (threshold > 0 && ratio >= threshold && !resolveAccountExtraBool(a.Extra, "auto_pause_"+window+"_disabled"))) {
			return errNativeAudioNotReady
		}
	}
	return nil
}

func (s *AccountTestService) probeNativeAudio(ctx context.Context, id int64, automatic bool) (NativeAudioState, error) {
	if s == nil || s.httpUpstream == nil {
		return NativeAudioState{}, errNativeAudioUnavailable
	}
	if !s.nativeAudioProbeMu.TryLock() {
		return NativeAudioState{}, errNativeAudioBusy
	}
	defer s.nativeAudioProbeMu.Unlock()

	ctx, cancel := context.WithTimeout(ctx, nativeAudioTimeout+5*time.Second)
	defer cancel()
	a, err := s.nativeAudioAccount(ctx, id)
	if err != nil {
		return NativeAudioState{}, err
	}
	if automatic && !s.nativeAudioDue(a, time.Now()) {
		return NativeAudioState{}, errNativeAudioNotReady
	}
	ctx = s.openaiGatewayService.withOpenAIQuotaAutoPauseContext(ctx)
	if err := s.nativeAudioReady(ctx, a); err != nil {
		return NativeAudioState{}, err
	}
	if last := NativeAudioStatus(a).CheckedAt; last > 0 && time.Since(time.Unix(last, 0)) < nativeAudioCooldown {
		return NativeAudioState{}, errNativeAudioBusy
	}
	// A probe must never bypass the account's normal concurrency ceiling.
	if gw := s.openaiGatewayService; gw != nil && gw.concurrencyService != nil {
		slot, err := gw.concurrencyService.AcquireAccountSlot(ctx, a.ID, a.Concurrency)
		if err != nil || slot == nil || !slot.Acquired {
			return NativeAudioState{}, errNativeAudioBusy
		}
		defer slot.ReleaseFunc()
	}

	if !s.nativeAudioPermit(ctx, nativeAudioAccountKey(id), nativeAudioCooldown) {
		return NativeAudioState{}, errNativeAudioBusy
	}
	start := time.Now()
	status, httpStatus := s.testNativeAudio(ctx, a)
	if ctx.Err() != nil {
		return NativeAudioState{}, errNativeAudioUnavailable
	}
	ttl := 30
	if s.cfg != nil && s.cfg.Gateway.NativeAudio.TTLMinutes > 0 {
		ttl = s.cfg.Gateway.NativeAudio.TTLMinutes
	}
	state := NativeAudioState{Status: status, CheckedAt: start.Unix(), HTTPStatus: httpStatus, LatencyMS: time.Since(start).Milliseconds(), ExpiresAt: start.Add(time.Duration(ttl) * time.Minute).Unix()}
	if err := SaveNativeAudioState(ctx, s.accountRepo, a, state); err != nil {
		return NativeAudioState{}, errNativeAudioUnavailable
	}
	// A live rejection may take precedence while this probe is streaming.
	// Return only the state the scheduler would actually read.
	return s.GetNativeAudioStatus(ctx, id)
}

func (s *AccountTestService) testNativeAudio(ctx context.Context, a *Account) (string, int) {
	ctx, cancel := context.WithTimeout(ctx, nativeAudioTimeout)
	defer cancel()
	payload, err := json.Marshal(map[string]any{
		"model": NativeAudioModel, "stream": true, "store": false,
		"instructions": "Answer the user briefly. Do not use any tools.",
		"input": []any{map[string]any{"role": "user", "type": "message", "content": []map[string]string{
			{"type": "input_audio", "audio_url": "data:audio/mpeg;base64," + base64.StdEncoding.EncodeToString(nativeAudioProbeMP3)},
			{"type": "input_text", "text": "Listen to the recording. Reply with the five spoken digits in order, using only Arabic numerals. If inaudible reply UNKNOWN."},
		}}},
	})
	if err != nil {
		return "unavailable", 0
	}
	req, err := http.NewRequestWithContext(WithHTTPUpstreamProfile(ctx, HTTPUpstreamProfileOpenAI), http.MethodPost, chatgptCodexAPIURL, bytes.NewReader(payload))
	if err != nil {
		return "unavailable", 0
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+a.GetOpenAIAccessToken())
	applyOpenAIOAuthTestHeaders(req, a)
	a.ApplyHeaderOverrides(ctx, req.Header)
	var proxy string
	if a.ProxyID != nil {
		proxy = a.Proxy.URL()
	}

	// Reuse the admin probe transport only. The generic account test handler
	// recovers accounts and reconciles limits, neither of which belongs here.
	resp, err := s.doOpenAIAccountTestUpstream(req, proxy, a, true)
	if err != nil || resp == nil || resp.Body == nil {
		return "unavailable", 0
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusBadRequest {
			raw, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
			return nativeAudioProbeFailure(gjson.GetBytes(raw, "error.message").String()), resp.StatusCode
		}
		return "unavailable", resp.StatusCode
	}
	return nativeAudioProbeResult(resp.Body), resp.StatusCode
}

func nativeAudioProbeFailure(msg string) string {
	if strings.EqualFold(strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(msg), ".")), "Audio input is not supported by this model") {
		return "unsupported"
	}
	return "unavailable"
}

// An HTTP 200 can carry response.failed. Deltas alone, [DONE] or truncated
// streams cannot prove support. Never include an upstream response in errors.
func nativeAudioProbeResult(body io.Reader) string {
	sc := bufio.NewScanner(io.LimitReader(body, 1<<20))
	sc.Buffer(nil, 256<<10)
	var deltas strings.Builder
	for sc.Scan() {
		data, ok := bytes.CutPrefix(sc.Bytes(), []byte("data:"))
		if !ok {
			continue
		}
		data = bytes.TrimSpace(data)
		if !json.Valid(data) {
			return "unavailable"
		}
		ev := gjson.ParseBytes(data)
		switch ev.Get("type").String() {
		case "response.output_text.delta":
			deltas.WriteString(ev.Get("delta").String())
			if deltas.Len() > 128 {
				return "mismatch"
			}
		case "error":
			if msg := ev.Get("error.message"); msg.Exists() {
				return nativeAudioProbeFailure(msg.String())
			}
			return nativeAudioProbeFailure(ev.Get("message").String())
		case "response.failed":
			return nativeAudioProbeFailure(ev.Get("response.error.message").String())
		case "response.incomplete":
			return "unavailable"
		case "response.completed", "response.done":
			resp := ev.Get("response")
			if resp.Get("status").String() != "completed" || resp.Get("error").IsObject() {
				return "unavailable"
			}
			if resp.Get("model").String() != NativeAudioModel {
				return "mismatch"
			}
			var final strings.Builder
			for _, item := range resp.Get("output").Array() {
				if item.Get("type").String() != "message" {
					continue
				}
				for _, part := range item.Get("content").Array() {
					if part.Get("type").String() == "output_text" {
						final.WriteString(part.Get("text").String())
					}
				}
			}
			answer := strings.TrimSpace(final.String())
			if answer == "" {
				answer = strings.TrimSpace(deltas.String())
			}
			if answer != nativeAudioAnswer || (deltas.Len() > 0 && strings.TrimSpace(deltas.String()) != nativeAudioAnswer) {
				return "mismatch"
			}
			return "supported"
		}
	}
	return "unavailable"
}
