package suppression

import "context"

// Store persists records. The List calls it with normalized recipients
// and validated keys, and relies on these guarantees, which the storetest
// package checks:
//
//   - Find returns every record of the recipient whose tenant is in
//     tenants, revoked and expired ones included, in any order, and a nil
//     error with no records when there are none.
//   - Get returns the record with the key, including its Version, or an
//     error wrapping ErrNotFound.
//   - Put is a compare-and-swap: it stores r under r.Key() only if the
//     stored record's Version equals version, where 0 means the key must
//     not exist, and then sets the stored Version to version+1. Otherwise
//     it returns an error wrapping ErrConflict and stores nothing. Two
//     concurrent Puts with the same version never both succeed, across
//     every process that shares the store.
//   - Delete removes every record of the recipient in the tenant and
//     returns how many it removed.
//   - Times round-trip at millisecond precision in UTC.
//   - Every method returns the context's error, or one wrapping it, once
//     ctx is done.
//
// The List never asks a Store for a tenant other than the request's and
// Global, so a Store keyed by tenant keeps tenants apart. The Store is
// called directly from the caller's goroutine; the List adds no
// concurrency of its own.
type Store interface {
	Find(ctx context.Context, recipient string, tenants []string) ([]Record, error)
	Get(ctx context.Context, key Key) (Record, error)
	Put(ctx context.Context, r Record, version uint64) error
	Delete(ctx context.Context, tenant, recipient string) (int, error)
}
