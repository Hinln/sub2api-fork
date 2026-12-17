package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNativeAudioConfigScope(t *testing.T) {
	id, other := int64(15), int64(45)
	var c NativeAudioConfig
	require.NoError(t, c.validate())
	require.False(t, c.Includes(&id))
	c.Enabled = true
	require.Error(t, c.validate())
	c.GroupIDs = []int64{id}
	c.TTLMinutes = 30
	c.ProbeIntervalMinutes = 15
	c.AutoProbe = true
	require.NoError(t, c.validate())
	require.True(t, c.Includes(&id))
	require.False(t, c.Includes(&other))
	require.False(t, c.Includes(nil))
	c.ProbeIntervalMinutes = 30
	require.Error(t, c.validate())
	c.AutoProbe = false
	c.VideoEnabled = true
	c.FFmpegPath = "ffmpeg"
	require.Error(t, c.validate())
}
