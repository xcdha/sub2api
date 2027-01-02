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
	started, err := h.svc.StartPlanNow(id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"started": started, "already_running": !started})
}

func (h *PelicanHandler) AdminPlanRunStatus(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	response.Success(c, gin.H{"running": h.svc.IsPlanRunning(id)})
}
func (h *PelicanHandler) AdminListWorks(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "200"))
	groupID, _ := strconv.ParseInt(c.Query("group_id"), 10, 64)
	items, err := h.svc.ListAdminWorks(c.Request.Context(), limit, groupID, c.Query("model"))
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
	candy, _ := h.svc.ListCandyResults(c.Request.Context(), 200, 0, "")
	response.Success(c, gin.H{"enabled": true, "works": works, "settings": cfg, "candy_results": candy})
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
		APIKeyID        int64  `json:"api_key_id"`
		GroupID         int64  `json:"group_id"`
		Model           string `json:"model"`
		ReasoningEffort string `json:"reasoning_effort"`
		MaxTokens       int    `json:"max_tokens"`
		Prompt          string `json:"prompt"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	groupID := req.GroupID
	groupName := ""
	if req.APIKeyID > 0 && h.apiKeyService != nil {
		key, err := h.apiKeyService.GetByID(c.Request.Context(), req.APIKeyID)
		if err != nil || key == nil || key.UserID != subject.UserID || key.GroupID == nil {
			response.Forbidden(c, "API 密钥不存在或不属于当前用户")
			return
		}
		groupID = *key.GroupID
		if key.Group != nil {
			groupName = key.Group.Name
		}
	}
	if groupID <= 0 {
		response.BadRequest(c, "请选择自己的 API 密钥")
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
			if groups[i].ID == groupID {
				allowed = true
				if groupName == "" {
					groupName = groups[i].Name
				}
				break
			}
		}
		if !allowed {
			response.Forbidden(c, "无权使用该分组")
			return
		}
	}
	t, err := h.svc.CreateSelfTest(c.Request.Context(), subject.UserID, groupID, groupName, req.Model, req.ReasoningEffort, req.APIKeyID, req.MaxTokens, req.Prompt)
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

// ---- Candy tests (degradation detection) ----
func (h *PelicanHandler) AdminListCandyConfigs(c *gin.Context) {
	items, err := h.svc.ListCandyConfigs(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, items)
}
func (h *PelicanHandler) AdminCreateCandyConfig(c *gin.Context) {
	var req service.PelicanCandyConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	item, err := h.svc.CreateCandyConfig(c.Request.Context(), req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, item)
}
func (h *PelicanHandler) AdminUpdateCandyConfig(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req service.PelicanCandyConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	item, err := h.svc.UpdateCandyConfig(c.Request.Context(), id, req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, item)
}
func (h *PelicanHandler) AdminDeleteCandyConfig(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.svc.DeleteCandyConfig(c.Request.Context(), id); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"deleted": true})
}
func (h *PelicanHandler) AdminRunCandyConfig(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	res, err := h.svc.RunCandyConfigNow(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, res)
}
func (h *PelicanHandler) AdminListCandyResults(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "200"))
	items, err := h.svc.ListCandyResults(c.Request.Context(), limit, 0, "")
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, items)
}

func (h *PelicanHandler) AdminClearSelfTests(c *gin.Context) {
	deletedTests, deletedWorks, err := h.svc.ClearSelfTestRecords(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"deleted_self_tests": deletedTests, "deleted_works": deletedWorks})
}

func (h *PelicanHandler) AdminListCandyQuestions(c *gin.Context) {
	items, err := h.svc.ListCandyQuestions(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, items)
}
func (h *PelicanHandler) AdminCreateCandyQuestion(c *gin.Context) {
	var req struct {
		Question       string `json:"question"`
		ExpectedAnswer string `json:"expected_answer"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	q, err := h.svc.CreateCandyQuestion(c.Request.Context(), req.Question, req.ExpectedAnswer)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, q)
}
func (h *PelicanHandler) AdminDeleteCandyQuestion(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.svc.DeleteCandyQuestion(c.Request.Context(), id); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"deleted": true})
}

func (h *PelicanHandler) UserDeleteSelfTest(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.svc.DeleteSelfTest(c.Request.Context(), subject.UserID, id); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	response.Success(c, gin.H{"deleted": true})
}
