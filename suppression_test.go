package suppression_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/afluem/suppression"
	"github.com/afluem/suppression/memory"
)

var t0 = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

type clock struct{ now atomic.Pointer[time.Time] }

func newClock() *clock {
	c := &clock{}
	c.set(t0)
	return c
}

func (c *clock) set(t time.Time)     { c.now.Store(&t) }
func (c *clock) add(d time.Duration) { c.set(c.Now().Add(d)) }
func (c *clock) Now() time.Time      { return *c.now.Load() }
func newList(t *testing.T, s suppression.Store, c *clock) *suppression.List {
	t.Helper()
	l, err := suppression.New(suppression.Config{Store: s, Now: c.Now})
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func suppress(t *testing.T, l *suppression.List, r suppression.Record) suppression.Record {
	t.Helper()
	out, err := l.Suppress(context.Background(), r)
	if err != nil {
		t.Fatalf("Suppress(%+v): %v", r, err)
	}
	return out
}

func check(t *testing.T, l *suppression.List, req suppression.Request) suppression.Decision {
	t.Helper()
	d, err := l.Check(context.Background(), req)
	if err != nil {
		t.Fatalf("Check(%+v): %v", req, err)
	}
	return d
}

func TestNewRequiresStore(t *testing.T) {
	if _, err := suppression.New(suppression.Config{}); !errors.Is(err, suppression.ErrInvalidConfig) {
		t.Fatalf("New without Store: %v, want ErrInvalidConfig", err)
	}
}

func TestCheckApplies(t *testing.T) {
	const ana = "ana@example.com"
	records := []suppression.Record{
		{Tenant: "acme", Recipient: ana, Topic: "newsletter", Reason: suppression.ReasonUnsubscribe},
		{Tenant: "acme", Recipient: "bob@example.com", Topic: suppression.AllMarketing, Reason: suppression.ReasonComplaint},
		{Tenant: "acme", Recipient: "cid@example.com", Topic: suppression.AllMail, Reason: suppression.ReasonHardBounce},
		{Tenant: suppression.Global, Recipient: "dee@example.com", Topic: suppression.AllMail, Reason: suppression.ReasonHardBounce},
		{Tenant: "other", Recipient: "eve@example.com", Topic: suppression.AllMail, Reason: suppression.ReasonManual},
	}
	l := newList(t, memory.New(), newClock())
	for _, r := range records {
		suppress(t, l, r)
	}
	for _, tc := range []struct {
		name string
		req  suppression.Request
		want suppression.Status
	}{
		{"no record", suppression.Request{Tenant: "acme", Recipient: "new@example.com", Topic: "newsletter"}, suppression.StatusNotSuppressed},
		{"same topic", suppression.Request{Tenant: "acme", Recipient: ana, Topic: "newsletter"}, suppression.StatusSuppressed},
		{"same topic, normalized input", suppression.Request{Tenant: "acme", Recipient: " ana@EXAMPLE.com ", Topic: "newsletter"}, suppression.StatusSuppressed},
		{"local part case is a different recipient", suppression.Request{Tenant: "acme", Recipient: "Ana@example.com", Topic: "newsletter"}, suppression.StatusNotSuppressed},
		{"other topic", suppression.Request{Tenant: "acme", Recipient: ana, Topic: "billing"}, suppression.StatusNotSuppressed},
		{"no topic", suppression.Request{Tenant: "acme", Recipient: ana}, suppression.StatusNotSuppressed},
		{"transactional same topic", suppression.Request{Tenant: "acme", Recipient: ana, Topic: "newsletter", Transactional: true}, suppression.StatusSuppressed},
		{"other tenant", suppression.Request{Tenant: "beta", Recipient: ana, Topic: "newsletter"}, suppression.StatusNotSuppressed},
		{"all marketing, marketing", suppression.Request{Tenant: "acme", Recipient: "bob@example.com", Topic: "promo"}, suppression.StatusSuppressed},
		{"all marketing, no topic", suppression.Request{Tenant: "acme", Recipient: "bob@example.com"}, suppression.StatusSuppressed},
		{"all marketing, transactional", suppression.Request{Tenant: "acme", Recipient: "bob@example.com", Topic: "receipt", Transactional: true}, suppression.StatusNotSuppressed},
		{"all mail, transactional", suppression.Request{Tenant: "acme", Recipient: "cid@example.com", Topic: "receipt", Transactional: true}, suppression.StatusSuppressed},
		{"global applies to every tenant", suppression.Request{Tenant: "beta", Recipient: "dee@example.com", Transactional: true}, suppression.StatusSuppressed},
		{"global tenant request", suppression.Request{Tenant: suppression.Global, Recipient: "dee@example.com"}, suppression.StatusSuppressed},
		{"tenant record does not leak", suppression.Request{Tenant: "acme", Recipient: "eve@example.com"}, suppression.StatusNotSuppressed},
		{"tenant record does not reach Global", suppression.Request{Tenant: suppression.Global, Recipient: "eve@example.com"}, suppression.StatusNotSuppressed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := check(t, l, tc.req)
			if d.Status != tc.want {
				t.Fatalf("Status = %s, want %s (matches %+v)", d.Status, tc.want, d.Matches)
			}
			if (d.Status == suppression.StatusSuppressed) != (len(d.Matches) > 0) {
				t.Fatalf("Status %s with %d matches", d.Status, len(d.Matches))
			}
			if !d.CheckedAt.Equal(t0) {
				t.Fatalf("CheckedAt = %v, want %v", d.CheckedAt, t0)
			}
		})
	}
}

