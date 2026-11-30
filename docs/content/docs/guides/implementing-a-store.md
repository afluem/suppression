---
title: Implementing a store
weight: 2
description: The Store contract, a PostgreSQL schema, and the contract tests.
---

`suppression.Store` has four methods. The `List` puts every rule in Go and
asks the store for one thing beyond reads and writes: a compare-and-swap on
a version.

| Method | Guarantee |
|---|---|
| `Find(ctx, recipient, tenants)` | Every record of the recipient in those tenants, revoked and expired ones included, in one round trip |
| `Get(ctx, key)` | The record with its `Version`, or an error wrapping `suppression.ErrNotFound` |
| `Put(ctx, record, version)` | Stores the record only if the stored version equals `version` (0: the key must not exist), then sets it to `version+1`; otherwise an error wrapping `suppression.ErrConflict` |
| `Delete(ctx, tenant, recipient)` | Deletes every record of the recipient in the tenant and returns the count |

Times must round-trip at millisecond precision in UTC, and every method
must return the context's error once the context is done.

Compare recipients, tenants and topics byte for byte. A case-insensitive
collation (the MySQL default, or `citext` in PostgreSQL) makes `Find`
return another recipient's records; the `List` detects them and answers
`unknown` with `ErrInvalidRecord` instead of a decision.

## PostgreSQL

```sql
CREATE TABLE suppression (
  tenant      text        NOT NULL,
  recipient   text        NOT NULL,
  topic       text        NOT NULL,
  reason      text        NOT NULL,
  occurred_at timestamptz NOT NULL,
  expires_at  timestamptz,
  revoked_at  timestamptz,
  source      text        NOT NULL DEFAULT '',
  created_at  timestamptz NOT NULL,
  updated_at  timestamptz NOT NULL,
  version     bigint      NOT NULL,
  PRIMARY KEY (tenant, recipient, topic, reason)
);
CREATE INDEX suppression_recipient ON suppression (recipient, tenant);
```

- `Find`: `SELECT ... WHERE recipient = $1 AND tenant = ANY($2)`.
- `Put` with version 0: `INSERT ... ON CONFLICT DO NOTHING`, and
  `ErrConflict` when no row was inserted.
- `Put` with version n: `UPDATE ... SET ..., version = n + 1 WHERE <key>
  AND version = n`, and `ErrConflict` when no row was updated.
- Store NULL for zero `ExpiresAt` and `RevokedAt`, and convert back to the
  zero `time.Time`.

The same pattern works with a DynamoDB condition expression on `version`,
or a Redis script. A process-local mutex is not enough: several instances
of your application share the store.

## Run the contract tests

```go
func TestPostgresStore(t *testing.T) {
	storetest.Run(t, func(t *testing.T) suppression.Store {
		return newStoreOnAnEmptySchema(t)
	})
}
```

`storetest.Run` checks versions, conflicts, concurrent writers with one
version, tenant filtering, deletion, time precision and cancellation.

## Purging

Expired and revoked records stay until you delete them. Delete them on
your retention schedule, keeping revoked ones longer than providers may
redeliver events (SNS can retry for up to 23 days). `memory.Store` has a
`Purge` method as an example.
