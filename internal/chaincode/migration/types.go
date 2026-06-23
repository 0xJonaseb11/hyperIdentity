package migration

import "fmt"

type Migration struct {
	ID          string `json:"id" validate:"required"`
	Version     string `json:"version" validate:"required"`
	Description string `json:"description"`
	AppliedAt   int64  `json:"appliedAt"`
	Status      string `json:"status" validate:"required,oneof=PENDING APPLIED FAILED"`
}

func (m *Migration) Validate() error {
	if m.ID == "" {
		return fmt.Errorf("migration id is required")
	}
	if m.Version == "" {
		return fmt.Errorf("migration version is required")
	}

	switch m.Status {
	case "PENDING", "APPLIED", "FAILED":
	default:
		return fmt.Errorf("invalid status: %s", m.Status)
	}

	return nil
}
