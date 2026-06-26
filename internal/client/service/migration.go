package service

import (
	"context"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/migration"
)

type MigrationRepository interface {
	Get(ctx context.Context, id string) (*migration.Migration, error)
	ListByStatus(ctx context.Context, status string) ([]*migration.Migration, error)
	Register(ctx context.Context, item *migration.Migration) (*migration.Migration, error)
	Apply(ctx context.Context, id string) (*migration.Migration, error)
	Fail(ctx context.Context, id string) (*migration.Migration, error)
	GetEndorsementPolicy(ctx context.Context, id string) ([]string, error)
}

type MigrationService struct {
	repo MigrationRepository
}

func NewMigrationService(repo MigrationRepository) *MigrationService {
	return &MigrationService{repo: repo}
}

func (s *MigrationService) Get(ctx context.Context, id string) (*migration.Migration, error) {
	return s.repo.Get(ctx, id)
}

func (s *MigrationService) ListByStatus(ctx context.Context, status string) ([]*migration.Migration, error) {
	return s.repo.ListByStatus(ctx, status)
}

func (s *MigrationService) Register(ctx context.Context, item *migration.Migration) (*migration.Migration, error) {
	return s.repo.Register(ctx, item)
}

func (s *MigrationService) Apply(ctx context.Context, id string) (*migration.Migration, error) {
	return s.repo.Apply(ctx, id)
}

func (s *MigrationService) Fail(ctx context.Context, id string) (*migration.Migration, error) {
	return s.repo.Fail(ctx, id)
}

func (s *MigrationService) GetEndorsementPolicy(ctx context.Context, id string) ([]string, error) {
	return s.repo.GetEndorsementPolicy(ctx, id)
}
