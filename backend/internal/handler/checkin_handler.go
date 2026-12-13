package handler

import (
	"errors"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	middleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// CheckinHandler serves the daily check-in endpoints.
type CheckinHandler struct {
	checkin *service.CheckinService
}

// NewCheckinHandler builds the handler.
func NewCheckinHandler(checkin *service.CheckinService) *CheckinHandler {
	return &CheckinHandler{checkin: checkin}
}

func checkinPageParams(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	return page, size
}

func (h *CheckinHandler) requireSubject(c *gin.Context) (int64, bool) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not found in context")
		return 0, false
	}
	return subject.UserID, true
}

// Status returns the current user's check-in state.
func (h *CheckinHandler) Status(c *gin.Context) {
	userID, ok := h.requireSubject(c)
	if !ok {
		return
	}
	data, err := h.checkin.Status(c.Request.Context(), userID, c.Query("month"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, data)
}

// CheckIn performs the sign-in and credits the reward.
func (h *CheckinHandler) CheckIn(c *gin.Context) {
	userID, ok := h.requireSubject(c)
	if !ok {
		return
	}
	data, err := h.checkin.CheckIn(c.Request.Context(), userID, c.ClientIP())
	if err != nil {
		switch {
		case errors.Is(err, service.ErrCheckinDisabled):
			response.Forbidden(c, "签到功能未开启")
		case errors.Is(err, service.ErrCheckinAlreadyChecked):
			response.BadRequest(c, "今天已经签到过了")
		default:
			response.ErrorFrom(c, err)
		}
		return
	}
	response.Success(c, data)
}

// History returns the current user's paginated sign-in history.
func (h *CheckinHandler) History(c *gin.Context) {
	userID, ok := h.requireSubject(c)
	if !ok {
		return
	}
	page, size := checkinPageParams(c)
	data, err := h.checkin.History(c.Request.Context(), userID, page, size)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, data)
}

// AdminConfig returns the admin feature configuration.
func (h *CheckinHandler) AdminConfig(c *gin.Context) {
	data, err := h.checkin.Config(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, data)
}

type saveCheckinConfigRequest struct {
	Enabled *bool     `json:"enabled"`
	Rewards []float64 `json:"rewards"`
}

// SaveAdminConfig persists the admin feature configuration.
func (h *CheckinHandler) SaveAdminConfig(c *gin.Context) {
	var req saveCheckinConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	enabled := false
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	data, err := h.checkin.SaveConfig(c.Request.Context(), enabled, req.Rewards)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, data)
}

// AdminStats returns the aggregate dashboard numbers.
func (h *CheckinHandler) AdminStats(c *gin.Context) {
	data, err := h.checkin.Stats(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, data)
}

// AdminRecords returns the paginated admin record table.
func (h *CheckinHandler) AdminRecords(c *gin.Context) {
	page, size := checkinPageParams(c)
	data, err := h.checkin.Records(c.Request.Context(), page, size)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, data)
}
