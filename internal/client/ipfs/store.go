package ipfs

import "context"

type Store interface {
	Put(ctx context.Context, data []byte) (*StoredDocument, error)
}
