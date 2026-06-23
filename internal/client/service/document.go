package service

import (
	"context"
	"fmt"

	"github.com/0xJonaseb11/hyperIdentity/internal/client/ipfs"
)

type DocumentService struct {
	store ipfs.Store
}

func NewDocumentService(store ipfs.Store) *DocumentService {
	return &DocumentService{store: store}
}

func (s *DocumentService) Store(ctx context.Context, data []byte) (*ipfs.StoredDocument, error) {
	if s.store == nil {
		return nil, fmt.Errorf("ipfs store not configured")
	}
	return s.store.Put(ctx, data)
}
