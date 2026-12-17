package openaivideo

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/MoeForge/moego/ojson"
)

func mp4WithAudio(t *testing.T) []byte {
	t.Helper()
	data := mp4Fixtures(t)["faststart"]
	_, n, _ := nextBox(data)
	moov, m, _ := nextBox(data[n:])
	audio := mp4TestBox("trak", mp4TestBox("mdia", mp4TestBox("hdlr", make([]byte, 8), []byte("soun"))))
	return bytes.Join([][]byte{data[:n], mp4TestBox("moov", moov.body, audio), data[n+m:]}, nil)
}

func fakeNativeAudio(t *testing.T) (context.Context, *int) {
	t.Helper()
	data := mp4WithAudio(t)
	path, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx := WithFile(t.Context(), "file-control", data)
	calls := 0
	a := audioExtractor{path: path, render: func(ctx context.Context, _ string, got []byte, start, end float64, w io.Writer) error {
		calls++
		if _, ok := ctx.Deadline(); !ok || !bytes.Equal(data, got) || start != 0 || end != 6 {
			t.Fatal("wrong decoder input, interval or missing time limit")
		}
		_, err := w.Write([]byte{0xff, 0xf3, 0x68, 0xc4})
		return err
	}}
	return context.WithValue(ctx, nativeAudioKey{}, a), &calls
}

func TestNativeAudioReplay(t *testing.T) {
	ctx, decoded := fakeNativeAudio(t)
	store := NewStore()
	lease := store.NewWorkingLease()
	ctx = WithWorkingLease(ctx, lease)
	views := new(flexibleViewer)
	calls := 0
	out, err := Run(ctx, []byte(requestBody), views, func(payload []byte, turn *Turn) ([]byte, error) {
		calls++
		if err := turn.Prepare(ctx, payload); err != nil {
			return nil, err
		}
		if turn.HasAudio() != (calls > 1) {
			t.Fatal("wrong audio flag")
		}
		doc := ojson.ParseBytes(payload)
		if !strings.Contains(doc.Get("tools.0.description").String(), "original audio") {
			t.Fatal("missing tool description")
		}
		if calls == 1 {
			return []byte(callBody), nil
		}
		if doc.Get("input.3.content.0.type").String() != "input_image" ||
			doc.Get("input.3.content.1.type").String() != "input_audio" ||
			doc.Get("input.3.content.1.audio_url").String() != audioPrefix+"//NoxA==" ||
			doc.Get("input.2.call_id").String() != "call_1" ||
			!strings.Contains(doc.Get("input.2.output").String(), "Original audio") {
			t.Fatal("incorrect frame/audio replay")
		}
		if calls == 2 {
			return []byte(strings.Replace(callBody, "call_1", "call_2", 1)), nil
		}
		if bytes.Count(payload, []byte(audioPrefix)) != 1 || !strings.Contains(doc.Get("input.5.output").String(), "already supplied") {
			t.Fatal("duplicate interval should reuse earlier audio")
		}
		return []byte(answerBody), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	result := ojson.ParseBytes(out)
	if calls != 3 || *decoded != 1 || result.Get("output.0.modalities.1").String() != "audio" ||
		result.Get("output.1.modalities.#").Int() != 1 || result.Get("usage.total_tokens").Int() != 131 ||
		bytes.Contains(out, []byte("base64")) {
		t.Fatal("unexpected usage, modalities, exposed audio or decoder count")
	}
	lease.ReleaseAll()
	if store.WorkingUsed() != 0 {
		t.Fatal("working memory leaked")
	}
}

func TestNativeAudioEligibilityAndDisabledPath(t *testing.T) {
	av := mp4WithAudio(t)
	silent := mp4Fixtures(t)["faststart"]
	if ValidateMP4(av) != nil || !HasAudioTrack(av) || HasAudioTrack(silent) || HasAudioTrack(nil) ||
		HasAudioTrack(append(silent, mp4TestBox("free", []byte("soun"))...)) {
		t.Fatal("unexpected MP4 audio track detection")
	}
	for _, tc := range []struct {
		name    string
		enabled bool
		data    []byte
		wantErr bool
	}{
		{"disabled", false, av, false},
		{"no audio track", true, silent, false},
		{"missing executable", true, av, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := WithFile(t.Context(), "file-control", tc.data)
			if tc.enabled {
				ctx = WithNativeAudio(ctx, filepath.Join(t.TempDir(), "missing-ffmpeg"))
			}
			calls := 0
			_, err := runVideoFixture(ctx, []byte(requestBody), new(flexibleViewer), func(body []byte) ([]byte, error) {
				calls++
				if !bytes.Contains(body, []byte("frames only")) || bytes.Contains(body, []byte("input_audio")) {
					t.Fatal("unexpected audio request")
				}
				if calls == 1 {
					return []byte(callBody), nil
				}
				return []byte(answerBody), nil
			})
			if tc.wantErr {
				a, ok := errors.AsType[AudioUnavailableError](err)
				if !ok || a.StatusCode() != 503 || !IsAccountNeutralError(err) || calls != 0 || strings.Contains(err.Error(), "missing-ffmpeg") {
					t.Fatalf("missing binary should fail before upload, err=%v calls=%d", err, calls)
				}
			} else if err != nil || calls != 2 {
				t.Fatalf("frame path affected: %v (%d calls)", err, calls)
			}
		})
	}
}

func TestNativeAudioPrepareRejectsMissingChangedOrInjectedMedia(t *testing.T) {
	for _, mode := range []string{"injected", "changed", "removed", "extra file", "switched role"} {
		t.Run(mode, func(t *testing.T) {
			ctx, _ := fakeNativeAudio(t)
			calls := 0
			_, err := Run(ctx, []byte(requestBody), new(flexibleViewer), func(payload []byte, turn *Turn) ([]byte, error) {
				calls++
				doc := ojson.NewDoc(payload)
				if calls == 1 {
					if mode == "injected" {
						_ = doc.Set("input.0.content.-1", map[string]string{"type": "input_audio", "audio_url": "unexpected"})
					}
				} else {
					switch mode {
					case "changed":
						_ = doc.Set("input.3.content.1.audio_url", "unexpected")
					case "removed":
						_ = doc.Delete("input.3.content.1")
					case "extra file":
						_ = doc.Set("input.3.content.1.file_id", "file-unexpected")
					case "switched role":
						_ = doc.Set("input.3.role", "assistant")
					}
				}
				if err := turn.Prepare(ctx, doc.Bytes()); err != nil {
					return nil, err
				}
				if calls > 1 || mode == "injected" {
					t.Fatal("media tamper accepted")
				}
				return []byte(callBody), nil
			})
			if _, ok := errors.AsType[TurnError](err); !ok {
				t.Fatalf("expected request-scoped error, got %v", err)
			}
		})
	}
}

func TestNativeAudioBounds(t *testing.T) {
	ctx, calls := fakeNativeAudio(t)
	a, err := audioForTurn(ctx, File(ctx))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.clip(ctx, File(ctx), 0, maxAudioWindowSeconds+1, 1024); err == nil || *calls != 0 {
		t.Fatal("duration cap ineffective")
	}
	store := NewStore()
	store.maxWorking = 1
	lease := store.NewWorkingLease()
	if _, err := a.clip(WithWorkingLease(ctx, lease), File(ctx), 0, 6, 1024); err == nil || *calls != 0 || store.WorkingUsed() != 0 {
		t.Fatal("working memory cap ineffective")
	}
	if _, err := a.clip(ctx, File(ctx), 0, 6, len(audioPrefix)+4); err == nil || *calls != 1 {
		t.Fatal("output cap ineffective")
	}
	audioSlot <- struct{}{}
	_, err = a.clip(ctx, File(ctx), 0, 6, 1024)
	<-audioSlot
	if _, ok := errors.AsType[AudioUnavailableError](err); !ok || *calls != 1 {
		t.Fatal("concurrency cap ineffective")
	}
	a.render = func(context.Context, string, []byte, float64, float64, io.Writer) error { return nil }
	if _, err := a.clip(ctx, File(ctx), 0, 6, 1024); err == nil || !IsAccountNeutralError(err) {
		t.Fatal("decoder returned empty audio")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := a.clip(canceled, File(ctx), 0, 6, 1024); !errors.Is(err, context.Canceled) {
		t.Fatal("cancellation lost")
	}
}

func TestNativeAudioTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := NewStore()
		lease := store.NewWorkingLease()
		ctx := WithWorkingLease(t.Context(), lease)
		a := audioExtractor{render: func(ctx context.Context, _ string, _ []byte, _, _ float64, _ io.Writer) error {
			<-ctx.Done()
			return ctx.Err()
		}}
		_, err := a.clip(ctx, nil, 0, 1, 4096)
		unavailable, ok := errors.AsType[AudioUnavailableError](VideoFailure(ctx, err))
		if !ok || !strings.Contains(unavailable.Error(), "timed out") || !IsAccountNeutralError(err) ||
			store.WorkingUsed() != 0 || len(audioSlot) != 0 {
			t.Fatalf("timeout did not release local resources: %v", err)
		}
	})
}

