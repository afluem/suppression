---
title: Decisions
weight: 1
description: What suppressed, not_suppressed and unknown mean, and how failures are reported.
---

`List.Check` returns a `Decision` and an error.

| Status | Error | Meaning |
|---|---|---|
| `suppressed` | nil | At least one active record applies. `Matches` holds all of them. |
| `suppressed` | set | A record applies, and the store also returned a record that breaks its contract. The answer is certain; the error reports the bad data. |
| `not_suppressed` | always nil | No active record applies. |
| `unknown` | always set | The answer is missing: invalid request, store error, done context, or unreadable records with no valid match. |

There is no fail-open or fail-closed switch. An unknown decision is
returned as unknown, and what to do with it belongs to the sender: holding
the message and retrying is the safe default, since a store outage should
not become mail to people who asked not to receive it.

## Matches

`Matches` holds every applicable record, never one chosen reason. They are
ordered by tenant (`Global` first), topic, reason and creation time, so the
same records always give the same decision. There are no severity scores or
precedence rules: any applicable record suppresses.

## What not_suppressed does not mean

No applicable record was found. That is not consent, not permission under
any law, not proof that the address exists, and not a prediction of
delivery. A suppression recorded after the check, for example by a
complaint that arrives while the message is queued, does not stop a send
the check already allowed: a check and a send are separate operations.
