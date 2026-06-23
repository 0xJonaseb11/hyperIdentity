package middleware

import (
	"net/http"

	"github.com/0xJonaseb11/hyperIdentity/internal/pkg/metrics"
)

func Metrics(reg *metrics.Registry) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if reg == nil {
			return next
		}
		return reg.InstrumentHandler("api", next)
	}
}
