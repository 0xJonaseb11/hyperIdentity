package crypto

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

func MerkleRoot(hashes []string) (string, error) {
	if len(hashes) == 0 {
		return "", fmt.Errorf("empty hash list")
	}

	nodes := make([]string, len(hashes))
	copy(nodes, hashes)

	for len(nodes) > 1 {
		if len(nodes)%2 != 0 {
			nodes = append(nodes, nodes[len(nodes)-1])
		}

		next := make([]string, 0, len(nodes)/2)
		for i := 0; i < len(nodes); i += 2 {
			combined := nodes[i] + nodes[i+1]
			sum := sha256.Sum256([]byte(combined))
			next = append(next, hex.EncodeToString(sum[:]))
		}
		nodes = next
	}

	return nodes[0], nil
}

func MerkleProof(hashes []string, leafIndex int) (leaf string, path []string, root string, err error) {
	if len(hashes) == 0 {
		return "", nil, "", fmt.Errorf("empty hash list")
	}
	if leafIndex < 0 || leafIndex >= len(hashes) {
		return "", nil, "", fmt.Errorf("leaf index %d out of range", leafIndex)
	}

	nodes := make([]string, len(hashes))
	copy(nodes, hashes)
	index := leafIndex

	for len(nodes) > 1 {
		if len(nodes)%2 != 0 {
			nodes = append(nodes, nodes[len(nodes)-1])
		}

		sibling := index ^ 1
		path = append(path, nodes[sibling])

		next := make([]string, 0, len(nodes)/2)
		for i := 0; i < len(nodes); i += 2 {
			combined := nodes[i] + nodes[i+1]
			sum := sha256.Sum256([]byte(combined))
			next = append(next, hex.EncodeToString(sum[:]))
		}

		index /= 2
		nodes = next
	}

	return hashes[leafIndex], path, nodes[0], nil
}

func HashSHA256(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
