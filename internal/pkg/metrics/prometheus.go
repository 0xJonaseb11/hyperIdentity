package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

type Registry struct {
	verifyDuration *prometheus.HistogramVec
}

func NewRegistry() *Registry {
	verifyDuration := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "hyperidentity_verify_duration_seconds",
			Help:    "Identity verification duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"country"},
	)
	prometheus.MustRegister(verifyDuration)

	return &Registry{verifyDuration: verifyDuration}
}

func (r *Registry) ObserveVerifyDuration(country string, seconds float64) {
	r.verifyDuration.WithLabelValues(country).Observe(seconds)
}
