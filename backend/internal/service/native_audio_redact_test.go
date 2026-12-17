package service

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNativeAudioLogRedaction(t *testing.T) {
	for _, payload := range []string{
		"rejected data:audio/mpeg;base64,U0VDUkVU",
		"data:Audio/WAV;base64,U0VDUkVU",
		"{\"input_audio\":{\"data\":\"U0VDUkVU\",\"format\":\"wav\"}}",
		"{\"type\":\"input_audio\",\"data\":\"U0VDUkVU\"}",
		"{\"audio_url\":\"https://example.test/U0VDUkVU\"}",
		"data: {\"error\":{\"message\":\"data:audio\\/mpeg;base64,U0VDUkVU",
		"failed: {\\\"audio_url\\\":\\\"U0VDUkVU\\\"}",
		"{\"\\u0061udio_url\":\"U0VDUkVU\"}",
		"data\\u003aaudio\\u002fmpeg;base64,U0VDUkVU",
	} {
		require.True(t, ContainsAudioPayloadForLog([]byte(payload)))
		require.Equal(t, redactedAudioLog, RedactAudioForLog(payload))
		require.Equal(t, redactedAudioLog, SanitizeUpstreamErrorMessage(payload))
		out, _ := SanitizeOpsErrorBodyForQueue(payload)
		require.Equal(t, redactedAudioLog, out)
	}
	for _, ordinary := range []string{
		"Audio input is not supported by this model.",
		"Invalid parameter: 'input[0].content[0].audio_url'",
		"Missing input_audio, model does not support audio.",
		"{\"error\":{\"message\":\"invalid input_audio format\"}}",
		"unknown parameter \\u0061udio_url",
		"data: {\"error\":\"invalid_request_error\"}",
		"data:image/png;base64,AA==",
	} {
		require.False(t, ContainsAudioPayloadForLog([]byte(ordinary)))
		require.Equal(t, ordinary, RedactAudioForLog(ordinary))
		require.Equal(t, ordinary, SanitizeUpstreamErrorMessage(ordinary))
	}
	require.Equal(t, "url?key=***", SanitizeUpstreamErrorMessage("url?key=secret"))
}

func TestNativeAudioLogOpsQueueAndStorage(t *testing.T) {
	for _, queued := range []bool{true, false} {
		msg := "invalid data:audio/mpeg;base64,U0VDUkVU"
		body := "{\"error\":{\"message\":\"" + msg + "\"}}"
		detail := "{\"input_audio\":{\"data\":\"U0VDUkVU" + strings.Repeat("Q", 2048)
		entry := &OpsInsertErrorLogInput{
			ErrorMessage: msg, ErrorBody: body,
			UpstreamErrorMessage: &msg, UpstreamErrorDetail: &detail,
			UpstreamErrors: []*OpsUpstreamErrorEvent{{
				UpstreamStatusCode: 400, Message: msg, Detail: detail, UpstreamResponseBody: body,
			}},
		}
		assertRedacted := func() {
			t.Helper()
			require.Equal(t, redactedAudioLog, entry.ErrorMessage)
			require.Equal(t, redactedAudioLog, entry.ErrorBody)
			require.Equal(t, redactedAudioLog, *entry.UpstreamErrorMessage)
			require.Equal(t, redactedAudioLog, *entry.UpstreamErrorDetail)
			require.Nil(t, entry.UpstreamErrors)
			require.NotNil(t, entry.UpstreamErrorsJSON)
			require.NotContains(t, *entry.UpstreamErrorsJSON, "U0VDUkVU")
			events, err := ParseOpsUpstreamErrors(*entry.UpstreamErrorsJSON)
			require.NoError(t, err)
			require.Len(t, events, 1)
			require.Equal(t, 400, events[0].UpstreamStatusCode)
			require.Equal(t, redactedAudioLog, events[0].Message)
			require.Equal(t, redactedAudioLog, events[0].Detail)
			require.Equal(t, redactedAudioLog, events[0].UpstreamResponseBody)
		}
		if queued {
			entry.ErrorBody, _ = SanitizeOpsErrorBodyForQueue(entry.ErrorBody)
			require.NoError(t, SanitizeOpsUpstreamErrorsForQueue(entry))
			assertRedacted()
		}
		svc := OpsService{opsRepo: &opsRepoMock{}}
		_, ok, err := svc.prepareErrorLogInput(t.Context(), entry)
		require.NoError(t, err)
		require.True(t, ok)
		assertRedacted()
		require.Contains(t, msg, "U0VDUkVU")
		require.Contains(t, detail, "U0VDUkVU")
	}
}
