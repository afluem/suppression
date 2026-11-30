package suppression

import (
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Reason is why a recipient is suppressed. Each reason is a claim about
// the recipient; deciding that an event supports the claim is the
// caller's policy.
type Reason string

const (
	// ReasonHardBounce: the address or its domain does not exist or has
	// changed owner, as in enhanced status codes X.1.1, X.1.2, X.1.3,
	// X.1.6, X.1.10 (null MX, RFC 7505), X.7.17 and X.7.18. A permanent
	// failure caused by the sender, the content, the network or a policy
	// (X.3 to X.7 otherwise) is not a hard bounce of the recipient.
	ReasonHardBounce Reason = "hard_bounce"

	// ReasonSoftBounce: repeated temporary failures on the recipient's
	// side, such as a full or disabled mailbox. Always temporary: a record
	// with this reason needs ExpiresAt.
	ReasonSoftBounce Reason = "soft_bounce"

	// ReasonComplaint: the recipient reported a message as spam, through
	// a feedback loop (RFC 5965) or a provider's complaint event.
	ReasonComplaint Reason = "complaint"

	// ReasonUnsubscribe: the recipient asked to stop receiving the
	// topic's messages (RFC 2369, RFC 8058 or a preference page).
	ReasonUnsubscribe Reason = "unsubscribe"

	// ReasonManual: an operator or an application rule decided to stop
	// sending. Source says who or which rule.
	ReasonManual Reason = "manual"
)

func (r Reason) valid() bool {
	switch r {
	case ReasonHardBounce, ReasonSoftBounce, ReasonComplaint, ReasonUnsubscribe, ReasonManual:
		return true
	}
	return false
}

// Reserved scope values. They begin with "*", which tenant and topic
// names may not.
const (
	// Global is the tenant whose records apply to every tenant's checks,
	// such as a platform-wide list of addresses that do not exist. It is
	// never implied: an empty tenant is invalid, not global.
	Global = "*global"

	// AllMail is the record topic that applies to every message of the
	// tenant, transactional ones included.
	AllMail = "*"

	// AllMarketing is the record topic that applies to every message of
	// the tenant that is not transactional.
	AllMarketing = "*marketing"
)

const (
	maxNameBytes   = 256
	maxSourceBytes = 512
)

// Record is one suppression: a recipient, in a tenant and topic, for one
// reason. A recipient can have several records, one per topic and reason.
//
// When a Record is passed to List.Suppress, only Tenant, Recipient, Topic,
// Reason, OccurredAt, ExpiresAt and Source are read; the List sets the
// other fields.
type Record struct {
	// Tenant isolates records: a check sees only its tenant's records and
	// Global's. Required.
	Tenant string `json:"tenant"`

	// Recipient is the address. The List stores it as Normalize returns
	// it.
	Recipient string `json:"recipient"`

	// Topic is a topic name, AllMarketing or AllMail. Required.
	Topic string `json:"topic"`

	Reason Reason `json:"reason"`

	// OccurredAt is when the fact behind the record happened, such as the
	// bounce or the unsubscribe request. Zero means now. When the same key
	// is suppressed again it keeps the latest time. Set it from the event:
	// a replayed event older than a revocation is ignored only because its
	// OccurredAt is older.
	OccurredAt time.Time `json:"occurred_at"`

	// ExpiresAt is when the record stops applying. Zero means never.
	ExpiresAt time.Time `json:"expires_at,omitzero"`

	// RevokedAt is when List.Revoke ended the record. Zero means not
	// revoked.
	RevokedAt time.Time `json:"revoked_at,omitzero"`

	// Source is the caller's reference to the evidence, such as an event
	// ID or "dsn:5.1.1". It must not contain personal data. At most 512
	// bytes, no control characters.
	Source string `json:"source,omitempty"`

	// CreatedAt is when the key was first suppressed.
	CreatedAt time.Time `json:"created_at"`

	// UpdatedAt is when the List last changed the record.
	UpdatedAt time.Time `json:"updated_at"`

	// Version is the Store's version of the record, for compare-and-swap.
	Version uint64 `json:"version"`
}

// Key identifies a record.
type Key struct {
	Tenant    string `json:"tenant"`
	Recipient string `json:"recipient"`
	Topic     string `json:"topic"`
	Reason    Reason `json:"reason"`
}

// Key returns the record's key.
func (r Record) Key() Key {
	return Key{Tenant: r.Tenant, Recipient: r.Recipient, Topic: r.Topic, Reason: r.Reason}
}

// Active reports whether the record applies at t: not revoked, and
// permanent or t before ExpiresAt. At ExpiresAt the record is expired.
func (r Record) Active(t time.Time) bool {
	return r.RevokedAt.IsZero() && (r.ExpiresAt.IsZero() || t.Before(r.ExpiresAt))
}

func validName(kind, s string, reserved ...string) error {
	for _, v := range reserved {
		if s == v {
			return nil
		}
	}
	switch {
	case s == "":
		return fmt.Errorf("%w: %s is empty", ErrInvalidScope, kind)
	case len(s) > maxNameBytes:
		return fmt.Errorf("%w: %s longer than %d bytes", ErrInvalidScope, kind, maxNameBytes)
	case strings.HasPrefix(s, "*"):
		return fmt.Errorf("%w: %s %q is reserved or not allowed here", ErrInvalidScope, kind, s)
	case !printable(s):
		return fmt.Errorf("%w: %s is not valid UTF-8 or has a control character", ErrInvalidScope, kind)
	}
	return nil
}

func printable(s string) bool {
	if !utf8.ValidString(s) {
		return false
	}
	for _, r := range s {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

func utc(t time.Time) time.Time {
	if t.IsZero() {
		return t
	}
	return t.UTC().Truncate(time.Millisecond)
}

// validStored checks that a record returned by the Store for recipient in
// tenants keeps the invariants every record written by a List keeps, so a
// record from a Store that breaks the contract is not trusted.
func validStored(r Record, recipient string, tenants []string) bool {
	if r.Recipient != recipient || !containsString(tenants, r.Tenant) ||
		validName("topic", r.Topic, AllMail, AllMarketing) != nil ||
		!r.Reason.valid() || r.CreatedAt.IsZero() || r.OccurredAt.IsZero() {
		return false
	}
	return r.Reason != ReasonSoftBounce || !r.ExpiresAt.IsZero()
}

func containsString(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
