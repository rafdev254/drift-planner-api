package timeutil

import (
	"testing"
	"time"
)

func TestClockPeriodBoundaries(t *testing.T) {
	clock, err := NewClock("Asia/Jakarta")
	if err != nil {
		t.Fatalf("NewClock failed: %v", err)
	}

	// 2026-12-13 is a Sunday
	anchor, err := clock.ParseDate("2026-12-13")
	if err != nil {
		t.Fatalf("ParseDate failed: %v", err)
	}

	start, end, label, err := clock.PeriodRange("weekly", anchor)
	if err != nil {
		t.Fatalf("PeriodRange weekly failed: %v", err)
	}
	if FormatDate(start) != "2026-12-07" || FormatDate(end) != "2026-12-13" || label != "2026-W50" {
		t.Fatalf("unexpected weekly range: start=%s end=%s label=%s", FormatDate(start), FormatDate(end), label)
	}

	start, end, label, err = clock.PeriodRange("monthly", anchor)
	if err != nil {
		t.Fatalf("PeriodRange monthly failed: %v", err)
	}
	if FormatDate(start) != "2026-12-01" || FormatDate(end) != "2026-12-31" || label != "2026-12" {
		t.Fatalf("unexpected monthly range: start=%s end=%s label=%s", FormatDate(start), FormatDate(end), label)
	}

	start, end, label, err = clock.PeriodRange("quarterly", anchor)
	if err != nil {
		t.Fatalf("PeriodRange quarterly failed: %v", err)
	}
	if FormatDate(start) != "2026-10-01" || FormatDate(end) != "2026-12-31" || label != "2026-Q4" {
		t.Fatalf("unexpected quarterly range: start=%s end=%s label=%s", FormatDate(start), FormatDate(end), label)
	}
}

func TestClockTimezoneConversion(t *testing.T) {
	clock, err := NewClock("Asia/Jakarta")
	if err != nil {
		t.Fatalf("NewClock failed: %v", err)
	}

	// 2026-01-01 18:00:00 UTC is 2026-01-02 01:00:00 Asia/Jakarta
	utcTime := time.Date(2026, 1, 1, 18, 0, 0, 0, time.UTC)
	localDate := clock.DateOnly(utcTime)
	if FormatDate(localDate) != "2026-01-02" {
		t.Fatalf("expected 2026-01-02 in Asia/Jakarta, got %s", FormatDate(localDate))
	}
}
