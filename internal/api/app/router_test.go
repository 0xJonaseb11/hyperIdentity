package app_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apiapp "github.com/0xJonaseb11/hyperIdentity/internal/api/app"
	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/credential"
	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/identity"
	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/migration"
	clientapp "github.com/0xJonaseb11/hyperIdentity/internal/client/app"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/gateway"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/service"
	"github.com/0xJonaseb11/hyperIdentity/internal/pkg/metrics"
	"github.com/0xJonaseb11/hyperIdentity/pkg/config"
	"github.com/0xJonaseb11/hyperIdentity/pkg/redis"
)

const testDID = "did:hyperidentity:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"

type identityRepoStub struct{}

func (identityRepoStub) Get(_ context.Context, _ string) (*identity.Identity, error) {
	return &identity.Identity{ID: testDID, Status: "ACTIVE", Nationality: "US"}, nil
}

func (identityRepoStub) GetPII(_ context.Context, _ string) (*identity.IdentityPII, error) {
	return &identity.IdentityPII{ID: testDID}, nil
}

func (identityRepoStub) Issue(_ context.Context, input *identity.IssueInput) (*identity.Identity, error) {
	return &identity.Identity{ID: input.ID, Status: "ACTIVE", Nationality: input.Nationality}, nil
}

func (identityRepoStub) Erase(_ context.Context, _ string) (*identity.Identity, error) {
	return &identity.Identity{ID: testDID, Status: "INACTIVE"}, nil
}

type migrationRepoStub struct{}

func (migrationRepoStub) Get(_ context.Context, _ string) (*migration.Migration, error) {
	return nil, nil
}

func (migrationRepoStub) ListByStatus(_ context.Context, _ string) ([]*migration.Migration, error) {
	return nil, nil
}

func (migrationRepoStub) Register(_ context.Context, item *migration.Migration) (*migration.Migration, error) {
	return item, nil
}

func (migrationRepoStub) Apply(_ context.Context, _ string) (*migration.Migration, error) {
	return nil, nil
}

func (migrationRepoStub) Fail(_ context.Context, _ string) (*migration.Migration, error) {
	return nil, nil
}

func (migrationRepoStub) GetEndorsementPolicy(_ context.Context, _ string) ([]string, error) {
	return []string{"Org1MSP"}, nil
}

type credentialRepoStub struct{}

func (credentialRepoStub) Get(_ context.Context, _ string) (*credential.Credential, error) {
	return nil, nil
}

func (credentialRepoStub) Issue(_ context.Context, item *credential.Credential) (*credential.Credential, error) {
	return item, nil
}

func (credentialRepoStub) GetBatchDisclosureProof(_ context.Context, _ string, _ int) (*credential.DisclosureProof, error) {
	return nil, nil
}

func newTestServices(t *testing.T) *clientapp.Services {
	t.Helper()

	mr, err := miniredis.Run()
	require.NoError(t, err)
	t.Cleanup(mr.Close)

	redisClient, err := redis.NewClient(redis.Config{Addr: mr.Addr(), PoolSize: 5})
	require.NoError(t, err)
	t.Cleanup(func() { _ = redisClient.Close() })

	mock := &gateway.MockContract{
		EvaluateFn: func(_ context.Context, name string, _ ...string) ([]byte, error) {
			if name == "GetIdentity" {
				return nil, errors.New("identity not found")
			}
			return nil, nil
		},
	}
	gwClient, err := gateway.NewClient(nil, gateway.Config{
		MSPID:        "Org1MSP",
		ChannelName:  "hyperidentity-channel",
		ContractName: "hyperidentity",
	}, gateway.WithContract(mock))
	require.NoError(t, err)
	t.Cleanup(func() { _ = gwClient.Close() })

	identitySvc := service.NewIdentityService(identityRepoStub{})
	jurisdictionSvc := service.NewJurisdictionService(service.DefaultJurisdictionRegistry(), identitySvc)

	return &clientapp.Services{
		Identity:     identitySvc,
		Jurisdiction: jurisdictionSvc,
		Credential:   service.NewCredentialService(credentialRepoStub{}, nil),
		Migration:    service.NewMigrationService(migrationRepoStub{}),
		Verification: service.NewVerificationService(identitySvc, nil, false, metrics.NewRegistry()),
		Redis:        redisClient,
		Gateway:      gwClient,
		Config:       &config.Config{APIKey: "test-key", RateLimitRPS: 1000},
		Metrics:      metrics.NewRegistry(),
	}
}

func TestRouterPublicAndProtectedRoutes(t *testing.T) {
	services := newTestServices(t)
	router := apiapp.NewRouter(services)
	handler := router.Handler(services.Config, services.Metrics)

	t.Run("health", func(t *testing.T) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("ready", func(t *testing.T) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/ready", nil))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("docs", func(t *testing.T) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/docs", nil))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("jurisdictions requires auth", func(t *testing.T) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/jurisdictions", nil))
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("jurisdictions with key", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/jurisdictions", nil)
		req.Header.Set("X-API-Key", "test-key")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code)

		var resp map[string]any
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		assert.NotNil(t, resp["data"])
	})
}
