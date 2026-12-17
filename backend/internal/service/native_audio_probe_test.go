//go:build unit

package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

const nativeAudioCompleted = `data: {"type":"response.completed","response":{"model":"gpt-6.3-astra","status":"completed","output":[{"type":"message","content":[{"type":"output_text","text":"69824"}]}]}}`
const nativeAudioFailure = `{"error":{"message":"Audio input is not supported by this model."}}`

type nativeAudioRepoFake struct {
	AccountRepository // Every unexpected account mutation panics.
	accounts          map[int64]*Account
	listed            []Account
	groups            []int64
	written           []int64
	saveErr           error
	newerRejection    bool
}

func (r *nativeAudioRepoFake) GetByID(_ context.Context, id int64) (*Account, error) {
	if r.accounts[id] == nil {
		return nil, ErrAccountNotFound
	}
	return r.accounts[id], nil
}

func (r *nativeAudioRepoFake) UpdateExtra(_ context.Context, id int64, m map[string]any) error {
	if len(m) != 1 || m[NativeAudioExtraKey] == nil {
		panic("unrelated account mutation")
	}
	if r.saveErr != nil {
		return r.saveErr
	}
	a := r.accounts[id]
	if r.newerRejection {
		s := m[NativeAudioExtraKey].(NativeAudioState)
		s.Status, s.HTTPStatus = "unsupported", http.StatusBadRequest
		a.Extra[NativeAudioExtraKey] = s
		return nil
	}
	a.Extra[NativeAudioExtraKey] = m[NativeAudioExtraKey]
	r.written = append(r.written, id)
	return nil
}

func (r *nativeAudioRepoFake) ListSchedulableByGroupIDAndPlatform(_ context.Context, g int64, p string) ([]Account, error) {
	if p != PlatformOpenAI {
		panic("unexpected platform")
	}
	r.groups = append(r.groups, g)
	return r.listed, nil
}

func nativeAudioProbeAccount(id int64) *Account {
	return &Account{ID: id, Platform: PlatformOpenAI, Type: AccountTypeOAuth, Status: StatusActive, Schedulable: true, GroupIDs: []int64{15},
		Credentials: map[string]any{"access_token": "synthetic", "chatgpt_account_id": fmt.Sprintf("test-%d", id)}, Extra: map[string]any{}}
}

type nativeAudioHTTPFake struct {
	HTTPUpstream
	requests []*http.Request
	proxies  []string
	status   int
	body     string
}

func (u *nativeAudioHTTPFake) DoWithTLS(r *http.Request, proxy string, _ int64, _ int, _ *tlsfingerprint.Profile) (*http.Response, error) {
	u.requests = append(u.requests, r)
	u.proxies = append(u.proxies, proxy)
	if u.status == 0 {
		return nil, errors.New("transport failure with private detail")
	}
	return &http.Response{StatusCode: u.status, Body: io.NopCloser(strings.NewReader(u.body))}, nil
}

func newNativeAudioTestSvc() (*AccountTestService, *nativeAudioRepoFake, *nativeAudioHTTPFake) {
	repo := &nativeAudioRepoFake{accounts: map[int64]*Account{1: nativeAudioProbeAccount(1)}}
	upstream := &nativeAudioHTTPFake{status: 200, body: nativeAudioCompleted}
	c := &config.Config{}
	c.Gateway.NativeAudio = config.NativeAudioConfig{GroupIDs: []int64{15}, ProbeIntervalMinutes: 15, TTLMinutes: 30}
	return &AccountTestService{cfg: c, accountRepo: repo, httpUpstream: upstream}, repo, upstream
}

