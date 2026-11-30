# Security policy

## Reporting a vulnerability

Please report vulnerabilities privately through GitHub: open the
repository's **Security** tab and choose **Report a vulnerability**. A
private report lets a fix ship before the details are public.

Include the module version, the input or store behavior that triggers the
problem, and what it causes.

This is a volunteer project with no guaranteed response time. Reports are
handled as soon as a maintainer can, and fixes are released before details
are published.

## Supported versions

Only the latest release receives fixes.

## Scope

In scope:

- `StatusNotSuppressed` returned with an error, or for a request that an
  active, valid record applies to;
- a record applying outside its tenant (other than `Global`), outside its
  topic, or to a transactional message when its topic is `AllMarketing`;
- two different addresses normalized to the same key, or one address to
  two keys;
- `Revoke` or `Forget` changing a record outside the key or tenant asked
  for;
- a panic, or unbounded memory or CPU use, on any input or any value a
  store returns;
- a goroutine, network call, file access or log write by the package, or
  a recipient address in an error message.

Authorization is outside the package: it cannot tell who calls it, so an
application must check that a caller may act for a tenant before passing
that tenant. The durability, isolation and access control of a store are
the responsibility of the store and the application.
