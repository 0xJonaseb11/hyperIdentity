package app

import (
	"net/http"

	"github.com/0xJonaseb11/hyperIdentity/internal/api/handler"
	"github.com/0xJonaseb11/hyperIdentity/internal/api/middleware"
	"github.com/0xJonaseb11/hyperIdentity/internal/api/openapi"
	clientapp "github.com/0xJonaseb11/hyperIdentity/internal/client/app"
	"github.com/0xJonaseb11/hyperIdentity/internal/pkg/metrics"
	"github.com/0xJonaseb11/hyperIdentity/pkg/config"
)

type Router struct {
	mux *http.ServeMux
}

func NewRouter(services *clientapp.Services) *Router {
	mux := http.NewServeMux()

	health := handler.NewHealthHandler(func(r *http.Request) error {
		return services.Ready(r.Context())
	})
	mux.HandleFunc("GET /health", health.Health)
	mux.HandleFunc("GET /ready", health.Ready)

	docs := openapi.NewHandler()
	mux.HandleFunc("GET /api/openapi.yaml", docs.Spec)
	mux.HandleFunc("GET /api/docs", docs.UI)

	identityHandler := handler.NewIdentityHandler(services.Identity)
	mux.HandleFunc("GET /api/v1/identities/{id}", identityHandler.Get)
	mux.HandleFunc("POST /api/v1/identities", identityHandler.Issue)
	mux.HandleFunc("POST /api/v1/identities/{id}/erase", identityHandler.Erase)

	credentialHandler := handler.NewCredentialHandler(services.Credential)
	mux.HandleFunc("GET /api/v1/credentials/{id}", credentialHandler.Get)
	mux.HandleFunc("GET /api/v1/credentials/disclosure-proof", credentialHandler.DisclosureProof)
	mux.HandleFunc("POST /api/v1/credentials", credentialHandler.Issue)

	verificationHandler := handler.NewVerificationHandler(services.Verification)
	mux.HandleFunc("POST /api/v1/verifications", verificationHandler.Verify)

	jurisdictionHandler := handler.NewJurisdictionHandler(services.Jurisdiction)
	mux.HandleFunc("GET /api/v1/jurisdictions", jurisdictionHandler.List)
	mux.HandleFunc("POST /api/v1/jurisdictions/validate", jurisdictionHandler.Validate)

	if services.Document != nil {
		documentHandler := handler.NewDocumentHandler(services.Document)
		mux.HandleFunc("POST /api/v1/documents", documentHandler.Store)
	}

	migrationHandler := handler.NewMigrationHandler(services.Migration)
	mux.HandleFunc("GET /api/v1/migrations", migrationHandler.List)
	mux.HandleFunc("GET /api/v1/migrations/{id}", migrationHandler.Get)
	mux.HandleFunc("POST /api/v1/migrations", migrationHandler.Register)
	mux.HandleFunc("GET /api/v1/migrations/{id}/endorsement", migrationHandler.Endorsement)
	mux.HandleFunc("POST /api/v1/migrations/{id}/apply", migrationHandler.Apply)
	mux.HandleFunc("POST /api/v1/migrations/{id}/fail", migrationHandler.Fail)

	return &Router{mux: mux}
}

func (r *Router) Handler(cfg *config.Config, metricsReg *metrics.Registry) http.Handler {
	limiter := middleware.NewRateLimiter(cfg.RateLimitRPS)
	chain := middleware.Logging(r.mux)
	chain = middleware.Metrics(metricsReg)(chain)
	chain = limiter.Handler(chain)
	chain = middleware.Auth(cfg.APIKey)(chain)
	return chain
}
