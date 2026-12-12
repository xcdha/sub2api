package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
)

const (
	// SettingKeyCheckinEnabled toggles the daily check-in feature.
	SettingKeyCheckinEnabled = "CHECKIN_ENABLED"
	// SettingKeyCheckinRewards stores the 5-day reward ladder as a JSON array.
	SettingKeyCheckinRewards = "CHECKIN_REWARDS"

	// CheckinCycleDays is the length of one reward cycle.
	CheckinCycleDays = 5
	checkinMaxReward = 999999999999.99999999
	checkinTZName    = "Asia/Shanghai"
)

// CheckinConfig is the admin-configurable part of the feature.
type CheckinConfig struct {
	Enabled bool      `json:"enabled"`
	Rewards []float64 `json:"rewards"`
}

// CheckinCalendarDay marks one signed day inside a month.
type CheckinCalendarDay struct {
	Date    string `json:"date"`
	Checked bool   `json:"checked"`
}

// CheckinHistoryItem is one row of the user's sign-in history.
type CheckinHistoryItem struct {
	Date      string  `json:"date"`
	StreakDay int     `json:"streak_day"`
	Reward    float64 `json:"reward"`
}

// CheckinHistoryPage is a paginated history payload.
type CheckinHistoryPage struct {
	Items []CheckinHistoryItem `json:"items"`
	Total int                  `json:"total"`
}

// CheckinStatus is the user-facing state payload.
type CheckinStatus struct {
	Enabled         bool                  `json:"enabled"`
	CheckedIn       bool                  `json:"checked_in"`
	Date            string                `json:"date"`
	Reward          float64               `json:"reward"`
	NextReward      float64               `json:"next_reward"`
	Rewards         []float64             `json:"rewards"`
	ConsecutiveDays int                   `json:"consecutive_days"`
	StreakDay       int                   `json:"streak_day"`
	ProgressCount   int                   `json:"progress_count"`
	Calendar        []CheckinCalendarDay  `json:"calendar"`
	Month           string                `json:"month"`
	Balance         float64               `json:"balance"`
	Currency        string                `json:"currency"`
}

// CheckinResult is returned after a successful sign-in.
type CheckinResult struct {
	Reward          float64 `json:"reward"`
	Balance         float64 `json:"balance"`
	BalanceBefore   float64 `json:"balance_before"`
	ConsecutiveDays int     `json:"consecutive_days"`
	StreakDay       int     `json:"streak_day"`
	Date            string  `json:"date"`
}

// CheckinStats powers the admin dashboard cards.
type CheckinStats struct {
	TodayUsers    int     `json:"today_users"`
	TotalUsers    int     `json:"total_users"`
	TotalCheckins int     `json:"total_checkins"`
	TotalReward   float64 `json:"total_reward"`
}

// CheckinRecord is one row of the admin record table.
type CheckinRecord struct {
	UserID    int64   `json:"user_id"`
	Email     string  `json:"email"`
	Date      string  `json:"date"`
	StreakDay int     `json:"streak_day"`
	Reward    float64 `json:"reward"`
}

// CheckinRecordsPage is a paginated admin record payload.
type CheckinRecordsPage struct {
	Items []CheckinRecord `json:"items"`
	Total int             `json:"total"`
}

// CheckinService implements the daily check-in feature.
type CheckinService struct {
	entClient   *dbent.Client
	settingRepo SettingRepository
	userRepo    UserRepository
	settings    *SettingService
}

// NewCheckinService builds the service.
func NewCheckinService(entClient *dbent.Client, settingRepo SettingRepository, userRepo UserRepository, settings *SettingService) *CheckinService {
	return &CheckinService{entClient: entClient, settingRepo: settingRepo, userRepo: userRepo, settings: settings}
}

func checkinLocation() *time.Location {
	loc, err := time.LoadLocation(checkinTZName)
	if err != nil {
		return time.FixedZone("CST", 8*3600)
	}
	return loc
}

func checkinToday() time.Time {
	now := time.Now().In(checkinLocation())
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, checkinLocation())
}

// defaultCheckinRewards is used when the setting is missing or malformed.
func defaultCheckinRewards() []float64 {
	return []float64{0.10, 0.20, 0.30, 0.50, 1.00}
}

