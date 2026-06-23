package benchmark_test

import (
	"testing"

	"github.com/0xJonaseb11/hyperIdentity/internal/pkg/crypto"
)

func BenchmarkMerkleRoot(b *testing.B) {
	hashes := []string{"a", "b", "c", "d", "e", "f", "g", "h"}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = crypto.MerkleRoot(hashes)
	}
}