func TestCheckReturnsEveryMatchInOrder(t *testing.T) {
	l := newList(t, memory.New(), newClock())
	const ana = "ana@example.com"
	for _, r := range []suppression.Record{
		{Tenant: "acme", Recipient: ana, Topic: "newsletter", Reason: suppression.ReasonUnsubscribe},
		{Tenant: "acme", Recipient: ana, Topic: suppression.AllMarketing, Reason: suppression.ReasonComplaint},
		{Tenant: "acme", Recipient: ana, Topic: suppression.AllMail, Reason: suppression.ReasonManual},
		{Tenant: "acme", Recipient: ana, Topic: suppression.AllMail, Reason: suppression.ReasonHardBounce},
		{Tenant: suppression.Global, Recipient: ana, Topic: suppression.AllMail, Reason: suppression.ReasonHardBounce},
		{Tenant: "acme", Recipient: ana, Topic: "billing", Reason: suppression.ReasonUnsubscribe},
	} {
		suppress(t, l, r)
	}
	d := check(t, l, suppression.Request{Tenant: "acme", Recipient: ana, Topic: "newsletter"})
	var got []string
	for _, m := range d.Matches {
		got = append(got, fmt.Sprintf("%s/%s/%s", m.Tenant, m.Topic, m.Reason))
	}
	want := []string{
		"*global/*/hard_bounce",
		"acme/*/hard_bounce",
		"acme/*/manual",
		"acme/*marketing/complaint",
		"acme/newsletter/unsubscribe",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("matches\n got %v\nwant %v", got, want)
	}
}

func TestExpiryBoundary(t *testing.T) {
	c := newClock()
	l := newList(t, memory.New(), c)
	expires := t0.Add(time.Hour)
	suppress(t, l, suppression.Record{
		Tenant: "acme", Recipient: "ana@example.com", Topic: suppression.AllMail,
		Reason: suppression.ReasonSoftBounce, ExpiresAt: expires,
	})
	req := suppression.Request{Tenant: "acme", Recipient: "ana@example.com"}
	for _, tc := range []struct {
		at   time.Time
		want suppression.Status
	}{
		{expires.Add(-time.Millisecond), suppression.StatusSuppressed},
		{expires, suppression.StatusNotSuppressed},
		{expires.Add(time.Millisecond), suppression.StatusNotSuppressed},
		{expires.Add(365 * 24 * time.Hour), suppression.StatusNotSuppressed},
	} {
		c.set(tc.at)
		if d := check(t, l, req); d.Status != tc.want {
			t.Errorf("at %v: %s, want %s", tc.at, d.Status, tc.want)
		}
	}
	c.set(t0.AddDate(100, 0, 0))
	suppress(t, l, suppression.Record{Tenant: "acme", Recipient: "bob@example.com", Topic: suppression.AllMail, Reason: suppression.ReasonHardBounce})
	c.set(c.Now().AddDate(1000, 0, 0))
	if d := check(t, l, suppression.Request{Tenant: "acme", Recipient: "bob@example.com"}); d.Status != suppression.StatusSuppressed {
		t.Fatalf("a permanent record expired: %s", d.Status)
	}
}

