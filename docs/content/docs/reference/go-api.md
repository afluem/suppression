---
title: Go API
weight: 1
description: The public API of suppression, memory and storetest.
---

The full documentation, with runnable examples, is on
[pkg.go.dev](https://pkg.go.dev/github.com/afluem/suppression).

## suppression

| Symbol | Purpose |
|---|---|
| `New(Config) (*List, error)` | A list over a `Store`; `Config.Now` sets the clock |
| `List.Check(ctx, Request) (Decision, error)` | Whether any record applies to a message |
| `List.Suppress(ctx, Record) (Record, error)` | Create or merge a record |
| `List.Revoke(ctx, Key) (Record, error)` | End one record, keeping it |
| `List.Forget(ctx, tenant, recipient) (int, error)` | Delete a recipient's records in a tenant |
| `List.Records(ctx, tenant, recipient) ([]Record, error)` | Every record of a recipient in a tenant |
| `Normalize(string) (string, error)` | The recipient key |
| `Record`, `Key`, `Request`, `Decision` | Data types, with JSON tags |
| `Status` | `suppressed`, `not_suppressed`, `unknown` |
| `Reason` | `hard_bounce`, `soft_bounce`, `complaint`, `unsubscribe`, `manual` |
| `Global`, `AllMail`, `AllMarketing` | Reserved tenant and topics |
| `Store` | The storage contract |

## Errors

All are sentinel values for `errors.Is`; messages never contain an
address.

| Error | When |
|---|---|
| `ErrInvalidConfig` | `New` without a `Store` |
| `ErrInvalidAddress` | The recipient is not an address `Normalize` accepts |
| `ErrInvalidScope` | Empty, reserved or malformed tenant or topic |
| `ErrInvalidRecord` | Unknown reason, bad times or source, or a stored record that breaks the contract |
| `ErrNotFound` | `Revoke` of a key without a record |
| `ErrConflict` | A write lost three compare-and-swap retries |
| `ErrStore` | Any other store error, wrapped with its cause |

## memory and storetest

- `memory.New() *memory.Store`: an in-memory `Store` with `Purge(before)`
  and `Len()`. Not durable.
- `storetest.Run(t, newStore)`: the contract tests for any `Store`.
