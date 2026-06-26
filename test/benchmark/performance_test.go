package benchmark_test

import (
	"testing"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/identity"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/sanctions"
	"github.com/0xJonaseb11/hyperIdentity/internal/pkg/crypto"
)

func BenchmarkMerkleRoot(b *testing.B) {
	hashes := []string{"a", "b", "c", "d", "e", "f", "g", "h"}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = crypto.MerkleRoot(hashes)
	}
}

func BenchmarkIssueInputValidate(b *testing.B) {
	input := &identity.IssueInput{
		LegalName: identity.LegalName{
			GivenNames: []string{"Jane", "Marie"},
			FamilyName: "Doe",
		},
		BirthDate:   631152000,
		Nationality: "US",
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = input.Validate()
	}
}

func BenchmarkSanctionsCacheKey(b *testing.B) {
	req := sanctions.CheckRequest{
		GivenNames:  []string{"Jane"},
		FamilyName:  "Doe",
		CountryCode: "US",
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = sanctions.CacheKey(req)
	}
}

func BenchmarkMerkleRootLarge(b *testing.B) {
	hashes := make([]string, 128)
	for i := range hashes {
		hashes[i] = crypto.HashSHA256([]byte{byte(i)})
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = crypto.MerkleRoot(hashes)
	}
}

func BenchmarkIssueInputValidateParallel(b *testing.B) {
	input := &identity.IssueInput{
		LegalName: identity.LegalName{
			GivenNames: []string{"Jane", "Marie"},
			FamilyName: "Doe",
		},
		BirthDate:   631152000,
		Nationality: "US",
	}
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = input.Validate()
		}
	})
}
