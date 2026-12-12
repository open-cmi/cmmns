package codec

import (
	"errors"
	"fmt"
	"time"
)

var epoch = time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

// ErrMaintExpired indicates the release date exceeds the maintenance period.

var ErrMaintExpired = errors.New("版本发布日超出维保期")

// DateToDay 将 YYYY-MM-DD 日期转换为自 2020-01-01 起的天数（0 表示无限制）。
func DateToDay(dateStr string) (uint16, error) {
	if dateStr == "" {
		return 0, nil
	}
	t, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return 0, err
	}
	if t.Before(epoch) {
		return 0, fmt.Errorf("date %s is before epoch 2020-01-01", dateStr)
	}
	days := t.Sub(epoch) / (24 * time.Hour)
	if days > 65535 {
		return 0, fmt.Errorf("date %s is outside the uint16 day range", dateStr)
	}
	return uint16(days), nil
}

// DayToDate 将自 2020-01-01 起的天数转换为 YYYY-MM-DD（0 返回空字符串）。
func DayToDate(day uint16) string {
	if day == 0 {
		return ""
	}
	return epoch.AddDate(0, 0, int(day)).Format("2006-01-02")
}

// CheckMaintenance 校验版本发布日是否在维保截止日之内（等于当天允许）。
func CheckMaintenance(releaseDate, maintUntil string) error {
	if maintUntil == "" {
		return nil
	}
	if releaseDate == "" {
		return ErrFormat
	}
	rel, err := time.Parse("2006-01-02", releaseDate)
	if err != nil {
		return ErrFormat
	}
	until, err := time.Parse("2006-01-02", maintUntil)
	if err != nil {
		return ErrFormat
	}
	if rel.After(until) {
		return ErrMaintExpired
	}
	return nil
}
