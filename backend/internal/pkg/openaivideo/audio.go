package openaivideo

import (
	"context"
	"encoding/base64"
	"errors"
	"io"
	"math"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

const (
	// At 48 kbit/s each window uses at most ~1 MiB of encoded audio.
	// All four reads share the existing 16 MiB media budget with the frames.
	maxAudioWindowSeconds = 120
	audioTimeout          = 12 * time.Second
	audioPrefix           = "data:audio/mpeg;base64,"
)

// Limit local decoding independently of the wider video read concurrency.
var audioSlot = make(chan struct{}, 1)

type nativeAudioKey struct{}

type audioExtractor struct {
	path   string
	render func(context.Context, string, []byte, float64, float64, io.Writer) error
}

// WithNativeAudio enables original audio on a hosted video turn for a
// caller-selected, audio-capable account. ffmpegPath is deployment config only.
func WithNativeAudio(ctx context.Context, ffmpegPath string) context.Context {
	path := strings.TrimSpace(ffmpegPath)
	if path == "" {
		path = "ffmpeg"
	}
	return context.WithValue(ctx, nativeAudioKey{}, audioExtractor{path: path, render: runFFmpeg})
}

func audioForTurn(ctx context.Context, data []byte) (*audioExtractor, error) {
	a, enabled := ctx.Value(nativeAudioKey{}).(audioExtractor)
	if !enabled || !HasAudioTrack(data) {
		return nil, nil
	}
	// Check before the first upload or billable model call.
	path, err := exec.LookPath(a.path)
	if err != nil {
		return nil, AudioUnavailableError{"video audio processor unavailable"}
	}
	a.path = path
	return &a, nil
}

// audioBuffer limits subprocess output even when a malformed file contains
// misleading timestamps. Never retain or expose FFmpeg stderr.
type audioBuffer struct {
	data     []byte
	exceeded bool
}

func (b *audioBuffer) Write(p []byte) (int, error) {
	if len(p) > cap(b.data)-len(b.data) {
		b.exceeded = true
		return 0, io.ErrShortWrite
	}
	b.data = append(b.data, p...)
	return len(p), nil
}

func (a *audioExtractor) clip(ctx context.Context, data []byte, start, end float64, budget int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if !(start >= 0 && end > start && end-start <= maxAudioWindowSeconds) || int64(len(data)) > DefaultMaxFileBytes {
		return "", NewTurnError("invalid video audio interval or file size")
	}
	if budget <= len(audioPrefix) {
		return "", NewTurnError("video audio and frame budget exceeded")
	}
	select {
	case audioSlot <- struct{}{}:
		defer func() { <-audioSlot }()
	default:
		return "", AudioUnavailableError{"video audio processor busy; retry later"}
	}
	// Fixed 48 kbit/s MP3 plus encoder delay and frame padding. Reserve
	// both the seekable input copy and bounded binary output before allocation.
	maxBytes := min(int(math.Ceil((end-start)*6000))+4096, (budget-len(audioPrefix))/4*3)
	lease := WorkingLeaseFromContext(ctx)
	scratch := int64(len(data)+maxBytes) + (64 << 10)
	if err := lease.AddReadBytes(scratch); err != nil {
		return "", err
	}
	defer lease.ReleaseReadBytes(scratch)
	buf := &audioBuffer{data: make([]byte, 0, maxBytes)}
	decodeCtx, cancel := context.WithTimeout(ctx, audioTimeout)
	defer cancel()
	err := a.render(decodeCtx, a.path, data, start, end, buf)
	switch {
	case ctx.Err() != nil:
		return "", ctx.Err()
	case decodeCtx.Err() != nil:
		return "", AudioUnavailableError{"video audio processing timed out"}
	case buf.exceeded:
		return "", NewTurnError("video audio and frame budget exceeded")
	case err != nil:
		return "", err
	case len(buf.data) < 4 || buf.data[0] != 0xff || buf.data[1]&0xe0 != 0xe0:
		return "", NewTurnError("no decodable audio in requested video interval")
	}
	// The URL stays live for Turn.Prepare and every later replay.
	size := len(audioPrefix) + base64.StdEncoding.EncodedLen(len(buf.data))
	if err := lease.AddFrameBytes(int64(size)); err != nil {
		return "", err
	}
	var url strings.Builder
	url.Grow(size)
	url.WriteString(audioPrefix)
	enc := base64.NewEncoder(base64.StdEncoding, &url)
	if _, err := enc.Write(buf.data); err != nil {
		return "", NewTurnError("video audio encoding failed")
	}
	if err := enc.Close(); err != nil {
		return "", NewTurnError("video audio encoding failed")
	}
	return url.String(), nil
}

func runFFmpeg(ctx context.Context, path string, data []byte, start, end float64, w io.Writer) error {
	// Fixed command, no shell, no inherited secrets or diagnostic reports.
	// Only stdin can feed the forced MOV demuxer. External tracks, filesystem
	// input and network protocols are disabled even for untrusted containers.
	cmd := exec.CommandContext(ctx, path) // #nosec G204 -- administrator-configured executable only
	cmd.Env = []string{"LC_ALL=C"}
	cmd.WaitDelay = time.Second
	cmd.Stdout = w
	input, closeInput, err := audioInput(cmd, data)
	if err != nil {
		return AudioUnavailableError{"video audio input unavailable"}
	}
	defer closeInput()
	seconds := func(v float64) string { return strconv.FormatFloat(v, 'f', 6, 64) }
	cmd.Args = append(cmd.Args,
		"-nostdin", "-hide_banner", "-loglevel", "error", "-xerror",
		"-threads", "1", "-filter_threads", "1", "-max_alloc", "33554432", "-max_streams", "64", "-max_pixels", "67108864",
		"-protocol_whitelist", "fd,pipe", "-f", "mov", "-enable_drefs", "0", "-use_absolute_path", "0", "-ignore_chapters", "1",
		"-i", input, "-ss", seconds(start), "-t", seconds(end-start),
		"-map", "0:a:0", "-vn", "-sn", "-dn", "-map_metadata", "-1", "-map_chapters", "-1",
		"-threads", "1", "-ac", "1", "-ar", "16000", "-c:a", "libmp3lame", "-b:a", "48k",
		"-write_xing", "0", "-id3v2_version", "0", "-f", "mp3", "pipe:1",
	)
	if err := cmd.Run(); err != nil {
		if _, ok := errors.AsType[*exec.ExitError](err); ok {
			return NewTurnError("could not decode video audio track")
		}
		return AudioUnavailableError{"video audio processor unavailable"}
	}
	return nil
}
