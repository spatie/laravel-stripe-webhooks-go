---
title: Usage
weight: 3
---

Stripe sends webhooks for several event types. You can find the [full list of event types](https://docs.stripe.com/api/events/types) in the Stripe documentation.

Stripe signs all requests hitting the webhook URL of your app. This package automatically verifies if the signature is valid. If it is not, the request was probably not sent by Stripe.

Unless something goes wrong, the package responds with a `200` to webhook requests. This prevents Stripe from resending the same event over and over again. Accepted calls are logged in `webhook_calls`, with the entire payload in the `payload` column.

Stripe might occasionally send a duplicate webhook request. The default profile skips events whose ID is already stored for Stripe. Lookup and storage are separate operations, so concurrent deliveries can still race. Make your processing jobs idempotent.

If the signature is invalid, the request is not stored and the package responds with a `500`. Dispatch and first-stage processing errors are saved in the call's `exception` field. Errors that occur later in an application job use Laravel's failed-job handling.

There are two ways to handle webhook requests. You can queue a job or listen to the events the package fires.

## Handling webhook requests using jobs

If you want to do something when a specific event type comes in, define a job that does the work:

```go
type HandleInvoice struct {
    Call webhookclient.WebhookCall `json:"call" queue:"model"`
}

func (j HandleInvoice) Handle(ctx context.Context) error {
    // Access the payload with j.Call.Payload.V and perform your work here.
    return nil
}
```

We highly recommend using a real queue connection to minimize the response time of webhook requests and avoid timeouts.

After creating your job, register it in the `Jobs` map:

```go
func Stripe() laravel.Package {
    return stripewebhooks.New(func(cfg *stripewebhooks.Config) {
        job := webhookclient.NewQueuedJob(func(call webhookclient.WebhookCall) HandleInvoice {
            return HandleInvoice{Call: call}
        })
        cfg.Jobs["invoice.paid"] = &job
        cfg.Connection = "database"
        cfg.Queue = "payments"
    })
}
```

Import `webhookclient` from `github.com/spatie/laravel-webhook-client-go`. Both dotted Stripe event names and PHP-style keys with dots replaced by underscores work. The package registers your job type with Laravel's worker.

Set `cfg.DefaultJob` to a `NewQueuedJob` value's address to process event types without a specific job. Without a matching or default job, the call is still stored and its event is fired. A `nil` entry in `Jobs` suppresses the default job for that event type.

## Handling webhook requests using events

Instead of using jobs, you can listen to the events the package fires. A typed event contains the Stripe event type and stored webhook call:

```go
func InvoicePaid(ctx context.Context, e stripewebhooks.Event[webhookclient.WebhookCall]) error {
    if e.Type != "invoice.paid" {
        return nil
    }
    // Access the payload with e.Call.Payload.V and perform your work here.
    return nil
}

func Listeners() []laravel.Listener {
    return []laravel.Listener{laravel.Listen(InvoicePaid)}
}
```

Add these listeners to `laravel.Options.Listeners`. Events are fired before the matching job is dispatched. Use a queued listener for slow work to minimize the response time of webhook requests.
