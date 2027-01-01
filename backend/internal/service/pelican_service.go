package service

import (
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
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
)

const defaultPelicanPrompt = "Generate a complete, self-contained animated SVG or HTML+SVG scene of a pelican riding a bicycle. Make the wheels rotate, pedals turn, legs follow the pedals, and keep the frame fixed. Return only the complete HTML or SVG document in a single code block."

type PelicanSettings struct {
	Enabled         bool `json:"enabled"`
	ShowcaseEnabled bool `json:"showcase_enabled"`
	MaxItems        int  `json:"max_items"`
	RetentionDays   int  `json:"retention_days"`
}

type PelicanPlan struct {
	ID              int64      `json:"id"`
	GroupID         int64      `json:"group_id"`
	GroupName       string     `json:"group_name"`
	Model           string     `json:"model"`
	ReasoningEffort string     `json:"reasoning_effort"`
	Prompt          string     `json:"prompt"`
	Enabled         bool       `json:"enabled"`
	IntervalMinutes int        `json:"interval_minutes"`
	Samples         int        `json:"samples"`
	NextRunAt       *time.Time `json:"next_run_at,omitempty"`
	LastRunAt       *time.Time `json:"last_run_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type PelicanWork struct {
	ID              int64     `json:"id"`
	PlanID          *int64    `json:"plan_id,omitempty"`
	GroupID         int64     `json:"group_id"`
	GroupName       string    `json:"group_name"`
	Model           string    `json:"model"`
	ReasoningEffort string    `json:"reasoning_effort"`
	Prompt          string    `json:"prompt"`
	Content         string    `json:"content,omitempty"`
	Format          string    `json:"format"`
	Status          string    `json:"status"`
	DurationMs      int       `json:"duration_ms"`
	ErrorMessage    string    `json:"error_message,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

type PelicanService struct {
	db          *sql.DB
	accountRepo AccountRepository
	httpClient  *http.Client
}

func NewPelicanService(db *sql.DB, accountRepo AccountRepository) *PelicanService {
	return &PelicanService{db: db, accountRepo: accountRepo, httpClient: &http.Client{Timeout: 180 * time.Second}}
}

// Start launches a lightweight minute scheduler; safe to call once at startup.
func (s *PelicanService) Start() {
	if s == nil || s.db == nil {
		return
	}
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			s.runDue(context.Background())
		}
	}()
}

