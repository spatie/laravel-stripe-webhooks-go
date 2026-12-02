---
title: Usage
weight: 3
---

Stripe sends webhooks for several event types. You can find the [full list of event types](https://docs.stripe.com/api/events/types) in the Stripe documentation.

The integration is not implemented yet. The sections below describe the PHP behavior the Go port must preserve, not a currently usable API.

## Handling webhook requests using jobs

Define a job that does the work when a specific event type comes in. The job receives the stored webhook call, including its complete payload. Queue work that could delay the HTTP response.

Event-specific jobs take precedence over the default job. Without a matching job or a default job, the package still stores the event and dispatches its event. PHP uses event names with dots replaced by underscores as configuration keys. The Go API will support the original dotted Stripe event names as well.

## Handling webhook requests using events

Instead of queueing jobs, you can listen to the events the package fires. PHP calls these events `stripe-webhooks::<name-of-the-event>`. Go listeners will receive a typed event with the original type and the application-selected stored model. Events run before a mapped job is dispatched.

## Validation and duplicates

Signature verification uses the original body and every `v1` signature in the `Stripe-Signature` header. The implemented validator accepts signatures exactly five minutes old or in the future and rejects timestamps beyond that window. Like Stripe's PHP library and the Rust port, it checks both directions.

The default duplicate policy will look for a stored Stripe event with the same event ID. Another webhook provider's event ID must not suppress a Stripe event. An ID in the signed body takes precedence over a query parameter. Changing an event's type does not make a duplicate ID new.

The PHP lookup and insert are separate operations. They do not guarantee exactly-once processing under concurrency. Use an atomic storage policy and idempotent business jobs when your application needs stronger guarantees. Pruning stored calls also removes their duplicate history.
