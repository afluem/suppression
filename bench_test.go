package suppression_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/afluem/suppression"
	"github.com/afluem/suppression/memory"
)

func BenchmarkNormalize(b *testing.B) {
	for _, in := range []string{"ana.lima@example.com", "Ana@BÜCHER.example", `"ana lima"@example.com`} {
		b.Run(in, func(b *testing.B) {
			for b.Loop() {
				if _, err := suppression.Normalize(in); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkCheck(b *testing.B) {
	ctx := context.Background()
	s := memory.New()
	l, _ := suppression.New(suppression.Config{Store: s})
	for i := range 10000 {
		_, _ = l.Suppress(ctx, suppression.Record{
			Tenant: "acme", Recipient: fmt.Sprintf("user%d@example.com", i), Topic: "newsletter", Reason: suppression.ReasonUnsubscribe,
		})
	}
	for _, r := range []suppression.Reason{suppression.ReasonComplaint, suppression.ReasonHardBounce} {
		_, _ = l.Suppress(ctx, suppression.Record{Tenant: "acme", Recipient: "user7@example.com", Topic: suppression.AllMail, Reason: r})
	}
	for name, req := range map[string]suppression.Request{
		"not_suppressed": {Tenant: "acme", Recipient: "nobody@example.com", Topic: "newsletter"},
		"suppressed":     {Tenant: "acme", Recipient: "user7@example.com", Topic: "newsletter"},
	} {
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				if _, err := l.Check(ctx, req); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
	b.Run("parallel", func(b *testing.B) {
		req := suppression.Request{Tenant: "acme", Recipient: "user7@example.com", Topic: "newsletter"}
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				if _, err := l.Check(ctx, req); err != nil {
					b.Fatal(err)
				}
			}
		})
	})
}
