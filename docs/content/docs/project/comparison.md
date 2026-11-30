---
title: Comparison
weight: 2
description: How email providers and open-source platforms model suppression, checked against their documentation and source.
---

Checked against official documentation and source code on 2026-11-30.

## Providers

| Provider | Scope | Reasons | Removal | Expiry |
|---|---|---|---|---|
| Amazon SES | account and Region, configuration set, tenant | bounce, complaint | any entry, through a 1 request per second API | global list up to 14 days |
| Postmark | message stream | hard bounce, spam complaint, manual | complaints only by support | none |
| Resend | team | bounce, complaint | any entry | none |
| SendGrid | subuser; global or unsubscribe group | bounce, block, invalid, spam report, unsubscribe | any entry | optional bounce purge, 1 to 3650 days |
| Mailgun | domain, unsubscribe tag | bounce, complaint, unsubscribe | any entry | none |
| SparkPost | subaccount; transactional or non-transactional | spam complaint, list unsubscribe, bounce rule, manual, compliance | compliance entries cannot be removed | none |

All of them suppress on hard, address-level bounces only, and all deliver
events at least once without documented ordering. Their lists cannot be
queried fast enough to check every send, and each has its own scopes, so a
local, portable record is useful even with one provider.

## Open-source platforms

listmonk, Postal, Mautic, useSend, Keila, Plunk, Hyvor Relay and mox keep
suppression inside the application. Their source shows the failures this
library is built to rule out:

| Failure | Seen in | Here |
|---|---|---|
| A failed lookup lets the message through | useSend | `unknown` with an error |
| One boolean for every reason, or the last reason overwrites the others | Plunk, useSend, Keila | one record per reason |
| Check-then-insert races | Postal, Mautic, Hyvor Relay | compare-and-swap in the store |
| Local parts rewritten (dots, `+` tags) | mox | local part kept as is |
| Suppression on sender-side policy codes or delays | mox, Mautic | reasons are claims about the recipient; your policy maps events |
| Soft bounces counted for life with no window | listmonk | soft bounces are temporary records |

## Go packages

The importable Go packages found each cover one part: storage without
tenants or expiry, interfaces, or bounce parsing without state. None
combines scopes, several reasons per recipient, expiry, narrow revocation
and replay safety, which is what this library provides.
