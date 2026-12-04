package scheduler

import (
	"encoding/json"
	"testing"
	"time"
)

func TestCronTimezoneAndDST(t *testing.T) {
	for _, tc := range []struct {
		name, timezone, expr, after, want string
	}{
		{"UTC", "UTC", "0 2 * * *", "2026-12-04T00:00:00Z", "2026-12-04T02:00:00Z"},
		{"Singapore", "Asia/Singapore", "0 2 * * *", "2026-12-04T00:00:00Z", "2026-12-04T18:00:00Z"},
		{"QuarterHour", "Asia/Kathmandu", "0 2 * * *", "2026-12-04T00:00:00Z", "2026-12-04T20:15:00Z"},
		{"SpringSkippedHour", "America/New_York", "30 2 * * *", "2026-03-08T06:00:00Z", "2026-03-09T06:30:00Z"},
		{"AutumnRepeatedHour", "America/New_York", "30 1 * * *", "2026-11-01T05:31:00Z", "2026-11-01T06:30:00Z"},
		{"HalfHourDST", "Australia/Lord_Howe", "0 2 * * *", "2026-10-03T14:00:00Z", "2026-10-04T15:00:00Z"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			schedule, err := ParseCron(tc.expr, tc.timezone)
			if err != nil {
				t.Fatal(err)
			}
			after, err := time.Parse(time.RFC3339, tc.after)
			if err != nil {
				t.Fatal(err)
			}
			if got := schedule.Next(after).UTC().Format(time.RFC3339); got != tc.want {
				t.Fatalf("next = %s, want %s", got, tc.want)
			}
		})
	}
	for _, expr := range []string{"CRON_TZ=UTC 0 2 * * *", "TZ=Asia/Singapore 0 2 * * *"} {
		schedule, err := ParseCron(expr, "Asia/Kathmandu")
		if err != nil {
			t.Fatal(err)
		}
		after := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
		if got := schedule.Next(after).UTC().Format(time.RFC3339); got != "2026-12-04T20:15:00Z" {
			t.Fatalf("expression overrides system timezone: %s, next=%s", expr, got)
		}
	}
}

func TestPreviewCron(t *testing.T) {
	times, err := PreviewCron("0 4 * * *", 5)
	if err != nil {
		t.Fatalf("PreviewCron valid failed: %v", err)
	}
	if len(times) != 5 {
		t.Fatalf("expected 5 upcoming times, got %d", len(times))
	}
	for i := 1; i < len(times); i++ {
		if !times[i].After(times[i-1]) {
			t.Fatalf("expected strictly increasing times, got %v", times)
		}
	}

	if _, err := PreviewCron("not-a-cron", 5); err == nil {
		t.Fatal("expected error for invalid cron expression")
	}
	if _, err := PreviewCron("   ", 5); err == nil {
		t.Fatal("expected error for empty cron expression")
	}
}

func TestNormalizeJobConfig(t *testing.T) {
	got, err := NormalizeJobConfig("cleanup_audit_logs", json.RawMessage(`{"retention_days":30}`))
	if err != nil || got != `{"retention_days":30}` {
		t.Fatalf("unexpected cleanup_audit_logs normalize: got=%q err=%v", got, err)
	}
	if _, err := NormalizeJobConfig("cleanup_audit_logs", json.RawMessage(`{"retention_days":0}`)); err == nil {
		t.Fatal("expected error for retention_days=0")
	}

	got, err = NormalizeJobConfig("cleanup_orphan_spool", json.RawMessage(`{"max_age_hours":12,"failed_spool_retention_hours":48}`))
	if err != nil {
		t.Fatalf("cleanup_orphan_spool normalize failed: %v", err)
	}
	var spool map[string]int
	if err := json.Unmarshal([]byte(got), &spool); err != nil || spool["max_age_hours"] != 12 || spool["failed_spool_retention_hours"] != 48 {
		t.Fatalf("unexpected spool config: %s", got)
	}

	got, err = NormalizeJobConfig("upstream_health_check", json.RawMessage(`{"probe_timeout_sec":15}`))
	if err != nil || got != `{"probe_timeout_sec":15}` {
		t.Fatalf("unexpected upstream_health_check normalize: got=%q err=%v", got, err)
	}
	if _, err := NormalizeJobConfig("upstream_health_check", json.RawMessage(`{"probe_timeout_sec":999}`)); err == nil {
		t.Fatal("expected error for probe_timeout_sec > 120")
	}
}
