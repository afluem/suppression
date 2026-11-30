// Package suppression decides whether a recipient is suppressed for a
// message, from suppression records kept in a store you control.
//
// A record says that a recipient, in a tenant and a topic, is suppressed
// for one reason, permanently or until a time. A check returns
// StatusSuppressed with every record that applies, StatusNotSuppressed,
// or StatusUnknown with an error when the records could not be read.
//
//	list, err := suppression.New(suppression.Config{Store: memory.New()})
//	...
//	_, err = list.Suppress(ctx, suppression.Record{
//		Tenant:    "acme",
//		Recipient: "ana@example.com",
//		Topic:     suppression.AllMail,
//		Reason:    suppression.ReasonHardBounce,
//	})
//	...
//	d, err := list.Check(ctx, suppression.Request{
//		Tenant:    "acme",
//		Recipient: "ana@example.com",
//		Topic:     "newsletter",
//	})
//	if err != nil {
//		// Unknown: the records could not be read. Hold or retry the message.
//	}
//	if d.Status == suppression.StatusSuppressed {
//		// Do not send. d.Matches says why.
//	}
//
// StatusNotSuppressed means only that no applicable record was found. It
// does not mean the recipient consented, that sending is lawful, that the
// address exists or that the message will be delivered. A record created
// after a check does not stop a send that the check already allowed.
//
// The package starts no goroutines, performs no I/O except through the
// Store, and logs nothing.
package suppression

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"time"
)

// Config configures a List. Only Store is required.
type Config struct {
	// Store keeps the records. memory.New is a reference implementation
	// for tests and examples; it is not durable.
	Store Store

	// Now returns the current time. Nil means time.Now. Every call reads
	// it once, so a check, a write and its expiry comparisons use one
	// instant.
	Now func() time.Time
}

// List checks and changes suppression records in a Store. It is safe for
// concurrent use, as long as the Store is.
type List struct {
	store Store
	now   func() time.Time
}

const (
	maxRetries     = 3
	maxFutureSkew  = 5 * time.Minute
	globalFirstKey = ""
)

// New returns a List, or an error wrapping ErrInvalidConfig when
// cfg.Store is nil.
func New(cfg Config) (*List, error) {
	if cfg.Store == nil {
		return nil, fmt.Errorf("%w: Store is required", ErrInvalidConfig)
	}
	now := cfg.Now
	if now == nil {
		now = time.Now
	}
	return &List{store: cfg.Store, now: now}, nil
}

// Status is the outcome of a check.
type Status string

const (
	// StatusSuppressed: at least one active record applies to the request.
	StatusSuppressed Status = "suppressed"

	// StatusNotSuppressed: no active record applies. This is not consent,
	// permission to send, address validity or deliverability. It is only
	// returned with a nil error.
	StatusNotSuppressed Status = "not_suppressed"

	// StatusUnknown: the records could not be read or trusted, so the
	// check has no answer. It is always returned with an error.
	StatusUnknown Status = "unknown"
)

// Request describes a message about to be sent to one recipient.
type Request struct {
	// Tenant is the sender's tenant. Required; Global checks only the
	// global records.
	Tenant string `json:"tenant"`

	// Recipient is the address, normalized with Normalize.
	Recipient string `json:"recipient"`

	// Topic is the message's topic, such as "newsletter", or empty for a
	// message without one. AllMail and AllMarketing are not allowed here.
	Topic string `json:"topic,omitempty"`

	// Transactional marks a message the recipient cannot opt out of, such
	// as a receipt or a password reset. AllMarketing records do not apply
	// to it; AllMail records and records for its topic do. The zero value
	// is the stricter one.
	Transactional bool `json:"transactional,omitempty"`
}

// Decision is the result of a check.
type Decision struct {
	Status Status `json:"status"`

	// Matches holds every active record that applies, ordered by tenant
	// (Global first), topic, reason and CreatedAt. Empty unless Status is
	// StatusSuppressed.
	Matches []Record `json:"matches,omitempty"`

	// CheckedAt is the instant the records were evaluated at.
	CheckedAt time.Time `json:"checked_at"`
}