func TestNativeAudioProbeSSE(t *testing.T) {
	delta := `data: {"type":"response.output_text.delta","delta":"69824"}` + "\n\n"
	for _, tc := range []struct{ name, body, want string }{
		{"completed", nativeAudioCompleted, "supported"},
		{"delta only", delta + "data: [DONE]", "unavailable"},
		{"terminal done", delta + `data:{"type":"response.done","response":{"model":"gpt-6.3-astra","status":"completed"}}`, "supported"},
		{"failed", delta + `data: {"type":"response.failed","response":{"error":{"message":"Audio input is not supported by this model."}}}`, "unsupported"},
		{"incomplete", delta + `data: {"type":"response.incomplete"}`, "unavailable"},
		{"malformed", "data: {", "unavailable"},
		{"limit", "data: " + strings.Repeat("x", 300<<10) + "\n" + nativeAudioCompleted, "unavailable"},
		{"status", strings.Replace(nativeAudioCompleted, `"status":"completed"`, `"status":"failed"`, 1), "unavailable"},
		{"wrong model", strings.Replace(nativeAudioCompleted, NativeAudioModel, "other", 1), "mismatch"},
		{"wrong answer", strings.Replace(nativeAudioCompleted, nativeAudioAnswer, "12345", 1), "mismatch"},
		{"conflicting answer", strings.Replace(delta, nativeAudioAnswer, "12345", 1) + nativeAudioCompleted, "mismatch"},
	} {
		t.Run(tc.name, func(t *testing.T) { require.Equal(t, tc.want, nativeAudioProbeResult(strings.NewReader(tc.body))) })
	}
}

func TestNativeAudioProbeRequestAndCooldown(t *testing.T) {
	s, repo, u := newNativeAudioTestSvc()
	a := repo.accounts[1]
	a.Proxy = &Proxy{ID: 4, Status: StatusActive, Protocol: "http", Host: "test.invalid", Port: 3010}
	a.ProxyID = &a.Proxy.ID
	a.Credentials["chatgpt_account_is_fedramp"] = true
	ctx := context.Background()
	before, err := s.GetNativeAudioStatus(ctx, 1)
	require.NoError(t, err)
	require.Equal(t, "unknown", before.Status)
	require.Empty(t, u.requests)
	st, err := s.ProbeNativeAudio(ctx, 1)
	require.NoError(t, err)
	require.Equal(t, "supported", st.Status)
	require.Equal(t, 200, st.HTTPStatus)
	require.Equal(t, int64(1800), st.ExpiresAt-st.CheckedAt)
	require.Empty(t, st.Binding)
	require.Len(t, u.requests, 1)
	req := u.requests[0]
	require.Equal(t, "http://test.invalid:3010", u.proxies[0])
	require.Equal(t, chatgptCodexAPIURL, req.URL.String())
	require.Equal(t, "Bearer synthetic", req.Header.Get("Authorization"))
	require.Equal(t, "test-1", req.Header.Get("chatgpt-account-id"))
	require.Equal(t, "true", req.Header.Get("x-openai-fedramp"))
	require.Equal(t, "text/event-stream", req.Header.Get("Accept"))
	require.NotEmpty(t, req.Header.Get("Originator"))
	require.NotEmpty(t, req.Header.Get("User-Agent"))
	_, set := req.Context().Deadline()
	require.True(t, set)
	raw, err := io.ReadAll(req.Body)
	require.NoError(t, err)
	j := gjson.ParseBytes(raw)
	require.Equal(t, NativeAudioModel, j.Get("model").String())
	require.Equal(t, gjson.False, j.Get("store").Type)
	require.True(t, j.Get("stream").Bool())
	require.Equal(t, "input_audio", j.Get("input.0.content.0.type").String())
	require.Equal(t, "data:audio/mpeg;base64,"+base64.StdEncoding.EncodeToString(nativeAudioProbeMP3), j.Get("input.0.content.0.audio_url").String())
	require.NotContains(t, j.Get("input.0.content.1.text").String()+j.Get("instructions").String(), nativeAudioAnswer)
	after, err := s.GetNativeAudioStatus(ctx, 1)
	require.NoError(t, err)
	require.Equal(t, st, after)
	_, err = s.ProbeNativeAudio(ctx, 1)
	require.ErrorIs(t, err, errNativeAudioBusy)
	require.Len(t, u.requests, 1)
	require.Equal(t, []int64{1}, repo.written)
}

