package service

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func TestNativeAudioInputDetection(t *testing.T) {
	for _, input := range []string{
		`{"input":[{"role":"user","content":[{"type":"input_audio","audio_url":"data:audio/mpeg;base64,AA=="}]}]}`,
		`{"input":[{"type":"function_call_output","output":[{"type":"input_audio","file_id":"file-test"}]}]}`,
		`{"input":[{"type":"custom_tool_call_output","output":[{"type":"input_audio"}]},{"role":"user","content":"hello"}]}`,
		`{"input":[{"type":"video_read_call_output","output":{"audio":{"audio_url":"data:audio/wav;base64,AA=="}}}]}`,
		`{"input":[{"type":"input_\u0061udio"}]}`,
	} {
		require.True(t, HasOpenAIInputAudio([]byte(input)), input)
	}
	for _, input := range []string{
		`{"input":"Example: input_audio"}`,
		`{"input":[{"role":"user","content":[{"type":"input_text","text":"input_audio"}]}]}`,
		`{"input":[{"type":"function_call","arguments":"input_audio"}],"tools":[{"type":"input_audio"}]}`,
		`{"input":[{"type":"function_call_output","output":"[\"input_audio\"]"}]}`,
		`{"input":[{"type":"message","content":[{"type":"input_image","image_url":"abc"}]}]}`,
	} {
		require.False(t, HasOpenAIInputAudio([]byte(input)), input)
	}
}

type audioRouteRepo struct {
	AccountRepository
	a             *Account
	writes, reads int
}

func (repo *audioRouteRepo) GetByID(_ context.Context, id int64) (*Account, error) {
	repo.reads++
	if id != repo.a.ID {
		return nil, ErrAccountNotFound
	}
	return repo.a, nil
}
func (repo *audioRouteRepo) UpdateExtra(_ context.Context, _ int64, updates map[string]any) error {
	repo.writes++
	raw, err := json.Marshal(updates)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, &repo.a.Extra)
}

