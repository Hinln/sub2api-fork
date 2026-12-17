package service

import (
	"bytes"
	"regexp"
	"strings"
)

const redactedAudioLog = "[REDACTED AUDIO]"

// Match both Responses data URLs and Chat Completions input_audio.data.
// Error messages may quote an escaped JSON object or end mid-payload.
var (
	audioLogPayload = regexp.MustCompile(`(?i)data:\s*audio(?:\\*/|;)|["'](?:audio_url|input_audio)\\*["']\s*:|["']type\\*["']\s*:\s*\\*["']input_audio\\*["']`)
	audioLogEscape  = regexp.MustCompile(`\\u00[0-9a-fA-F]{2}`)
)

// ContainsAudioPayloadForLog detects audio in malformed request bodies as well
// as complete JSON. Inspect before taking head/tail snippets: a tail may
// contain only Base64, without any indication of the original content type.
func ContainsAudioPayloadForLog(body []byte) bool {
	// Avoid copying or running a regexp over a multi-MiB failed upload.
	// For those bodies conservatively omit snippets on escaped ASCII or
	// any audio marker, even if we cannot recover its surrounding syntax.
	if len(body) > 512<<10 {
		for i := 0; i+5 <= len(body); i++ {
			if (body[i] == 'a' || body[i] == 'A') && (body[i+1] == 'u' || body[i+1] == 'U') &&
				bytes.EqualFold(body[i:i+5], []byte("audio")) {
				return true
			}
		}
		return bytes.Contains(body, []byte(`\u00`))
	}
	if bytes.Contains(body, []byte(`\u00`)) {
		body = audioLogEscape.ReplaceAllFunc(body, func(escape []byte) []byte {
			r, _ := parseJSONHex4(escape[2:])
			return []byte{byte(r)}
		})
	}
	return audioLogPayload.Match(body)
}

// RedactAudioForLog removes the entire affected log field, including any
// continuation after a truncated data URL. Do not use it on forwarded media.
func RedactAudioForLog(value string) string {
	if !strings.ContainsAny(value, ":\\") {
		return value
	}
	if ContainsAudioPayloadForLog([]byte(value)) {
		return redactedAudioLog
	}
	return value
}
