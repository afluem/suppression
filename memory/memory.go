// Package memory is an in-memory suppression.Store for tests, examples
// and local development.
//
// It is not durable: every record is lost when the process exits, and it
// is not shared between processes. It grows until Purge or Delete removes
// records. Do not use it as the only suppression store of a delivery
// system.
package memory

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/afluem/suppression"
)

// Store is a concurrency-safe suppression.Store held in memory. The zero
// value is not usable; call New.
type Store struct {
	mu      sync.Mutex
	records map[string]map[suppression.Key]suppression.Record
}

// New returns an empty Store.
func New() *Store {
	return &Store{records: map[string]map[suppression.Key]suppression.Record{}}
}

// Find implements suppression.Store.
func (s *Store) Find(ctx context.Context, recipient string, tenants []string) ([]suppression.Record, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []suppression.Record
	for _, r := range s.records[recipient] {
		for _, t := range tenants {
			if r.Tenant == t {
				out = append(out, r)
				break
			}
		}
	}
	return out, nil
}

// Get implements suppression.Store.
func (s *Store) Get(ctx context.Context, key suppression.Key) (suppression.Record, error) {
	if err := ctx.Err(); err != nil {
		return suppression.Record{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.records[key.Recipient][key]
	if !ok {
		return suppression.Record{}, suppression.ErrNotFound
	}
	return r, nil
}

// Put implements suppression.Store.
func (s *Store) Put(ctx context.Context, r suppression.Record, version uint64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	key := r.Key()
	cur, ok := s.records[key.Recipient][key]
	switch {
	case !ok && version != 0:
		return fmt.Errorf("%w: the record does not exist", suppression.ErrConflict)
	case ok && cur.Version != version:
		return fmt.Errorf("%w: stored version %d, expected %d", suppression.ErrConflict, cur.Version, version)
	}
	r.Version = version + 1
	byKey := s.records[key.Recipient]
	if byKey == nil {
		byKey = map[suppression.Key]suppression.Record{}
		s.records[key.Recipient] = byKey
	}
	byKey[key] = r
	return nil
}

// Delete implements suppression.Store.
func (s *Store) Delete(ctx context.Context, tenant, recipient string) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for k := range s.records[recipient] {
		if k.Tenant == tenant {
			delete(s.records[recipient], k)
			n++
		}
	}
	if len(s.records[recipient]) == 0 {
		delete(s.records, recipient)
	}
	return n, nil
}

// Purge deletes the records that stopped applying before t: expired at or
// before t, or revoked before t. It returns how many it deleted. A purged
// revoked record no longer protects its key from a replayed older event,
// so keep revoked records at least as long as events can be redelivered.
func (s *Store) Purge(t time.Time) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for recipient, byKey := range s.records {
		for k, r := range byKey {
			expired := !r.ExpiresAt.IsZero() && !r.ExpiresAt.After(t)
			revoked := !r.RevokedAt.IsZero() && r.RevokedAt.Before(t)
			if expired || revoked {
				delete(byKey, k)
				n++
			}
		}
		if len(byKey) == 0 {
			delete(s.records, recipient)
		}
	}
	return n
}

// Len returns the number of stored records.
func (s *Store) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, byKey := range s.records {
		n += len(byKey)
	}
	return n
}
