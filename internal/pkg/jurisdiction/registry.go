package jurisdiction

import (
	"context"
	"fmt"
	"sync"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/identity"
)

type ValidationResult struct {
	CountryCode string `json:"countryCode"`
	Valid       bool   `json:"valid"`
	Reason      string `json:"reason,omitempty"`
}

type Validator interface {
	CountryCode() string
	Validate(ctx context.Context, item *identity.Identity) (*ValidationResult, error)
}

type Registry struct {
	mu         sync.RWMutex
	validators map[string]Validator
}

func NewRegistry(validators ...Validator) *Registry {
	r := &Registry{validators: make(map[string]Validator)}
	for _, v := range validators {
		r.Register(v)
	}
	return r
}

func (r *Registry) Register(v Validator) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.validators[v.CountryCode()] = v
}

func (r *Registry) Validate(ctx context.Context, item *identity.Identity, countryCodes []string) ([]*ValidationResult, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	results := make([]*ValidationResult, 0, len(countryCodes))
	for _, code := range countryCodes {
		v, ok := r.validators[code]
		if !ok {
			results = append(results, &ValidationResult{
				CountryCode: code,
				Valid:       false,
				Reason:      "unsupported jurisdiction",
			})
			continue
		}

		result, err := v.Validate(ctx, item)
		if err != nil {
			return nil, fmt.Errorf("validation failed for %s: %w", code, err)
		}
		results = append(results, result)
	}

	return results, nil
}

func (r *Registry) SupportedCountries() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]string, 0, len(r.validators))
	for code := range r.validators {
		out = append(out, code)
	}
	return out
}
