package keys

import "strings"

const (
	ObjectIdentity   = "identity"
	ObjectCredential = "credential"
	ObjectMigration  = "migration"
)

func MakeKey(parts ...string) string {
	return strings.Join(parts, "~")
}
