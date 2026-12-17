package admin

import (
	"net/http"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// NativeAudioStatus returns the last synthetic challenge outcome only.
func (h *AccountHandler) NativeAudioStatus(c *gin.Context) { h.nativeAudio(c, false) }

// ProbeNativeAudio never accepts arbitrary user media, prompts or destinations.
func (h *AccountHandler) ProbeNativeAudio(c *gin.Context) { h.nativeAudio(c, true) }

func (h *AccountHandler) nativeAudio(c *gin.Context, probe bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid account ID")
		return
	}
	if h == nil || h.accountTestService == nil {
		response.ErrorWithDetails(c, http.StatusServiceUnavailable, "Native audio probe temporarily unavailable", "NATIVE_AUDIO_UNAVAILABLE", nil)
		return
	}
	var state service.NativeAudioState
	if probe {
		state, err = h.accountTestService.ProbeNativeAudio(c.Request.Context(), id)
	} else {
		state, err = h.accountTestService.GetNativeAudioStatus(c.Request.Context(), id)
	}
	if response.ErrorFrom(c, err) {
		return
	}
	response.Success(c, state)
}
