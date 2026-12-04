// Package metrics holds the Prometheus registry of the exporter.
package metrics

import (
	"net/http"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/yama6a/gokit/v2/jobmetrics"
	"github.com/yama6a/gokit/v2/promreg"
)

// Workflow is the state of one workflow on its repo's default branch.
type Workflow struct {
	Owner    string
	Repo     string
	Branch   string
	Workflow string
	Name     string
	Failed   bool
	Updated  time.Time
}

// Metrics owns the registry and every series.
type Metrics struct {
	reg         *prometheus.Registry
	workflows   *workflowCollector
	scan        *jobmetrics.Job
	scanSuccess prometheus.Gauge
	repos       prometheus.Gauge
	remaining   prometheus.Gauge
}

// New registers every series. The build_info gauge carries version.
func New(version string) *Metrics {
	reg := promreg.New()
	m := &Metrics{
		reg:       reg,
		workflows: &workflowCollector{},
		scan:      jobmetrics.New(reg, "gha_exporter", "scan"),
		scanSuccess: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "gha_exporter_scan_success",
			Help: "1 if the last scan read every repo, else 0.",
		}),
		repos: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "gha_exporter_repos",
			Help: "Repos in the last scan, after filtering.",
		}),
		remaining: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "gha_exporter_rate_limit_remaining",
			Help: "Last x-ratelimit-remaining.",
		}),
	}

	info := prometheus.NewGauge(prometheus.GaugeOpts{
		Name:        "gha_exporter_build_info",
		Help:        "Always 1. The version label holds the build version.",
		ConstLabels: prometheus.Labels{"version": version},
	})
	info.Set(1)

	reg.MustRegister(m.workflows, info, m.scanSuccess, m.repos, m.remaining)
	return m
}

// Handler serves the registry.
func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.reg, promhttp.HandlerOpts{})
}

// SetWorkflows replaces the workflow series. The caller must not change ws afterwards.
func (m *Metrics) SetWorkflows(ws []Workflow) {
	m.workflows.mu.Lock()
	m.workflows.snapshot = ws
	m.workflows.mu.Unlock()
}

// SetRepos sets the repo count of the last scan.
func (m *Metrics) SetRepos(n int) { m.repos.Set(float64(n)) }

// SetRemaining sets the last known API quota.
func (m *Metrics) SetRemaining(n int) { m.remaining.Set(float64(n)) }

// ScanDone records a scan that started at start and ended with err.
func (m *Metrics) ScanDone(start time.Time, err error) {
	m.scan.Observe(start, err)
	if err != nil {
		m.scanSuccess.Set(0)
		return
	}
	m.scanSuccess.Set(1)
}

var (
	workflowLabels = []string{"owner", "repo", "branch", "workflow", "workflow_name"}
	failedDesc     = prometheus.NewDesc("gha_workflow_last_run_failed",
		"1 if the latest decisive completed run on the default branch has an alerting conclusion, else 0.",
		workflowLabels, nil)
	timestampDesc = prometheus.NewDesc("gha_workflow_last_run_timestamp_seconds",
		"updated_at of the latest decisive completed run.", workflowLabels, nil)
)

type workflowCollector struct {
	mu       sync.Mutex
	snapshot []Workflow
}

func (c *workflowCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- failedDesc
	ch <- timestampDesc
}

func (c *workflowCollector) Collect(ch chan<- prometheus.Metric) {
	c.mu.Lock()
	snapshot := c.snapshot
	c.mu.Unlock()

	for _, w := range snapshot {
		labels := []string{w.Owner, w.Repo, w.Branch, w.Workflow, w.Name}
		failed := 0.0
		if w.Failed {
			failed = 1
		}
		ch <- prometheus.MustNewConstMetric(failedDesc, prometheus.GaugeValue, failed, labels...)
		ch <- prometheus.MustNewConstMetric(timestampDesc, prometheus.GaugeValue, float64(w.Updated.Unix()), labels...)
	}
}
