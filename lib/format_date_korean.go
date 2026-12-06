package lib

import (
	"fmt"
	"strings"
	"time"
)

// KST는 한국 표준시(UTC+09:00) 타임존입니다.
var KST = time.FixedZone("KST", 9*60*60)

// ParsePostDate는 프론트 매터 날짜 문자열을 KST 기준 time.Time으로 파싱합니다.
// 지원 형식:
//   - "2006-01-02"
//   - "2006-01-02T15:04:05"
//   - "2006-01-02T15:04:05Z07:00" (RFC3339)
func ParsePostDate(dateString string) (time.Time, error) {
	s := strings.TrimSpace(dateString)
	if s == "" {
		return time.Time{}, fmt.Errorf("날짜 형식 오류: %q", dateString)
	}

	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.In(KST), nil
	}
	if t, err := time.ParseInLocation("2006-01-02T15:04:05", s, KST); err == nil {
		return t, nil
	}
	if t, err := time.ParseInLocation("2006-01-02", s, KST); err == nil {
		return t, nil
	}

	return time.Time{}, fmt.Errorf("날짜 파싱 실패: %q", dateString)
}

// FormatDateKorean은 다음 형식을 모두 처리합니다:
//   - "2026-08-22"
//   - "2026-08-22T14:32:23"
//   - "2026-08-22T14:32:23+09:00" (RFC3339)
func FormatDateKorean(dateString string) (string, error) {
	t, err := ParsePostDate(dateString)
	if err != nil {
		return "", err
	}

	return t.Format("2006년 01월 02일"), nil
}
