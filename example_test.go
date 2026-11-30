package suppression_test

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/afluem/suppression"
	"github.com/afluem/suppression/memory"
)

func Example() {
	ctx := context.Background()
	list, err := suppression.New(suppression.Config{Store: memory.New()})
	if err != nil {
		panic(err)
	}

	// The recipient unsubscribed from the newsletter.
	_, err = list.Suppress(ctx, suppression.Record{
		Tenant:    "acme",
		Recipient: "ana@example.com",
		Topic:     "newsletter",
		Reason:    suppression.ReasonUnsubscribe,
		Source:    "one-click",
	})
	if err != nil {
		panic(err)
	}

	for _, topic := range []string{"newsletter", "billing"} {
		d, err := list.Check(ctx, suppression.Request{
			Tenant:    "acme",
			Recipient: "ana@example.com",
			Topic:     topic,
		})
		if err != nil {
			panic(err)
		}
		fmt.Println(topic, d.Status)
	}
	// Output:
	// newsletter suppressed
	// billing not_suppressed
}

func Example_temporary() {
	ctx := context.Background()
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	list, _ := suppression.New(suppression.Config{
		Store: memory.New(),
		Now:   func() time.Time { return now },
	})

	// A full mailbox kept failing: pause the recipient for three days.
	_, _ = list.Suppress(ctx, suppression.Record{
		Tenant:    "acme",
		Recipient: "ana@example.com",
		Topic:     suppression.AllMarketing,
		Reason:    suppression.ReasonSoftBounce,
		ExpiresAt: now.Add(72 * time.Hour),
	})
	req := suppression.Request{Tenant: "acme", Recipient: "ana@example.com", Topic: "newsletter"}

	d, _ := list.Check(ctx, req)
	fmt.Println("now:", d.Status)

	now = now.Add(72 * time.Hour)
	d, _ = list.Check(ctx, req)
	fmt.Println("after 72h:", d.Status)
	// Output:
	// now: suppressed
	// after 72h: not_suppressed
}

// unavailableStore stands in for a database that cannot be reached.
type unavailableStore struct{ suppression.Store }

func (unavailableStore) Find(context.Context, string, []string) ([]suppression.Record, error) {
	return nil, errors.New("dial tcp 192.0.2.10:5432: connection refused")
}

func ExampleList_Check_unknown() {
	list, _ := suppression.New(suppression.Config{Store: unavailableStore{}})

	d, err := list.Check(context.Background(), suppression.Request{
		Tenant:    "acme",
		Recipient: "ana@example.com",
		Topic:     "newsletter",
	})
	switch {
	case err != nil:
		// The answer is unknown, not "send": hold the message and retry.
		fmt.Println(d.Status, errors.Is(err, suppression.ErrStore))
	case d.Status == suppression.StatusSuppressed:
		fmt.Println("skip")
	default:
		fmt.Println("send")
	}
	// Output:
	// unknown true
}

func ExampleList_Revoke() {
	ctx := context.Background()
	list, _ := suppression.New(suppression.Config{Store: memory.New()})
	for _, reason := range []suppression.Reason{suppression.ReasonUnsubscribe, suppression.ReasonComplaint} {
		_, _ = list.Suppress(ctx, suppression.Record{
			Tenant: "acme", Recipient: "ana@example.com", Topic: "newsletter", Reason: reason,
		})
	}

	// The recipient subscribed again: revoke the unsubscribe only.
	_, err := list.Revoke(ctx, suppression.Key{
		Tenant: "acme", Recipient: "ana@example.com", Topic: "newsletter", Reason: suppression.ReasonUnsubscribe,
	})
	if err != nil {
		panic(err)
	}

	d, _ := list.Check(ctx, suppression.Request{Tenant: "acme", Recipient: "ana@example.com", Topic: "newsletter"})
	fmt.Println(d.Status, d.Matches[0].Reason)
	// Output:
	// suppressed complaint
}

func ExampleNormalize() {
	for _, in := range []string{" Ana.Lima+news@BÜCHER.Example ", `"ana"@example.com`, "ana@[192.0.2.1]"} {
		key, err := suppression.Normalize(in)
		fmt.Printf("%q %v\n", key, err)
	}
	// Output:
	// "Ana.Lima+news@xn--bcher-kva.example" <nil>
	// "ana@example.com" <nil>
	// "" suppression: invalid address: address literals are not supported
}
