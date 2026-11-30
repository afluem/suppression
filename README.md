<img alt="Afluem" src="https://raw.githubusercontent.com/afluem/design-system/main/packages/brand/assets/mark.svg" width="48" height="48">

# suppression

Know when not to send.

suppression is a Go library that records why a recipient should not
receive mail (hard bounce, complaint, unsubscribe, manual) and checks every
send against those records, in a store you control.

[Documentation](https://afluem.github.io/suppression/) |
[Quickstart](https://afluem.github.io/suppression/docs/quickstart/) |
[Go API](https://pkg.go.dev/github.com/afluem/suppression)

## Install

```
go get github.com/afluem/suppression
```

Go 1.26 or later.

## Use

```go
list, err := suppression.New(suppression.Config{Store: store})

_, err = list.Suppress(ctx, suppression.Record{
	Tenant:    "acme",
	Recipient: "ana@example.com",
	Topic:     "newsletter",
	Reason:    suppression.ReasonUnsubscribe,
})

d, err := list.Check(ctx, suppression.Request{
	Tenant:    "acme",
	Recipient: "ana@example.com",
	Topic:     "newsletter",
})
if err != nil {
	return err // unknown: do not send
}
if d.Status == suppression.StatusSuppressed {
	return nil // d.Matches says why
}
```

A check returns `suppressed`, `not_suppressed`, or `unknown` with an error.
A store failure is never reported as `not_suppressed`.

`not_suppressed` only means no record applies. It is not consent, a valid
address or a promise of delivery.

## Learn more

- [Tenants and topics](https://afluem.github.io/suppression/docs/concepts/scope/):
  which records apply to a message.
- [Record lifecycle](https://afluem.github.io/suppression/docs/concepts/lifecycle/):
  expiry, revocation and erasure.
- [Implementing a store](https://afluem.github.io/suppression/docs/guides/implementing-a-store/):
  the four-method contract and its tests.
- [Privacy and limits](https://afluem.github.io/suppression/docs/project/privacy-and-limits/).

## License

Apache-2.0.