func TestSuppressValidates(t *testing.T) {
	l := newList(t, memory.New(), newClock())
	ok := suppression.Record{Tenant: "acme", Recipient: "ana@example.com", Topic: "news", Reason: suppression.ReasonManual}
	for _, tc := range []struct {
		name   string
		change func(r *suppression.Record)
		want   error
	}{
		{"empty tenant is not global", func(r *suppression.Record) { r.Tenant = "" }, suppression.ErrInvalidScope},
		{"reserved tenant", func(r *suppression.Record) { r.Tenant = "*acme" }, suppression.ErrInvalidScope},
		{"empty topic", func(r *suppression.Record) { r.Topic = "" }, suppression.ErrInvalidScope},
		{"unknown wildcard topic", func(r *suppression.Record) { r.Topic = "*news" }, suppression.ErrInvalidScope},
		{"control character", func(r *suppression.Record) { r.Topic = "news\n" }, suppression.ErrInvalidScope},
		{"invalid address", func(r *suppression.Record) { r.Recipient = "ana" }, suppression.ErrInvalidAddress},
		{"unknown reason", func(r *suppression.Record) { r.Reason = "policy" }, suppression.ErrInvalidRecord},
		{"empty reason", func(r *suppression.Record) { r.Reason = "" }, suppression.ErrInvalidRecord},
		{"expiry now", func(r *suppression.Record) { r.ExpiresAt = t0 }, suppression.ErrInvalidRecord},
		{"expiry in the past", func(r *suppression.Record) { r.ExpiresAt = t0.Add(-time.Hour) }, suppression.ErrInvalidRecord},
		{"expiry before occurrence", func(r *suppression.Record) {
			r.OccurredAt, r.ExpiresAt = t0.Add(3*time.Minute), t0.Add(2*time.Minute)
		}, suppression.ErrInvalidRecord},
		{"occurrence in the future", func(r *suppression.Record) { r.OccurredAt = t0.Add(6 * time.Minute) }, suppression.ErrInvalidRecord},
		{"soft bounce without expiry", func(r *suppression.Record) { r.Reason = suppression.ReasonSoftBounce }, suppression.ErrInvalidRecord},
		{"source with a newline", func(r *suppression.Record) { r.Source = "a\nb" }, suppression.ErrInvalidRecord},
		{"long source", func(r *suppression.Record) { r.Source = string(make([]byte, 513)) }, suppression.ErrInvalidRecord},
	} {
		r := ok
		tc.change(&r)
		if _, err := l.Suppress(context.Background(), r); !errors.Is(err, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, err, tc.want)
		}
	}
	r := ok
	r.OccurredAt = t0.Add(5 * time.Minute)
	if _, err := l.Suppress(context.Background(), r); err != nil {
		t.Errorf("OccurredAt five minutes ahead is allowed: %v", err)
	}
}

func TestCheckValidates(t *testing.T) {
	l := newList(t, memory.New(), newClock())
	for _, tc := range []struct {
		req  suppression.Request
		want error
	}{
		{suppression.Request{Recipient: "ana@example.com"}, suppression.ErrInvalidScope},
		{suppression.Request{Tenant: "acme", Recipient: "ana@example.com", Topic: suppression.AllMail}, suppression.ErrInvalidScope},
		{suppression.Request{Tenant: "acme", Recipient: "ana@example.com", Topic: suppression.AllMarketing}, suppression.ErrInvalidScope},
		{suppression.Request{Tenant: "acme", Recipient: "not an address"}, suppression.ErrInvalidAddress},
	} {
		d, err := l.Check(context.Background(), tc.req)
		if !errors.Is(err, tc.want) || d.Status != suppression.StatusUnknown {
			t.Errorf("Check(%+v) = %s, %v; want unknown, %v", tc.req, d.Status, err, tc.want)
		}
	}
}

