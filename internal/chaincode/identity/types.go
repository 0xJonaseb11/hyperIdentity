package identity

type LegalName struct {
	GivenNames []string `json:"givenNames" validate:"required,min=1"`
	FamilyName string   `json:"familyName" validate:"required"`
}

type IdentityPII struct {
	ID        string    `json:"id" validate:"required"`
	LegalName LegalName `json:"legalName" validate:"required"`
	BirthDate int64     `json:"birthDate" validate:"required,min=0"`
}

type Identity struct {
	ID          string `json:"id" validate:"required"`
	Nationality string `json:"nationality" validate:"required"`
	Status      string `json:"status" validate:"required,oneof=ACTIVE SUSPENDED INACTIVE"`
	IssuedAt    int64  `json:"issuedAt"`
	UpdatedAt   int64  `json:"updatedAt"`
}

type identityInput struct {
	ID             string    `json:"id"`
	LegalName      LegalName `json:"legalName"`
	BirthDate      int64     `json:"birthDate"`
	Nationality    string    `json:"nationality"`
	IssuingCountry string    `json:"issuingCountry"`
	Status         string    `json:"status"`
	IssuedAt       int64     `json:"issuedAt"`
}

func (in identityInput) toPublic() Identity {
	return Identity{
		ID:          in.ID,
		Nationality: in.Nationality,
		Status:      in.Status,
		IssuedAt:    in.IssuedAt,
		UpdatedAt:   in.IssuedAt,
	}
}

func (in identityInput) toPII() IdentityPII {
	return IdentityPII{
		ID:        in.ID,
		LegalName: in.LegalName,
		BirthDate: in.BirthDate,
	}
}

type IssueInput struct {
	ID             string    `json:"id"`
	LegalName      LegalName `json:"legalName"`
	BirthDate      int64     `json:"birthDate"`
	Nationality    string    `json:"nationality"`
	IssuingCountry string    `json:"issuingCountry"`
	Status         string    `json:"status"`
	IssuedAt       int64     `json:"issuedAt"`
}

func (in *IssueInput) asInternal() identityInput {
	return identityInput{
		ID:             in.ID,
		LegalName:      in.LegalName,
		BirthDate:      in.BirthDate,
		Nationality:    in.Nationality,
		IssuingCountry: in.IssuingCountry,
		Status:         in.Status,
		IssuedAt:       in.IssuedAt,
	}
}

func (in *IssueInput) Validate() error {
	internal := in.asInternal()
	return (&internal).Validate()
}

func (in *IssueInput) PublicIdentity() Identity {
	return in.asInternal().toPublic()
}
