package suppression_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/afluem/suppression"
)

func TestNormalize(t *testing.T) {
	long63 := strings.Repeat("a", 63)
	for _, tc := range []struct {
		in, want string
	}{
		{"ana@example.com", "ana@example.com"},
		{"  ana@example.com\r\n", "ana@example.com"},
		{"Ana@EXAMPLE.Com", "Ana@example.com"},
		{"ANA@example.com", "ANA@example.com"},
		{"ana.lima@example.com", "ana.lima@example.com"},
		{"ana+news@example.com", "ana+news@example.com"},
		{"ana-news@example.com", "ana-news@example.com"},
		{"a.b.c@gmail.com", "a.b.c@gmail.com"},
		{"!#$%&'*+-/=?^_`{|}~@example.com", "!#$%&'*+-/=?^_`{|}~@example.com"},
		{`"ana"@example.com`, "ana@example.com"},
		{`"ana lima"@example.com`, `"ana lima"@example.com`},
		{`"a\b"@example.com`, "ab@example.com"},
		{`"a\"b"@example.com`, `"a\"b"@example.com`},
		{`"a\\b"@example.com`, `"a\\b"@example.com`},
		{`"a@b"@example.com`, `"a@b"@example.com`},
		{`".ana"@example.com`, `".ana"@example.com`},
		{"ana@bücher.example", "ana@xn--bcher-kva.example"},
		{"ana@BÜCHER.example", "ana@xn--bcher-kva.example"},
		{"ana@xn--bcher-kva.example", "ana@xn--bcher-kva.example"},
		{"ana@ＥＸＡＭＰＬＥ.com", "ana@example.com"},
		{"josé@example.com", "josé@example.com"},
		{"josé@example.com", "josé@example.com"},
		{"用户@例子.广告", "用户@xn--fsqu00a.xn--4rr70v"},
		{"ana@localhost", "ana@localhost"},
		{"ana@" + long63 + ".com", "ana@" + long63 + ".com"},
	} {
		got, err := suppression.Normalize(tc.in)
		if err != nil || got != tc.want {
			t.Errorf("Normalize(%q) = %q, %v; want %q", tc.in, got, err, tc.want)
		}
	}
}

func TestNormalizeRejects(t *testing.T) {
	for _, in := range []string{
		"",
		"   ",
		"ana",
		"@example.com",
		"ana@",
		"ana@@example.com",
		`""@example.com`,
		".ana@example.com",
		"ana.@example.com",
		"an..a@example.com",
		"an a@example.com",
		"Ana <ana@example.com>",
		"ana@example.com (Ana)",
		"ana(c)@example.com",
		`"ana@example.com`,
		`"an"a@example.com`,
		"\"a\x01\"@example.com",
		"a\x00@example.com",
		"ana@[192.0.2.1]",
		"ana@192.0.2.1",
		"ana@example..com",
		"ana@-example.com",
		"ana@example-.com",
		"ana@exa_mple.com",
		"ana@example.com.",
		"ana@.example.com",
		"ana@" + strings.Repeat("a", 64) + ".com",
		strings.Repeat("a", 65) + "@example.com",
		"a@" + strings.Repeat("abcdefghi.", 25) + "com",
		strings.Repeat("a", 64) + "@" + strings.Repeat("abcdefghi.", 18) + "example.com",
		"\xff@example.com",
		strings.Repeat("a", 2000),
	} {
		got, err := suppression.Normalize(in)
		if !errors.Is(err, suppression.ErrInvalidAddress) {
			t.Errorf("Normalize(%q) = %q, %v; want ErrInvalidAddress", in, got, err)
		}
		if err != nil && in != "" && strings.Contains(err.Error(), strings.TrimSpace(in)) && len(strings.TrimSpace(in)) > 3 {
			t.Errorf("Normalize(%q) error %q repeats the input", in, err)
		}
	}
}

func TestNormalizeKeepsDistinctRecipientsApart(t *testing.T) {
	distinct := []string{
		"ana@example.com", "Ana@example.com", "a.na@example.com", "ana+x@example.com",
		"ana-x@example.com", `"ana "@example.com`, "ana@example.org",
	}
	seen := map[string]string{}
	for _, in := range distinct {
		n, err := suppression.Normalize(in)
		if err != nil {
			t.Fatalf("Normalize(%q): %v", in, err)
		}
		if prev, ok := seen[n]; ok {
			t.Errorf("%q and %q normalize to the same key %q", prev, in, n)
		}
		seen[n] = in
	}
}

func FuzzNormalize(f *testing.F) {
	for _, s := range []string{
		"ana@example.com", `"a b"@example.com`, "用户@例子.广告", "Ana@BÜCHER.example",
		`"a\"b"@x.org`, "ana@[192.0.2.1]", " x@y.z ", "a@b@c",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, in string) {
		n, err := suppression.Normalize(in)
		if err != nil {
			if !errors.Is(err, suppression.ErrInvalidAddress) {
				t.Fatalf("error does not wrap ErrInvalidAddress: %v", err)
			}
			return
		}
		if len(n) > 254 {
			t.Fatalf("Normalize(%q) = %q, longer than 254 octets", in, n)
		}
		again, err := suppression.Normalize(n)
		if err != nil || again != n {
			t.Fatalf("Normalize is not idempotent: %q -> %q -> %q, %v", in, n, again, err)
		}
	})
}
