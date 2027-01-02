package service

import (
	"bufio"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
)

const defaultPelicanPrompt = "创建一个HTML，内容是SVG绘制一个鹈鹕骑自行车的2D动画，你不需要任何测试"

type PelicanSettings struct {
	Enabled                   bool    `json:"enabled"`
	ShowcaseEnabled           bool    `json:"showcase_enabled"`
	AllowAPIAccess            bool    `json:"allow_api_access"`
	MaxItems                  int     `json:"max_items"`
	RetentionDays             int     `json:"retention_days"`
	SelfTestPriceUSD          float64 `json:"self_test_price_usd"`
	SelfTestFixedPriceEnabled bool    `json:"self_test_fixed_price_enabled"`
}

type PelicanQuestion struct {
	ID        int64     `json:"id"`
	Prompt    string    `json:"prompt"`
	Criteria  string    `json:"criteria"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type PelicanSelfTest struct {
	ID              int64     `json:"id"`
	UserID          int64     `json:"user_id"`
	GroupID         int64     `json:"group_id"`
	GroupName       string    `json:"group_name"`
	Model           string    `json:"model"`
	ReasoningEffort string    `json:"reasoning_effort"`
	Prompt          string    `json:"prompt"`
	APIKeyID        *int64    `json:"api_key_id,omitempty"`
	MaxTokens       int       `json:"max_tokens"`
	Status          string    `json:"status"`
	WorkID          *int64    `json:"work_id,omitempty"`
	CostUSD         float64   `json:"cost_usd"`
	ErrorMessage    string    `json:"error_message"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type PelicanPlan struct {
	ID                int64      `json:"id"`
	GroupID           int64      `json:"group_id"`
	GroupName         string     `json:"group_name"`
	Model             string     `json:"model"`
	ReasoningEffort   string     `json:"reasoning_effort"`
	Prompt            string     `json:"prompt"`
	Enabled           bool       `json:"enabled"`
	IntervalMinutes   int        `json:"interval_minutes"`
	Samples           int        `json:"samples"`
	MaxTokens         int        `json:"max_tokens"`
	UseRandomQuestion bool       `json:"use_random_question"`
	CandyEnabled      bool       `json:"candy_enabled"`
	NextRunAt         *time.Time `json:"next_run_at,omitempty"`
	LastRunAt         *time.Time `json:"last_run_at,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type PelicanWork struct {
	ID              int64      `json:"id"`
	PlanID          *int64     `json:"plan_id,omitempty"`
	GroupID         int64      `json:"group_id"`
	GroupName       string     `json:"group_name"`
	Model           string     `json:"model"`
	ReasoningEffort string     `json:"reasoning_effort"`
	Prompt          string     `json:"prompt"`
	Content         string     `json:"content,omitempty"`
	Format          string     `json:"format"`
	Status          string     `json:"status"`
	DurationMs      int        `json:"duration_ms"`
	ErrorMessage    string     `json:"error_message,omitempty"`
	Source          string     `json:"source"`
	AccountID       int64      `json:"account_id,omitempty"`
	AccountName     string     `json:"account_name,omitempty"`
	UpstreamURL     string     `json:"upstream_url,omitempty"`
	CandyEnabled    bool       `json:"candy_enabled"`
	CandyQuestion   string     `json:"candy_question,omitempty"`
	CandyVerdict    string     `json:"candy_verdict,omitempty"`
	CandyAnswer     string     `json:"candy_answer,omitempty"`
	CandyError      string     `json:"candy_error,omitempty"`
	CandyCheckedAt  *time.Time `json:"candy_checked_at,omitempty"`
	Score           int        `json:"score"`
	CandyScore      int        `json:"candy_score"`
	CreatedAt       time.Time  `json:"created_at"`
}

type PelicanService struct {
	db             *sql.DB
	accountRepo    AccountRepository
	settingService *SettingService
	pricingService *PricingService
	httpClient     *http.Client
	planRunMu      sync.Mutex
	planRunning    map[int64]bool
}

func NewPelicanService(db *sql.DB, accountRepo AccountRepository, settingService *SettingService, pricingService *PricingService) *PelicanService {
	return &PelicanService{db: db, accountRepo: accountRepo, settingService: settingService, pricingService: pricingService, httpClient: &http.Client{Timeout: 180 * time.Second}, planRunning: make(map[int64]bool)}
}

type pelicanUsage struct {
	InputTokens      int64
	OutputTokens     int64
	CacheReadTokens  int64
	CacheWriteTokens int64
}

// Start launches a lightweight minute scheduler; safe to call once at startup.
func (s *PelicanService) Start() {
	if s == nil || s.db == nil {
		return
	}
	go func() {
		s.backfillWorkScores(context.Background())
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			s.runDue(context.Background())
			s.runDueCandy(context.Background())
		}
	}()
}

func (s *PelicanService) GetSettings(ctx context.Context) (*PelicanSettings, error) {
	cfg := &PelicanSettings{}
	read := func() error {
		return s.db.QueryRowContext(ctx, `SELECT enabled, showcase_enabled, allow_api_access, max_items, retention_days, self_test_price_usd, self_test_fixed_price_enabled FROM pelican_settings WHERE id = 1`).
			Scan(&cfg.Enabled, &cfg.ShowcaseEnabled, &cfg.AllowAPIAccess, &cfg.MaxItems, &cfg.RetentionDays, &cfg.SelfTestPriceUSD, &cfg.SelfTestFixedPriceEnabled)
	}
	err := read()
	if errors.Is(err, sql.ErrNoRows) {
		_, _ = s.db.ExecContext(ctx, `INSERT INTO pelican_settings (id) VALUES (1) ON CONFLICT (id) DO NOTHING`)
		err = read()
	}
	if err != nil {
		return nil, fmt.Errorf("get pelican settings: %w", err)
	}
	cfg.MaxItems = clampInt(cfg.MaxItems, 1, 200)
	cfg.RetentionDays = clampInt(cfg.RetentionDays, 1, 180)
	return cfg, nil
}

func (s *PelicanService) UpdateSettings(ctx context.Context, cfg PelicanSettings) (*PelicanSettings, error) {
	cfg.MaxItems = clampInt(cfg.MaxItems, 1, 200)
	cfg.RetentionDays = clampInt(cfg.RetentionDays, 1, 180)
	if cfg.SelfTestPriceUSD < 0 || cfg.SelfTestPriceUSD > 100 {
		cfg.SelfTestPriceUSD = 0.05
	}
	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO pelican_settings (id, enabled, showcase_enabled, allow_api_access, max_items, retention_days, self_test_price_usd, self_test_fixed_price_enabled, updated_at)
		VALUES (1, $1, $2, $3, $4, $5, $6, $7, NOW())
		ON CONFLICT (id) DO UPDATE SET enabled=$1, showcase_enabled=$2, allow_api_access=$3, max_items=$4, retention_days=$5, self_test_price_usd=$6, self_test_fixed_price_enabled=$7, updated_at=NOW()`,
		cfg.Enabled, cfg.ShowcaseEnabled, cfg.AllowAPIAccess, cfg.MaxItems, cfg.RetentionDays, cfg.SelfTestPriceUSD, cfg.SelfTestFixedPriceEnabled); err != nil {
		return nil, fmt.Errorf("update pelican settings: %w", err)
	}
	// 同步公开设置，用户侧边栏据此显隐。
	enabled := "false"
	if cfg.Enabled {
		enabled = "true"
	}
	sidebar := "false"
	if cfg.Enabled && cfg.ShowcaseEnabled {
		sidebar = "true"
	}
	_, _ = s.db.ExecContext(ctx, `INSERT INTO settings (key, value, updated_at) VALUES ('pelican_enabled', $1, NOW()) ON CONFLICT (key) DO UPDATE SET value=EXCLUDED.value, updated_at=NOW()`, enabled)
	_, _ = s.db.ExecContext(ctx, `INSERT INTO settings (key, value, updated_at) VALUES ('pelican_sidebar_enabled', $1, NOW()) ON CONFLICT (key) DO UPDATE SET value=EXCLUDED.value, updated_at=NOW()`, sidebar)
	s.settingService.InvalidateCaches()
	return s.GetSettings(ctx)
}