// normalizeRewards pads or trims to exactly CheckinCycleDays entries.
func normalizeRewards(raw []float64) []float64 {
	out := make([]float64, 0, CheckinCycleDays)
	for _, v := range raw {
		if len(out) >= CheckinCycleDays {
			break
		}
		out = append(out, v)
	}
	def := defaultCheckinRewards()
	for len(out) < CheckinCycleDays {
		out = append(out, def[len(out)])
	}
	return out
}

// Config reads the current feature configuration.
func (s *CheckinService) Config(ctx context.Context) (CheckinConfig, error) {
	cfg := CheckinConfig{Enabled: false, Rewards: defaultCheckinRewards()}
	if s.settingRepo == nil {
		return cfg, nil
	}
	if raw, err := s.settingRepo.GetValue(ctx, SettingKeyCheckinEnabled); err == nil {
		cfg.Enabled = strings.EqualFold(strings.TrimSpace(raw), "true") || strings.TrimSpace(raw) == "1"
	}
	if raw, err := s.settingRepo.GetValue(ctx, SettingKeyCheckinRewards); err == nil && strings.TrimSpace(raw) != "" {
		var parsed []float64
		if jsonErr := json.Unmarshal([]byte(raw), &parsed); jsonErr == nil && len(parsed) > 0 {
			cfg.Rewards = normalizeRewards(parsed)
		}
	}
	return cfg, nil
}

// SaveConfig validates and persists the feature configuration.
func (s *CheckinService) SaveConfig(ctx context.Context, enabled bool, rewards []float64) (CheckinConfig, error) {
	if len(rewards) != CheckinCycleDays {
		return CheckinConfig{}, fmt.Errorf("必须提供 %d 天奖励", CheckinCycleDays)
	}
	clean := make([]float64, 0, CheckinCycleDays)
	for i, v := range rewards {
		if math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 || v > checkinMaxReward {
			return CheckinConfig{}, fmt.Errorf("第 %d 天奖励必须大于 0，且不超过 NUMERIC(20,8) 的可存范围", i+1)
		}
		clean = append(clean, v)
	}
	if s.settingRepo == nil {
		return CheckinConfig{}, fmt.Errorf("设置存储不可用")
	}
	payload, err := json.Marshal(clean)
	if err != nil {
		return CheckinConfig{}, err
	}
	if err := s.settingRepo.Set(ctx, SettingKeyCheckinEnabled, strconv.FormatBool(enabled)); err != nil {
		return CheckinConfig{}, err
	}
	if err := s.settingRepo.Set(ctx, SettingKeyCheckinRewards, string(payload)); err != nil {
		return CheckinConfig{}, err
	}
	// CHECKIN_ENABLED is part of the SSR-injected public settings; expire index.html immediately.
	if s.settings != nil && s.settings.onUpdate != nil {
		s.settings.onUpdate()
	}
	return CheckinConfig{Enabled: enabled, Rewards: clean}, nil
}

// scanRow runs a query expected to return a single row and scans it.
// ent.Client exposes QueryContext/ExecContext but not QueryRowContext.
func (s *CheckinService) scanRow(ctx context.Context, query string, args []any, dest ...any) error {
	rows, err := s.entClient.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return err
		}
		return sql.ErrNoRows
	}
	return rows.Scan(dest...)
}

// historyDates returns the set of signed dates (YYYY-MM-DD) for a user.
func (s *CheckinService) historyDates(ctx context.Context, userID int64, limit int) (map[string]bool, error) {
	out := make(map[string]bool)
	if s.entClient == nil || userID <= 0 {
		return out, nil
	}
	if limit <= 0 || limit > 1000 {
		limit = 400
	}
	rows, err := s.entClient.QueryContext(ctx,
		`SELECT checkin_date::text FROM user_checkins WHERE user_id = $1
		 ORDER BY checkin_date DESC LIMIT $2`, userID, limit)
	if err != nil {
		return out, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			return out, err
		}
		out[d] = true
	}
	return out, rows.Err()
}

// countStreak counts consecutive signed days ending at the given date.
func countStreak(seen map[string]bool, end time.Time) int {
	n := 0
	cursor := end
	for {
		if !seen[cursor.Format("2006-01-02")] {
			break
		}
		n++
		cursor = cursor.AddDate(0, 0, -1)
		if n > 400 {
			break
		}
	}
	return n
}