func TestNativeAudioProbeReturnsPersistedVerdict(t *testing.T) {
	s, repo, u := newNativeAudioTestSvc()
	repo.newerRejection = true
	state, err := s.ProbeNativeAudio(context.Background(), 1)
	require.NoError(t, err)
	require.Len(t, u.requests, 1)
	require.Empty(t, repo.written)
	require.Equal(t, "unsupported", state.Status)
	require.Equal(t, http.StatusBadRequest, state.HTTPStatus)
	require.Empty(t, state.Binding)
}

func TestNativeAudioProbeFailureIsLocal(t *testing.T) {
	for _, tc := range []struct {
		code       int
		body, want string
	}{
		{400, nativeAudioFailure, "unsupported"},
		{400, `{"error":{"message":"wrong audio format"}}`, "unavailable"},
		{400, `{"error":{"message":"Invalid format. Audio input is not supported by this model."}}`, "unavailable"},
		{401, nativeAudioFailure, "unavailable"}, {402, nativeAudioFailure, "unavailable"}, {429, nativeAudioFailure, "unavailable"},
		{503, "private detail", "unavailable"}, {0, "", "unavailable"},
	} {
		s, repo, u := newNativeAudioTestSvc()
		u.status = tc.code
		u.body = tc.body
		st, err := s.ProbeNativeAudio(context.Background(), 1)
		require.NoError(t, err)
		require.Equal(t, tc.want, st.Status)
		require.Equal(t, tc.code, st.HTTPStatus)
		require.Equal(t, []int64{1}, repo.written)
		require.True(t, repo.accounts[1].IsSchedulable())
		stored, _ := json.Marshal(repo.accounts[1].Extra)
		for _, sensitive := range []string{"private detail", nativeAudioAnswer, "audio/mpeg", "test-1", "synthetic", "wrong audio format"} {
			require.NotContains(t, string(stored), sensitive)
		}
	}
}

func TestNativeAudioProbeRefusesUnsafeAccounts(t *testing.T) {
	later := time.Now().Add(time.Hour)
	for name, mutate := range map[string]func(a *Account){
		"setup token":         func(a *Account) { a.Type = AccountTypeSetupToken },
		"shadow":              func(a *Account) { a.ParentAccountID = &a.ID },
		"passthrough":         func(a *Account) { a.Extra["openai_passthrough"] = true },
		"missing identity":    func(a *Account) { delete(a.Credentials, "chatgpt_account_id") },
		"missing token":       func(a *Account) { delete(a.Credentials, "access_token") },
		"inactive":            func(a *Account) { a.Status = StatusDisabled },
		"limited":             func(a *Account) { a.RateLimitResetAt = &later },
		"quota":               func(a *Account) { a.Extra["codex_7d_used_percent"] = 100 },
		"misconfigured proxy": func(a *Account) { a.ProxyID = &a.ID },
		"different upstream":  func(a *Account) { a.Credentials["model_mapping"] = map[string]any{NativeAudioModel: "gpt-5"} },
	} {
		t.Run(name, func(t *testing.T) {
			s, repo, u := newNativeAudioTestSvc()
			mutate(repo.accounts[1])
			_, err := s.ProbeNativeAudio(context.Background(), 1)
			require.Error(t, err)
			require.Empty(t, u.requests)
			require.Empty(t, repo.written)
		})
	}
	s, repo, u := newNativeAudioTestSvc()
	_, err := s.ProbeNativeAudio(context.Background(), 99)
	require.ErrorIs(t, err, ErrAccountNotFound)
	repo.saveErr = errors.New("private storage details")
	_, err = s.ProbeNativeAudio(context.Background(), 1)
	require.True(t, infraerrors.IsServiceUnavailable(err))
	require.NotContains(t, err.Error(), "private")
	require.Len(t, u.requests, 1)
}