func (s *PelicanService) ListPlans(ctx context.Context) ([]PelicanPlan, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, group_id, group_name, model, reasoning_effort, prompt, enabled,
		       interval_minutes, samples, max_tokens, use_random_question, candy_enabled, next_run_at, last_run_at, created_at, updated_at
		FROM pelican_plans ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]PelicanPlan, 0)
	for rows.Next() {
		var p PelicanPlan
		var next, last sql.NullTime
		if err := rows.Scan(&p.ID, &p.GroupID, &p.GroupName, &p.Model, &p.ReasoningEffort, &p.Prompt,
			&p.Enabled, &p.IntervalMinutes, &p.Samples, &p.MaxTokens, &p.UseRandomQuestion, &p.CandyEnabled, &next, &last, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		if next.Valid {
			t := next.Time
			p.NextRunAt = &t
		}
		if last.Valid {
			t := last.Time
			p.LastRunAt = &t
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *PelicanService) CreatePlan(ctx context.Context, p PelicanPlan) (*PelicanPlan, error) {
	if p.GroupID <= 0 {
		return nil, errors.New("group_id is required")
	}
	p.Model = strings.TrimSpace(p.Model)
	p.Prompt = strings.TrimSpace(p.Prompt)
	if p.UseRandomQuestion {
		p.Prompt = ""
	}
	p.IntervalMinutes = clampInt(p.IntervalMinutes, 1, 10080)
	p.Samples = clampInt(p.Samples, 1, 4)
	var out PelicanPlan
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO pelican_plans (group_id, group_name, model, reasoning_effort, prompt, enabled, interval_minutes, samples, max_tokens, use_random_question, candy_enabled, next_run_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,NOW())
		RETURNING id, group_id, group_name, model, reasoning_effort, prompt, enabled, interval_minutes, samples, max_tokens, use_random_question, candy_enabled, next_run_at, created_at, updated_at`,
		p.GroupID, p.GroupName, p.Model, strings.TrimSpace(p.ReasoningEffort), p.Prompt, p.Enabled, p.IntervalMinutes, p.Samples, normalizePelicanMaxTokens(p.MaxTokens), p.UseRandomQuestion, p.CandyEnabled).
		Scan(&out.ID, &out.GroupID, &out.GroupName, &out.Model, &out.ReasoningEffort, &out.Prompt, &out.Enabled,
			&out.IntervalMinutes, &out.Samples, &out.MaxTokens, &out.UseRandomQuestion, &out.CandyEnabled, &out.NextRunAt, &out.CreatedAt, &out.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *PelicanService) UpdatePlan(ctx context.Context, id int64, p PelicanPlan) (*PelicanPlan, error) {
	p.Model = strings.TrimSpace(p.Model)
	p.Prompt = strings.TrimSpace(p.Prompt)
	if p.UseRandomQuestion {
		p.Prompt = ""
	}
	p.IntervalMinutes = clampInt(p.IntervalMinutes, 1, 10080)
	p.Samples = clampInt(p.Samples, 1, 4)
	var out PelicanPlan
	err := s.db.QueryRowContext(ctx, `
		UPDATE pelican_plans SET group_id=$1, group_name=$2, model=$3, reasoning_effort=$4, prompt=$5,
		       enabled=$6, interval_minutes=$7, samples=$8, max_tokens=$9, use_random_question=$10, candy_enabled=$11, updated_at=NOW()
		WHERE id=$12
		RETURNING id, group_id, group_name, model, reasoning_effort, prompt, enabled, interval_minutes, samples, max_tokens, use_random_question, candy_enabled,
		          next_run_at, last_run_at, created_at, updated_at`,
		p.GroupID, p.GroupName, p.Model, strings.TrimSpace(p.ReasoningEffort), p.Prompt, p.Enabled, p.IntervalMinutes, p.Samples, normalizePelicanMaxTokens(p.MaxTokens), p.UseRandomQuestion, p.CandyEnabled, id).
		Scan(&out.ID, &out.GroupID, &out.GroupName, &out.Model, &out.ReasoningEffort, &out.Prompt, &out.Enabled,
			&out.IntervalMinutes, &out.Samples, &out.MaxTokens, &out.UseRandomQuestion, &out.CandyEnabled, &out.NextRunAt, &out.LastRunAt, &out.CreatedAt, &out.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *PelicanService) DeletePlan(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM pelican_plans WHERE id=$1`, id)
	return err
}

func (s *PelicanService) ListWorks(ctx context.Context, limit int, groupID int64, model string) ([]PelicanWork, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	query := `SELECT id, plan_id, group_id, group_name, model, reasoning_effort, prompt, content, format, status, duration_ms, error_message, COALESCE(source,'admin'), account_id, account_name, upstream_url, candy_enabled, candy_question, candy_verdict, candy_answer, candy_error, candy_checked_at, score, candy_score, created_at
		FROM pelican_works WHERE status='success'`
	args := []any{}
	if groupID > 0 {
		args = append(args, groupID)
		query += fmt.Sprintf(" AND group_id=$%d", len(args))
	}
	if strings.TrimSpace(model) != "" {
		args = append(args, strings.TrimSpace(model))
		query += fmt.Sprintf(" AND model=$%d", len(args))
	}
	args = append(args, limit)
	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d", len(args))
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]PelicanWork, 0)
	for rows.Next() {
		var w PelicanWork
		var planID sql.NullInt64
		var candyAt sql.NullTime
		if err := rows.Scan(&w.ID, &planID, &w.GroupID, &w.GroupName, &w.Model, &w.ReasoningEffort, &w.Prompt,
			&w.Content, &w.Format, &w.Status, &w.DurationMs, &w.ErrorMessage, &w.Source, &w.AccountID, &w.AccountName, &w.UpstreamURL, &w.CandyEnabled, &w.CandyQuestion, &w.CandyVerdict, &w.CandyAnswer, &w.CandyError, &candyAt, &w.Score, &w.CandyScore, &w.CreatedAt); err != nil {
			return nil, err
		}
		if planID.Valid {
			id := planID.Int64
			w.PlanID = &id
		}
		if candyAt.Valid {
			t := candyAt.Time
			w.CandyCheckedAt = &t
		}
		w.AccountID = 0
		w.AccountName = ""
		w.UpstreamURL = ""
		out = append(out, w)
	}
	return out, rows.Err()
}