func TestNativeAudioRouting(t *testing.T) {
	ctx := context.Background()
	group, other := int64(15), int64(45)
	a := &Account{ID: 125, GroupIDs: []int64{group}, Type: AccountTypeOAuth, Status: StatusActive, Schedulable: true, Platform: PlatformOpenAI, Credentials: map[string]any{"chatgpt_account_id": "a", "plan_type": "plus"}, Extra: map[string]any{}}
	repo := &audioRouteRepo{a: a}
	gw := &OpenAIGatewayService{cfg: &config.Config{}, accountRepo: repo}
	body := []byte(`{"input":[{"role":"user","content":[{"type":"input_audio"}]}]}`)
	_, on := gw.WithNativeAudioRouting(ctx, &group, PlatformOpenAI, body, false)
	require.False(t, on)
	gw.cfg.Gateway.NativeAudio = config.NativeAudioConfig{Enabled: true, GroupIDs: []int64{group}, TTLMinutes: 30}
	_, on = gw.WithNativeAudioRouting(ctx, &other, PlatformOpenAI, body, false)
	require.False(t, on)
	_, on = gw.WithNativeAudioRouting(ctx, &group, PlatformOpenAI, body, true)
	require.False(t, on)
	_, on = gw.WithNativeAudioRouting(ctx, &group, PlatformOpenAI, []byte(`{"input":"text"}`), false)
	require.False(t, on)
	_, on = gw.WithNativeAudioRouting(ctx, &group, PlatformGrok, body, false)
	require.False(t, on)
	audio, on := gw.WithNativeAudioRouting(ctx, &group, PlatformOpenAI, body, false)
	require.True(t, on)
	advanced := &defaultOpenAIAccountScheduler{}
	for _, tc := range []struct {
		ctx context.Context
		ok  bool
	}{{ctx, true}, {audio, false}} {
		ok, reason := advanced.isAccountRequestCompatibleReason(tc.ctx, a, OpenAIAccountScheduleRequest{RequestedModel: NativeAudioModel, RequiredCapability: OpenAIEndpointCapabilityResponses})
		require.Equal(t, tc.ok, ok, reason)
		require.Equal(t, tc.ok, isOpenAICompatibleAccountEligibleForRequest(tc.ctx, a, PlatformOpenAI, NativeAudioModel, false, OpenAIEndpointCapabilityResponses))
	}
	require.Zero(t, repo.reads)
	now := time.Now().Unix()
	good := NativeAudioState{Status: "supported", CheckedAt: now - 2, ExpiresAt: now + 100, HTTPStatus: 200}
	require.NoError(t, SaveNativeAudioState(ctx, repo, a, good))
	require.Equal(t, good, NativeAudioStatus(a))
	require.True(t, NativeAudioAccountAllowed(audio, a, NativeAudioModel, false))
	require.True(t, gw.ConfirmNativeAudio(audio, a, NativeAudioModel, false))
	require.False(t, NativeAudioAccountAllowed(audio, a, "gpt-5.4", false))
	ok, reason := advanced.isAccountRequestCompatibleReason(audio, a, OpenAIAccountScheduleRequest{RequestedModel: NativeAudioModel, RequiredCapability: OpenAIEndpointCapabilityResponses})
	require.True(t, ok, reason)
	require.True(t, isOpenAICompatibleAccountEligibleForRequest(audio, a, PlatformOpenAI, NativeAudioModel, false, OpenAIEndpointCapabilityResponses))
	a.Credentials["chatgpt_account_id"] = "b"
	require.False(t, NativeAudioAccountAllowed(audio, a, NativeAudioModel, false))
	a.Credentials["chatgpt_account_id"] = "a"
	copyOf := *a
	copyOf.Extra = map[string]any{NativeAudioExtraKey: a.Extra[NativeAudioExtraKey]}
	gw.ObserveNativeAudioError(ctx, a, 400, "Audio input is not supported by this model.")
	gw.ObserveNativeAudioError(audio, a, 400, "Corrupt MP3")
	gw.ObserveNativeAudioError(audio, a, 429, "Audio input is not supported by this model.")
	require.Equal(t, 1, repo.writes)
	require.False(t, NativeAudioRejected(audio))
	a.GroupIDs = []int64{other}
	require.False(t, gw.ConfirmNativeAudio(audio, a, NativeAudioModel, false))
	a.GroupIDs = []int64{group}
	gw.ObserveNativeAudioError(audio, a, http.StatusBadRequest, "Audio input is not supported by this model.")
	require.Equal(t, "unsupported", NativeAudioStatus(a).Status)
	require.True(t, NativeAudioRejected(audio))
	gw.ObserveNativeAudioError(audio, a, 400, "Audio input is not supported by this model.")
	require.True(t, NativeAudioAccountAllowed(audio, &copyOf, NativeAudioModel, false))
	require.False(t, gw.ConfirmNativeAudio(audio, &copyOf, NativeAudioModel, false))
	require.True(t, NativeAudioAccountAllowed(ctx, a, NativeAudioModel, false))
	require.True(t, a.IsSchedulable())
	require.NoError(t, SaveNativeAudioState(ctx, repo, a, good))
	require.Equal(t, 2, repo.writes)
	require.Equal(t, "unsupported", NativeAudioStatus(a).Status)
	good.Binding = audioBinding(a)
	for _, state := range []NativeAudioState{
		{Status: "supported", HTTPStatus: 200, CheckedAt: now - 20, ExpiresAt: now - 1, Binding: good.Binding},
		{Status: "supported", HTTPStatus: 200, CheckedAt: now - 1900, ExpiresAt: now + 1, Binding: good.Binding},
		{Status: "supported", HTTPStatus: 429, CheckedAt: now - 1, ExpiresAt: now + 100, Binding: good.Binding},
		{Status: "supported", HTTPStatus: 200, CheckedAt: now - 1, ExpiresAt: now + 100},
	} {
		a.Extra[NativeAudioExtraKey] = state
		require.False(t, NativeAudioAccountAllowed(audio, a, NativeAudioModel, false))
	}
}