func TestSuppressMerges(t *testing.T) {
	ctx := context.Background()
	key := suppression.Record{Tenant: "acme", Recipient: "ana@example.com", Topic: "news", Reason: suppression.ReasonManual}
	at := func(occurred time.Time, expires time.Time, source string) suppression.Record {
		r := key
		r.OccurredAt, r.ExpiresAt, r.Source = occurred, expires, source
		return r
	}
	never := time.Time{}

	t.Run("duplicate is not written again", func(t *testing.T) {
		l := newList(t, memory.New(), newClock())
		first := suppress(t, l, at(t0, never, "evt-1"))
		again := suppress(t, l, at(t0, never, "evt-1"))
		if again.Version != first.Version || again.Version != 1 {
			t.Fatalf("versions %d then %d, want 1 and 1", first.Version, again.Version)
		}
	})

	t.Run("permanent wins over temporary", func(t *testing.T) {
		l := newList(t, memory.New(), newClock())
		suppress(t, l, at(t0, never, "a"))
		got := suppress(t, l, at(t0, t0.Add(time.Hour), "b"))
		if !got.ExpiresAt.IsZero() {
			t.Fatalf("ExpiresAt = %v, want permanent", got.ExpiresAt)
		}
		l = newList(t, memory.New(), newClock())
		suppress(t, l, at(t0, t0.Add(time.Hour), "a"))
		if got := suppress(t, l, at(t0, never, "b")); !got.ExpiresAt.IsZero() {
			t.Fatalf("ExpiresAt = %v, want permanent", got.ExpiresAt)
		}
	})

	t.Run("later expiry wins", func(t *testing.T) {
		l := newList(t, memory.New(), newClock())
		suppress(t, l, at(t0, t0.Add(2*time.Hour), "a"))
		if got := suppress(t, l, at(t0, t0.Add(time.Hour), "b")); !got.ExpiresAt.Equal(t0.Add(2 * time.Hour)) {
			t.Fatalf("ExpiresAt = %v, want the later one", got.ExpiresAt)
		}
	})

	t.Run("older fact keeps the newer source", func(t *testing.T) {
		l := newList(t, memory.New(), newClock())
		suppress(t, l, at(t0, never, "new"))
		got := suppress(t, l, at(t0.Add(-time.Hour), never, "old"))
		if got.Source != "new" || !got.OccurredAt.Equal(t0) {
			t.Fatalf("got source %q occurred %v, want new at %v", got.Source, got.OccurredAt, t0)
		}
	})

	t.Run("expired record becomes active again", func(t *testing.T) {
		c := newClock()
		l := newList(t, memory.New(), c)
		first := suppress(t, l, at(t0, t0.Add(time.Hour), "a"))
		c.add(2 * time.Hour)
		got := suppress(t, l, at(c.Now(), c.Now().Add(time.Hour), "b"))
		if !got.Active(c.Now()) || got.Source != "b" || !got.CreatedAt.Equal(first.CreatedAt) {
			t.Fatalf("got %+v", got)
		}
	})

	t.Run("replay older than a revocation is ignored", func(t *testing.T) {
		c := newClock()
		l := newList(t, memory.New(), c)
		suppress(t, l, at(t0, never, "bounce"))
		c.add(time.Hour)
		revoked, err := l.Revoke(ctx, key.Key())
		if err != nil {
			t.Fatal(err)
		}
		c.add(time.Hour)
		got := suppress(t, l, at(t0, never, "bounce"))
		if got.Active(c.Now()) || got.Version != revoked.Version {
			t.Fatalf("replay reactivated the record: %+v", got)
		}
		d := check(t, l, suppression.Request{Tenant: "acme", Recipient: "ana@example.com", Topic: "news"})
		if d.Status != suppression.StatusNotSuppressed {
			t.Fatalf("after replay: %s", d.Status)
		}
		got = suppress(t, l, at(c.Now(), never, "new bounce"))
		if !got.Active(c.Now()) {
			t.Fatalf("a fact after the revocation did not reactivate: %+v", got)
		}
	})
}

