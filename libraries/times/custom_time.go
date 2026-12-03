package times

import (
	"strings"
	"time"
)

// AppLocation is the application timezone for calendar-date fields.
var AppLocation = mustLoadLocation("Asia/Jakarta")

func mustLoadLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		return time.FixedZone("WIB", 7*60*60)
	}
	return loc
}

type CustomTime struct {
	time.Time
}

// UnmarshalText dipanggil otomatis oleh Go Fiber Binder saat parsing Form Data
func (ct *CustomTime) UnmarshalText(text []byte) error {
	str := strings.Trim(string(text), `"`)
	if str == "" {
		return nil
	}

	// 1. Parse string ISO 8601/RFC3339 yang sudah di-offset dari frontend
	t, err := time.Parse(time.RFC3339, str)
	if err == nil {
		ct.Time = StartOfDay(t)
		return nil
	}

	// 2. Fallback jika string yang dikirim berformat YYYY-MM-DD murni
	t, err = time.ParseInLocation("2006-01-02", str, AppLocation)
	if err == nil {
		ct.Time = t
		return nil
	}

	return err
}

// StartOfDay normalizes t to 00:00:00 in AppLocation (calendar date only).
func StartOfDay(t time.Time) time.Time {
	inLoc := t.In(AppLocation)
	return time.Date(inLoc.Year(), inLoc.Month(), inLoc.Day(), 0, 0, 0, 0, AppLocation)
}

// FormatDate formats t as YYYY-MM-DD in AppLocation.
func FormatDate(t time.Time) string {
	return t.In(AppLocation).Format("2006-01-02")
}
