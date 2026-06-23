package sanctions

type CheckRequest struct {
	GivenNames  []string `json:"givenNames"`
	FamilyName  string   `json:"familyName"`
	CountryCode string   `json:"countryCode"`
}

type CheckResult struct {
	Listed  bool `json:"listed"`
	Cached  bool `json:"cached"`
	Matched bool `json:"matched"`
}
