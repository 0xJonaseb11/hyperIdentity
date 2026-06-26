package service_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/identity"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/sanctions"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/service"
)

const testDID = "did:hyperidentity:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

type verifyRepoStub struct {
	item *identity.Identity
}

func (s *verifyRepoStub) Get(_ context.Context, _ string) (*identity.Identity, error) {
	return s.item, nil
}

func (s *verifyRepoStub) GetPII(_ context.Context, _ string) (*identity.IdentityPII, error) {
	return &identity.IdentityPII{
		ID:        testDID,
		LegalName: identity.LegalName{GivenNames: []string{"Jane"}, FamilyName: "Doe"},
		BirthDate: 631152000,
	}, nil
}

func (s *verifyRepoStub) Issue(_ context.Context, input *identity.IssueInput) (*identity.Identity, error) {
	return &identity.Identity{ID: input.ID, Nationality: input.Nationality, Status: "ACTIVE"}, nil
}

func (s *verifyRepoStub) Erase(_ context.Context, id string) (*identity.Identity, error) {
	return &identity.Identity{ID: id, Status: "INACTIVE"}, nil
}

type sanctionsStub struct {
	listed bool
}

func (s *sanctionsStub) Check(_ context.Context, _ sanctions.CheckRequest) (*sanctions.CheckResult, error) {
	return &sanctions.CheckResult{Listed: s.listed}, nil
}

func TestVerificationService_VerifyWithoutSanctions(t *testing.T) {
	repo := &verifyRepoStub{item: &identity.Identity{ID: testDID, Nationality: "US", Status: "ACTIVE"}}
	identitySvc := service.NewIdentityService(repo)
	svc := service.NewVerificationService(identitySvc, nil, false, nil)

	result, err := svc.Verify(context.Background(), testDID)
	require.NoError(t, err)
	assert.True(t, result.Verified)
	assert.True(t, result.SanctionsClear)
}

func TestVerificationService_VerifyWithSanctionsListed(t *testing.T) {
	repo := &verifyRepoStub{item: &identity.Identity{ID: testDID, Nationality: "US", Status: "ACTIVE"}}
	identitySvc := service.NewIdentityService(repo)
	svc := service.NewVerificationService(identitySvc, &sanctionsStub{listed: true}, true, nil)

	result, err := svc.Verify(context.Background(), testDID)
	require.NoError(t, err)
	assert.False(t, result.Verified)
	assert.False(t, result.SanctionsClear)
}