func (s *PelicanService) GetSettings(ctx context.Context) (*PelicanSettings, error) {
	cfg := &PelicanSettings{}
	err := s.db.QueryRowContext(ctx, `SELECT enabled, showcase_enabled, max_items, retention_days FROM pelican_settings WHERE id = 1`).
		Scan(&cfg.Enabled, &cfg.ShowcaseEnabled, &cfg.MaxItems, &cfg.RetentionDays)
	if errors.Is(err, sql.ErrNoRows) {
		_, _ = s.db.ExecContext(ctx, `INSERT INTO pelican_settings (id) VALUES (1) ON CONFLICT (id) DO NOTHING`)
		err = s.db.QueryRowContext(ctx, `SELECT enabled, showcase_enabled, max_items, retention_days FROM pelican_settings WHERE id = 1`).
			Scan(&cfg.Enabled, &cfg.ShowcaseEnabled, &cfg.MaxItems, &cfg.RetentionDays)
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
	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO pelican_settings (id, enabled, showcase_enabled, max_items, retention_days, updated_at)
		VALUES (1, $1, $2, $3, $4, NOW())
		ON CONFLICT (id) DO UPDATE SET enabled=$1, showcase_enabled=$2, max_items=$3, retention_days=$4, updated_at=NOW()`,
		cfg.Enabled, cfg.ShowcaseEnabled, cfg.MaxItems, cfg.RetentionDays); err != nil {
		return nil, fmt.Errorf("update pelican settings: %w", err)
	}
	return s.GetSettings(ctx)
}

func (s *PelicanService) ListPlans(ctx context.Context) ([]PelicanPlan, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, group_id, group_name, model, reasoning_effort, prompt, enabled,
		       interval_minutes, samples, next_run_at, last_run_at, created_at, updated_at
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
			&p.Enabled, &p.IntervalMinutes, &p.Samples, &next, &last, &p.CreatedAt, &p.UpdatedAt); err != nil {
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
	if p.Prompt == "" {
		p.Prompt = defaultPelicanPrompt
	}
	p.IntervalMinutes = clampInt(p.IntervalMinutes, 1, 10080)
	p.Samples = clampInt(p.Samples, 1, 4)
	var out PelicanPlan
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO pelican_plans (group_id, group_name, model, reasoning_effort, prompt, enabled, interval_minutes, samples, next_run_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,NOW())
		RETURNING id, group_id, group_name, model, reasoning_effort, prompt, enabled, interval_minutes, samples, next_run_at, created_at, updated_at`,
		p.GroupID, p.GroupName, p.Model, strings.TrimSpace(p.ReasoningEffort), p.Prompt, p.Enabled, p.IntervalMinutes, p.Samples).
		Scan(&out.ID, &out.GroupID, &out.GroupName, &out.Model, &out.ReasoningEffort, &out.Prompt, &out.Enabled,
			&out.IntervalMinutes, &out.Samples, &out.NextRunAt, &out.CreatedAt, &out.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *PelicanService) UpdatePlan(ctx context.Context, id int64, p PelicanPlan) (*PelicanPlan, error) {
	p.Model = strings.TrimSpace(p.Model)
	p.Prompt = strings.TrimSpace(p.Prompt)
	if p.Prompt == "" {
		p.Prompt = defaultPelicanPrompt
	}
	p.IntervalMinutes = clampInt(p.IntervalMinutes, 1, 10080)
	p.Samples = clampInt(p.Samples, 1, 4)
	var out PelicanPlan
	err := s.db.QueryRowContext(ctx, `
		UPDATE pelican_plans SET group_id=$1, group_name=$2, model=$3, reasoning_effort=$4, prompt=$5,
		       enabled=$6, interval_minutes=$7, samples=$8, updated_at=NOW()
		WHERE id=$9
		RETURNING id, group_id, group_name, model, reasoning_effort, prompt, enabled, interval_minutes, samples,
		          next_run_at, last_run_at, created_at, updated_at`,
		p.GroupID, p.GroupName, p.Model, strings.TrimSpace(p.ReasoningEffort), p.Prompt, p.Enabled, p.IntervalMinutes, p.Samples, id).
		Scan(&out.ID, &out.GroupID, &out.GroupName, &out.Model, &out.ReasoningEffort, &out.Prompt, &out.Enabled,
			&out.IntervalMinutes, &out.Samples, &out.NextRunAt, &out.LastRunAt, &out.CreatedAt, &out.UpdatedAt)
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
	query := `SELECT id, plan_id, group_id, group_name, model, reasoning_effort, prompt, content, format, status, duration_ms, error_message, created_at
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
		if err := rows.Scan(&w.ID, &planID, &w.GroupID, &w.GroupName, &w.Model, &w.ReasoningEffort, &w.Prompt,
			&w.Content, &w.Format, &w.Status, &w.DurationMs, &w.ErrorMessage, &w.CreatedAt); err != nil {
			return nil, err
		}
		if planID.Valid {
			id := planID.Int64
			w.PlanID = &id
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

func (s *PelicanService) DeleteWork(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM pelican_works WHERE id=$1`, id)
	return err
}