// cycleDay maps a consecutive-day count onto the reward ladder position.
func cycleDay(consecutive int) int {
	if consecutive <= 0 {
		return 1
	}
	return ((consecutive-1)%CheckinCycleDays) + 1
}

func (s *CheckinService) monthCalendar(ctx context.Context, userID int64, month string) ([]CheckinCalendarDay, error) {
	list := make([]CheckinCalendarDay, 0, 32)
	if s.entClient == nil || userID <= 0 {
		return list, nil
	}
	rows, err := s.entClient.QueryContext(ctx,
		`SELECT checkin_date::text FROM user_checkins
		 WHERE user_id = $1 AND to_char(checkin_date, 'YYYY-MM') = $2
		 ORDER BY checkin_date`, userID, month)
	if err != nil {
		return list, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			return list, err
		}
		list = append(list, CheckinCalendarDay{Date: d, Checked: true})
	}
	return list, rows.Err()
}

func (s *CheckinService) userBalance(ctx context.Context, userID int64) float64 {
	if s.userRepo == nil {
		return 0
	}
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil || user == nil {
		return 0
	}
	return user.Balance
}

// Status builds the user-facing state payload.
func (s *CheckinService) Status(ctx context.Context, userID int64, month string) (*CheckinStatus, error) {
	cfg, err := s.Config(ctx)
	if err != nil {
		return nil, err
	}
	today := checkinToday()
	todayStr := today.Format("2006-01-02")
	if strings.TrimSpace(month) == "" {
		month = today.Format("2006-01")
	}
	seen, err := s.historyDates(ctx, userID, 400)
	if err != nil {
		return nil, err
	}
	checkedToday := seen[todayStr]
	consecutive := 0
	progress := 0
	streakDay := 0
	reward := 0.0
	nextReward := 0.0
	if checkedToday {
		consecutive = countStreak(seen, today)
		streakDay = cycleDay(consecutive)
		progress = streakDay
		reward = cfg.Rewards[streakDay-1]
		nextReward = cfg.Rewards[cycleDay(consecutive+1)-1]
	} else {
		consecutive = countStreak(seen, today.AddDate(0, 0, -1))
		streakDay = cycleDay(consecutive + 1)
		progress = streakDay - 1
		reward = cfg.Rewards[streakDay-1]
		nextReward = reward
	}
	cal, err := s.monthCalendar(ctx, userID, month)
	if err != nil {
		return nil, err
	}
	return &CheckinStatus{
		Enabled:         cfg.Enabled,
		CheckedIn:       checkedToday,
		Date:            todayStr,
		Reward:          reward,
		NextReward:      nextReward,
		Rewards:         cfg.Rewards,
		ConsecutiveDays: consecutive,
		StreakDay:       streakDay,
		ProgressCount:   progress,
		Calendar:        cal,
		Month:           month,
		Balance:         s.userBalance(ctx, userID),
		Currency:        "CNY",
	}, nil
}

var (
	// ErrCheckinDisabled is returned when the feature is switched off.
	ErrCheckinDisabled = errors.New("checkin disabled")
	// ErrCheckinAlreadyChecked is returned on a duplicate sign-in for the same day.
	ErrCheckinAlreadyChecked = errors.New("already checked in")
)

