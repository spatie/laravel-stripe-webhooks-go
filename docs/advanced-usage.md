---
title: Advanced usage
weight: 4
---

## Retry handling a webhook

Incoming webhook requests are written to the database. This is valuable when something goes wrong while handling a webhook. After investigating and fixing the cause, you can retry processing the stored call:

```go
func retryWebhook(ctx context.Context, id int64) error {
    call, err := model.Find[webhookclient.WebhookCall](ctx, id)
    if err != nil {
        return err
    }
    return stripewebhooks.Retry(ctx, &call)
}
```

`Retry` clears the previous exception and queues the stored call again. The worker reloads the model by its primary key.

Drain pending v0.1.0 processing jobs before upgrading workers to v0.1.1. The queued representation changed from a full model to its primary key. Custom storage that does not use a native Laravel model needs its own `ProcessingJob` and lookup policy.

## Performing custom logic

You can add logic before or after event and job dispatch by replacing `ProcessingJob`:

```go
type CustomProcessing struct {
    Call webhookclient.WebhookCall `json:"call" queue:"model"`
}

func (j CustomProcessing) Handle(ctx context.Context) error {
    // Perform custom work before the standard processing.
    return (stripewebhooks.ProcessStripeWebhookJob[webhookclient.WebhookCall]{Call: j.Call}).Handle(ctx)
}

func Stripe() laravel.Package {
    return stripewebhooks.New(func(cfg *stripewebhooks.Config) {
        processing := webhookclient.NewQueuedJob(func(call webhookclient.WebhookCall) CustomProcessing {
            return CustomProcessing{Call: call}
        })
        cfg.ProcessingJob = &processing
    })
}
```

Calling `ProcessStripeWebhookJob.Handle` retains the standard event dispatch, job dispatch and exception handling.

Replace storage with `NewWithModel`. A custom storage type implements `CallModel[YourCall]`:

```go
type CallModel[T any] interface {
    StoreWebhook(context.Context, *web.Request, webhookclient.WebhookConfig, []webhookclient.Attachment) (T, error)
    SaveException(context.Context, *T, error) error
    Payload(T) map[string]any
    HasEvent(context.Context, string) (bool, error)
}
```

`StoreWebhook` returns a saved call. `SaveException` stores or clears an error. `Payload` exposes the event, and `HasEvent` checks for duplicates. Set `WithoutMigration` when registering your own schema. Set `ConfigureClient` to disable default retention with `client.DeleteAfterDays = nil` and supply your own pruning policy for a custom table.

## Determine if a request should be processed

You can use your own logic to determine if a request should be processed. Assign a function to `cfg.Webhook.WebhookProfile`. This example processes only invoice events, while keeping the default duplicate check:

```go
func configureProfile(cfg *stripewebhooks.Config) {
    duplicates := cfg.Webhook.WebhookProfile
    cfg.Webhook.WebhookProfile = func(r *web.Request) (bool, error) {
        payload, err := r.Bind[map[string]any]()
        if err != nil {
            return false, err
        }
        kind, _ := payload["type"].(string)
        if !strings.HasPrefix(kind, "invoice.") {
            return false, nil
        }
        return duplicates(r)
    }
}
```

The default profile checks event IDs only against stored Stripe webhooks. An ID in the JSON body takes precedence over a query parameter.

## Handling multiple signing secrets

When using [Stripe Connect](https://stripe.com/connect), you might want the package to handle multiple endpoints and secrets. Configure the named secrets like this:

```go
func StripeConnect(accountSecret, connectSecret string) laravel.Package {
    return stripewebhooks.New(func(cfg *stripewebhooks.Config) {
        cfg.SigningSecrets["account"] = accountSecret
        cfg.SigningSecrets["connect"] = connectSecret
    })
}
```

This registers `/stripe-webhooks/account` and `/stripe-webhooks/connect`, in addition to the default endpoint. With a custom `Path`, that path becomes the prefix. Unknown endpoint names return 404.

## Transforming the Webhook payload into a Stripe object

The complete event payload contains `data.object`. Decode it into an application-owned Go struct or a type from the Stripe Go SDK when typed access is useful. The package does not need a Stripe API key or an outgoing API request to validate a webhook signature.

```go
type Invoice struct {
    ID string `json:"id"`
    AmountPaid int64 `json:"amount_paid"`
}

func invoiceFrom(call webhookclient.WebhookCall) (Invoice, error) {
    data, err := json.Marshal(call.Payload.V["data"])
    if err != nil {
        return Invoice{}, err
    }
    var envelope struct {
        Object Invoice `json:"object"`
    }
    if err := json.Unmarshal(data, &envelope); err != nil {
        return Invoice{}, err
    }
    return envelope.Object, nil
}
```

Import `encoding/json/v2` for this example.

## About Cashier

The PHP package can be installed alongside Laravel Cashier. This Go package has no Cashier integration.
