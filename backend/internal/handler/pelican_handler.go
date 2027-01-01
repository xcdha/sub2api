package handler

import (
	"database/sql"
	"errors"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type PelicanHandler struct {
	svc           *service.PelicanService
	apiKeyService *service.APIKeyService
}

func NewPelicanHandler(svc *service.PelicanService, apiKeyService *service.APIKeyService) *PelicanHandler {
	return &PelicanHandler{svc: svc, apiKeyService: apiKeyService}
}

func (h *PelicanHandler) AdminGetSettings(c *gin.Context) {
	cfg, err := h.svc.GetSettings(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, cfg)
}
func (h *PelicanHandler) AdminUpdateSettings(c *gin.Context) {
	var req service.PelicanSettings
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	cfg, err := h.svc.UpdateSettings(c.Request.Context(), req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, cfg)
}
func (h *PelicanHandler) AdminListPlans(c *gin.Context) {
	items, err := h.svc.ListPlans(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, items)
}
func (h *PelicanHandler) AdminCreatePlan(c *gin.Context) {
	var req service.PelicanPlan
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	p, err := h.svc.CreatePlan(c.Request.Context(), req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, p)
}
func (h *PelicanHandler) AdminUpdatePlan(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req service.PelicanPlan
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	p, err := h.svc.UpdatePlan(c.Request.Context(), id, req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, p)
}
func (h *PelicanHandler) AdminDeletePlan(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.svc.DeletePlan(c.Request.Context(), id); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"deleted": true})
}
func (h *PelicanHandler) AdminRunPlan(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	works, err := h.svc.RunPlanNow(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"works": works})
}
func (h *PelicanHandler) AdminListWorks(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "200"))
	groupID, _ := strconv.ParseInt(c.Query("group_id"), 10, 64)
	items, err := h.svc.ListWorks(c.Request.Context(), limit, groupID, c.Query("model"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, items)
}
func (h *PelicanHandler) AdminDeleteWork(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.svc.DeleteWork(c.Request.Context(), id); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"deleted": true})
}

// ---- Question bank ----
func (h *PelicanHandler) AdminListQuestions(c *gin.Context) {
	items, err := h.svc.ListQuestions(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, items)
}
func (h *PelicanHandler) AdminCreateQuestion(c *gin.Context) {
	var req struct {
		Prompt   string `json:"prompt"`
		Criteria string `json:"criteria"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	q, err := h.svc.CreateQuestion(c.Request.Context(), req.Prompt, req.Criteria)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, q)
}
func (h *PelicanHandler) AdminDeleteQuestion(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.svc.DeleteQuestion(c.Request.Context(), id); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"deleted": true})
}

// ---- User showcase & self-paid tests ----
func (h *PelicanHandler) UserShowcase(c *gin.Context) {
	cfg, err := h.svc.GetSettings(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if !cfg.Enabled || !cfg.ShowcaseEnabled {
		response.Success(c, gin.H{"enabled": false, "works": []service.PelicanWork{}, "settings": cfg})
		return
	}
	works, err := h.svc.ListWorks(c.Request.Context(), 200, 0, "")
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"enabled": true, "works": works, "settings": cfg})
}

func (h *PelicanHandler) UserListSelfTests(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	items, err := h.svc.ListSelfTests(c.Request.Context(), subject.UserID, 30)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, items)
}

func (h *PelicanHandler) UserCreateSelfTest(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	var req struct {
		GroupID         int64  `json:"group_id"`
		Model           string `json:"model"`
		ReasoningEffort string `json:"reasoning_effort"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	if h.apiKeyService != nil {
		groups, err := h.apiKeyService.GetAvailableGroups(c.Request.Context(), subject.UserID)
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		allowed := false
		for i := range groups {
			if groups[i].ID == req.GroupID {
				allowed = true
				break
			}
		}
		if !allowed {
			response.Forbidden(c, "无权使用该分组")
			return
		}
	}
	groupName := ""
	if h.apiKeyService != nil {
		if groups, err := h.apiKeyService.GetAvailableGroups(c.Request.Context(), subject.UserID); err == nil {
			for i := range groups {
				if groups[i].ID == req.GroupID {
					groupName = groups[i].Name
					break
				}
			}
		}
	}
	t, err := h.svc.CreateSelfTest(c.Request.Context(), subject.UserID, req.GroupID, groupName, req.Model, req.ReasoningEffort)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, t)
}

// ---- Public API (API Key authenticated) ----
func (h *PelicanHandler) PublicList(c *gin.Context) {
	cfg, err := h.svc.GetSettings(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if !cfg.Enabled || !cfg.ShowcaseEnabled || !cfg.AllowAPIAccess {
		c.JSON(403, gin.H{"error": "pelican showcase API is disabled"})
		return
	}
	items, err := h.svc.ListWorks(c.Request.Context(), 200, 0, "")
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	c.JSON(200, gin.H{"items": items, "count": len(items)})
}
func (h *PelicanHandler) PublicGet(c *gin.Context) {
	cfg, err := h.svc.GetSettings(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if !cfg.Enabled || !cfg.ShowcaseEnabled || !cfg.AllowAPIAccess {
		c.JSON(403, gin.H{"error": "pelican showcase API is disabled"})
		return
	}
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	work, err := h.svc.GetWork(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(404, gin.H{"error": "work not found"})
			return
		}
		response.ErrorFrom(c, err)
		return
	}
	c.JSON(200, work)
}
