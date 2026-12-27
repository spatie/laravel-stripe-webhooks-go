---
title: Installation and setup
weight: 2
---

## Upgrading to v0.1.4

Upgrade Laravel Go to v0.7.0 with this package. Apply the [v0.6 and v0.7 migration steps](https://github.com/laravel/go-framework/blob/v0.7.0/docs/upgrade.md) in order. Check inferred table and resource parameter names, custom commands and jobs, and decimal comparisons before deploying.

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.7.0`. You can install the package with Go:

```sh
go get github.com/spatie/laravel-stripe-webhooks-go@v0.1.4
```

Add the package to `laravel.Options.Packages` in `bootstrap/app.go`:

```go
import (
    stripewebhooks "github.com/spatie/laravel-stripe-webhooks-go"
    laravel "go.laravel.com"
)

func Options() laravel.Options {
    return laravel.Options{
        Packages: []laravel.Package{stripewebhooks.New()},
    }
}
```

In your `.env` file, add a valid webhook secret. You can find it in [the webhook configuration settings on the Stripe dashboard](https://dashboard.stripe.com/webhooks).

```dotenv
STRIPE_WEBHOOK_SECRET=whsec_your_endpoint_secret
```

Pass a callback to `stripewebhooks.New` to configure jobs and other settings. Callbacks run after environment defaults. You can select the connection and queue with `STRIPE_WEBHOOK_CONNECTION` and `STRIPE_WEBHOOK_QUEUE`. To disable signature verification in a local environment, set `STRIPE_SIGNATURE_VERIFY=false`.

The package registers Webhook Client's migration. Register your application's database driver, then create the `webhook_calls` table by running your migrations:

```sh
laravel migrate
```

Finally, take care of routing. At [the Stripe dashboard](https://dashboard.stripe.com/webhooks), configure the public URL where Stripe webhooks should hit your app. By default, the package registers `POST /stripe-webhooks`. Set `cfg.Path` to choose another path.

The package route has no browser CSRF or session middleware. If your application adds global CSRF middleware, exclude this endpoint.

Use a real queue connection in production. For the database queue, add Laravel's `queue.CreateTables` migration and run a worker for your chosen queue:

```sh
laravel queue:work --queue=payments
```
