package validation

import "regexp"

var didPattern = regexp.MustCompile(`^did:hyperidentity:[a-f0-9]{64}$`)

func IsDID(value string) bool {
	return didPattern.MatchString(value)
}