func (s *PelicanService) ListAdminWorks(ctx context.Context, limit int, groupID int64, model string) ([]PelicanWork, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	query := `SELECT id, plan_id, group_id, group_name, model, reasoning_effort, prompt, content, format, status, duration_ms, error_message, COALESCE(source,'admin'), account_id, account_name, upstream_url, candy_enabled, candy_question, candy_verdict, candy_answer, candy_error, candy_checked_at, score, candy_score, created_at
		FROM pelican_works WHERE 1=1`
	args := []any{}
	if groupID > 0 {
		args = append(args, groupID)
		query += fmt.Sprintf(" AND group_id=$%d", len(args))
	}
	if strings.TrimSpace(model) != "" {
		args = append(args, strings.TrimSpace(model))
		query += fmt.Sprintf(" AND model=$%d", len(args))
	}
	args = append(args, limit)
	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d", len(args))
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]PelicanWork, 0)
	for rows.Next() {
		var w PelicanWork
		var planID sql.NullInt64
		var candyAt sql.NullTime
		if err := rows.Scan(&w.ID, &planID, &w.GroupID, &w.GroupName, &w.Model, &w.ReasoningEffort, &w.Prompt,
			&w.Content, &w.Format, &w.Status, &w.DurationMs, &w.ErrorMessage, &w.Source, &w.AccountID, &w.AccountName, &w.UpstreamURL, &w.CandyEnabled, &w.CandyQuestion, &w.CandyVerdict, &w.CandyAnswer, &w.CandyError, &candyAt, &w.Score, &w.CandyScore, &w.CreatedAt); err != nil {
			return nil, err
		}
		if planID.Valid {
			id := planID.Int64
			w.PlanID = &id
		}
		if candyAt.Valid {
			t := candyAt.Time
			w.CandyCheckedAt = &t
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

func (s *PelicanService) DeleteSelfTest(ctx context.Context, userID, id int64) error {
	var status string
	var workID sql.NullInt64
	err := s.db.QueryRowContext(ctx, `SELECT status, work_id FROM pelican_self_tests WHERE id=$1 AND user_id=$2`, id, userID).Scan(&status, &workID)
	if err != nil {
		return err
	}
	if status == "pending" || status == "running" {
		return errors.New("任务进行中，暂不能清除")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM pelican_self_tests WHERE id=$1 AND user_id=$2`, id, userID); err != nil {
		return err
	}
	if workID.Valid {
		_, _ = tx.ExecContext(ctx, `DELETE FROM pelican_works WHERE id=$1 AND source='self'`, workID.Int64)
	}
	return tx.Commit()
}

func (s *PelicanService) ClearSelfTestRecords(ctx context.Context) (int64, int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, err
	}
	defer func() { _ = tx.Rollback() }()
	resWorks, err := tx.ExecContext(ctx, `DELETE FROM pelican_works WHERE source='self'`)
	if err != nil {
		return 0, 0, err
	}
	deletedWorks, _ := resWorks.RowsAffected()
	resTests, err := tx.ExecContext(ctx, `DELETE FROM pelican_self_tests`)
	if err != nil {
		return 0, 0, err
	}
	deletedTests, _ := resTests.RowsAffected()
	if err := tx.Commit(); err != nil {
		return 0, 0, err
	}
	return deletedTests, deletedWorks, nil
}

func (s *PelicanService) GetWork(ctx context.Context, id int64) (*PelicanWork, error) {
	var w PelicanWork
	var planID sql.NullInt64
	var candyAt sql.NullTime
	err := s.db.QueryRowContext(ctx, `SELECT id, plan_id, group_id, group_name, model, reasoning_effort, prompt, content, format, status, duration_ms, error_message, COALESCE(source,'admin'), account_id, account_name, upstream_url, candy_enabled, candy_question, candy_verdict, candy_answer, candy_error, candy_checked_at, score, candy_score, created_at FROM pelican_works WHERE id=$1 AND status='success'`, id).
		Scan(&w.ID, &planID, &w.GroupID, &w.GroupName, &w.Model, &w.ReasoningEffort, &w.Prompt, &w.Content, &w.Format, &w.Status, &w.DurationMs, &w.ErrorMessage, &w.Source, &w.AccountID, &w.AccountName, &w.UpstreamURL, &w.CandyEnabled, &w.CandyQuestion, &w.CandyVerdict, &w.CandyAnswer, &w.CandyError, &candyAt, &w.Score, &w.CandyScore, &w.CreatedAt)
	if err != nil {
		return nil, err
	}
	if planID.Valid {
		v := planID.Int64
		w.PlanID = &v
	}
	if candyAt.Valid {
		t := candyAt.Time
		w.CandyCheckedAt = &t
	}
	w.AccountID = 0
	w.AccountName = ""
	w.UpstreamURL = ""
	return &w, nil
}

func (s *PelicanService) DeleteWork(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM pelican_works WHERE id=$1`, id)
	return err
}

func (s *PelicanService) RunPlanNow(ctx context.Context, id int64) ([]PelicanWork, error) {
	var p PelicanPlan
	err := s.db.QueryRowContext(ctx, `
		SELECT id, group_id, group_name, model, reasoning_effort, prompt, enabled, interval_minutes, samples, max_tokens, use_random_question, candy_enabled
		FROM pelican_plans WHERE id=$1`, id).
		Scan(&p.ID, &p.GroupID, &p.GroupName, &p.Model, &p.ReasoningEffort, &p.Prompt, &p.Enabled, &p.IntervalMinutes, &p.Samples, &p.MaxTokens, &p.UseRandomQuestion, &p.CandyEnabled)
	if err != nil {
		return nil, err
	}
	return s.runPlan(ctx, &p)
}

func (s *PelicanService) StartPlanNow(id int64) (bool, error) {
	s.planRunMu.Lock()
	if s.planRunning[id] {
		s.planRunMu.Unlock()
		return false, nil
	}
	s.planRunning[id] = true
	s.planRunMu.Unlock()
	go func() {
		defer func() {
			s.planRunMu.Lock()
			delete(s.planRunning, id)
			s.planRunMu.Unlock()
		}()
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Minute)
		defer cancel()
		if _, err := s.RunPlanNow(ctx, id); err != nil {
			logger.LegacyPrintf("service.pelican", "manual run plan=%d failed: %v", id, err)
		}
	}()
	return true, nil
}

func (s *PelicanService) IsPlanRunning(id int64) bool {
	s.planRunMu.Lock()
	defer s.planRunMu.Unlock()
	return s.planRunning[id]
}

func (s *PelicanService) runDue(ctx context.Context) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id FROM pelican_plans WHERE enabled=TRUE AND next_run_at <= NOW() ORDER BY next_run_at LIMIT 4`)
	if err != nil {
		return
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	rows.Close()
	for _, id := range ids {
		started, err := s.StartPlanNow(id)
		if err != nil {
			logger.LegacyPrintf("service.pelican", "run plan=%d failed: %v", id, err)
			continue
		}
		if !started {
			logger.LegacyPrintf("service.pelican", "run plan=%d skipped: already running", id)
		}
	}
}

func (s *PelicanService) runPlan(ctx context.Context, p *PelicanPlan) ([]PelicanWork, error) {
	accounts, err := s.accountRepo.ListSchedulableByGroupID(ctx, p.GroupID)
	if err != nil {
		return nil, err
	}
	if len(accounts) == 0 {
		accounts, err = s.accountRepo.ListByGroup(ctx, p.GroupID)
		if err != nil {
			return nil, err
		}
	}
	works := make([]PelicanWork, 0, len(accounts))
	if p.UseRandomQuestion {
		if prompt, err := s.randomQuestionPrompt(ctx); err == nil && prompt != "" {
			p.Prompt = prompt
		} else {
			p.Prompt = defaultPelicanPrompt
		}
	}
	if strings.TrimSpace(p.Prompt) == "" {
		p.Prompt = defaultPelicanPrompt
	}
	if len(accounts) == 0 {
		work := s.saveWork(ctx, p, "failed", "", "svg", 0, "分组下没有可用账号", nil)
		return []PelicanWork{work}, errors.New("分组下没有可用账号")
	}
	model := strings.TrimSpace(p.Model)
	for i := 0; i < clampInt(p.Samples, 1, 4); i++ {
		acc := &accounts[i%len(accounts)]
		if model == "" {
			model = acc.GetMappedModel("")
			if model == "" {
				model = "gpt-5"
			}
			p.Model = model
		}
		start := time.Now()
		text, _, callErr := s.callModel(ctx, acc, model, p.Prompt, normalizePelicanMaxTokens(p.MaxTokens))
		duration := int(time.Since(start).Milliseconds())
		if callErr != nil {
			works = append(works, s.saveWork(ctx, p, "failed", "", "svg", duration, callErr.Error(), acc))
			continue
		}
		artwork, format := extractPelicanArtwork(text)
		if artwork == "" {
			works = append(works, s.saveWork(ctx, p, "failed", "", "svg", duration, "模型未返回有效的 HTML/SVG 作品", acc))
			continue
		}
		candyEnabled := p.CandyEnabled
		candyQuestion, candyVerdict, candyAnswer, candyError := "", "", "", ""
		candyScore := 0
		var candyAt *time.Time
		if candyEnabled {
			candyQuestion, candyVerdict, candyAnswer, candyError = s.runWorkCandy(ctx, acc, model)
			if candyVerdict == "correct" {
				candyScore = 100
			} else {
				candyScore = 0
			}
			now := time.Now()
			candyAt = &now
		}
		var planID *int64
		if p.ID > 0 {
			id := p.ID
			planID = &id
		}
		works = append(works, s.insertWork(ctx, planID, p.GroupID, p.GroupName, p.Model, p.ReasoningEffort, p.Prompt, "success", artwork, format, duration, "", "admin", nil, acc.ID, acc.Name, acc.GetBaseURL(), candyEnabled, candyQuestion, candyVerdict, candyAnswer, candyError, candyAt, scorePelicanArtwork(artwork, p.Prompt), candyScore))
	}
	_, _ = s.db.ExecContext(ctx, `UPDATE pelican_plans SET last_run_at=NOW(), next_run_at=NOW() + ($2 || ' minutes')::interval, updated_at=NOW() WHERE id=$1`,
		p.ID, clampInt(p.IntervalMinutes, 1, 10080))
	s.prune(ctx)
	return works, nil
}

func (s *PelicanService) saveWork(ctx context.Context, p *PelicanPlan, status, content, format string, duration int, errMsg string, acc *Account) PelicanWork {
	var planID *int64
	if p != nil && p.ID > 0 {
		id := p.ID
		planID = &id
	}
	var accountID int64
	var accountName, upstreamURL string
	if acc != nil {
		accountID = acc.ID
		accountName = acc.Name
		upstreamURL = acc.GetBaseURL()
	}
	return s.insertWork(ctx, planID, p.GroupID, p.GroupName, p.Model, p.ReasoningEffort, p.Prompt, status, content, format, duration, errMsg, "admin", nil, accountID, accountName, upstreamURL, false, "", "", "", "", nil, 0, 0)
}

func (s *PelicanService) insertWork(ctx context.Context, planID *int64, groupID int64, groupName, model, effort, prompt, status, content, format string, duration int, errMsg, source string, userID *int64, accountID int64, accountName, upstreamURL string, candyEnabled bool, candyQuestion, candyVerdict, candyAnswer, candyError string, candyAt *time.Time, score, candyScore int) PelicanWork {
	w := PelicanWork{PlanID: planID, GroupID: groupID, GroupName: groupName, Model: model, ReasoningEffort: effort, Prompt: prompt, Content: content, Format: format, Status: status, DurationMs: duration, ErrorMessage: errMsg, Source: source, AccountID: accountID, AccountName: accountName, UpstreamURL: upstreamURL, CandyEnabled: candyEnabled, CandyQuestion: candyQuestion, CandyVerdict: candyVerdict, CandyAnswer: candyAnswer, CandyError: candyError, CandyCheckedAt: candyAt, Score: score, CandyScore: candyScore, CreatedAt: time.Now()}
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO pelican_works (plan_id, group_id, group_name, model, reasoning_effort, prompt, content, format, status, duration_ms, error_message, source, user_id, account_id, account_name, upstream_url, candy_enabled, candy_question, candy_verdict, candy_answer, candy_error, candy_checked_at, score, candy_score)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24)
		RETURNING id, created_at`,
		planID, w.GroupID, w.GroupName, w.Model, w.ReasoningEffort, w.Prompt, w.Content, w.Format, w.Status, w.DurationMs, w.ErrorMessage, w.Source, userID, accountID, accountName, upstreamURL, candyEnabled, candyQuestion, candyVerdict, candyAnswer, candyError, candyAt, score, candyScore).
		Scan(&w.ID, &w.CreatedAt)
	if err != nil {
		logger.LegacyPrintf("service.pelican", "save work failed: %v", err)
	}
	return w
}