// Check returns whether a record applies to the request.
//
// A record applies when its tenant is the request's or Global, it is
// active at the check's instant, and its topic is AllMail, AllMarketing
// for a request that is not transactional, or the request's topic.
//
// On a Store error, a done context or a stored record that breaks the
// Store contract, Check returns StatusUnknown and an error, unless a valid
// record applies, in which case it returns StatusSuppressed and the error.
// StatusNotSuppressed always comes with a nil error.
func (l *List) Check(ctx context.Context, req Request) (Decision, error) {
	now := utc(l.now())
	d := Decision{Status: StatusUnknown, CheckedAt: now}
	if err := validName("tenant", req.Tenant, Global); err != nil {
		return d, err
	}
	if req.Topic != "" {
		if err := validName("topic", req.Topic); err != nil {
			return d, err
		}
	}
	recipient, err := Normalize(req.Recipient)
	if err != nil {
		return d, err
	}
	if err := ctx.Err(); err != nil {
		return d, fmt.Errorf("%w: %w", ErrStore, err)
	}
	tenants := []string{req.Tenant}
	if req.Tenant != Global {
		tenants = append(tenants, Global)
	}
	recs, err := l.store.Find(ctx, recipient, tenants)
	if err != nil {
		return d, fmt.Errorf("%w: %w", ErrStore, err)
	}
	invalid := 0
	for _, r := range recs {
		if !validStored(r, recipient, tenants) {
			invalid++
			continue
		}
		if r.Active(now) && applies(r.Topic, req) {
			d.Matches = append(d.Matches, r)
		}
	}
	sortRecords(d.Matches)
	if invalid > 0 {
		err = fmt.Errorf("%w: the store returned %d record(s) that break its contract", ErrInvalidRecord, invalid)
	}
	switch {
	case len(d.Matches) > 0:
		d.Status = StatusSuppressed
	case err == nil:
		d.Status = StatusNotSuppressed
	}
	return d, err
}

func applies(topic string, req Request) bool {
	switch topic {
	case AllMail:
		return true
	case AllMarketing:
		return !req.Transactional
	}
	return req.Topic != "" && topic == req.Topic
}

func sortRecords(rs []Record) {
	slices.SortFunc(rs, func(a, b Record) int {
		if c := cmp.Compare(tenantOrder(a.Tenant), tenantOrder(b.Tenant)); c != 0 {
			return c
		}
		return cmp.Or(
			cmp.Compare(a.Topic, b.Topic),
			cmp.Compare(a.Reason, b.Reason),
			a.CreatedAt.Compare(b.CreatedAt),
		)
	})
}

func tenantOrder(t string) string {
	if t == Global {
		return globalFirstKey
	}
	return t
}

// Suppress creates the record, or merges it into the record with the same
// key, and returns the stored record.
//
// The merge only extends suppression: a permanent record stays permanent,
// the later ExpiresAt wins, and OccurredAt and Source follow the latest
// fact. A record that expired, or was revoked before r.OccurredAt, becomes
// active again. A record revoked at or after r.OccurredAt is returned
// unchanged, so a duplicate or replayed event cannot undo a revocation.
// Delivering the same facts in any order yields the same record.
//
// r.ExpiresAt must be after the current time and after r.OccurredAt;
// r.OccurredAt may not be more than five minutes in the future. A
// soft_bounce record needs ExpiresAt.
func (l *List) Suppress(ctx context.Context, r Record) (Record, error) {
	now := utc(l.now())
	in, err := l.validRecord(r, now)
	if err != nil {
		return Record{}, err
	}
	return l.update(ctx, in.Key(), func(ex Record, found bool) (Record, bool) {
		if !found {
			in.CreatedAt, in.UpdatedAt = now, now
			return in, true
		}
		return merge(ex, in, now)
	})
}

func (l *List) validRecord(r Record, now time.Time) (Record, error) {
	if err := validName("tenant", r.Tenant, Global); err != nil {
		return Record{}, err
	}
	if err := validName("topic", r.Topic, AllMail, AllMarketing); err != nil {
		return Record{}, err
	}
	recipient, err := Normalize(r.Recipient)
	if err != nil {
		return Record{}, err
	}
	if !r.Reason.valid() {
		return Record{}, fmt.Errorf("%w: unknown reason %q", ErrInvalidRecord, r.Reason)
	}
	if len(r.Source) > maxSourceBytes || !printable(r.Source) {
		return Record{}, fmt.Errorf("%w: source longer than %d bytes or not printable UTF-8", ErrInvalidRecord, maxSourceBytes)
	}
	occurred, expires := utc(r.OccurredAt), utc(r.ExpiresAt)
	if occurred.IsZero() {
		occurred = now
	}
	switch {
	case occurred.After(now.Add(maxFutureSkew)):
		return Record{}, fmt.Errorf("%w: OccurredAt is more than %s in the future", ErrInvalidRecord, maxFutureSkew)
	case !expires.IsZero() && !expires.After(now):
		return Record{}, fmt.Errorf("%w: ExpiresAt is not in the future", ErrInvalidRecord)
	case !expires.IsZero() && !expires.After(occurred):
		return Record{}, fmt.Errorf("%w: ExpiresAt is not after OccurredAt", ErrInvalidRecord)
	case r.Reason == ReasonSoftBounce && expires.IsZero():
		return Record{}, fmt.Errorf("%w: a soft_bounce record needs ExpiresAt", ErrInvalidRecord)
	}
	return Record{
		Tenant:     r.Tenant,
		Recipient:  recipient,
		Topic:      r.Topic,
		Reason:     r.Reason,
		OccurredAt: occurred,
		ExpiresAt:  expires,
		Source:     r.Source,
	}, nil
}

