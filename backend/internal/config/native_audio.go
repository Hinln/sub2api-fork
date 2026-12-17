package config

import (
	"fmt"
	"path/filepath"
	"slices"
)

// NativeAudioConfig limits verified native audio to opt-in OpenAI groups.
// Standalone admin probes do not turn on automatic probing or routing.
type NativeAudioConfig struct {
	Enabled              bool    `mapstructure:"enabled"`
	GroupIDs             []int64 `mapstructure:"group_ids"`
	AutoProbe            bool    `mapstructure:"auto_probe"`
	ProbeIntervalMinutes int     `mapstructure:"probe_interval_minutes"`
	TTLMinutes           int     `mapstructure:"ttl_minutes"`
	VideoEnabled         bool    `mapstructure:"video_enabled"`
	FFmpegPath           string  `mapstructure:"ffmpeg_path"`
}

func (c NativeAudioConfig) Includes(group *int64) bool {
	return c.Enabled && group != nil && *group > 0 && slices.Contains(c.GroupIDs, *group)
}

func (c NativeAudioConfig) validate() error {
	if !c.Enabled && !c.AutoProbe && !c.VideoEnabled {
		return nil
	}
	if !c.Enabled && c.VideoEnabled {
		return fmt.Errorf("gateway.native_audio.video_enabled requires enabled")
	}
	if len(c.GroupIDs) == 0 || slices.ContainsFunc(c.GroupIDs, func(i int64) bool { return i <= 0 }) {
		return fmt.Errorf("gateway.native_audio.group_ids requires explicit positive group IDs")
	}
	if c.TTLMinutes < 1 || c.TTLMinutes > 1440 {
		return fmt.Errorf("gateway.native_audio.ttl_minutes must be 1 to 1440")
	}
	if c.AutoProbe && (c.ProbeIntervalMinutes < 1 || c.ProbeIntervalMinutes >= c.TTLMinutes) {
		return fmt.Errorf("gateway.native_audio.probe_interval_minutes must be positive and less than ttl_minutes")
	}
	if c.VideoEnabled && !filepath.IsAbs(c.FFmpegPath) {
		return fmt.Errorf("gateway.native_audio.ffmpeg_path must be absolute")
	}
	return nil
}