func (s *PelicanService) RunPlanNow(ctx context.Context, id int64) ([]PelicanWork, error) {
	var p PelicanPlan
	err := s.db.QueryRowContext(ctx, `
		SELECT id, group_id, group_name, model, reasoning_effort, prompt, enabled, interval_minutes, samples
		FROM pelican_plans WHERE id=$1`, id).
		Scan(&p.ID, &p.GroupID, &p.GroupName, &p.Model, &p.ReasoningEffort, &p.Prompt, &p.Enabled, &p.IntervalMinutes, &p.Samples)
	if err != nil {
		return nil, err
	}
	return s.runPlan(ctx, &p)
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
		c, cancel := context.WithTimeout(ctx, 4*time.Minute)
		_, err := s.RunPlanNow(c, id)
		cancel()
		if err != nil {
			logger.LegacyPrintf("service.pelican", "run plan=%d failed: %v", id, err)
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
	if len(accounts) == 0 {
		work := s.saveWork(ctx, p, "failed", "", "svg", 0, "分组下没有可用账号")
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
		text, callErr := s.callModel(ctx, acc, model, p.Prompt)
		duration := int(time.Since(start).Milliseconds())
		if callErr != nil {
			works = append(works, s.saveWork(ctx, p, "failed", "", "svg", duration, callErr.Error()))
			continue
		}
		artwork, format := extractPelicanArtwork(text)
		if artwork == "" {
			works = append(works, s.saveWork(ctx, p, "failed", "", "svg", duration, "模型未返回有效的 HTML/SVG 作品"))
			continue
		}
		works = append(works, s.saveWork(ctx, p, "success", artwork, format, duration, ""))
	}
	_, _ = s.db.ExecContext(ctx, `UPDATE pelican_plans SET last_run_at=NOW(), next_run_at=NOW() + ($2 || ' minutes')::interval, updated_at=NOW() WHERE id=$1`,
		p.ID, clampInt(p.IntervalMinutes, 1, 10080))
	s.prune(ctx)
	return works, nil
}

func (s *PelicanService) saveWork(ctx context.Context, p *PelicanPlan, status, content, format string, duration int, errMsg string) PelicanWork {
	var w PelicanWork
	w.PlanID = &p.ID
	w.GroupID = p.GroupID
	w.GroupName = p.GroupName
	w.Model = p.Model
	w.ReasoningEffort = p.ReasoningEffort
	w.Prompt = p.Prompt
	w.Content = content
	w.Format = format
	w.Status = status
	w.DurationMs = duration
	w.ErrorMessage = errMsg
	w.CreatedAt = time.Now()
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO pelican_works (plan_id, group_id, group_name, model, reasoning_effort, prompt, content, format, status, duration_ms, error_message)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
		RETURNING id, created_at`,
		w.PlanID, w.GroupID, w.GroupName, w.Model, w.ReasoningEffort, w.Prompt, w.Content, w.Format, w.Status, w.DurationMs, w.ErrorMessage).
		Scan(&w.ID, &w.CreatedAt)
	if err != nil {
		logger.LegacyPrintf("service.pelican", "save work failed: %v", err)
	}
	return w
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

func (s *PelicanService) callModel(ctx context.Context, acc *Account, model, prompt string) (string, error) {
	base := strings.TrimRight(strings.TrimSpace(acc.GetBaseURL()), "/")
	apiKey := strings.TrimSpace(acc.GetCredential("api_key"))
	if apiKey == "" {
		apiKey = strings.TrimSpace(acc.GetCredential("access_token"))
	}
	if apiKey == "" {
		return "", errors.New("账号没有可用的 API Key")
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
		body := map[string]any{"contents": []map[string]any{{"role": "user", "parts": []map[string]string{{"text": prompt}}}}}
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
			"model": model, "max_tokens": 32000, "stream": false,
			"messages": []map[string]string{{"role": "user", "content": prompt}},
		}
		headers := map[string]string{"x-api-key": apiKey, "anthropic-version": "2023-06-01"}
		return s.doJSON(ctx, client, http.MethodPost, endpoint, "", body, parseAnthropicText, headers)
	}
	endpoint := pelicanChatCompletionsURL(base, platform)
	body := map[string]any{
		"model": model, "stream": false, "max_tokens": 16000,
		"messages": []map[string]string{{"role": "user", "content": prompt}},
	}
	headers := map[string]string{"Authorization": "Bearer " + apiKey}
	return s.doJSON(ctx, client, http.MethodPost, endpoint, "", body, parseChatText, headers)
}

func (s *PelicanService) doJSON(ctx context.Context, client *http.Client, method, endpoint, _ string, body any, parse func([]byte) (string, error), headers ...map[string]string) (string, error) {
	raw, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, method, endpoint, bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	for _, set := range headers {
		for k, v := range set {
			req.Header.Set(k, v)
		}
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("upstream HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(data)))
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

func parseAnthropicText(data []byte) (string, error) {
	var obj struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(data, &obj); err != nil {
		return "", err
	}
	if obj.Error != nil && obj.Error.Message != "" {
		return "", errors.New(obj.Error.Message)
	}
	var b strings.Builder
	for _, c := range obj.Content {
		if c.Type == "text" || c.Text != "" {
			b.WriteString(c.Text)
		}
	}
	if b.Len() == 0 {
		return "", errors.New("上游返回空内容")
	}
	return b.String(), nil
}

func parseChatText(data []byte) (string, error) {
	var obj map[string]any
	if err := json.Unmarshal(data, &obj); err != nil {
		return "", err
	}
	if choices, ok := obj["choices"].([]any); ok && len(choices) > 0 {
		if first, ok := choices[0].(map[string]any); ok {
			if msg, ok := first["message"].(map[string]any); ok {
				if content, ok := msg["content"]; ok {
					switch v := content.(type) {
					case string:
						return v, nil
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
							return b.String(), nil
						}
					}
				}
			}
			if text, ok := first["text"].(string); ok && text != "" {
				return text, nil
			}
		}
	}
	if output, ok := obj["output_text"].(string); ok && output != "" {
		return output, nil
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
			return b.String(), nil
		}
	}
	if errObj, ok := obj["error"].(map[string]any); ok {
		if msg, ok := errObj["message"].(string); ok && msg != "" {
			return "", errors.New(msg)
		}
	}
	return "", errors.New("上游返回空内容")
}

func parseGeminiText(data []byte) (string, error) {
	var obj struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(data, &obj); err != nil {
		return "", err
	}
	if obj.Error != nil && obj.Error.Message != "" {
		return "", errors.New(obj.Error.Message)
	}
	var b strings.Builder
	for _, c := range obj.Candidates {
		for _, p := range c.Content.Parts {
			b.WriteString(p.Text)
		}
	}
	if b.Len() == 0 {
		return "", errors.New("上游返回空内容")
	}
	return b.String(), nil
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

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
