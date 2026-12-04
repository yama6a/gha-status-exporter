package main

import (
	"errors"
	"flag"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap/zapcore"

	"github.com/yama6a/gokit/v2/flagenv"
)

type config struct {
	Owner            string
	Token            string
	ScanInterval     time.Duration
	RateLimitReserve int
	MaxRunAge        time.Duration
	Listen           string
	LogLevel         zapcore.Level
}

// parseConfig reads the GHA_STATUS_* variables, then args. An empty variable counts as unset.
func parseConfig(args []string, getenv func(string) string) (config, error) {
	var c config
	fs := flag.NewFlagSet("gha-status-exporter", flag.ContinueOnError)
	fs.StringVar(&c.Owner, "owner", "", "GitHub user or org whose repos are watched")
	fs.StringVar(&c.Token, "token", "", "fine-grained personal access token")
	fs.DurationVar(&c.ScanInterval, "scan-interval", 5*time.Minute, "time between scan starts")
	fs.IntVar(&c.RateLimitReserve, "rate-limit-reserve", 1000, "skip a scan while fewer API requests than this remain")
	fs.Func("max-run-age", "drop a workflow whose deciding run is older than this, such as 192h or 8d. 0 is off",
		func(v string) error {
			d, err := parseAge(v)
			c.MaxRunAge = d
			return err
		})
	fs.StringVar(&c.Listen, "listen", ":8080", "address of the probes and /metrics")
	fs.TextVar(&c.LogLevel, "log-level", zapcore.InfoLevel, "debug, info, warn or error")

	env := flagenv.Env{
		Prefix: "GHA_STATUS_",
		Lookup: func(k string) (string, bool) {
			v := getenv(k)
			return v, v != ""
		},
	}
	if err := env.Parse(fs, args); err != nil {
		return c, fmt.Errorf("config: %w", err)
	}

	switch {
	case c.Owner == "":
		return c, errors.New("GHA_STATUS_OWNER is required")
	case c.Token == "":
		return c, errors.New("GHA_STATUS_TOKEN is required")
	case c.ScanInterval <= 0:
		return c, fmt.Errorf("GHA_STATUS_SCAN_INTERVAL must be positive, got %s", c.ScanInterval)
	case c.RateLimitReserve < 0:
		return c, fmt.Errorf("GHA_STATUS_RATE_LIMIT_RESERVE must not be negative, got %d", c.RateLimitReserve)
	}
	return c, nil
}

// parseAge reads a Go duration or whole days such as "8d".
func parseAge(v string) (time.Duration, error) {
	var d time.Duration
	var err error
	if days, ok := strings.CutSuffix(v, "d"); ok {
		var n int
		n, err = strconv.Atoi(days)
		d = time.Duration(n) * 24 * time.Hour
	} else {
		d, err = time.ParseDuration(v)
	}
	if err != nil || d < 0 {
		return 0, fmt.Errorf("want a non-negative duration such as 192h or 8d, got %q", v)
	}
	return d, nil
}
