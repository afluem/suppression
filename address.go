package suppression

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/idna"
	"golang.org/x/text/unicode/norm"
)

const (
	maxInputBytes  = 1024
	maxLocalBytes  = 64
	maxDomainBytes = 253
	maxLabelBytes  = 63
	maxAddrBytes   = 254
)

var domainProfile = idna.New(
	idna.MapForLookup(),
	idna.BidiRule(),
	idna.Transitional(false),
	idna.StrictDomainName(true),
	idna.ValidateLabels(true),
)

// Normalize returns the key the List uses for an email address, or an
// error wrapping ErrInvalidAddress.
//
// It accepts an RFC 5321 Mailbox with an RFC 6531 UTF-8 local part:
// a dot-string or a quoted string, "@", and a domain name. Display names,
// comments, address literals and obsolete RFC 5322 forms are rejected.
// Leading and trailing whitespace is removed.
//
// The local part keeps its case, its dots and any "+" or "-" suffix, since
// RFC 5321 section 2.4 leaves its meaning to the destination host. Only
// quoting is reduced to the minimum (RFC 5321 section 4.1.2) and a UTF-8
// local part is put in Unicode Normalization Form C (RFC 6532 section
// 3.1). The domain becomes lowercase A-labels (IDNA2008, UTS #46
// nontransitional mapping). The limits are 64 octets for the local part,
// 253 for the domain and 254 for the address.
func Normalize(address string) (string, error) {
	if len(address) > maxInputBytes {
		return "", fmt.Errorf("%w: longer than %d bytes", ErrInvalidAddress, maxInputBytes)
	}
	s := strings.Trim(address, " \t\r\n")
	if s == "" {
		return "", fmt.Errorf("%w: empty", ErrInvalidAddress)
	}
	if !utf8.ValidString(s) {
		return "", fmt.Errorf("%w: not valid UTF-8", ErrInvalidAddress)
	}
	local, rest, err := parseLocal(s)
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(rest, "@") {
		return "", fmt.Errorf("%w: missing @ after the local part", ErrInvalidAddress)
	}
	domain, err := normalizeDomain(rest[1:])
	if err != nil {
		return "", err
	}
	if len(local) > maxLocalBytes {
		return "", fmt.Errorf("%w: local part longer than %d octets", ErrInvalidAddress, maxLocalBytes)
	}
	addr := local + "@" + domain
	if len(addr) > maxAddrBytes {
		return "", fmt.Errorf("%w: longer than %d octets", ErrInvalidAddress, maxAddrBytes)
	}
	return addr, nil
}

// parseLocal reads the local part at the start of s and returns it in
// canonical form with the rest of s.
func parseLocal(s string) (local, rest string, err error) {
	if strings.HasPrefix(s, `"`) {
		content, rest, err := parseQuoted(s)
		if err != nil {
			return "", "", err
		}
		content = norm.NFC.String(content)
		if content == "" {
			return "", "", fmt.Errorf("%w: empty local part", ErrInvalidAddress)
		}
		if isDotString(content) {
			return content, rest, nil
		}
		return quote(content), rest, nil
	}
	end := strings.LastIndexByte(s, '@')
	if end < 0 {
		return "", "", fmt.Errorf("%w: missing @", ErrInvalidAddress)
	}
	local = norm.NFC.String(s[:end])
	if local == "" {
		return "", "", fmt.Errorf("%w: empty local part", ErrInvalidAddress)
	}
	if !isDotString(local) {
		return "", "", fmt.Errorf("%w: local part is not a dot-string; quote it", ErrInvalidAddress)
	}
	return local, s[end:], nil
}

func parseQuoted(s string) (content, rest string, err error) {
	var b strings.Builder
	for i := 1; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == '"':
			return b.String(), s[i+1:], nil
		case r == '\\':
			if i+1 >= len(s) || s[i+1] < 32 || s[i+1] > 126 {
				return "", "", fmt.Errorf("%w: invalid quoted pair", ErrInvalidAddress)
			}
			b.WriteByte(s[i+1])
			i += 2
			continue
		case r < 0x80 && (r < 32 || r == 127):
			return "", "", fmt.Errorf("%w: control character in the local part", ErrInvalidAddress)
		case r >= 0x80 && unicode.IsControl(r):
			return "", "", fmt.Errorf("%w: control character in the local part", ErrInvalidAddress)
		}
		b.WriteRune(r)
		i += size
	}
	return "", "", fmt.Errorf("%w: unterminated quoted local part", ErrInvalidAddress)
}

func quote(content string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range content {
		if r == '"' || r == '\\' {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	b.WriteByte('"')
	return b.String()
}

func isDotString(s string) bool {
	if s == "" || s[0] == '.' || s[len(s)-1] == '.' || strings.Contains(s, "..") {
		return false
	}
	for _, r := range s {
		if r != '.' && !isAtext(r) {
			return false
		}
	}
	return true
}

func isAtext(r rune) bool {
	switch {
	case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		return true
	case strings.ContainsRune("!#$%&'*+-/=?^_`{|}~", r):
		return true
	case r >= 0x80:
		return !unicode.IsControl(r) && !unicode.IsSpace(r) && r != utf8.RuneError
	}
	return false
}

func normalizeDomain(d string) (string, error) {
	if d == "" {
		return "", fmt.Errorf("%w: empty domain", ErrInvalidAddress)
	}
	if strings.HasPrefix(d, "[") {
		return "", fmt.Errorf("%w: address literals are not supported", ErrInvalidAddress)
	}
	a, err := domainProfile.ToASCII(d)
	if err != nil {
		return "", fmt.Errorf("%w: domain is not a valid IDNA2008 name", ErrInvalidAddress)
	}
	a = strings.ToLower(a)
	if len(a) > maxDomainBytes {
		return "", fmt.Errorf("%w: domain longer than %d octets", ErrInvalidAddress, maxDomainBytes)
	}
	labels := strings.Split(a, ".")
	for _, l := range labels {
		if !isLDHLabel(l) {
			return "", fmt.Errorf("%w: domain label is empty, longer than %d octets or not letters, digits and hyphens", ErrInvalidAddress, maxLabelBytes)
		}
	}
	if strings.Trim(labels[len(labels)-1], "0123456789") == "" {
		return "", fmt.Errorf("%w: domain ends with a numeric label", ErrInvalidAddress)
	}
	return a, nil
}

func isLDHLabel(l string) bool {
	if l == "" || len(l) > maxLabelBytes || l[0] == '-' || l[len(l)-1] == '-' {
		return false
	}
	for i := 0; i < len(l); i++ {
		c := l[i]
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '-' {
			return false
		}
	}
	return true
}
