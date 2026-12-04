package server

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"safekeep/internal/config"
	"safekeep/internal/db"
)

func TestSettingsTimezoneReloadAndPreview(t *testing.T) {
	env := setupTestEnv(t)
	response := env.adminReq(t, http.MethodPost, "/admin/api/v1/setup/init", map[string]string{"username": "admin", "password": "password123"})
	response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("setup failed: %d", response.StatusCode)
	}
	// 旧数据库缺少配置项时使用 UTC。
	if _, err := env.store.DB().ExecContext(context.Background(), `DELETE FROM system_settings WHERE key = 'cron_timezone'`); err != nil {
		t.Fatal(err)
	}
	response = env.adminReq(t, http.MethodGet, "/admin/api/v1/settings", nil)
	var settings config.SystemSettings
	err := json.NewDecoder(response.Body).Decode(&settings)
	response.Body.Close()
	if err != nil || settings.CronTimezone != "UTC" {
		t.Fatalf("default timezone: %+v, err=%v", settings, err)
	}
	for _, timezone := range []string{"Asia/Singapore", "America/New_York", "Asia/Kathmandu", "UTC"} {
		settings.CronTimezone = timezone
		response = env.adminReq(t, http.MethodPut, "/admin/api/v1/settings", settings)
		response.Body.Close()
		if response.StatusCode != http.StatusOK {
			t.Fatalf("save timezone %s: %d", timezone, response.StatusCode)
		}
		response = env.adminReq(t, http.MethodGet, "/admin/api/v1/cron-jobs", nil)
		var listed struct {
			Items    []db.CronJob `json:"items"`
			Timezone string       `json:"timezone"`
		}
		err := json.NewDecoder(response.Body).Decode(&listed)
		response.Body.Close()
		if err != nil || listed.Timezone != timezone || len(listed.Items) == 0 {
			t.Fatalf("list timezone %s: %+v, err=%v", timezone, listed, err)
		}
		loc, err := time.LoadLocation(timezone)
		if err != nil {
			t.Fatal(err)
		}
		for _, job := range listed.Items {
			if job.Timezone != timezone || len(job.NextRuns) != 5 {
				t.Fatalf("job ignores timezone: %+v", job)
			}
			if job.JobKey == "cleanup_audit_logs" {
				for _, next := range job.NextRuns {
					if at := next.In(loc); at.Hour() != 2 || at.Minute() != 0 {
						t.Fatalf("preview ignored %s: %s", timezone, at)
					}
				}
				if job.NextRunAt == nil || !job.NextRunAt.Equal(job.NextRuns[0]) {
					t.Fatalf("live schedule differs from preview: %+v", job)
				}
			}
		}
		response = env.adminReq(t, http.MethodPost, "/admin/api/v1/cron-jobs/preview", map[string]string{"schedule": "0 2 * * *"})
		var preview struct {
			NextRuns []time.Time `json:"next_runs"`
			Timezone string      `json:"timezone"`
		}
		err = json.NewDecoder(response.Body).Decode(&preview)
		response.Body.Close()
		if err != nil || preview.Timezone != timezone || len(preview.NextRuns) != 5 || preview.NextRuns[0].In(loc).Hour() != 2 {
			t.Fatalf("preview timezone mismatch: %+v, err=%v", preview, err)
		}
	}
	for _, timezone := range []string{"", "Local", "invalid/timezone", "UTC 0 2 * * *"} {
		settings.CronTimezone = timezone
		response = env.adminReq(t, http.MethodPut, "/admin/api/v1/settings", settings)
		response.Body.Close()
		if response.StatusCode != http.StatusBadRequest {
			t.Fatalf("invalid timezone %q accepted: %d", timezone, response.StatusCode)
		}
	}
	settings.CronTimezone = "Asia/Singapore"
	response = env.adminReq(t, http.MethodPut, "/admin/api/v1/settings", settings)
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("save timezone failed: %d", response.StatusCode)
	}
	raw, err := json.Marshal(settings)
	if err != nil {
		t.Fatal(err)
	}
	var legacy map[string]any
	if err := json.Unmarshal(raw, &legacy); err != nil {
		t.Fatal(err)
	}
	delete(legacy, "cron_timezone")
	response = env.adminReq(t, http.MethodPut, "/admin/api/v1/settings", legacy)
	err = json.NewDecoder(response.Body).Decode(&settings)
	response.Body.Close()
	if response.StatusCode != http.StatusOK || err != nil || settings.CronTimezone != "Asia/Singapore" {
		t.Fatalf("legacy client reset timezone: %+v, err=%v", settings, err)
	}
}
