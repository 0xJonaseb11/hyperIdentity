package sanctions

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type CacheStore interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
}

type CachedChecker struct {
	inner Checker
	cache CacheStore
	ttl   time.Duration
}

func NewCachedChecker(inner Checker, cache CacheStore, ttl time.Duration) *CachedChecker {
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	return &CachedChecker{inner: inner, cache: cache, ttl: ttl}
}

func (c *CachedChecker) Check(ctx context.Context, req CheckRequest) (*CheckResult, error) {
	key := CacheKey(req)

	cached, err := c.cache.Get(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("sanctions cache get: %w", err)
	}
	if cached != nil {
		var result CheckResult
		if err := json.Unmarshal(cached, &result); err != nil {
			return nil, fmt.Errorf("sanctions cache decode: %w", err)
		}
		result.Cached = true
		return &result, nil
	}

	result, err := c.inner.Check(ctx, req)
	if err != nil {
		return nil, err
	}

	encoded, err := json.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("sanctions cache encode: %w", err)
	}
	if err := c.cache.Set(ctx, key, encoded, c.ttl); err != nil {
		return nil, fmt.Errorf("sanctions cache set: %w", err)
	}

	return result, nil
}

func CacheKey(req CheckRequest) string {
	names := strings.Join(req.GivenNames, " ")
	raw := names + "|" + req.FamilyName + "|" + req.CountryCode
	sum := sha256.Sum256([]byte(raw))
	return "sanctions:" + hex.EncodeToString(sum[:])
}
