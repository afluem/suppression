---
title: suppression
layout: hextra-home
description: Email suppression decisions for Go, with records in a store you control.
---

<section class="af-hero not-prose">
<div>
<span class="af-eyebrow">Open source - Go library - Apache-2.0</span>
<h1 class="af-display">Know when<br><em>not to send.</em></h1>
<p class="af-lead">suppression records why a recipient should not receive mail, in a tenant and a topic, permanently or until a time, and checks every send against those records. It answers suppressed, not suppressed, or unknown, never a guess.</p>
<div class="af-actions">
<a class="af-button af-button--primary" href="docs/quickstart/">Quickstart</a>
<a class="af-button" href="https://github.com/afluem/suppression">View on GitHub</a>
</div>
{{< install command="go get github.com/afluem/suppression" >}}
</div>
</section>

<div class="hx:mt-16"></div>

<section class="not-prose">
<span class="af-eyebrow">Three checks of ana@example.com</span>
<h2 class="af-title">An unsubscribe is not a hard bounce.</h2>
<p class="af-lead">Each record keeps its reason and its scope, and a failed lookup is not a green light.</p>

{{< receipt title="Check" target="ana@example.com" >}}
acme  newsletter  unsubscribe 2026-11-30
  <span class="af-fail">suppressed</span> <span class="af-dim">topic newsletter</span>

acme  billing, transactional
  <span class="af-ok">not_suppressed</span> <span class="af-dim">the unsubscribe was for newsletter</span>

acme  newsletter, store timed out
  <span class="af-warn">unknown</span> <span class="af-dim">hold the message and retry</span>
{{< /receipt >}}

</section>

<div class="hx:mt-16"></div>

{{< hextra/feature-grid >}}
  {{< hextra/feature-card
    title="Unknown is not clear to send"
    subtitle="A store error, a cancelled context or a corrupt record returns unknown with the error. not_suppressed only comes with a nil error."
  >}}
  {{< hextra/feature-card
    title="Every reason kept apart"
    subtitle="One record per tenant, recipient, topic and reason. Revoking an unsubscribe never lifts a complaint."
  >}}
  {{< hextra/feature-card
    title="Scopes that do not leak"
    subtitle="Tenants are required and isolated. An unsubscribe from one topic never blocks another, or a receipt."
  >}}
  {{< hextra/feature-card
    title="Safe under replays"
    subtitle="Duplicate and reordered events converge to the same record, and an old event cannot undo a revocation."
  >}}
  {{< hextra/feature-card
    title="Addresses are not rewritten"
    subtitle="Domains become lowercase A-labels. Local parts keep their case, dots and + tags, so two people never share a key."
  >}}
  {{< hextra/feature-card
    title="Your store, no background work"
    subtitle="Four methods with a compare-and-swap, contract tests, an in-memory reference. No goroutines, network, cache or logs."
  >}}
{{< /hextra/feature-grid >}}

<div class="hx:mt-16"></div>

<div class="hx:w-full">

{{< cards cols="3" >}}
  {{< card link="docs/quickstart" title="Quickstart" icon="lightning-bolt" subtitle="Record and check a suppression." >}}
  {{< card link="docs/concepts/decisions" title="Decisions" icon="academic-cap" subtitle="What each status means and does not mean." >}}
  {{< card link="docs/guides/delivery-pipeline" title="Delivery pipeline" icon="shield-check" subtitle="From a bounce to a skipped send." >}}
{{< /cards >}}

</div>