func TestSuppressOrderIndependent(t *testing.T) {
	base := suppression.Record{Tenant: "acme", Recipient: "ana@example.com", Topic: "news", Reason: suppression.ReasonSoftBounce}
	facts := []suppression.Record{base, base, base, base}
	facts[0].OccurredAt, facts[0].ExpiresAt, facts[0].Source = t0.Add(-3*time.Hour), t0.Add(time.Hour), "a"
	facts[1].OccurredAt, facts[1].ExpiresAt, facts[1].Source = t0.Add(-time.Hour), t0.Add(3*time.Hour), "b"
	facts[2].OccurredAt, facts[2].ExpiresAt, facts[2].Source = t0.Add(-time.Hour), t0.Add(2*time.Hour), "c"
	facts[3].OccurredAt, facts[3].ExpiresAt, facts[3].Source = t0.Add(-2*time.Hour), t0.Add(30*time.Minute), "d"

	var want *suppression.Record
	permute(len(facts), func(order []int) {
		l := newList(t, memory.New(), newClock())
		var got suppression.Record
		for _, i := range order {
			got = suppress(t, l, facts[i])
		}
		stored, err := l.Records(context.Background(), "acme", "ana@example.com")
		if err != nil || len(stored) != 1 {
			t.Fatalf("Records: %v, %v", stored, err)
		}
		got = stored[0]
		if want == nil {
			want = &got
			return
		}
		if got.Source != want.Source || !got.OccurredAt.Equal(want.OccurredAt) || !got.ExpiresAt.Equal(want.ExpiresAt) {
			t.Fatalf("order %v gave %+v, another order gave %+v", order, got, *want)
		}
	})
	if want.Source != "c" || !want.ExpiresAt.Equal(t0.Add(3*time.Hour)) || !want.OccurredAt.Equal(t0.Add(-time.Hour)) {
		t.Fatalf("merged record %+v", *want)
	}
}

func permute(n int, f func([]int)) {
	idx := make([]int, n)
	for i := range idx {
		idx[i] = i
	}
	var rec func(k int)
	rec = func(k int) {
		if k == n {
			f(slices.Clone(idx))
			return
		}
		for i := k; i < n; i++ {
			idx[k], idx[i] = idx[i], idx[k]
			rec(k + 1)
			idx[k], idx[i] = idx[i], idx[k]
		}
	}
	rec(0)
}

