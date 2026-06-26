package handler_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/0xJonaseb11/hyperIdentity/internal/api/handler"
	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/migration"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/service"
)

type migrationRepoStub struct {
	item *migration.Migration
}

func (s *migrationRepoStub) Get(_ context.Context, _ string) (*migration.Migration, error) {
	return s.item, nil
}

func (s *migrationRepoStub) ListByStatus(_ context.Context, status string) ([]*migration.Migration, error) {
	if s.item != nil && s.item.Status == status {
		return []*migration.Migration{s.item}, nil
	}
	return []*migration.Migration{}, nil
}

func (s *migrationRepoStub) Register(_ context.Context, item *migration.Migration) (*migration.Migration, error) {
	s.item = item
	return item, nil
}

func (s *migrationRepoStub) Apply(_ context.Context, id string) (*migration.Migration, error) {
	s.item.Status = "APPLIED"
	s.item.ID = id
	return s.item, nil
}

func (s *migrationRepoStub) Fail(_ context.Context, id string) (*migration.Migration, error) {
	s.item.Status = "FAILED"
	s.item.ID = id
	return s.item, nil
}

func (s *migrationRepoStub) GetEndorsementPolicy(_ context.Context, _ string) ([]string, error) {
	return []string{"Org1MSP", "Org2MSP"}, nil
}

func TestMigrationHandler_List(t *testing.T) {
	item := &migration.Migration{
		ID:            "migration-001",
		IdentityDID:   testDID,
		SourceCountry: "US",
		TargetCountry: "GB",
		Version:       "1.0.0",
		Status:        "PENDING",
	}
	h := handler.NewMigrationHandler(service.NewMigrationService(&migrationRepoStub{item: item}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/migrations?status=PENDING", nil)
	rec := httptest.NewRecorder()

	h.List(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestMigrationHandler_Get(t *testing.T) {
	item := &migration.Migration{
		ID:            "migration-001",
		IdentityDID:   testDID,
		SourceCountry: "US",
		TargetCountry: "GB",
		Version:       "1.0.0",
		Status:        "PENDING",
	}
	h := handler.NewMigrationHandler(service.NewMigrationService(&migrationRepoStub{item: item}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/migrations/migration-001", nil)
	req.SetPathValue("id", "migration-001")
	rec := httptest.NewRecorder()

	h.Get(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestMigrationHandler_Endorsement(t *testing.T) {
	item := &migration.Migration{
		ID:            "migration-001",
		IdentityDID:   testDID,
		SourceCountry: "US",
		TargetCountry: "GB",
		Version:       "1.0.0",
		Status:        "PENDING",
	}
	h := handler.NewMigrationHandler(service.NewMigrationService(&migrationRepoStub{item: item}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/migrations/migration-001/endorsement", nil)
	req.SetPathValue("id", "migration-001")
	rec := httptest.NewRecorder()

	h.Endorsement(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "Org1MSP")
	assert.Contains(t, rec.Body.String(), "Org2MSP")
}

func TestMigrationHandler_Register(t *testing.T) {
	h := handler.NewMigrationHandler(service.NewMigrationService(&migrationRepoStub{}))

	body := `{
		"id":"migration-001",
		"identityDid":"` + testDID + `",
		"sourceCountry":"US",
		"targetCountry":"GB",
		"version":"1.0.0"
	}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/migrations", strings.NewReader(body))
	rec := httptest.NewRecorder()

	h.Register(rec, req)
	assert.Equal(t, http.StatusCreated, rec.Code)
}
