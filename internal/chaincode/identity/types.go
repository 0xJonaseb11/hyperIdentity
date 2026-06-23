package identity

type LegalName struct {
	GivenNames []string `json:"givenNames" validate:"required,min=1"`
	FamilyName string   `json:"familyName" validate:"required"`
}

type Identity struct {
	ID          string    `json:"id" validate:"required"`
	LegalName   LegalName `json:"legalName" validate:"required"`
	BirthDate   int64     `json:"birthDate" validate:"required,min=0"`
	Nationality string    `json:"nationality" validate:"required"`
	Status      string    `json:"status" validate:"required,oneof=ACTIVE SUSPENDED INACTIVE"`
	IssuedAt    int64     `json:"issuedAt"`
}