// merge returns the record that results from suppressing in over ex at
// now, and whether it differs from ex.
func merge(ex, in Record, now time.Time) (Record, bool) {
	if !ex.RevokedAt.IsZero() && !in.OccurredAt.After(ex.RevokedAt) {
		return ex, false
	}
	out := ex
	if !ex.Active(now) {
		out.OccurredAt, out.ExpiresAt, out.Source, out.RevokedAt = in.OccurredAt, in.ExpiresAt, in.Source, time.Time{}
	} else {
		if !ex.ExpiresAt.IsZero() && (in.ExpiresAt.IsZero() || in.ExpiresAt.After(ex.ExpiresAt)) {
			out.ExpiresAt = in.ExpiresAt
		}
		if in.OccurredAt.After(ex.OccurredAt) || (in.OccurredAt.Equal(ex.OccurredAt) && in.Source > ex.Source) {
			out.OccurredAt, out.Source = in.OccurredAt, in.Source
		}
	}
	if out.OccurredAt.Equal(ex.OccurredAt) && out.ExpiresAt.Equal(ex.ExpiresAt) &&
		out.Source == ex.Source && out.RevokedAt.Equal(ex.RevokedAt) {
		return ex, false
	}
	out.UpdatedAt = now
	return out, true
}

// Revoke ends the one record with the key, keeping it as evidence with
// RevokedAt set, and returns it. Other reasons and topics of the recipient
// are untouched, so revoking an unsubscribe never lifts a complaint. A
// later Suppress for the key reactivates it only with an OccurredAt after
// the revocation. Revoking a revoked record returns it unchanged. The
// error wraps ErrNotFound when no record has the key.
func (l *List) Revoke(ctx context.Context, key Key) (Record, error) {
	now := utc(l.now())
	if err := validName("tenant", key.Tenant, Global); err != nil {
		return Record{}, err
	}
	if err := validName("topic", key.Topic, AllMail, AllMarketing); err != nil {
		return Record{}, err
	}
	if !key.Reason.valid() {
		return Record{}, fmt.Errorf("%w: unknown reason %q", ErrInvalidRecord, key.Reason)
	}
	recipient, err := Normalize(key.Recipient)
	if err != nil {
		return Record{}, err
	}
	key.Recipient = recipient
	return l.update(ctx, key, func(ex Record, found bool) (Record, bool) {
		if !found || !ex.RevokedAt.IsZero() {
			return ex, false
		}
		ex.RevokedAt, ex.UpdatedAt = now, now
		return ex, true
	})
}

// update reads the record with key, applies change and writes the result
// with compare-and-swap, retrying a conflict up to three times.
func (l *List) update(ctx context.Context, key Key, change func(ex Record, found bool) (Record, bool)) (Record, error) {
	for attempt := 0; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return Record{}, fmt.Errorf("%w: %w", ErrStore, err)
		}
		ex, err := l.store.Get(ctx, key)
		found := err == nil
		if err != nil && !errors.Is(err, ErrNotFound) {
			return Record{}, fmt.Errorf("%w: %w", ErrStore, err)
		}
		if found && ex.Key() != key {
			return Record{}, fmt.Errorf("%w: the store returned a record for another key", ErrInvalidRecord)
		}
		out, changed := change(ex, found)
		if !found && !changed {
			return Record{}, fmt.Errorf("%w", ErrNotFound)
		}
		if !changed {
			return ex, nil
		}
		err = l.store.Put(ctx, out, ex.Version)
		if err == nil {
			out.Version = ex.Version + 1
			return out, nil
		}
		if !errors.Is(err, ErrConflict) {
			return Record{}, fmt.Errorf("%w: %w", ErrStore, err)
		}
		if attempt == maxRetries {
			return Record{}, err
		}
	}
}

// Forget deletes every record of the recipient in the tenant, revoked
// ones included, and returns how many it deleted. It is erasure, not
// reactivation: without the records, nothing stops messages to the
// recipient, including marketing they objected to. Use Revoke when the
// recipient opted in again.
func (l *List) Forget(ctx context.Context, tenant, recipient string) (int, error) {
	if err := validName("tenant", tenant, Global); err != nil {
		return 0, err
	}
	r, err := Normalize(recipient)
	if err != nil {
		return 0, err
	}
	if err := ctx.Err(); err != nil {
		return 0, fmt.Errorf("%w: %w", ErrStore, err)
	}
	n, err := l.store.Delete(ctx, tenant, r)
	if err != nil {
		return n, fmt.Errorf("%w: %w", ErrStore, err)
	}
	return n, nil
}

// Records returns every record of the recipient in the tenant, revoked
// and expired ones included, ordered like Decision.Matches.
func (l *List) Records(ctx context.Context, tenant, recipient string) ([]Record, error) {
	if err := validName("tenant", tenant, Global); err != nil {
		return nil, err
	}
	r, err := Normalize(recipient)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrStore, err)
	}
	recs, err := l.store.Find(ctx, r, []string{tenant})
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrStore, err)
	}
	sortRecords(recs)
	return recs, nil
}
