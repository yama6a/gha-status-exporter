package metrics_test

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/yama6a/gha-status-exporter/internal/metrics"
)

func scrape(t *testing.T, m *metrics.Metrics) string {
	t.Helper()
	rec := httptest.NewRecorder()
	m.Handler().ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/metrics", nil))
	b, err := io.ReadAll(rec.Body)
	require.NoError(t, err)
	return string(b)
}

func TestStartState(t *testing.T) {
	t.Parallel()

	out := scrape(t, metrics.New("v1.2.3"))

	require.Contains(t, out, `gha_exporter_build_info{version="v1.2.3"} 1`)
	require.Contains(t, out, "go_build_info{")
	require.Contains(t, out, "gha_exporter_scan_success 0")
	require.Contains(t, out, `gha_exporter_job_last_success_timestamp_seconds{task="scan"} 0`)
	require.Contains(t, out, `gha_exporter_job_runs_total{result="error",task="scan"} 0`)
}

func TestScanDone(t *testing.T) {
	t.Parallel()

	m := metrics.New("dev")

	m.ScanDone(time.Now(), errors.New("boom"))
	out := scrape(t, m)
	require.Contains(t, out, "gha_exporter_scan_success 0")
	require.Contains(t, out, `gha_exporter_job_runs_total{result="error",task="scan"} 1`)
	require.Contains(t, out, `gha_exporter_job_last_success_timestamp_seconds{task="scan"} 0`)

	m.ScanDone(time.Now(), nil)
	out = scrape(t, m)
	require.Contains(t, out, "gha_exporter_scan_success 1")
	require.Contains(t, out, `gha_exporter_job_runs_total{result="success",task="scan"} 1`)
	require.Contains(t, out, `gha_exporter_job_duration_seconds_count{task="scan"} 2`)
	require.NotContains(t, out, `gha_exporter_job_last_success_timestamp_seconds{task="scan"} 0`)
}