func (s *PelicanService) backfillWorkScores(ctx context.Context) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, content, prompt FROM pelican_works WHERE status='success' AND score=0 AND content <> ''`)
	if err != nil {
		return
	}
	type item struct {
		id      int64
		content string
		prompt  string
	}
	var items []item
	for rows.Next() {
		var it item
		if rows.Scan(&it.id, &it.content, &it.prompt) == nil {
			items = append(items, it)
		}
	}
	rows.Close()
	for _, it := range items {
		score := scorePelicanArtwork(it.content, it.prompt)
		if score <= 0 {
			continue
		}
		_, _ = s.db.ExecContext(ctx, `UPDATE pelican_works SET score=$2 WHERE id=$1 AND score=0`, it.id, score)
	}
	if len(items) > 0 {
		logger.LegacyPrintf("service.pelican", "backfilled scores for %d works", len(items))
	}
}

func scorePelicanArtwork(content, prompt string) int {
	if strings.TrimSpace(content) == "" {
		return 0
	}
	lower := strings.ToLower(content)
	promptLower := strings.ToLower(prompt)
	score := 100

	// 结构完整性
	if !strings.Contains(lower, "<svg") && !strings.Contains(lower, "<html") {
		score -= 25
	}
	if !strings.Contains(lower, "</svg>") && !strings.Contains(lower, "</html>") {
		score -= 30
	}
	if !strings.Contains(lower, "viewbox") {
		score -= 2
	}
	if !strings.Contains(lower, "transform") {
		score -= 1
	}

	// 动画要求
	animations := 0
	for _, marker := range []string{"@keyframes", "<animate", "animatetransform", "requestanimationframe", "setinterval", "animation:"} {
		animations += strings.Count(lower, marker)
	}
	if animations == 0 {
		score -= 20
	} else if animations < 3 {
		score -= 4
	} else if animations < 6 {
		score -= 1
	}

	// 图形复杂度
	shapes := 0
	for _, marker := range []string{"<path", "<circle", "<rect", "<polygon", "<polyline", "<ellipse", "<line", "<g"} {
		shapes += strings.Count(lower, marker)
	}
	switch {
	case shapes < 10:
		score -= 12
	case shapes < 30:
		score -= 6
	case shapes < 50:
		score -= 2
	}

	// 视觉细节
	if !strings.Contains(lower, "lineargradient") && !strings.Contains(lower, "radialgradient") {
		score -= 3
	}
	if !strings.Contains(lower, "<filter") {
		score -= 1
	}
	if !strings.Contains(lower, "fill") && !strings.Contains(lower, "stroke") {
		score -= 4
	}

	// 内容体量
	if len(content) < 2000 {
		score -= 8
	} else if len(content) < 6000 {
		score -= 3
	}

	// 占位/异常内容
	for _, bad := range []string{"lorem ipsum", "todo", "placeholder", "undefined", "nan"} {
		if strings.Contains(lower, bad) {
			score -= 6
		}
	}

	// 提示词关键元素匹配（仅对常见主题做扣分）
	if strings.Contains(promptLower, "鹈鹕") || strings.Contains(promptLower, "pelican") {
		if !strings.Contains(lower, "鹈鹕") && !strings.Contains(lower, "pelican") {
			score -= 8
		}
	}
	if strings.Contains(promptLower, "自行车") || strings.Contains(promptLower, "bicycle") || strings.Contains(promptLower, "bike") {
		if !strings.Contains(lower, "自行车") && !strings.Contains(lower, "bicycle") && !strings.Contains(lower, "bike") {
			score -= 6
		}
	}
	if strings.Contains(promptLower, "鲸鱼") || strings.Contains(promptLower, "whale") {
		if !strings.Contains(lower, "鲸鱼") && !strings.Contains(lower, "whale") {
			score -= 8
		}
	}
	if strings.Contains(promptLower, "彩虹") || strings.Contains(promptLower, "rainbow") {
		if !strings.Contains(lower, "彩虹") && !strings.Contains(lower, "rainbow") {
			score -= 6
		}
	}

	// 提示词主题匹配 + 主体部件完整性检查（基于 SVG/HTML 源码，不等同于视觉评测）
	partDeduction := 0
	hasLabels := strings.Contains(lower, "class=") || strings.Contains(lower, "id=")
	containsAnyIn := func(text string, tokens ...string) bool {
		for _, token := range tokens {
			if strings.Contains(text, token) {
				return true
			}
		}
		return false
	}
	motifs := [][]string{
		{"鹈鹕", "pelican"}, {"自行车", "bicycle", "bike"}, {"鲸鱼", "whale"}, {"彩虹", "rainbow"},
		{"云", "cloud"}, {"猫", "cat"}, {"狗", "dog"}, {"龙", "dragon"}, {"火箭", "rocket"},
		{"汽车", "car"}, {"星星", "star"}, {"月亮", "moon"}, {"太阳", "sun"}, {"树", "tree"},
		{"花", "flower"}, {"鱼", "fish"}, {"鸟", "bird"}, {"山", "mountain"}, {"海洋", "ocean", "sea"},
		{"城市", "city"}, {"机器人", "robot"}, {"城堡", "castle"}, {"雪", "snow"}, {"雨", "rain"},
		{"火", "fire"}, {"船", "boat", "ship"}, {"熊猫", "panda"}, {"兔子", "rabbit"}, {"狐狸", "fox"},
		{"蝴蝶", "butterfly"}, {"星空", "galaxy", "space"}, {"森林", "forest"}, {"沙漠", "desert"},
	}
	missingMotifs := 0
	for _, keys := range motifs {
		if !containsAnyIn(promptLower, keys...) {
			continue
		}
		if !containsAnyIn(lower, keys...) {
			missingMotifs++
		}
	}
	if missingMotifs > 0 {
		partDeduction += missingMotifs * 5
		if partDeduction > 12 {
			partDeduction = 12
		}
	}
	wantPelican := containsAnyIn(promptLower, "鹈鹕", "pelican")
	wantBike := containsAnyIn(promptLower, "自行车", "bicycle", "bike")
	if hasLabels && (wantPelican || wantBike) {
		missing := 0
		if wantBike && !containsAnyIn(lower, "wheel", "轮") {
			missing++
		}
		if wantBike && !containsAnyIn(lower, "frame", "crank", "pedal", "handlebar", "车架", "踏板", "车把") {
			missing++
		}
		if wantPelican && !containsAnyIn(lower, "beak", "bill", "pouch", "喙", "嘴") {
			missing++
		}
		if wantPelican && !containsAnyIn(lower, "wing", "翅") {
			missing++
		}
		if wantPelican && !containsAnyIn(lower, "leg", "foot", "feet", "腿", "脚") {
			missing++
		}
		if wantPelican && !containsAnyIn(lower, "eye", "眼") {
			missing++
		}
		if missing > 0 {
			partDeduction += missing * 3
			if partDeduction > 15 {
				partDeduction = 15
			}
		}
	}
	if hasLabels && containsAnyIn(promptLower, "鲸鱼", "whale") {
		missing := 0
		if !containsAnyIn(lower, "喷", "spout", "water", "水柱") {
			missing++
		}
		if containsAnyIn(promptLower, "彩虹", "rainbow") && !containsAnyIn(lower, "彩虹", "rainbow") {
			missing++
		}
		if containsAnyIn(promptLower, "云", "cloud") && !containsAnyIn(lower, "云", "cloud") {
			missing++
		}
		if missing > 0 {
			partDeduction += missing * 3
			if partDeduction > 15 {
				partDeduction = 15
			}
		}
	}
	score -= partDeduction

	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	return score
}

func (s *PelicanService) runWorkCandy(ctx context.Context, acc *Account, model string) (string, string, string, string) {
	question, expected, err := s.randomCandyQuestion(ctx)
	if err != nil || strings.TrimSpace(question) == "" {
		question = defaultCandyQuestion
		expected = "21"
	}
	text, _, callErr := s.callModel(ctx, acc, model, question, 1024)
	if callErr != nil {
		return question, "error", "", callErr.Error()
	}
	answer := strings.TrimSpace(text)
	if len(answer) > 1000 {
		answer = answer[:1000]
	}
	if strings.Contains(strings.ToLower(answer), strings.ToLower(expected)) {
		return question, "correct", answer, ""
	}
	return question, "incorrect", answer, ""
}

// ---------- Question bank ----------

func (s *PelicanService) ListQuestions(ctx context.Context) ([]PelicanQuestion, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, prompt, criteria, enabled, created_at, updated_at FROM pelican_questions ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]PelicanQuestion, 0)
	for rows.Next() {
		var q PelicanQuestion
		if err := rows.Scan(&q.ID, &q.Prompt, &q.Criteria, &q.Enabled, &q.CreatedAt, &q.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	return out, rows.Err()
}

func (s *PelicanService) CreateQuestion(ctx context.Context, prompt, criteria string) (*PelicanQuestion, error) {
	prompt = strings.TrimSpace(prompt)
	if prompt == "" {
		return nil, errors.New("prompt is required")
	}
	var q PelicanQuestion
	err := s.db.QueryRowContext(ctx, `INSERT INTO pelican_questions (prompt, criteria) VALUES ($1,$2) RETURNING id, prompt, criteria, enabled, created_at, updated_at`, prompt, strings.TrimSpace(criteria)).
		Scan(&q.ID, &q.Prompt, &q.Criteria, &q.Enabled, &q.CreatedAt, &q.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &q, nil
}

func (s *PelicanService) DeleteQuestion(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM pelican_questions WHERE id=$1`, id)
	return err
}

