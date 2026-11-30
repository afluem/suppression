---
title: Quickstart
weight: 2
description: Install suppression, record a suppression and check a recipient.
---

```bash
go get github.com/afluem/suppression
```

Go 1.26 or later.

## Record and check

```go
package main

import (
	"context"
	"fmt"

	"github.com/afluem/suppression"
	"github.com/afluem/suppression/memory"
)

func main() {
	ctx := context.Background()
	list, err := suppression.New(suppression.Config{Store: memory.New()})
	if err != nil {
		panic(err)
	}

	_, err = list.Suppress(ctx, suppression.Record{
		Tenant:    "acme",
		Recipient: "ana@example.com",
		Topic:     "newsletter",
		Reason:    suppression.ReasonUnsubscribe,
	})
	if err != nil {
		panic(err)
	}

	d, err := list.Check(ctx, suppression.Request{
		Tenant:    "acme",
		Recipient: "ana@example.com",
		Topic:     "newsletter",
	})
	if err != nil {
		panic(err) // unknown: in a sender, hold the message and retry
	}
	fmt.Println(d.Status, d.Matches[0].Reason)
}
```

```text
suppressed unsubscribe
```

`memory.New()` keeps records in the process and loses them on exit. In
production, implement [the Store contract](../guides/implementing-a-store/)
on your database.

## Handle every status

```go
d, err := list.Check(ctx, req)
switch {
case err != nil:
	// unknown: the store failed or a record was unreadable. Do not send;
	// requeue the message or fail the job so it is retried.
case d.Status == suppression.StatusSuppressed:
	// skip, and keep d.Matches if you log why
default:
	// not_suppressed: no record applies; other checks still apply
}
```

## Next

- [Decisions](../concepts/decisions/): what each status means.
- [Tenants and topics](../concepts/scope/): which records apply.
- [Delivery pipeline](../guides/delivery-pipeline/): from a bounce to a
  skipped send.
