# Handle Stripe webhooks in a Laravel Go application

[![Latest version](https://img.shields.io/github/v/release/spatie/laravel-stripe-webhooks-go?style=flat-square)](https://github.com/spatie/laravel-stripe-webhooks-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/laravel-stripe-webhooks-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/laravel-stripe-webhooks-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/laravel-stripe-webhooks-go.svg)](https://pkg.go.dev/github.com/spatie/laravel-stripe-webhooks-go)

[Stripe](https://stripe.com) can notify your application of events using webhooks. This package can help you handle those webhooks. Out of the box it verifies the Stripe signature of incoming requests and logs valid calls to the database. You can define jobs or listen to events when specific event types hit your app.

This package will not handle what should be done after the webhook request has been validated and the right job or event is called. You should still code up any work regarding payments yourself.

Before using this package we highly recommend reading [Stripe's webhook documentation](https://docs.stripe.com/webhooks).

## Support us

[<img src="https://spatie.be/github-ad-image/laravel-stripe-webhooks-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/laravel-stripe-webhooks-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

### Upgrading

Drain pending v0.1.0 processing jobs before upgrading to v0.1.1. The queued representation changed from a full model to its primary key. Non-ORM storage needs a custom `ProcessingJob`.

## Installation

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.1.0`.

```sh
go get github.com/spatie/laravel-stripe-webhooks-go@v0.1.1
```

Install the package explicitly in `bootstrap/app.go`:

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

Set `STRIPE_WEBHOOK_SECRET` to the signing secret from Stripe's dashboard. Configure your database driver and run your application's migrations to create `webhook_calls`. The package registers `POST /stripe-webhooks` as a bare route without browser CSRF or session middleware. Configure that URL in Stripe's dashboard.

## Usage

Stripe sends webhooks for several event types. The package verifies their signatures, stores accepted calls in `webhook_calls` and responds with a `200`. Invalid signatures are not stored and receive a `500` response.

You can queue a job or listen to the events the package fires.

### Handling webhook requests using jobs

Define a job that does the work, then map it to a Stripe event type:

```go
type HandleInvoice struct {
    Call webhookclient.WebhookCall `json:"call" queue:"model"`
}

func (j HandleInvoice) Handle(ctx context.Context) error {
    // Access the payload with j.Call.Payload.V and perform your work here.
    return nil
}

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

Import `webhookclient` from `github.com/spatie/laravel-webhook-client-go`. The package registers your job for queue workers. Dotted event names and PHP-style underscore keys both work.

An optional `DefaultJob` handles event types without a matching job. Without either, the call is still stored and its event is fired.

Set up your queue connection and its tables, then run a worker for `payments`. Jobs and listeners must be idempotent. Duplicate delivery filtering is not an exactly-once guarantee.

### Handling webhook requests using events

Instead of using jobs, register a listener for `stripewebhooks.Event[webhookclient.WebhookCall]`. It contains the event `Type` and stored `Call`. Events are fired before the matching job is dispatched. See [usage](docs/usage.md#handling-webhook-requests-using-events) for an example.

## Advanced usage

After investigating and fixing a processing failure, use `Retry(ctx, &call)` to retry the stored call. You can use your own processing job, model or profile, and configure multiple signing secrets for Stripe Connect. See [advanced usage](docs/advanced-usage.md).

See the [full documentation](https://spatie.be/docs/laravel-stripe-webhooks-go/v1/introduction).

## Testing

```sh
go test -race ./...
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/laravel-stripe-webhooks-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