func TestNativeAudioFFmpeg(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg not available")
	}
	for _, faststart := range []bool{true, false} {
		if !faststart && runtime.GOOS != "linux" {
			continue
		}
		path := filepath.Join(t.TempDir(), "fixture.mp4")
		args := []string{"-nostdin", "-v", "error", "-f", "lavfi", "-i", "color=c=blue:s=96x64:r=8:d=2", "-f", "lavfi", "-i", "sine=frequency=530:duration=2", "-c:v", "mpeg4", "-c:a", "aac"}
		if faststart {
			args = append(args, "-movflags", "+faststart")
		}
		if out, err := exec.CommandContext(t.Context(), ffmpeg, append(args, path)...).CombinedOutput(); err != nil {
			t.Fatalf("build fixture: %v %s", err, out)
		}
		data, err := os.ReadFile(path)
		if err != nil || ValidateMP4(data) != nil || !HasAudioTrack(data) {
			t.Fatalf("MP4 fixture invalid: %v", err)
		}
		ctx := WithNativeAudio(WithFile(t.Context(), "file-control", data), ffmpeg)
		calls := 0
		_, err = runVideoFixture(ctx, []byte(requestBody), new(flexibleViewer), func(body []byte) ([]byte, error) {
			calls++
			if calls == 1 {
				return []byte(strings.Replace(callBody, `\":0,`, `\":0.5,`, 1)), nil
			}
			url := ojson.ParseBytes(body).Get("input.3.content.1.audio_url").String()
			clip, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(url, audioPrefix))
			if err != nil || !strings.HasPrefix(url, audioPrefix) || len(clip) < 8800 || len(clip) > 10000 {
				t.Fatalf("expected 1.5s of 48 kbit/s MP3 with padding, got %d bytes", len(clip))
			}
			return []byte(answerBody), nil
		})
		if err != nil || calls != 2 {
			t.Fatalf("ffmpeg bridge: %v (%d calls)", err, calls)
		}
	}
}
