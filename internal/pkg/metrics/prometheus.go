package metrics

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Registry struct {
	reg             *prometheus.Registry
	verifyDuration  *prometheus.HistogramVec
	httpDuration    *prometheus.HistogramVec
	httpRequests    *prometheus.CounterVec
	sanctionsChecks *prometheus.CounterVec
}

func NewRegistry() *Registry {
	reg := prometheus.NewRegistry()

	verifyDuration := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "hyperidentity_verify_duration_seconds",
			Help:    "Identity verification duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"country"},
	)
	httpDuration := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "hyperidentity_http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path", "status"},
	)
	httpRequests := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "hyperidentity_http_requests_total",
			Help: "Total HTTP requests",
		},
		[]string{"method", "path", "status"},
	)
	sanctionsChecks := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "hyperidentity_sanctions_checks_total",
			Help: "Sanctions oracle checks",
		},
		[]string{"result"},
	)

	reg.MustRegister(verifyDuration, httpDuration, httpRequests, sanctionsChecks)

	return &Registry{
		reg:             reg,
		verifyDuration:  verifyDuration,
		httpDuration:    httpDuration,
		httpRequests:    httpRequests,
		sanctionsChecks: sanctionsChecks,
	}
}

func (r *Registry) Handler() http.Handler {
	return promhttp.HandlerFor(r.reg, promhttp.HandlerOpts{})
}

func (r *Registry) ObserveVerifyDuration(country string, seconds float64) {
	r.verifyDuration.WithLabelValues(country).Observe(seconds)
}

func (r *Registry) ObserveHTTP(method, path string, status int, seconds float64) {
	statusLabel := strconv.Itoa(status)
	r.httpDuration.WithLabelValues(method, path, statusLabel).Observe(seconds)
	r.httpRequests.WithLabelValues(method, path, statusLabel).Inc()
}

func (r *Registry) IncSanctionsCheck(result string) {
	r.sanctionsChecks.WithLabelValues(result).Inc()
}

func (r *Registry) InstrumentHandler(pattern string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, req)
		r.ObserveHTTP(req.Method, pattern, rec.status, time.Since(start).Seconds())
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}
