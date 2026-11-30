---
title: Introduction
weight: 1
description: What suppression records, what a check returns, and what it does not mean.
---

Every sender keeps a list of addresses it must not mail: addresses that do
not exist, people who complained or unsubscribed, recipients an operator
blocked. Providers keep their own, each with different reasons, scopes and
removal rules, and none can be queried fast enough to check every send.
suppression keeps that list in your store and answers one question per
send: does a suppression apply to this message?

| Question | Where |
|---|---|
| Is this recipient suppressed for this message? | `Decision.Status`: `suppressed`, `not_suppressed`, `unknown` |
| Why? | `Decision.Matches`: every applicable record, with reason, topic, tenant and source |
| Permanent or temporary? | `Record.ExpiresAt`, zero for permanent |
| Which event caused it? | `Record.Source` and `Record.OccurredAt` |
| Can the recipient be mailed again? | `List.Revoke` on one record, kept as evidence |

## Who it is for

Teams that build sending platforms, multi-tenant SaaS email, MTAs and
delivery workers in Go, and want suppression rules they can read, test and
move between providers.

## What a decision does not mean

> [!NOTE]
> `not_suppressed` means no applicable record was found. It does not establish consent, permission to send, that the address exists, deliverability, inbox placement or sender reputation.

suppression does not parse bounces or webhooks, count events, call
providers, send mail or give legal guarantees. It stores the records you
give it and evaluates them.

{{< cards >}}
  {{< card link="quickstart" title="Quickstart" icon="lightning-bolt" subtitle="Record and check a suppression." >}}
  {{< card link="concepts/scope" title="Tenants and topics" icon="academic-cap" subtitle="Which records apply to a message." >}}
{{< /cards >}}