func (s *PelicanService) randomQuestionPrompt(ctx context.Context) (string, error) {
	var prompt string
	err := s.db.QueryRowContext(ctx, `SELECT prompt FROM pelican_questions WHERE enabled=TRUE ORDER BY RANDOM() LIMIT 1`).Scan(&prompt)
	if err != nil {
		return "", err
	}
	return prompt, nil
}

// ---------- Self-paid tests ----------

func (s *PelicanService) ListSelfTests(ctx context.Context, userID int64, limit int) ([]PelicanSelfTest, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id, user_id, group_id, group_name, model, reasoning_effort, prompt, api_key_id, max_tokens, status, work_id, cost_usd, error_message, created_at, updated_at FROM pelican_self_tests WHERE user_id=$1 ORDER BY id DESC LIMIT $2`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]PelicanSelfTest, 0)
	for rows.Next() {
		var t PelicanSelfTest
		var workID, apiKeyID sql.NullInt64
		if err := rows.Scan(&t.ID, &t.UserID, &t.GroupID, &t.GroupName, &t.Model, &t.ReasoningEffort, &t.Prompt, &apiKeyID, &t.MaxTokens, &t.Status, &workID, &t.CostUSD, &t.ErrorMessage, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		if workID.Valid {
			id := workID.Int64
			t.WorkID = &id
		}
		if apiKeyID.Valid {
			id := apiKeyID.Int64
			t.APIKeyID = &id
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *PelicanService) CreateSelfTest(ctx context.Context, userID, groupID int64, groupName, model, effort string, apiKeyID int64, maxTokens int, customPrompt string) (*PelicanSelfTest, error) {
	if userID <= 0 || groupID <= 0 {
		return nil, errors.New("invalid user or group")
	}
	cfg, err := s.GetSettings(ctx)
	if err != nil {
		return nil, err
	}
	if !cfg.Enabled || !cfg.ShowcaseEnabled {
		return nil, errors.New("鹈鹕测智暂未开放")
	}
	price := cfg.SelfTestPriceUSD
	if price < 0 {
		price = 0
	}
	if !cfg.SelfTestFixedPriceEnabled {
		price = 0
	}
	prompt := strings.TrimSpace(customPrompt)
	if len(prompt) > 32000 {
		return nil, errors.New("提示词过长")
	}
	if prompt == "" {
		prompt, err = s.randomQuestionPrompt(ctx)
		if err != nil || prompt == "" {
			prompt = defaultPelicanPrompt
		}
	}
	model = strings.TrimSpace(model)
	effort = strings.TrimSpace(effort)
	if model == "" {
		return nil, errors.New("请填写模型 ID")
	}
	var balance float64
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	if cfg.SelfTestFixedPriceEnabled {
		if price > 0 {
			err = tx.QueryRowContext(ctx, `UPDATE users SET balance = balance - $1 WHERE id=$2 AND status='active' AND balance >= $1 RETURNING balance`, price, userID).Scan(&balance)
			if err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return nil, errors.New("余额不足")
				}
				return nil, err
			}
		}
	} else {
		err = tx.QueryRowContext(ctx, `SELECT balance FROM users WHERE id=$1 AND status='active' AND balance > 0`, userID).Scan(&balance)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, errors.New("余额不足")
			}
			return nil, err
		}
	}
	var t PelicanSelfTest
	var apiKeyPtr *int64
	if apiKeyID > 0 {
		apiKeyPtr = &apiKeyID
	}
	maxTokens = normalizePelicanMaxTokens(maxTokens)
	err = tx.QueryRowContext(ctx, `INSERT INTO pelican_self_tests (user_id, group_id, group_name, model, reasoning_effort, prompt, api_key_id, max_tokens, status, cost_usd) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'pending',$9) RETURNING id, user_id, group_id, group_name, model, reasoning_effort, prompt, api_key_id, max_tokens, status, cost_usd, created_at, updated_at`,
		userID, groupID, groupName, model, effort, prompt, apiKeyPtr, maxTokens, price).
		Scan(&t.ID, &t.UserID, &t.GroupID, &t.GroupName, &t.Model, &t.ReasoningEffort, &t.Prompt, &t.APIKeyID, &t.MaxTokens, &t.Status, &t.CostUSD, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	go s.runSelfTest(t.ID)
	return &t, nil
}

func (s *PelicanService) runSelfTest(id int64) {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	var t PelicanSelfTest
	err := s.db.QueryRowContext(ctx, `SELECT id, user_id, group_id, group_name, model, reasoning_effort, prompt, max_tokens, status, cost_usd FROM pelican_self_tests WHERE id=$1`, id).
		Scan(&t.ID, &t.UserID, &t.GroupID, &t.GroupName, &t.Model, &t.ReasoningEffort, &t.Prompt, &t.MaxTokens, &t.Status, &t.CostUSD)
	if err != nil {
		return
	}
	_, _ = s.db.ExecContext(ctx, `UPDATE pelican_self_tests SET status='running', updated_at=NOW() WHERE id=$1`, id)
	fail := func(msg string) {
		if t.CostUSD > 0 {
			_, _ = s.db.ExecContext(ctx, `UPDATE users SET balance = balance + $1 WHERE id=$2`, t.CostUSD, t.UserID)
		}
		_, _ = s.db.ExecContext(ctx, `UPDATE pelican_self_tests SET status='failed', error_message=$2, updated_at=NOW() WHERE id=$1`, id, msg)
	}
	accounts, err := s.accountRepo.ListSchedulableByGroupID(ctx, t.GroupID)
	if err != nil || len(accounts) == 0 {
		if accounts, err = s.accountRepo.ListByGroup(ctx, t.GroupID); err != nil || len(accounts) == 0 {
			fail("分组下没有可用账号")
			return
		}
	}
	acc := &accounts[0]
	start := time.Now()
	text, usage, callErr := s.callModel(ctx, acc, t.Model, t.Prompt, normalizePelicanMaxTokens(t.MaxTokens))
	duration := int(time.Since(start).Milliseconds())
	if callErr != nil {
		fail(callErr.Error())
		return
	}
	artwork, format := extractPelicanArtwork(text)
	if artwork == "" {
		fail("模型未返回有效的 HTML/SVG 作品")
		return
	}
	work := s.insertWork(ctx, nil, t.GroupID, t.GroupName, t.Model, t.ReasoningEffort, t.Prompt, "success", artwork, format, duration, "", "self", &t.UserID, acc.ID, acc.Name, acc.GetBaseURL(), false, "", "", "", "", nil, scorePelicanArtwork(artwork, t.Prompt), 0)
	finalCost := t.CostUSD
	if cfg, cfgErr := s.GetSettings(ctx); cfgErr == nil && !cfg.SelfTestFixedPriceEnabled {
		finalCost = s.computePelicanCost(ctx, t.Model, usage)
		if finalCost < 0 {
			finalCost = 0
		}
		if finalCost > 0 {
			_, _ = s.db.ExecContext(ctx, `UPDATE users SET balance = balance - $1 WHERE id=$2`, finalCost, t.UserID)
		}
	}
	_, _ = s.db.ExecContext(ctx, `UPDATE pelican_self_tests SET status='success', work_id=$2, cost_usd=$3, updated_at=NOW() WHERE id=$1`, id, work.ID, finalCost)
	s.prune(ctx)
}

func (s *PelicanService) prune(ctx context.Context) {
	cfg, err := s.GetSettings(ctx)
	if err != nil {
		return
	}
	_, _ = s.db.ExecContext(ctx, `DELETE FROM pelican_works WHERE created_at < NOW() - ($1 || ' days')::interval`, cfg.RetentionDays)
	_, _ = s.db.ExecContext(ctx, `
		DELETE FROM pelican_works w WHERE w.id IN (
			SELECT id FROM (
				SELECT id, ROW_NUMBER() OVER (PARTITION BY group_id ORDER BY created_at DESC) AS rn
				FROM pelican_works WHERE status='success'
			) ranked WHERE rn > $1
		)`, cfg.MaxItems)
}

func (s *PelicanService) callModel(ctx context.Context, acc *Account, model, prompt string, maxTokens int) (string, pelicanUsage, error) {
	base := strings.TrimRight(strings.TrimSpace(acc.GetBaseURL()), "/")
	apiKey := strings.TrimSpace(acc.GetCredential("api_key"))
	if apiKey == "" {
		apiKey = strings.TrimSpace(acc.GetCredential("access_token"))
	}
	if apiKey == "" {
		return "", pelicanUsage{}, errors.New("账号没有可用的 API Key")
	}
	platform := strings.ToLower(acc.Platform)
	client := s.httpClient
	if platform == PlatformGemini || strings.Contains(base, "generativelanguage.googleapis.com") {
		endpoint := base
		if endpoint == "" {
			endpoint = "https://generativelanguage.googleapis.com"
		}
		if !strings.Contains(endpoint, "/v1beta") && !strings.Contains(endpoint, "/v1") {
			endpoint += "/v1beta"
		}
		endpoint += "/models/" + url.PathEscape(model) + ":generateContent"
		if !strings.Contains(endpoint, "key=") {
			sep := "?"
			if strings.Contains(endpoint, "?") {
				sep = "&"
			}
			endpoint += sep + "key=" + url.QueryEscape(apiKey)
		}
		body := map[string]any{"contents": []map[string]any{{"role": "user", "parts": []map[string]string{{"text": prompt}}}}, "generationConfig": map[string]any{"maxOutputTokens": maxTokens}}
		return s.doJSON(ctx, client, http.MethodPost, endpoint, "", body, parseGeminiText)
	}
	if platform == PlatformAnthropic || acc.IsAnthropicProtocol() || strings.Contains(base, "anthropic") {
		endpoint := ""
		if base == "" {
			endpoint = "https://api.anthropic.com/v1/messages"
		} else {
			endpoint = buildAnthropicMessagesURL(base)
		}
		body := map[string]any{
			"model": model, "max_tokens": maxTokens, "stream": false,
			"messages": []map[string]string{{"role": "user", "content": prompt}},
		}
		headers := map[string]string{"x-api-key": apiKey, "anthropic-version": "2023-06-01"}
		return s.doJSON(ctx, client, http.MethodPost, endpoint, "", body, parseAnthropicText, headers)
	}
	endpoint := pelicanChatCompletionsURL(base, platform)
	body := map[string]any{
		"model": model, "stream": true, "max_tokens": maxTokens,
		"messages": []map[string]string{{"role": "user", "content": prompt}},
	}
	headers := map[string]string{"Authorization": "Bearer " + apiKey, "Accept": "text/event-stream"}
	return s.doStreamChat(ctx, endpoint, body, headers)
}

func (s *PelicanService) doStreamChat(ctx context.Context, endpoint string, body any, headers map[string]string) (string, pelicanUsage, error) {
	raw, _ := json.Marshal(body)
	streamCtx := ctx
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		streamCtx, cancel = context.WithTimeout(ctx, 6*time.Minute)
		defer cancel()
	}
	req, err := http.NewRequestWithContext(streamCtx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return "", pelicanUsage{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	transport := s.httpClient.Transport
	if transport == nil {
		transport = http.DefaultTransport
	}
	client := &http.Client{Transport: transport}
	resp, err := client.Do(req)
	if err != nil {
		return "", pelicanUsage{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		return "", pelicanUsage{}, fmt.Errorf("upstream HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(data)))
	}
	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	if !strings.Contains(ct, "text/event-stream") {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
		// Some relays ignore stream=true and return a normal JSON response.
		if strings.HasPrefix(strings.TrimSpace(string(data)), "{") && strings.Contains(string(data), "choices") && !strings.Contains(string(data), "data:") {
			return parseChatText(data)
		}
		return "", pelicanUsage{}, fmt.Errorf("上游返回了非流式响应: %s", strings.TrimSpace(string(data)))
	}
	var out strings.Builder
	var usage pelicanUsage
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 64*1024), 8<<20)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ":") || !strings.HasPrefix(line, "data:") {
			continue
		}
		payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if payload == "[DONE]" {
			break
		}
		var chunk struct {
			Choices []struct {
				Delta struct {
					Content          string `json:"content"`
					ReasoningContent string `json:"reasoning_content"`
				} `json:"delta"`
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
				FinishReason *string `json:"finish_reason"`
			} `json:"choices"`
			Usage *struct {
				PromptTokens        int64 `json:"prompt_tokens"`
				CompletionTokens    int64 `json:"completion_tokens"`
				PromptTokensDetails *struct {
					CachedTokens int64 `json:"cached_tokens"`
				} `json:"prompt_tokens_details"`
				PromptCacheHitTokens    int64 `json:"prompt_cache_hit_tokens"`
				PromptCacheMissTokens   int64 `json:"prompt_cache_miss_tokens"`
				CacheReadInputTokens    int64 `json:"cache_read_input_tokens"`
				CacheCreationInputToken int64 `json:"cache_creation_input_tokens"`
			} `json:"usage"`
			Error *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal([]byte(payload), &chunk); err != nil {
			continue
		}
		if chunk.Error != nil && chunk.Error.Message != "" {
			return "", usage, errors.New(chunk.Error.Message)
		}
		for _, choice := range chunk.Choices {
			if choice.Delta.Content != "" {
				out.WriteString(choice.Delta.Content)
			} else if choice.Message.Content != "" {
				out.WriteString(choice.Message.Content)
			}
		}
		if chunk.Usage != nil {
			usage.InputTokens = chunk.Usage.PromptTokens
			usage.OutputTokens = chunk.Usage.CompletionTokens
			if chunk.Usage.PromptTokensDetails != nil {
				usage.CacheReadTokens = chunk.Usage.PromptTokensDetails.CachedTokens
			}
			if chunk.Usage.CacheReadInputTokens > 0 {
				usage.CacheReadTokens = chunk.Usage.CacheReadInputTokens
			}
			if chunk.Usage.PromptCacheHitTokens > 0 {
				usage.CacheReadTokens = chunk.Usage.PromptCacheHitTokens
			}
			if chunk.Usage.CacheCreationInputToken > 0 {
				usage.CacheWriteTokens = chunk.Usage.CacheCreationInputToken
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return "", usage, err
	}
	text := out.String()
	if strings.TrimSpace(text) == "" {
		return "", usage, errors.New("上游流式响应为空")
	}
	return text, usage, nil
}

func (s *PelicanService) doJSON(ctx context.Context, client *http.Client, method, endpoint, _ string, body any, parse func([]byte) (string, pelicanUsage, error), headers ...map[string]string) (string, pelicanUsage, error) {
	raw, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, method, endpoint, bytes.NewReader(raw))
	if err != nil {
		return "", pelicanUsage{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	for _, set := range headers {
		for k, v := range set {
			req.Header.Set(k, v)
		}
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", pelicanUsage{}, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", pelicanUsage{}, fmt.Errorf("upstream HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(data)))
	}
	return parse(data)
}

func pelicanChatCompletionsURL(base, platform string) string {
	if base == "" {
		switch platform {
		case "grok":
			base = "https://api.x.ai/v1"
		case "deepseek":
			base = "https://api.deepseek.com/v1"
		default:
			base = "https://api.openai.com/v1"
		}
	}
	base = strings.TrimRight(base, "/")
	if strings.HasSuffix(base, "/chat/completions") {
		return base
	}
	if strings.HasSuffix(base, "/v1") {
		return base + "/chat/completions"
	}
	return base + "/v1/chat/completions"
}

func parseAnthropicText(data []byte) (string, pelicanUsage, error) {
	var obj struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		Usage struct {
			InputTokens              int64 `json:"input_tokens"`
			OutputTokens             int64 `json:"output_tokens"`
			CacheCreationInputTokens int64 `json:"cache_creation_input_tokens"`
			CacheReadInputTokens     int64 `json:"cache_read_input_tokens"`
		} `json:"usage"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(data, &obj); err != nil {
		return "", pelicanUsage{}, err
	}
	if obj.Error != nil && obj.Error.Message != "" {
		return "", pelicanUsage{}, errors.New(obj.Error.Message)
	}
	var b strings.Builder
	for _, c := range obj.Content {
		if c.Type == "text" || c.Text != "" {
			b.WriteString(c.Text)
		}
	}
	if b.Len() == 0 {
		return "", pelicanUsage{}, errors.New("上游返回空内容")
	}
	return b.String(), pelicanUsage{
		InputTokens: obj.Usage.InputTokens, OutputTokens: obj.Usage.OutputTokens,
		CacheReadTokens: obj.Usage.CacheReadInputTokens, CacheWriteTokens: obj.Usage.CacheCreationInputTokens,
	}, nil
}
func parseChatText(data []byte) (string, pelicanUsage, error) {
	var obj map[string]any
	if err := json.Unmarshal(data, &obj); err != nil {
		return "", pelicanUsage{}, err
	}
	usage := pelicanUsage{}
	if u, ok := obj["usage"].(map[string]any); ok {
		usage.InputTokens = anyInt64(u["prompt_tokens"])
		usage.OutputTokens = anyInt64(u["completion_tokens"])
		if usage.InputTokens == 0 {
			usage.InputTokens = anyInt64(u["input_tokens"])
		}
		if usage.OutputTokens == 0 {
			usage.OutputTokens = anyInt64(u["output_tokens"])
		}
		if details, ok := u["prompt_tokens_details"].(map[string]any); ok {
			usage.CacheReadTokens = anyInt64(details["cached_tokens"])
		}
		if details, ok := u["input_tokens_details"].(map[string]any); ok && usage.CacheReadTokens == 0 {
			usage.CacheReadTokens = anyInt64(details["cached_tokens"])
		}
	}
	if choices, ok := obj["choices"].([]any); ok && len(choices) > 0 {
		if first, ok := choices[0].(map[string]any); ok {
			if msg, ok := first["message"].(map[string]any); ok {
				if content, ok := msg["content"]; ok {
					switch v := content.(type) {
					case string:
						return v, usage, nil
					case []any:
						var b strings.Builder
						for _, part := range v {
							if m, ok := part.(map[string]any); ok {
								if t, ok := m["text"].(string); ok {
									b.WriteString(t)
								}
							}
						}
						if b.Len() > 0 {
							return b.String(), usage, nil
						}
					}
				}
			}
			if text, ok := first["text"].(string); ok && text != "" {
				return text, usage, nil
			}
		}
	}
	if output, ok := obj["output_text"].(string); ok && output != "" {
		return output, usage, nil
	}
	if out, ok := obj["output"].([]any); ok {
		var b strings.Builder
		for _, item := range out {
			m, _ := item.(map[string]any)
			parts, _ := m["content"].([]any)
			for _, part := range parts {
				pm, _ := part.(map[string]any)
				if t, ok := pm["text"].(string); ok {
					b.WriteString(t)
				}
			}
		}
		if b.Len() > 0 {
			return b.String(), usage, nil
		}
	}
	if errObj, ok := obj["error"].(map[string]any); ok {
		if msg, ok := errObj["message"].(string); ok && msg != "" {
			return "", usage, errors.New(msg)
		}
	}
	return "", usage, errors.New("上游返回空内容")
}

