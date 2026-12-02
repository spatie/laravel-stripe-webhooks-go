---
title: Advanced usage
weight: 4
---

These integration contracts are being ported. Examples will be added against Webhook Client Go's released API.

## Retry handling a webhook

All accepted incoming webhook requests should be written to the database before processing. After investigating and fixing a failure, retry processing the stored call rather than sending an unsigned HTTP request. A successful enqueue does not mean a queued application job has completed. Later execution failures belong to Laravel's failed-job handling.

## Performing custom logic

The Go integration must preserve replacement models and processing jobs. A custom model must be used across persistence, duplicate lookup, replay, events and queued job execution. It is not enough to expose a configuration field that processing ignores.

Add before-and-after processing logic with a custom processor. Keep signature validation ahead of storage and business logic.

## Determine if a request should be processed

Use a custom profile to decide whether a validated request should be stored and processed. For example, a profile can restrict accepted event types or use a different duplicate policy. A profile is not a replacement for signature validation.

## Handling multiple signing secrets

When using [Stripe Connect](https://stripe.com/connect), you may need multiple endpoints and signing secrets. Select the secret from an explicitly configured endpoint, not an unverified `account` field in the payload. Unknown endpoint names must fail instead of falling back to the default secret.

After verification, the payload's `account` identifies the connected account. Preserve that field when passing the call to a job. Keep test-mode and live-mode endpoints separate.

## Transforming the Webhook payload into a Stripe object

The complete event payload contains `data.object`. Decode it into an application-owned Go struct or a type from the Stripe Go SDK when typed access is useful. The package does not need a Stripe API key or an outgoing API request to validate a webhook signature.

## About Cashier

The PHP package can be installed alongside Laravel Cashier. This does not establish compatibility with a Go Cashier port. No Go Cashier integration has been verified here.
