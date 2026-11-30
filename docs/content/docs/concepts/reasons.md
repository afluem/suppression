---
title: Reasons
weight: 3
description: What each reason claims about the recipient, and which events support it.
---

A reason is a claim about the recipient. Deciding that an event supports it
is your policy; the library stores the claim.

| Reason | Claim | Typical source |
|---|---|---|
| `hard_bounce` | The address or its domain does not exist, or changed owner | Enhanced status X.1.1, X.1.2, X.1.3, X.1.6, X.1.10 or reply 556 (null MX), X.7.17, X.7.18 |
| `soft_bounce` | Repeated temporary failures on the recipient's side; always temporary, needs `ExpiresAt` | Full or disabled mailbox (X.2.2, X.2.1) over a period |
| `complaint` | The recipient reported a message as spam | ARF feedback loop report (RFC 5965), provider complaint event |
| `unsubscribe` | The recipient asked to stop the topic | List-Unsubscribe (RFC 2369), one-click (RFC 8058), preference page |
| `manual` | An operator or application rule decided to stop | Support request, abuse review; say which in `Source` |

## Failures that are not about the recipient

A permanent failure is often about the sender, not the address: X.7.x
policy and authentication rejections, X.3.x and X.4.x server and routing
problems, X.6.x content, X.5.x protocol errors, rate limits and reputation
blocks. Suppressing the recipient for those hides a problem on your side
and loses a valid address. A temporary failure (4xx, or a DSN with Action
`delayed`) is not an event to record at all.

[bounce](https://afluem.github.io/bounce/) classifies replies and DSNs and
sets `Suppression` to `consider` only for the recipient-specific codes
above. It reads the address from Final-Recipient; for suppression, use the
DSN recipient's Original-Recipient when present, since Final-Recipient can
be rewritten by forwarding (RFC 3464 section 2.3).

## Events that are not new facts

Providers report a send they dropped because the address was already
suppressed: SES `OnAccountSuppressionList`, SendGrid `dropped`, Mailgun
code 605, SparkPost bounce class 25, Postmark error 406. Recording them as
new bounces turns one bounce into many. A "not spam" report never lifts a
suppression.