// CheckIn performs a sign-in for the given user.
func (s *CheckinService) CheckIn(ctx context.Context, userID int64, ip string) (*CheckinResult, error) {
	if s.entClient == nil || userID <= 0 {
		return nil, fmt.Errorf("用户信息无效")
	}
	cfg, err := s.Config(ctx)
	if err != nil {
		return nil, err
	}
	if !cfg.Enabled {
		return nil, ErrCheckinDisabled
	}
	today := checkinToday()
	todayStr := today.Format("2006-01-02")
	seen, err := s.historyDates(ctx, userID, 400)
	if err != nil {
		return nil, err
	}
	if seen[todayStr] {
		return nil, ErrCheckinAlreadyChecked
	}
	consecutive := countStreak(seen, today.AddDate(0, 0, -1))
	streakDay := cycleDay(consecutive + 1)
	reward := cfg.Rewards[streakDay-1]
	if reward <= 0 {
		return nil, fmt.Errorf("签到奖励配置无效")
	}
	before := s.userBalance(ctx, userID)
	var recordID int64
	err = s.scanRow(ctx,
		`INSERT INTO user_checkins (user_id, checkin_date, streak_day, reward, balance_before, ip)
		 VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''))
		 ON CONFLICT (user_id, checkin_date) DO NOTHING
		 RETURNING id`,
		[]any{userID, todayStr, streakDay, reward, before, ip}, &recordID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrCheckinAlreadyChecked
	}
	if err != nil {
		return nil, err
	}
	change, err := s.userRepo.AdjustBalance(ctx, userID, reward)
	if err != nil {
		_, _ = s.entClient.ExecContext(ctx, `DELETE FROM user_checkins WHERE id = $1`, recordID)
		return nil, err
	}
	_, _ = s.entClient.ExecContext(ctx,
		`UPDATE user_checkins SET balance_after = $1 WHERE id = $2`, change.New, recordID)
	return &CheckinResult{
		Reward:          reward,
		Balance:         change.New,
		BalanceBefore:   change.Old,
		ConsecutiveDays: consecutive + 1,
		StreakDay:       streakDay,
		Date:            todayStr,
	}, nil
}

// History returns a paginated sign-in history for one user.
func (s *CheckinService) History(ctx context.Context, userID int64, page, pageSize int) (*CheckinHistoryPage, error) {
	out := &CheckinHistoryPage{Items: []CheckinHistoryItem{}, Total: 0}
	if s.entClient == nil || userID <= 0 {
		return out, nil
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	if err := s.scanRow(ctx,
		`SELECT COUNT(*) FROM user_checkins WHERE user_id = $1`, []any{userID}, &out.Total); err != nil {
		return nil, err
	}
	rows, err := s.entClient.QueryContext(ctx,
		`SELECT checkin_date::text, streak_day, reward::float8 FROM user_checkins
		 WHERE user_id = $1 ORDER BY checkin_date DESC LIMIT $2 OFFSET $3`,
		userID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var item CheckinHistoryItem
		if err := rows.Scan(&item.Date, &item.StreakDay, &item.Reward); err != nil {
			return nil, err
		}
		out.Items = append(out.Items, item)
	}
	return out, rows.Err()
}

// Stats aggregates the admin dashboard numbers.
func (s *CheckinService) Stats(ctx context.Context) (*CheckinStats, error) {
	out := &CheckinStats{}
	if s.entClient == nil {
		return out, nil
	}
	todayStr := checkinToday().Format("2006-01-02")
	if err := s.scanRow(ctx,
		`SELECT
		   (SELECT COUNT(DISTINCT user_id) FROM user_checkins WHERE checkin_date = $1),
		   (SELECT COUNT(DISTINCT user_id) FROM user_checkins),
		   (SELECT COUNT(*) FROM user_checkins),
		   (SELECT COALESCE(SUM(reward), 0)::float8 FROM user_checkins)`,
		[]any{todayStr}, &out.TodayUsers, &out.TotalUsers, &out.TotalCheckins, &out.TotalReward); err != nil {
		return nil, err
	}
	return out, nil
}

// Records returns the paginated admin record table.
func (s *CheckinService) Records(ctx context.Context, page, pageSize int) (*CheckinRecordsPage, error) {
	out := &CheckinRecordsPage{Items: []CheckinRecord{}, Total: 0}
	if s.entClient == nil {
		return out, nil
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	if err := s.scanRow(ctx,
		`SELECT COUNT(*) FROM user_checkins`, nil, &out.Total); err != nil {
		return nil, err
	}
	rows, err := s.entClient.QueryContext(ctx,
		`SELECT c.user_id, COALESCE(u.email, ''), c.checkin_date::text, c.streak_day, c.reward::float8
		 FROM user_checkins c LEFT JOIN users u ON u.id = c.user_id
		 ORDER BY c.checkin_date DESC, c.id DESC LIMIT $1 OFFSET $2`,
		pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var rec CheckinRecord
		if err := rows.Scan(&rec.UserID, &rec.Email, &rec.Date, &rec.StreakDay, &rec.Reward); err != nil {
			return nil, err
		}
		out.Items = append(out.Items, rec)
	}
	return out, rows.Err()
}