func TestRevokeIsNarrow(t *testing.T) {
	ctx := context.Background()
	l := newList(t, memory.New(), newClock())
	const ana = "ana@example.com"
	for _, r := range []suppression.Record{
		{Tenant: "acme", Recipient: ana, Topic: "news", Reason: suppression.ReasonUnsubscribe},
		{Tenant: "acme", Recipient: ana, Topic: "news", Reason: suppression.ReasonComplaint},
		{Tenant: "acme", Recipient: ana, Topic: "billing", Reason: suppression.ReasonUnsubscribe},
		{Tenant: "beta", Recipient: ana, Topic: "news", Reason: suppression.ReasonUnsubscribe},
	} {
		suppress(t, l, r)
	}
	got, err := l.Revoke(ctx, suppression.Key{Tenant: "acme", Recipient: " ana@EXAMPLE.com", Topic: "news", Reason: suppression.ReasonUnsubscribe})
	if err != nil || got.RevokedAt.IsZero() {
		t.Fatalf("Revoke: %+v, %v", got, err)
	}
	again, err := l.Revoke(ctx, got.Key())
	if err != nil || again.Version != got.Version || !again.RevokedAt.Equal(got.RevokedAt) {
		t.Fatalf("second Revoke changed the record: %+v, %v", again, err)
	}
	d := check(t, l, suppression.Request{Tenant: "acme", Recipient: ana, Topic: "news"})
	if d.Status != suppression.StatusSuppressed || len(d.Matches) != 1 || d.Matches[0].Reason != suppression.ReasonComplaint {
		t.Fatalf("after revoking the unsubscribe: %+v", d)
	}
	for _, req := range []suppression.Request{
		{Tenant: "acme", Recipient: ana, Topic: "billing"},
		{Tenant: "beta", Recipient: ana, Topic: "news"},
	} {
		if d := check(t, l, req); d.Status != suppression.StatusSuppressed {
			t.Fatalf("Revoke reached %+v", req)
		}
	}
	recs, _ := l.Records(ctx, "acme", ana)
	if len(recs) != 3 {
		t.Fatalf("Records after Revoke: %d, want 3 (the revoked one kept as evidence)", len(recs))
	}
	_, err = l.Revoke(ctx, suppression.Key{Tenant: "acme", Recipient: ana, Topic: "news", Reason: suppression.ReasonManual})
	if !errors.Is(err, suppression.ErrNotFound) {
		t.Fatalf("Revoke of a missing key: %v, want ErrNotFound", err)
	}
	if _, err := l.Revoke(ctx, suppression.Key{Tenant: "acme", Recipient: ana, Topic: "news", Reason: "all"}); !errors.Is(err, suppression.ErrInvalidRecord) {
		t.Fatalf("Revoke with an unknown reason: %v", err)
	}
}

func TestForget(t *testing.T) {
	ctx := context.Background()
	l := newList(t, memory.New(), newClock())
	for _, r := range []suppression.Record{
		{Tenant: "acme", Recipient: "ana@example.com", Topic: "news", Reason: suppression.ReasonUnsubscribe},
		{Tenant: "acme", Recipient: "ana@example.com", Topic: suppression.AllMail, Reason: suppression.ReasonHardBounce},
		{Tenant: "beta", Recipient: "ana@example.com", Topic: "news", Reason: suppression.ReasonUnsubscribe},
	} {
		suppress(t, l, r)
	}
	n, err := l.Forget(ctx, "acme", "ANA@example.com")
	if err != nil || n != 0 {
		t.Fatalf("Forget of a different local part: %d, %v; want 0", n, err)
	}
	n, err = l.Forget(ctx, "acme", "ana@Example.com")
	if err != nil || n != 2 {
		t.Fatalf("Forget = %d, %v; want 2", n, err)
	}
	if d := check(t, l, suppression.Request{Tenant: "acme", Recipient: "ana@example.com", Topic: "news"}); d.Status != suppression.StatusNotSuppressed {
		t.Fatalf("after Forget: %s", d.Status)
	}
	if d := check(t, l, suppression.Request{Tenant: "beta", Recipient: "ana@example.com", Topic: "news"}); d.Status != suppression.StatusSuppressed {
		t.Fatalf("Forget reached another tenant")
	}
}

type faultyStore struct {
	suppression.Store
	findErr, getErr, putErr error
	findExtra               []suppression.Record
	puts                    atomic.Int32
}

func (s *faultyStore) Find(ctx context.Context, recipient string, tenants []string) ([]suppression.Record, error) {
	if s.findErr != nil {
		return nil, s.findErr
	}
	recs, err := s.Store.Find(ctx, recipient, tenants)
	return append(recs, s.findExtra...), err
}

func (s *faultyStore) Get(ctx context.Context, k suppression.Key) (suppression.Record, error) {
	if s.getErr != nil {
		return suppression.Record{}, s.getErr
	}
	return s.Store.Get(ctx, k)
}

func (s *faultyStore) Put(ctx context.Context, r suppression.Record, v uint64) error {
	s.puts.Add(1)
	if s.putErr != nil {
		return s.putErr
	}
	return s.Store.Put(ctx, r, v)
}

