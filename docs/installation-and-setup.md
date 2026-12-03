---
title: Installation and setup
weight: 2
---

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.1.0`.

You can install the package with Go:

```sh
go get github.com/spatie/laravel-stripe-webhooks-go@v0.1.1
```

The package depends on Webhook Client Go v0.1.1. Go resolves that dependency automatically. Adding a Go module does not activate it. Install the package explicitly in `bootstrap/app.go`:

```go
import (
    stripewebhooks "github.com/spatie/laravel-stripe-webhooks-go"
    laravel "go.laravel.com"
)

func Options() laravel.Options {
    return laravel.Options{
        Packages: []laravel.Package{
            stripewebhooks.New(func(cfg *stripewebhooks.Config) {
                cfg.Path = "/stripe-webhooks"
            }),
        },
    }
}
```

Keep your application's other options, database drivers and migrations. Do not register Webhook Client a second time just for this endpoint. Stripe registers the client's migration, pruning command and jobs itself.

## Signing secret

Stripe signs each webhook using a secret. You can find the secret in [the webhook configuration settings on the Stripe dashboard](https://dashboard.stripe.com/webhooks). A webhook signing secret starts with `whsec_`. It is not your Stripe API key. Keep it out of source control and logs.

The Stripe CLI uses a different signing secret from your Dashboard endpoint. Use the CLI's secret for forwarded local events and the Dashboard secret for events sent directly to your deployed endpoint.

Pass the original request body to signature verification. Parsing and re-encoding JSON changes the signed bytes and invalidates the signature.

## Configuration

Configuration callbacks run after environment defaults. Set these values in your environment:

```dotenv
STRIPE_WEBHOOK_SECRET=whsec_your_endpoint_secret
STRIPE_SIGNATURE_VERIFY=true
STRIPE_WEBHOOK_CONNECTION=database
STRIPE_WEBHOOK_QUEUE=payments
```

An empty connection or queue uses the application's default. A configured per-event job can select its own connection or queue, taking precedence over these package defaults. Disable verification only for local development. Invalid typed environment values stop startup.

`Config` has `Path`, `Webhook`, `SigningSecrets`, `Jobs`, `DefaultJob`, `ProcessingJob`, `Connection`, `Queue`, `WithoutMigration` and `ConfigureClient`. `Webhook` starts with Webhook Client's defaults, with the name fixed to `stripe`, signature header `Stripe-Signature`, the Stripe validator and the selected model's duplicate profile. Use its `StoreHeaders`, `StoreAttachments`, `WebhookProfile`, `SignatureValidator` and `WebhookResponse` fields to customize those policies.

`ConfigureClient` runs after the Stripe endpoint settings and can change Webhook Client options such as retention. By default, `WEBHOOK_CLIENT_DELETE_AFTER_DAYS` is 30. Run or schedule `webhook-client:prune` to remove old calls. Pruning also removes their duplicate-detection history.

## Storage and routing

Configure a persistent database connection and register its Laravel driver. Run your application's migrations:

```sh
go run . migrate
```

The package creates `webhook_calls` using Webhook Client's migration. Custom models can set `WithoutMigration` and register their own schema.

At [the Stripe dashboard](https://dashboard.stripe.com/webhooks), configure the public URL that ends in `/stripe-webhooks`. The package registers that path as a bare `POST` route without a browser CSRF check or session middleware. Keep HTTPS enabled in production. If your application adds global CSRF middleware, exclude only this endpoint.

The package does not create queue-driver tables. For the database queue, register a migration using `queue.CreateTables`, migrate it, and run your application's worker:

```sh
go run . queue:work --queue=payments
```
