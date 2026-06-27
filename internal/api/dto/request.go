package dto

type IssueIdentityRequest struct {
	ID             string   `json:"id" validate:"required"`
	GivenNames     []string `json:"givenNames" validate:"required,min=1"`
	FamilyName     string   `json:"familyName" validate:"required"`
	BirthDate      int64    `json:"birthDate" validate:"required,min=0"`
	Nationality    string   `json:"nationality" validate:"required"`
	IssuingCountry string   `json:"issuingCountry"`
}

type IssueCredentialRequest struct {
	ID             string `json:"id" validate:"required"`
	HolderDID      string `json:"holderDid" validate:"required"`
	IssuerDID      string `json:"issuerDid" validate:"required"`
	Type           string `json:"type" validate:"required"`
	DocumentHash   string `json:"documentHash"`
	DocumentBase64 string `json:"documentBase64"`
	HolderCountry  string `json:"holderCountry"`
	IssuerCountry  string `json:"issuerCountry"`
}

type VerifyIdentityRequest struct {
	IdentityID string `json:"identityId" validate:"required"`
}

type ValidateJurisdictionsRequest struct {
	IdentityID   string   `json:"identityId" validate:"required"`
	CountryCodes []string `json:"countryCodes" validate:"required,min=1"`
}

type RegisterMigrationRequest struct {
	ID            string `json:"id" validate:"required"`
	IdentityDID   string `json:"identityDid" validate:"required"`
	SourceCountry string `json:"sourceCountry" validate:"required"`
	TargetCountry string `json:"targetCountry" validate:"required"`
	Version       string `json:"version" validate:"required"`
	Description   string `json:"description"`
}
