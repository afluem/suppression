---
title: Record lifecycle
weight: 4
description: Expiry, merging repeated events, revocation, erasure and purging.
---

## Expiry

A record with `ExpiresAt` applies until that instant: before it the record
applies, at it and after it the record does not. Expiry is evaluated at
check time from `Config.Now`, so no worker deletes anything and an expired
record left in the store is harmless. A record without `ExpiresAt` never
expires.

## One record per key

The key is (tenant, recipient, topic, reason). Suppressing an existing key
merges into it, inside one compare-and-swap:

- a permanent record stays permanent;
- the later `ExpiresAt` wins;
- `OccurredAt` and `Source` follow the latest fact;
- an expired record becomes active again with the new values;
- a revoked record stays revoked unless the new fact's `OccurredAt` is
  after the revocation.

The merge only extends suppression, so the same events delivered twice, or
in a different order, give the same record. Providers deliver events at
least once and without ordering guarantees, and can redeliver for days; a
replayed bounce cannot undo a revocation that came after it.

## Revoke, Forget, purge

These are three different operations:

| Operation | Use it when | Effect |
|---|---|---|
| `List.Revoke(key)` | The recipient opted in again, or a record was wrong | Ends one record and keeps it, with `RevokedAt`, as evidence |
| `List.Forget(tenant, recipient)` | A deletion request | Deletes every record of the recipient in the tenant |
| Your store's purge | Retention | Deletes expired and revoked records past your retention period |

`Revoke` needs the exact reason, so lifting an unsubscribe cannot lift a
complaint. After `Forget`, nothing stops mail to the recipient, including
marketing they objected to; regulators such as the UK ICO recommend
keeping the minimum needed to honor an objection instead. Keep revoked
records at least as long as providers may redeliver events, or a replay
can suppress the recipient again.
