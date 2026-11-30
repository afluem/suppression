---
title: Security
weight: 3
description: How to report a vulnerability and what is in scope.
---

Please report vulnerabilities privately: open the repository's Security
tab on GitHub and choose Report a vulnerability. A private report lets a
fix ship before the details are public.

In scope:

- `not_suppressed` with an error, or for a request an active, valid record
  applies to;
- a record applying outside its tenant, topic or message class;
- two addresses normalized to one key, or one address to two keys;
- `Revoke` or `Forget` changing records outside the key or tenant asked
  for;
- a panic or unbounded resource use on any input or store result;
- a goroutine, network call, file access or log write by the package, or
  an address in an error message.

The full policy is in
[SECURITY.md](https://github.com/afluem/suppression/blob/main/.github/SECURITY.md).
