---
title: Addresses
weight: 5
description: How suppression turns an email address into a key, and what it refuses.
---

Every operation passes the recipient through `suppression.Normalize`, so a
write, a check, a revocation and an erasure always use the same key.

| Part | Rule | Source |
|---|---|---|
| Whitespace | Removed at both ends | |
| Local part | Kept as is: case, dots, `+` and `-` suffixes | RFC 5321 section 2.4 |
| Quoting | Reduced to the minimum: `"ana"` becomes `ana`, `"ana lima"` stays quoted | RFC 5321 section 4.1.2 |
| UTF-8 local part | Unicode NFC, never NFKC | RFC 6532 section 3.1 |
| Domain | Lowercase A-labels (IDNA2008, UTS #46 nontransitional) | RFC 5890 |
| Lengths | Local part 64 octets, domain 253, address 254 | RFC 5321 section 4.5.3.1 |

`Ana@example.com` and `ana@example.com` are different keys. RFC 5321 leaves
the meaning of the local part to the destination host, and many hosts treat
case, dots and tags as distinct mailboxes. Folding them, or applying one
provider's rules to every domain, can suppress one person because of
another. If your application stores addresses lowercased, pass them the
same way to every call.

Refused: display names (`Ana <ana@example.com>`), comments, address
literals (`ana@[192.0.2.1]`), obsolete RFC 5322 forms, control characters,
invalid UTF-8, and domains that end in a numeric label.
