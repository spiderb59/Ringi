package httpapi

import (
	"bytes"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/spiderb59/ringi/internal/reqid"
)

var defaultHTTPDurationBuckets = []float64{
	0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0, 2.5, 5.0, 10.0,
}

type metricKey struct {
	method      string
	route       string
	statusClass string
}

type metricSeries struct {
	count   uint64
	sumSec  float64
	buckets []uint64 // non-cumulative counts per bucket in defaultHTTPDurationBuckets; rendered cumulatively on scrape
}

// MetricsCollector records low-cardinality Prometheus RED (Rate, Errors, Duration) HTTP metrics
// using stdlib exposition format without third-party dependencies.
type MetricsCollector struct {
	inFlight atomic.Int64

	mu     sync.Mutex
	series map[metricKey]*metricSeries
}

// NewMetricsCollector constructs an empty RED MetricsCollector.
func NewMetricsCollector() *MetricsCollector {
	return &MetricsCollector{
		series: make(map[metricKey]*metricSeries),
	}
}

// SeriesCount returns the number of distinct (method, route, status_class) label sets recorded.
func (m *MetricsCollector) SeriesCount() int {
	if m == nil {
		return 0
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.series)
}

// Middleware measures request rate, status class, duration, and in-flight gauge per Echo route template.
// Raw URL paths and entity UUIDs are never copied into metric labels.
func (m *MetricsCollector) Middleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			if m == nil {
				return next(c)
			}
			start := time.Now()
			m.inFlight.Add(1)
			defer m.inFlight.Add(-1)

			err := next(c)

			status := http.StatusOK
			if resp, uErr := echo.UnwrapResponse(c.Response()); uErr == nil && resp.Committed && resp.Status > 0 {
				status = resp.Status
			} else if err != nil {
				status, _, _, _, _, _ = mapDomainError(err)
			}

			key := metricKey{
				method:      normalizeMetricMethod(c.Request().Method),
				route:       normalizeMetricRoute(c.Path()),
				statusClass: normalizeStatusClass(status),
			}
			durSec := time.Since(start).Seconds()
			if durSec < 0 {
				durSec = 0
			}
			m.observe(key, durSec)
			return err
		}
	}
}

func (m *MetricsCollector) observe(key metricKey, durSec float64) {
	bucketIdx := -1
	for i, upper := range defaultHTTPDurationBuckets {
		if durSec <= upper {
			bucketIdx = i
			break
		}
	}

	m.mu.Lock()
	s, ok := m.series[key]
	if !ok {
		s = &metricSeries{
			buckets: make([]uint64, len(defaultHTTPDurationBuckets)),
		}
		m.series[key] = s
	}
	s.count++
	s.sumSec += durSec
	if bucketIdx >= 0 {
		s.buckets[bucketIdx]++
	}
	m.mu.Unlock()
}

// NewMetricsMux constructs a dedicated internal HTTP mux serving ONLY GET/HEAD /metrics
// per go-observability Rule 4 (never mounted on the public application listener).
func NewMetricsMux(collector *MetricsCollector) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/metrics" {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Method == http.MethodHead {
			w.WriteHeader(http.StatusOK)
			return
		}
		payload := collector.renderPrometheusText()
		w.WriteHeader(http.StatusOK)
		if _, wErr := w.Write(payload); wErr != nil {
			slog.WarnContext(r.Context(), "write prometheus metrics response failed", slog.Any("err", wErr))
		}
	})
	return mux
}

type seriesSnapshot struct {
	key     metricKey
	count   uint64
	sumSec  float64
	buckets []uint64
}

func (m *MetricsCollector) renderPrometheusText() []byte {
	var inFlight int64
	var snaps []seriesSnapshot

	if m != nil {
		inFlight = m.inFlight.Load()
		m.mu.Lock()
		snaps = make([]seriesSnapshot, 0, len(m.series))
		for k, s := range m.series {
			bCopy := make([]uint64, len(s.buckets))
			copy(bCopy, s.buckets)
			snaps = append(snaps, seriesSnapshot{
				key:     k,
				count:   s.count,
				sumSec:  s.sumSec,
				buckets: bCopy,
			})
		}
		m.mu.Unlock()
	}

	slices.SortFunc(snaps, func(a, b seriesSnapshot) int {
		if c := strings.Compare(a.key.route, b.key.route); c != 0 {
			return c
		}
		if c := strings.Compare(a.key.method, b.key.method); c != 0 {
			return c
		}
		return strings.Compare(a.key.statusClass, b.key.statusClass)
	})

	var buf bytes.Buffer
	buf.WriteString("# HELP http_requests_in_flight Current number of in-flight HTTP requests.\n")
	buf.WriteString("# TYPE http_requests_in_flight gauge\n")
	fmt.Fprintf(&buf, "http_requests_in_flight %d\n", inFlight)

	buf.WriteString("# HELP http_requests_total Total HTTP requests partitioned by method, route template, and status class.\n")
	buf.WriteString("# TYPE http_requests_total counter\n")
	for _, sn := range snaps {
		labels := formatMetricLabels(sn.key)
		fmt.Fprintf(&buf, "http_requests_total{%s} %d\n", labels, sn.count)
	}

	buf.WriteString("# HELP http_request_duration_seconds HTTP request latency histogram in seconds.\n")
	buf.WriteString("# TYPE http_request_duration_seconds histogram\n")
	for _, sn := range snaps {
		labels := formatMetricLabels(sn.key)
		var cumulative uint64
		for i, upper := range defaultHTTPDurationBuckets {
			cumulative += sn.buckets[i]
			le := strconv.FormatFloat(upper, 'f', -1, 64)
			fmt.Fprintf(&buf, "http_request_duration_seconds_bucket{%s,le=%q} %d\n", labels, le, cumulative)
		}
		fmt.Fprintf(&buf, "http_request_duration_seconds_bucket{%s,le=\"+Inf\"} %d\n", labels, sn.count)
		fmt.Fprintf(&buf, "http_request_duration_seconds_sum{%s} %.6f\n", labels, sn.sumSec)
		fmt.Fprintf(&buf, "http_request_duration_seconds_count{%s} %d\n", labels, sn.count)
	}

	return buf.Bytes()
}

func formatMetricLabels(k metricKey) string {
	return fmt.Sprintf("method=%q,route=%q,status_class=%q", k.method, k.route, k.statusClass)
}

func normalizeMetricMethod(method string) string {
	switch strings.ToUpper(method) {
	case http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch,
		http.MethodDelete, http.MethodHead, http.MethodOptions:
		return strings.ToUpper(method)
	default:
		return "OTHER"
	}
}

func normalizeMetricRoute(routeTemplate string) string {
	switch routeTemplate {
	case "", "/api", "/api/*":
		return "unmatched"
	case "/*":
		return "/spa"
	}
	if !strings.HasPrefix(routeTemplate, "/") || strings.Contains(routeTemplate, "*") {
		return "unmatched"
	}
	// Defensive cardinality backstop: never allow a concrete 36-char UUID segment into a metric label.
	for _, seg := range strings.Split(routeTemplate, "/") {
		if _, isUUID := reqid.Parse(seg); isUUID {
			return "unmatched"
		}
	}
	return routeTemplate
}

func normalizeStatusClass(status int) string {
	switch {
	case status >= 200 && status < 300:
		return "2xx"
	case status >= 300 && status < 400:
		return "3xx"
	case status >= 400 && status < 500:
		return "4xx"
	case status >= 500:
		return "5xx"
	default:
		return "1xx"
	}
}
