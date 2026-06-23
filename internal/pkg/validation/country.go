package validation

var countryCodes = map[string]struct{}{
	"US": {},
	"GB": {},
	"DE": {},
	"FR": {},
	"AE": {},
	"CA": {},
	"AU": {},
	"JP": {},
	"SG": {},
	"KE": {},
	"NG": {},
	"ZA": {},
	"IN": {},
	"BR": {},
}

func IsCountryCode(code string) bool {
	_, ok := countryCodes[code]
	return ok
}