func TestFailuresAreNeverNotSuppressed(t *testing.T) {
	ctx := context.Background()
	unavailable := errors.New("connection refused")
	req := suppression.Request{Tenant: "acme", Recipient: "ana@example.com", Topic: "news"}

	t.Run("store error", func(t *testing.T) {
		l := newList(t, &faultyStore{Store: memory.New(), findErr: unavailable}, newClock())
		d, err := l.Check(ctx, req)
		if d.Status != suppression.StatusUnknown || !errors.Is(err, suppression.ErrStore) || !errors.Is(err, unavailable) {
			t.Fatalf("got %s, %v", d.Status, err)
		}
	})

	t.Run("cancelled context", func(t *testing.T) {
		l := newList(t, memory.New(), newClock())
		done, cancel := context.WithCancel(ctx)
		cancel()
		d, err := l.Check(done, req)
		if d.Status != suppression.StatusUnknown || !errors.Is(err, context.Canceled) {
			t.Fatalf("got %s, %v", d.Status, err)
		}
		if _, err := l.Suppress(done, suppression.Record{Tenant: "acme", Recipient: "ana@example.com", Topic: "news", Reason: suppression.ReasonManual}); !errors.Is(err, context.Canceled) {
			t.Fatalf("Suppress: %v", err)
		}
	})

	t.Run("deadline", func(t *testing.T) {
		l := newList(t, memory.New(), newClock())
		done, cancel := context.WithDeadline(ctx, time.Now().Add(-time.Second))
		defer cancel()
		d, err := l.Check(done, req)
		if d.Status != suppression.StatusUnknown || !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("got %s, %v", d.Status, err)
		}
	})

	bad := []suppression.Record{
		{Tenant: "acme", Recipient: "ana@example.com", Topic: "news", Reason: "policy", OccurredAt: t0, CreatedAt: t0},
		{Tenant: "beta", Recipient: "ana@example.com", Topic: "news", Reason: suppression.ReasonManual, OccurredAt: t0, CreatedAt: t0},
		{Tenant: "acme", Recipient: "bob@example.com", Topic: "news", Reason: suppression.ReasonManual, OccurredAt: t0, CreatedAt: t0},
		{Tenant: "acme", Recipient: "ana@example.com", Topic: "news", Reason: suppression.ReasonSoftBounce, OccurredAt: t0, CreatedAt: t0},
		{Tenant: "acme", Recipient: "ana@example.com", Topic: "news", Reason: suppression.ReasonManual},
	}
	for i, r := range bad {
		t.Run(fmt.Sprintf("invalid stored record %d", i), func(t *testing.T) {
			l := newList(t, &faultyStore{Store: memory.New(), findExtra: []suppression.Record{r}}, newClock())
			d, err := l.Check(ctx, req)
			if d.Status != suppression.StatusUnknown || !errors.Is(err, suppression.ErrInvalidRecord) || len(d.Matches) != 0 {
				t.Fatalf("got %s, %v, %v", d.Status, err, d.Matches)
			}
		})
	}

	t.Run("valid match with an invalid record is suppressed and reports the error", func(t *testing.T) {
		s := &faultyStore{Store: memory.New(), findExtra: bad[:1]}
		l := newList(t, s, newClock())
		suppress(t, l, suppression.Record{Tenant: "acme", Recipient: "ana@example.com", Topic: "news", Reason: suppression.ReasonUnsubscribe})
		d, err := l.Check(ctx, req)
		if d.Status != suppression.StatusSuppressed || !errors.Is(err, suppression.ErrInvalidRecord) || len(d.Matches) != 1 {
			t.Fatalf("got %s, %v, %v", d.Status, err, d.Matches)
		}
	})

	t.Run("write errors", func(t *testing.T) {
		r := suppression.Record{Tenant: "acme", Recipient: "ana@example.com", Topic: "news", Reason: suppression.ReasonManual}
		l := newList(t, &faultyStore{Store: memory.New(), getErr: unavailable}, newClock())
		if _, err := l.Suppress(ctx, r); !errors.Is(err, suppression.ErrStore) || !errors.Is(err, unavailable) {
			t.Fatalf("Get failure: %v", err)
		}
		l = newList(t, &faultyStore{Store: memory.New(), putErr: unavailable}, newClock())
		if _, err := l.Suppress(ctx, r); !errors.Is(err, suppression.ErrStore) || !errors.Is(err, unavailable) {
			t.Fatalf("Put failure: %v", err)
		}
	})

	t.Run("conflicts retry three times", func(t *testing.T) {
		s := &faultyStore{Store: memory.New(), putErr: fmt.Errorf("%w: busy", suppression.ErrConflict)}
		l := newList(t, s, newClock())
		_, err := l.Suppress(ctx, suppression.Record{Tenant: "acme", Recipient: "ana@example.com", Topic: "news", Reason: suppression.ReasonManual})
		if !errors.Is(err, suppression.ErrConflict) || s.puts.Load() != 4 {
			t.Fatalf("got %v after %d puts, want ErrConflict after 4", err, s.puts.Load())
		}
	})
}

