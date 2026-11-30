---
title: Privacy and limits
weight: 1
description: What suppression stores and sends, the caller's responsibilities, and the guarantees it does not make.
---

## What the library does with addresses

Email addresses are personal data. suppression stores the records you
pass, in the store you provide, and nothing else: no telemetry, no network
calls, no logs, no background work. Error messages never contain an
address. `Record.Source` is yours to fill; keep personal data out of it.

## Yours to decide

- **Retention.** Records stay until you purge them. Decide how long, and
  delete expired and revoked records on that schedule.
- **Erasure.** `List.Forget` deletes a recipient's records. After it,
  nothing stops mail to that person, including marketing they objected to.
  Under the GDPR an objection to direct marketing is absolute (Article
  21(3)), and the UK ICO advises keeping just enough to honor it rather
  than deleting it from a suppression list.
- **Hashing.** The library does not hash. An unkeyed hash of an email
  address is not anonymous: common addresses are recovered by trying
  candidates. A keyed construction such as HMAC with a secret only protects
  against those without the key. If you hash, hash the output of
  `Normalize`, and do it in your store.
- **Access.** The library cannot tell who calls it. Authorize callers per
  tenant before passing a tenant.
- **Deadlines.** CAN-SPAM requires honoring opt-outs within 10 business
  days and does not apply opt-outs to transactional or relationship
  messages; Google and Yahoo ask bulk senders to process unsubscribes
  within two days. Recording requests when they arrive is necessary, not
  sufficient.

suppression is a technical primitive, not a compliance product. Using it
does not make a sender compliant with the GDPR, the LGPD, CAN-SPAM or any
other law.

## Limits

- A check and a send are separate: a suppression recorded between them
  does not stop that send.
- The decision covers only the records you wrote. Providers also drop mail
  to addresses on their own lists, which the library cannot see.
- `memory.Store` is not durable and grows until purged.
- The local part is compared exactly; `Ana@` and `ana@` are different
  recipients.