func anyInt64(v any) int64 {
	switch n := v.(type) {
	case float64:
		return int64(n)
	case int64:
		return n
	case int:
		return int64(n)
	case json.Number:
		i, _ := n.Int64()
		return i
	default:
		return 0
	}
}
func parseGeminiText(data []byte) (string, pelicanUsage, error) {
	var obj struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
		UsageMetadata struct {
			PromptTokenCount        int64 `json:"promptTokenCount"`
			CandidatesTokenCount    int64 `json:"candidatesTokenCount"`
			CachedContentTokenCount int64 `json:"cachedContentTokenCount"`
		} `json:"usageMetadata"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(data, &obj); err != nil {
		return "", pelicanUsage{}, err
	}
	if obj.Error != nil && obj.Error.Message != "" {
		return "", pelicanUsage{}, errors.New(obj.Error.Message)
	}
	var b strings.Builder
	for _, c := range obj.Candidates {
		for _, p := range c.Content.Parts {
			b.WriteString(p.Text)
		}
	}
	if b.Len() == 0 {
		return "", pelicanUsage{}, errors.New("上游返回空内容")
	}
	return b.String(), pelicanUsage{InputTokens: obj.UsageMetadata.PromptTokenCount, OutputTokens: obj.UsageMetadata.CandidatesTokenCount, CacheReadTokens: obj.UsageMetadata.CachedContentTokenCount}, nil
}

var pelicanFenceRe = regexp.MustCompile("(?s)```(?:html|svg|xml)?\\s*(.*?)```")

func extractPelicanArtwork(text string) (string, string) {
	text = strings.TrimSpace(text)
	if m := pelicanFenceRe.FindStringSubmatch(text); len(m) > 1 {
		candidate := strings.TrimSpace(m[1])
		if strings.Contains(strings.ToLower(candidate), "<svg") || strings.Contains(strings.ToLower(candidate), "<html") {
			return candidate, formatOfArtwork(candidate)
		}
	}
	lower := strings.ToLower(text)
	if idx := strings.Index(lower, "<svg"); idx >= 0 {
		if end := strings.LastIndex(lower, "</svg>"); end > idx {
			svg := strings.TrimSpace(text[idx : end+len("</svg>")])
			return svg, "svg"
		}
	}
	if idx := strings.Index(lower, "<html"); idx >= 0 {
		return strings.TrimSpace(text[idx:]), "html"
	}
	if idx := strings.Index(lower, "<!doctype html"); idx >= 0 {
		return strings.TrimSpace(text[idx:]), "html"
	}
	return "", "svg"
}

func formatOfArtwork(content string) string {
	lower := strings.ToLower(content)
	if strings.Contains(lower, "<html") || strings.Contains(lower, "<!doctype html") {
		return "html"
	}
	return "svg"
}

type PelicanCandyConfig struct {
	ID              int64      `json:"id"`
	GroupID         int64      `json:"group_id"`
	GroupName       string     `json:"group_name"`
	Model           string     `json:"model"`
	ReasoningEffort string     `json:"reasoning_effort"`
	Question        string     `json:"question"`
	ExpectedAnswer  string     `json:"expected_answer"`
	Enabled         bool       `json:"enabled"`
	IntervalMinutes int        `json:"interval_minutes"`
	NextRunAt       *time.Time `json:"next_run_at,omitempty"`
	LastRunAt       *time.Time `json:"last_run_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type PelicanCandyResult struct {
	ID              int64     `json:"id"`
	ConfigID        *int64    `json:"config_id,omitempty"`
	GroupID         int64     `json:"group_id"`
	GroupName       string    `json:"group_name"`
	Model           string    `json:"model"`
	ReasoningEffort string    `json:"reasoning_effort"`
	Question        string    `json:"question,omitempty"`
	Answer          string    `json:"answer,omitempty"`
	Verdict         string    `json:"verdict"`
	ErrorMessage    string    `json:"error_message,omitempty"`
	DurationMs      int       `json:"duration_ms"`
	CreatedAt       time.Time `json:"created_at"`
}

