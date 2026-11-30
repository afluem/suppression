---
title: Tenants and topics
weight: 2
description: How a record's tenant and topic decide which messages it applies to.
---

Every record and every check has a tenant and a topic.

## Tenants

A tenant isolates records: a customer of a platform, a sending domain, a
brand. It is required, and an empty tenant is an error, never "global".
A check reads only its own tenant's records and those of
`suppression.Global`, a reserved tenant for records that apply to every
tenant, such as a platform-wide list of addresses that do not exist.
Global records exist only when you write them.

The library cannot tell who calls it. Check that the caller may act for a
tenant before passing it; the store and the application own access
control.

## Topics

A record's topic is one of:

| Record topic | Applies to |
|---|---|
| a name, such as `newsletter` | messages with that topic |
| `suppression.AllMarketing` | every message that is not transactional |
| `suppression.AllMail` | every message, transactional ones included |

A check carries the message's topic (or none) and `Transactional`, which
marks messages the recipient cannot opt out of, such as receipts and
password resets. Its zero value, false, is the stricter one.

An unsubscribe from `newsletter` never blocks `billing` or a receipt. A
record with `AllMarketing` never blocks a transactional message. Nothing
widens a record's scope implicitly.

## Suggested scopes

| Event | Record |
|---|---|
| Hard bounce: the address does not exist | `AllMail`, in the tenant or in `Global` |
| Complaint (spam report) | `AllMarketing`; RFC 6449 scopes a complaint to the sender's lists |
| Unsubscribe from one list (RFC 8058) | that list's topic |
| Unsubscribe that names no list | `AllMarketing` |
| Repeated full-mailbox failures | `AllMarketing` or `AllMail`, with `ExpiresAt` |

These are suggestions; your policy chooses.
