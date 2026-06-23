package dto

type IssueIdentityRequest struct {
	ID          string   `json:"id" validate:"required"`
	GivenNames  []string `json:"givenNames" validate:"required,min=1"`
	FamilyName  string   `json:"familyName" validate:"required"`
	BirthDate   int64    `json:"birthDate" validate:"required,min=0"`
	Nationality string   `json:"nationality" validate:"required"`
}

type IssueCredentialRequest struct {
	ID           string `json:"id" validate:"required"`
	HolderDID    string `json:"holderDid" validate:"required"`
	IssuerDID    string `json:"issuerDid" validate:"required"`
	Type         string `json:"type" validate:"required"`
	DocumentHash string `json:"documentHash"`
}

type VerifyIdentityRequest struct {
	IdentityID string `json:"identityId" validate:"required"`
}