const defaultCandyQuestion = "只回答数字：21 加 0 等于多少？"

func (s *PelicanService) ListCandyConfigs(ctx context.Context) ([]PelicanCandyConfig, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, group_id, group_name, model, reasoning_effort, question, expected_answer, enabled, interval_minutes, next_run_at, last_run_at, created_at, updated_at FROM pelican_candy_configs ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]PelicanCandyConfig, 0)
	for rows.Next() {
		var c PelicanCandyConfig
		var next, last sql.NullTime
		if err := rows.Scan(&c.ID, &c.GroupID, &c.GroupName, &c.Model, &c.ReasoningEffort, &c.Question, &c.ExpectedAnswer, &c.Enabled, &c.IntervalMinutes, &next, &last, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		if next.Valid {
			t := next.Time
			c.NextRunAt = &t
		}
		if last.Valid {
			t := last.Time
			c.LastRunAt = &t
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *PelicanService) CreateCandyConfig(ctx context.Context, c PelicanCandyConfig) (*PelicanCandyConfig, error) {
	if c.GroupID <= 0 {
		return nil, errors.New("group_id is required")
	}
	c.Model = strings.TrimSpace(c.Model)
	c.Question = strings.TrimSpace(c.Question)
	c.ExpectedAnswer = strings.TrimSpace(c.ExpectedAnswer)
	if c.ExpectedAnswer == "" {
		c.ExpectedAnswer = "21"
	}
	c.IntervalMinutes = clampInt(c.IntervalMinutes, 1, 10080)
	var out PelicanCandyConfig
	err := s.db.QueryRowContext(ctx, `INSERT INTO pelican_candy_configs (group_id, group_name, model, reasoning_effort, question, expected_answer, enabled, interval_minutes, next_run_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,NOW()) RETURNING id, group_id, group_name, model, reasoning_effort, question, expected_answer, enabled, interval_minutes, next_run_at, created_at, updated_at`,
		c.GroupID, c.GroupName, c.Model, strings.TrimSpace(c.ReasoningEffort), c.Question, c.ExpectedAnswer, c.Enabled, c.IntervalMinutes).
		Scan(&out.ID, &out.GroupID, &out.GroupName, &out.Model, &out.ReasoningEffort, &out.Question, &out.ExpectedAnswer, &out.Enabled, &out.IntervalMinutes, &out.NextRunAt, &out.CreatedAt, &out.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *PelicanService) UpdateCandyConfig(ctx context.Context, id int64, c PelicanCandyConfig) (*PelicanCandyConfig, error) {
	c.Model = strings.TrimSpace(c.Model)
	c.Question = strings.TrimSpace(c.Question)
	c.ExpectedAnswer = strings.TrimSpace(c.ExpectedAnswer)
	if c.ExpectedAnswer == "" {
		c.ExpectedAnswer = "21"
	}
	c.IntervalMinutes = clampInt(c.IntervalMinutes, 1, 10080)
	var out PelicanCandyConfig
	err := s.db.QueryRowContext(ctx, `UPDATE pelican_candy_configs SET group_id=$1, group_name=$2, model=$3, reasoning_effort=$4, question=$5, expected_answer=$6, enabled=$7, interval_minutes=$8, updated_at=NOW() WHERE id=$9 RETURNING id, group_id, group_name, model, reasoning_effort, question, expected_answer, enabled, interval_minutes, next_run_at, last_run_at, created_at, updated_at`,
		c.GroupID, c.GroupName, c.Model, strings.TrimSpace(c.ReasoningEffort), c.Question, c.ExpectedAnswer, c.Enabled, c.IntervalMinutes, id).
		Scan(&out.ID, &out.GroupID, &out.GroupName, &out.Model, &out.ReasoningEffort, &out.Question, &out.ExpectedAnswer, &out.Enabled, &out.IntervalMinutes, &out.NextRunAt, &out.LastRunAt, &out.CreatedAt, &out.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *PelicanService) DeleteCandyConfig(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM pelican_candy_configs WHERE id=$1`, id)
	return err
}

func (s *PelicanService) ListCandyResults(ctx context.Context, limit int, groupID int64, model string) ([]PelicanCandyResult, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	query := `SELECT id, config_id, group_id, group_name, model, reasoning_effort, verdict, error_message, duration_ms, created_at FROM pelican_candy_results WHERE 1=1`
	args := []any{}
	if groupID > 0 {
		args = append(args, groupID)
		query += fmt.Sprintf(" AND group_id=$%d", len(args))
	}
	if strings.TrimSpace(model) != "" {
		args = append(args, strings.TrimSpace(model))
		query += fmt.Sprintf(" AND model=$%d", len(args))
	}
	args = append(args, limit)
	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d", len(args))
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]PelicanCandyResult, 0)
	for rows.Next() {
		var r PelicanCandyResult
		var cfgID sql.NullInt64
		if err := rows.Scan(&r.ID, &cfgID, &r.GroupID, &r.GroupName, &r.Model, &r.ReasoningEffort, &r.Verdict, &r.ErrorMessage, &r.DurationMs, &r.CreatedAt); err != nil {
			return nil, err
		}
		if cfgID.Valid {
			id := cfgID.Int64
			r.ConfigID = &id
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *PelicanService) RunCandyConfigNow(ctx context.Context, id int64) (*PelicanCandyResult, error) {
	var c PelicanCandyConfig
	err := s.db.QueryRowContext(ctx, `SELECT id, group_id, group_name, model, reasoning_effort, question, expected_answer, enabled, interval_minutes FROM pelican_candy_configs WHERE id=$1`, id).
		Scan(&c.ID, &c.GroupID, &c.GroupName, &c.Model, &c.ReasoningEffort, &c.Question, &c.ExpectedAnswer, &c.Enabled, &c.IntervalMinutes)
	if err != nil {
		return nil, err
	}
	return s.runCandy(ctx, &c)
}

func (s *PelicanService) runDueCandy(ctx context.Context) {
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM pelican_candy_configs WHERE enabled=TRUE AND next_run_at <= NOW() ORDER BY next_run_at LIMIT 4`)
	if err != nil {
		return
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	rows.Close()
	for _, id := range ids {
		c, cancel := context.WithTimeout(ctx, 2*time.Minute)
		_, _ = s.RunCandyConfigNow(c, id)
		cancel()
	}
}

type PelicanCandyQuestion struct {
	ID             int64     `json:"id"`
	Question       string    `json:"question"`
	ExpectedAnswer string    `json:"expected_answer"`
	Enabled        bool      `json:"enabled"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (s *PelicanService) ListCandyQuestions(ctx context.Context) ([]PelicanCandyQuestion, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, question, expected_answer, enabled, created_at, updated_at FROM pelican_candy_questions ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]PelicanCandyQuestion, 0)
	for rows.Next() {
		var q PelicanCandyQuestion
		if err := rows.Scan(&q.ID, &q.Question, &q.ExpectedAnswer, &q.Enabled, &q.CreatedAt, &q.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	return out, rows.Err()
}

func (s *PelicanService) CreateCandyQuestion(ctx context.Context, question, expected string) (*PelicanCandyQuestion, error) {
	question = strings.TrimSpace(question)
	expected = strings.TrimSpace(expected)
	if question == "" {
		return nil, errors.New("question is required")
	}
	if expected == "" {
		expected = "21"
	}
	var q PelicanCandyQuestion
	err := s.db.QueryRowContext(ctx, `INSERT INTO pelican_candy_questions (question, expected_answer) VALUES ($1,$2) RETURNING id, question, expected_answer, enabled, created_at, updated_at`, question, expected).
		Scan(&q.ID, &q.Question, &q.ExpectedAnswer, &q.Enabled, &q.CreatedAt, &q.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &q, nil
}

func (s *PelicanService) DeleteCandyQuestion(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM pelican_candy_questions WHERE id=$1`, id)
	return err
}

func (s *PelicanService) randomCandyQuestion(ctx context.Context) (string, string, error) {
	var q, exp string
	err := s.db.QueryRowContext(ctx, `SELECT question, expected_answer FROM pelican_candy_questions WHERE enabled=TRUE ORDER BY RANDOM() LIMIT 1`).Scan(&q, &exp)
	return q, exp, err
}

func (s *PelicanService) runCandy(ctx context.Context, c *PelicanCandyConfig) (*PelicanCandyResult, error) {
	if strings.TrimSpace(c.Question) == "" {
		if q, exp, err := s.randomCandyQuestion(ctx); err == nil {
			c.Question = q
			c.ExpectedAnswer = exp
		} else {
			c.Question = defaultCandyQuestion
			if strings.TrimSpace(c.ExpectedAnswer) == "" {
				c.ExpectedAnswer = "21"
			}
		}
	}
	result := PelicanCandyResult{ConfigID: &c.ID, GroupID: c.GroupID, GroupName: c.GroupName, Model: c.Model, ReasoningEffort: c.ReasoningEffort, Question: c.Question}
	accounts, err := s.accountRepo.ListSchedulableByGroupID(ctx, c.GroupID)
	if err != nil || len(accounts) == 0 {
		accounts, err = s.accountRepo.ListByGroup(ctx, c.GroupID)
	}
	if err != nil || len(accounts) == 0 {
		result.Verdict = "error"
		result.ErrorMessage = "分组下没有可用账号"
		result = s.saveCandyResult(ctx, result)
		_, _ = s.db.ExecContext(ctx, `UPDATE pelican_candy_configs SET last_run_at=NOW(), next_run_at=NOW() + ($2 || ' minutes')::interval, updated_at=NOW() WHERE id=$1`, c.ID, clampInt(c.IntervalMinutes, 1, 10080))
		return &result, errors.New(result.ErrorMessage)
	}
	model := strings.TrimSpace(c.Model)
	if model == "" {
		model = "gpt-5"
		c.Model = model
		result.Model = model
	}
	start := time.Now()
	text, _, callErr := s.callModel(ctx, &accounts[0], model, c.Question, 1024)
	result.DurationMs = int(time.Since(start).Milliseconds())
	if callErr != nil {
		result.Verdict = "error"
		result.ErrorMessage = callErr.Error()
	} else {
		result.Answer = strings.TrimSpace(text)
		if len(result.Answer) > 1000 {
			result.Answer = result.Answer[:1000]
		}
		expected := strings.TrimSpace(c.ExpectedAnswer)
		if expected == "" {
			expected = "21"
		}
		if strings.Contains(strings.ToLower(result.Answer), strings.ToLower(expected)) {
			result.Verdict = "correct"
		} else {
			result.Verdict = "incorrect"
		}
	}
	result = s.saveCandyResult(ctx, result)
	_, _ = s.db.ExecContext(ctx, `UPDATE pelican_candy_configs SET last_run_at=NOW(), next_run_at=NOW() + ($2 || ' minutes')::interval, updated_at=NOW() WHERE id=$1`, c.ID, clampInt(c.IntervalMinutes, 1, 10080))
	return &result, nil
}

func (s *PelicanService) saveCandyResult(ctx context.Context, r PelicanCandyResult) PelicanCandyResult {
	r.CreatedAt = time.Now()
	err := s.db.QueryRowContext(ctx, `INSERT INTO pelican_candy_results (config_id, group_id, group_name, model, reasoning_effort, question, answer, verdict, error_message, duration_ms) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id, created_at`,
		r.ConfigID, r.GroupID, r.GroupName, r.Model, r.ReasoningEffort, r.Question, r.Answer, r.Verdict, r.ErrorMessage, r.DurationMs).Scan(&r.ID, &r.CreatedAt)
	if err != nil {
		logger.LegacyPrintf("service.pelican", "save candy result failed: %v", err)
	}
	return r
}

func (s *PelicanService) computePelicanCost(ctx context.Context, model string, usage pelicanUsage) float64 {
	if s.pricingService != nil {
		if p := s.pricingService.GetModelPricing(model); p != nil {
			cost := float64(usage.InputTokens)*p.InputCostPerToken +
				float64(usage.OutputTokens)*p.OutputCostPerToken +
				float64(usage.CacheReadTokens)*p.CacheReadInputTokenCost +
				float64(usage.CacheWriteTokens)*p.CacheCreationInputTokenCost
			if cost > 0 {
				return cost
			}
		}
	}
	if cfg, err := s.GetSettings(ctx); err == nil {
		return cfg.SelfTestPriceUSD
	}
	return 0
}

func normalizePelicanMaxTokens(v int) int {
	if v <= 0 {
		return 8192
	}
	if v < 1024 {
		return 1024
	}
	if v > 65536 {
		return 65536
	}
	return v
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