func TestErrorsDoNotContainTheAddress(t *testing.T) {
	ctx := context.Background()
	l := newList(t, &faultyStore{Store: memory.New(), findErr: errors.New("down")}, newClock())
	const secret = "very.private.person@example.com"
	_, err := l.Check(ctx, suppression.Request{Tenant: "acme", Recipient: secret})
	_, err2 := l.Suppress(ctx, suppression.Record{Tenant: "acme", Recipient: secret, Topic: "x", Reason: "bad"})
	_, err3 := suppression.Normalize("very.private..person@example.com")
	for _, e := range []error{err, err2, err3} {
		if e == nil {
			t.Fatal("expected an error")
		}
		if msg := e.Error(); len(msg) > 0 && (strings.Contains(msg, "very.private") || strings.Contains(msg, "example.com")) {
			t.Errorf("error %q contains the address", msg)
		}
	}
}

func TestConcurrentSuppressConverges(t *testing.T) {
	ctx := context.Background()
	l := newList(t, memory.New(), newClock())
	const writers = 32
	var wg sync.WaitGroup
	var conflicts atomic.Int32
	for i := range writers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := suppression.Record{
				Tenant: "acme", Recipient: "ana@example.com", Topic: "news", Reason: suppression.ReasonSoftBounce,
				ExpiresAt: t0.Add(time.Duration(i+1) * time.Hour), OccurredAt: t0.Add(-time.Minute),
				Source: fmt.Sprintf("evt-%02d", i),
			}
			for {
				_, err := l.Suppress(ctx, r)
				if errors.Is(err, suppression.ErrConflict) {
					conflicts.Add(1)
					continue
				}
				if err != nil {
					t.Error(err)
				}
				return
			}
		}()
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := l.Check(ctx, suppression.Request{Tenant: "acme", Recipient: "ana@example.com", Topic: "news"}); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	recs, err := l.Records(ctx, "acme", "ana@example.com")
	if err != nil || len(recs) != 1 {
		t.Fatalf("Records: %v, %v", recs, err)
	}
	if got := recs[0]; !got.ExpiresAt.Equal(t0.Add(writers*time.Hour)) || got.Source != fmt.Sprintf("evt-%02d", writers-1) {
		t.Fatalf("after %d concurrent writers (%d conflicts returned): %+v", writers, conflicts.Load(), got)
	}
}

func TestDecisionMatchesAreNotShared(t *testing.T) {
	l := newList(t, memory.New(), newClock())
	suppress(t, l, suppression.Record{Tenant: "acme", Recipient: "ana@example.com", Topic: suppression.AllMail, Reason: suppression.ReasonManual, Source: "a"})
	req := suppression.Request{Tenant: "acme", Recipient: "ana@example.com"}
	d := check(t, l, req)
	d.Matches[0].Source = "changed"
	if again := check(t, l, req); again.Matches[0].Source != "a" {
		t.Fatalf("changing a decision changed the store: %q", again.Matches[0].Source)
	}
}
