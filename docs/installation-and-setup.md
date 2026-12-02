---
title: Installation and setup
weight: 2
---

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.1.0`.

The first release will be v0.1.0. It is blocked on Webhook Client Go v0.1.0. Installation, migration and routing examples will be added against that released API, after end-to-end tests pass.

## Signing secret

Stripe signs each webhook using a secret. You can find the secret in [the webhook configuration settings on the Stripe dashboard](https://dashboard.stripe.com/webhooks). A webhook signing secret starts with `whsec_`. It is not your Stripe API key. Keep it out of source control and logs.

The Stripe CLI uses a different signing secret from your Dashboard endpoint. Use the CLI's secret for forwarded local events and the Dashboard secret for events sent directly to your deployed endpoint.

Pass the original request body to signature verification. Parsing and re-encoding JSON changes the signed bytes and invalidates the signature.