func TestNativeAudioProbeAutomaticScope(t *testing.T) {
	s, repo, u := newNativeAudioTestSvc()
	ctx := context.Background()
	s.runNativeAudioProbes(ctx)
	require.Empty(t, repo.groups)
	opt := &s.cfg.Gateway.NativeAudio
	opt.AutoProbe = true
	opt.GroupIDs = nil
	s.runNativeAudioProbes(ctx)
	require.Empty(t, repo.groups)
	opt.GroupIDs = []int64{15, 45}
	for id := int64(1); id <= 12; id++ {
		a := nativeAudioProbeAccount(id)
		repo.accounts[id] = a
		switch id {
		case 1:
			a.GroupIDs = []int64{16}
		case 2:
			a.Schedulable = false
		case 3:
			now := time.Now().Unix()
			a.Extra[NativeAudioExtraKey] = NativeAudioState{Status: "unsupported", CheckedAt: now - 1200, ExpiresAt: now + 600, Binding: audioBinding(a)}
		}
		repo.listed = append(repo.listed, *a)
	}
	// Simulate an account leaving the selected group after the scan.
	repo.accounts[4].GroupIDs = []int64{77}
	s.runNativeAudioProbes(ctx)
	require.Equal(t, []int64{15, 45}, repo.groups)
	require.Equal(t, []int64{5, 6, 7, 8, 9, 10}, repo.written)
	require.Len(t, u.requests, nativeAudioMaxPerTick)
	s.runNativeAudioProbes(ctx)
	require.Equal(t, []int64{5, 6, 7, 8, 9, 10, 11, 12}, repo.written)
	require.Len(t, u.requests, 8)
}

func TestNativeAudioProbeBackoff(t *testing.T) {
	s, repo, _ := newNativeAudioTestSvc()
	s.cfg.Gateway.NativeAudio.AutoProbe = true
	a := repo.accounts[1]
	start := time.Unix(time.Now().Unix(), 0)
	for _, tc := range []struct {
		status string
		code   int
		delay  time.Duration
	}{
		{"supported", 200, 15 * time.Minute},
		{"mismatch", 200, 15 * time.Minute},
		{"unsupported", 400, time.Hour},
		{"unavailable", 429, time.Hour},
		{"unavailable", 401, 6 * time.Hour},
		{"unavailable", 403, 6 * time.Hour},
	} {
		a.Extra[NativeAudioExtraKey] = NativeAudioState{Status: tc.status, HTTPStatus: tc.code,
			CheckedAt: start.Unix(), ExpiresAt: start.Add(30 * time.Minute).Unix(), Binding: audioBinding(a)}
		require.False(t, s.nativeAudioDue(a, start.Add(tc.delay-time.Second)))
		require.True(t, s.nativeAudioDue(a, start.Add(tc.delay)))
	}
}

type nativeAudioLockFake struct{ LeaderLockCache }

func (*nativeAudioLockFake) TryAcquireLeaderLock(context.Context, string, string, time.Duration) (bool, error) {
	return false, nil
}

func TestNativeAudioProbeLockAndStop(t *testing.T) {
	s, repo, u := newNativeAudioTestSvc()
	s.cfg.Gateway.NativeAudio.AutoProbe = true
	s.nativeAudioLocks = &nativeAudioLockFake{}
	s.runNativeAudioProbes(context.Background())
	require.Empty(t, repo.groups)
	_, err := s.ProbeNativeAudio(context.Background(), 1)
	require.ErrorIs(t, err, errNativeAudioBusy)
	require.Empty(t, u.requests)
	runner := ProvideScheduledTestRunnerService(nil, nil, s, nil, s.cfg)
	require.NotNil(t, runner.cancelNativeAudio)
	require.Len(t, runner.cron.Entries(), 2)
	runner.Stop()
	s.cfg.Gateway.NativeAudio.AutoProbe = false
	runner = ProvideScheduledTestRunnerService(nil, nil, s, nil, s.cfg)
	require.Nil(t, runner.cancelNativeAudio)
	require.Len(t, runner.cron.Entries(), 1)
	runner.Stop()
}
