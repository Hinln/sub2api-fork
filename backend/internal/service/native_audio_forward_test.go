//go:build unit

package service

import (
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestNativeAudioForward(t *testing.T) {
	const rejection = `{"error":{"message":"Audio input is not supported by this model.","type":"invalid_request_error"}}`
	const failure = `{"type":"response.failed","response":{"status":"failed","error":{"message":"Audio input is not supported by this model."}}}`
	const success = `{"id":"resp_audio","object":"response","status":"completed","model":"gpt-6.3-astra","output":[{"type":"message","id":"msg_1","role":"assistant","content":[{"type":"output_text","text":"ok"}]}],"usage":{"input_tokens":10,"output_tokens":1,"total_tokens":11}}`
	url := "data:audio/mpeg;base64," + base64.StdEncoding.EncodeToString(nativeAudioProbeMP3)
	for _, tc := range []struct {
		name               string
		status             int
		stream, body, want string
	}{
		{"stream", 200, "true", codexCompletedSSE(success), "supported"},
		{"buffered", 200, "false", codexCompletedSSE(success), "supported"},
		{"rejected", 400, "true", rejection, "unsupported"},
		{"bad_input", 400, "false", `{"error":{"message":"Bad MP3","type":"invalid_request_error"}}`, "supported"},
		{"failed", 200, "true", "data: " + failure + "\n\n", "unsupported"},
		{"buffered_failed", 200, "false", "data: " + failure + "\n\n", "unsupported"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			group := int64(15)
			f := newAstraOAuthSetup(t, false)
			f.account.GroupIDs = []int64{group}
			repo := &audioRouteRepo{a: f.account}
			f.svc.accountRepo = repo
			f.svc.cfg.Gateway.NativeAudio = config.NativeAudioConfig{Enabled: true, GroupIDs: []int64{group}, TTLMinutes: 30}
			now := time.Now().Unix()
			require.NoError(t, SaveNativeAudioState(context.Background(), repo, f.account, NativeAudioState{Status: "supported", HTTPStatus: 200, CheckedAt: now - 2, ExpiresAt: now + 600}))
			body := []byte(`{"model":"gpt-6.3-astra","stream":` + tc.stream + `,"input":[{"role":"user","type":"message","content":[{"type":"input_audio","audio_url":"` + url + `"},{"type":"input_text","text":"listen"}]}]}`)
			ctx, active := f.svc.WithNativeAudioRouting(context.Background(), &group, PlatformOpenAI, body, false)
			require.True(t, active)
			f.c.Request = f.c.Request.WithContext(ctx)
			require.True(t, f.svc.ConfirmNativeAudio(ctx, f.account, NativeAudioModel, false))
			contentType := "text/event-stream"
			if tc.status != http.StatusOK {
				contentType = "application/json"
			}
			f.upstream.resp = &http.Response{StatusCode: tc.status, Header: http.Header{"Content-Type": []string{contentType}}, Body: io.NopCloser(strings.NewReader(tc.body))}
			_, err := f.svc.Forward(ctx, f.c, f.account, body)
			if tc.name == "stream" || tc.name == "buffered" {
				require.NoError(t, err)
			}
			require.NotNil(t, f.upstream.lastReq)
			require.Equal(t, astraProCodexResponsesURL, f.upstream.lastReq.URL.String())
			require.Equal(t, NativeAudioModel, gjson.GetBytes(f.upstream.lastBody, "model").String())
			require.True(t, HasOpenAIInputAudio(f.upstream.lastBody))
			require.True(t, strings.Contains(string(f.upstream.lastBody), url))
			require.Equal(t, tc.want, NativeAudioStatus(f.account).Status)
			require.True(t, f.account.IsSchedulable())
		})
	}
}

func TestNativeAudioWSLaterTurn(t *testing.T) {
	group := int64(15)
	s := newAstraOAuthSetup(t, false)
	s.svc.cfg.Gateway.NativeAudio = config.NativeAudioConfig{Enabled: true, GroupIDs: []int64{group}, TTLMinutes: 30}
	repo := &audioRouteRepo{a: s.account}
	s.svc.accountRepo = repo
	ctx := context.Background()
	rejection := []byte(`{"type":"error","error":{"message":"Audio input is not supported by this model."}}`)
	text := []byte(`{"type":"response.create","input":"ok"}`)
	audio := []byte(`{"type":"response.create","input":[{"role":"user","content":[{"type":"input_audio","file_id":"file-a"}]}]}`)
	s.svc.observeNativeAudioTurnFailure(ctx, s.account, group, text, rejection, http.StatusOK)
	s.svc.observeNativeAudioTurnFailure(ctx, s.account, group+1, audio, rejection, http.StatusOK)
	s.svc.observeNativeAudioTurnFailure(ctx, s.account, group, audio, rejection, http.StatusTooManyRequests)
	require.Zero(t, repo.writes)
	s.svc.observeNativeAudioTurnFailure(ctx, s.account, group, audio, rejection, http.StatusOK)
	require.Equal(t, 1, repo.writes)
	require.Equal(t, "unsupported", NativeAudioStatus(s.account).Status)
}
