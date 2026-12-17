package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sort"
	"time"

	"github.com/google/uuid"
)

const nativeAudioMaxPerTick = 6

func (s *AccountTestService) nativeAudioAutoProbeEnabled() bool {
	return s != nil && s.cfg != nil && s.cfg.Gateway.NativeAudio.AutoProbe && len(s.cfg.Gateway.NativeAudio.GroupIDs) > 0 && s.cfg.Gateway.NativeAudio.ProbeIntervalMinutes > 0
}

func (s *AccountTestService) nativeAudioDue(a *Account, now time.Time) bool {
	if !s.nativeAudioAutoProbeEnabled() || a == nil {
		return false
	}
	settings := s.cfg.Gateway.NativeAudio
	member := false
	for _, group := range settings.GroupIDs {
		if group > 0 && a.matchesSchedulingGroup(&group) {
			member = true
			break
		}
	}
	if !member {
		return false
	}
	state := NativeAudioStatus(a)
	interval := time.Duration(settings.ProbeIntervalMinutes) * time.Minute
	// Do not keep spending requests on unverified routes, especially while
	// access is denied. Admin probes remain available for a controlled recheck.
	switch {
	case state.HTTPStatus == http.StatusUnauthorized || state.HTTPStatus == http.StatusForbidden:
		if interval < 6*time.Hour {
			interval = 6 * time.Hour
		}
	case state.HTTPStatus == http.StatusTooManyRequests || state.Status == "unsupported":
		if interval < time.Hour {
			interval = time.Hour
		}
	}
	return state.CheckedAt == 0 || !now.Before(time.Unix(state.CheckedAt, 0).Add(interval))
}

// Reserve a short cooldown across replicas. This is a fixed-window limiter,
// not a releasable job lock. Losing Redis must not duplicate paid probes.
func (s *AccountTestService) nativeAudioPermit(ctx context.Context, key string, ttl time.Duration) bool {
	if s.nativeAudioLocks == nil {
		return true
	}
	acquired, err := s.nativeAudioLocks.TryAcquireLeaderLock(ctx, "native_audio:probe:"+key, uuid.NewString(), ttl)
	return err == nil && acquired
}

func (s *AccountTestService) runNativeAudioProbes(parent context.Context) {
	if !s.nativeAudioAutoProbeEnabled() || s.accountRepo == nil {
		return
	}
	ctx, cancel := context.WithTimeout(parent, 50*time.Second)
	defer cancel()
	if !s.nativeAudioPermit(ctx, "tick", 55*time.Second) {
		return
	}
	ctx = s.openaiGatewayService.withOpenAIQuotaAutoPauseContext(ctx)
	type candidate struct{ id, checked int64 }
	var due []candidate
	seen := make(map[int64]bool)
	for _, groupID := range s.cfg.Gateway.NativeAudio.GroupIDs {
		if groupID <= 0 || ctx.Err() != nil {
			continue
		}
		accounts, err := s.accountRepo.ListSchedulableByGroupIDAndPlatform(ctx, groupID, PlatformOpenAI)
		if err != nil {
			slog.Warn("native_audio_probe_list_failed", "group_id", groupID)
			continue
		}
		for i := range accounts {
			a := &accounts[i]
			if seen[a.ID] || !s.nativeAudioDue(a, time.Now()) || s.nativeAudioReady(ctx, a) != nil {
				continue
			}
			seen[a.ID] = true
			due = append(due, candidate{a.ID, NativeAudioStatus(a).CheckedAt})
		}
	}
	sort.SliceStable(due, func(i, j int) bool { return due[i].checked < due[j].checked })
	// Serial per instance. Re-read every account under its normal admission
	// checks; a group or account may have changed since the scan.
	deadline, _ := ctx.Deadline()
	attempts := 0
	// Bound both account lookups and actual inference attempts. A few busy
	// accounts at the head of the queue must not starve the other accounts.
	for _, c := range due[:min(len(due), 4*nativeAudioMaxPerTick)] {
		if attempts >= nativeAudioMaxPerTick || ctx.Err() != nil || time.Until(deadline) < nativeAudioTimeout {
			break
		}
		_, err := s.probeNativeAudio(ctx, c.id, true)
		if errors.Is(err, errNativeAudioBusy) || errors.Is(err, errNativeAudioNotReady) {
			continue
		}
		attempts++
		if errors.Is(err, errNativeAudioUnavailable) && ctx.Err() == nil {
			slog.Warn("native_audio_probe_unavailable", "account_id", c.id)
		}
	}
}

func nativeAudioAccountKey(id int64) string { return fmt.Sprintf("account:%d", id) }
