---
title: Delivery pipeline
weight: 1
description: Turn a bounce into a suppression record and check it before the next send.
---

A typical flow: a DSN arrives, you classify it, your policy decides whether
it is a fact about the recipient, you record it, and the next send checks
it.

## Record a hard bounce from a DSN

This uses [bounce](https://afluem.github.io/bounce/) to parse the DSN.
suppression does not depend on it; any classifier works.

```go
dsn, err := bounce.ParseDSN(msg)
if err != nil {
	return err
}
for _, rcpt := range dsn.Recipients {
	res := rcpt.Classify()
	if res.Failure != bounce.FailurePermanent || res.Suppression != bounce.SuppressionConsider {
		continue // not a fact about the recipient: sender, content, policy or temporary
	}
	addr := rcpt.FinalRecipient.Address
	if o := rcpt.OriginalRecipient; (o.Type == "rfc822" || o.Type == "utf-8") && o.Address != "" {
		addr = o.Address // the address you sent to, before any forwarding
	}
	_, err := list.Suppress(ctx, suppression.Record{
		Tenant:     tenant,
		Recipient:  addr,
		Topic:      suppression.AllMail,
		Reason:     suppression.ReasonHardBounce,
		OccurredAt: rcpt.LastAttemptDate,
		Source:     "dsn:" + rcpt.Status.String(),
	})
	switch {
	case errors.Is(err, suppression.ErrInvalidAddress), errors.Is(err, suppression.ErrInvalidRecord):
		log.Printf("dsn %s: recipient skipped: %v", id, err) // bad data: retrying will not fix it
	case err != nil:
		return err // retry the DSN later; Suppress is safe to repeat
	}
}
```

Use Original-Recipient when its type is `rfc822` or `utf-8`. bounce
decodes RFC 6533 `utf-8` addresses (`jos\x{E9}@example.net`) since v0.2.0;
with v0.1.0, use `rfc822` only. Set `OccurredAt` from the event, not from the time you
process it: it is what lets a replayed DSN lose to a later revocation.

The same DSN processed twice leaves one record. A DSN replayed after an
operator revoked the record does not suppress the recipient again, because
its `OccurredAt` is older than the revocation.

## Check before each send

```go
d, err := list.Check(ctx, suppression.Request{
	Tenant:        msg.Tenant,
	Recipient:     msg.To,
	Topic:         msg.Topic,
	Transactional: msg.Transactional,
})
if err != nil {
	return requeue(msg, err) // unknown: never send on a failed check
}
if d.Status == suppression.StatusSuppressed {
	return markSkipped(msg, d.Matches)
}
return send(msg)
```

The check and the send are separate operations: a complaint that arrives
between them does not stop that message.

## Unsubscribes

Record a one-click unsubscribe (RFC 8058) against the list the message
came from, and an unsubscribe that names no list as `AllMarketing`:

```go
_, err = list.Suppress(ctx, suppression.Record{
	Tenant:    tenant,
	Recipient: recipient,
	Topic:     listTopic, // or suppression.AllMarketing
	Reason:    suppression.ReasonUnsubscribe,
	Source:    "one-click",
})
```

Google and Yahoo ask bulk senders to process unsubscribes within two days;
recording them when the request arrives meets that on your side.
