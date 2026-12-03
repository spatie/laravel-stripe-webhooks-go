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

Webhook Client's migration, pruning command and selected job types are registered by this package. You do not need to install another copy of its provider.

## Usage

Map a Stripe event type to your application's native job:

```go
stripewebhooks.New(func(cfg *stripewebhooks.Config) {
    job := webhookclient.NewQueuedJob(func(call webhookclient.WebhookCall) HandleInvoice {
        return HandleInvoice{Call: call}
    })
    cfg.Jobs["invoice.paid"] = &job
    cfg.Connection = "database"
    cfg.Queue = "payments"
})
```

Import `webhookclient` from `github.com/spatie/laravel-webhook-client-go`. `HandleInvoice` is your serializable struct with a `Call webhookclient.WebhookCall` field and `Handle(context.Context) error` method. The actual job type is registered for queue workers automatically. Dotted event names and PHP-style underscore keys both work.

The package dispatches a typed `stripewebhooks.Event[webhookclient.WebhookCall]` before the matching job. An optional `DefaultJob` handles unmapped event types. Without a matching or default job, the call is still stored and its event is dispatched.

Set up your queue connection and its tables, then run a worker for `payments`. Jobs and listeners must be idempotent. Duplicate delivery filtering is not an exactly-once guarantee.

The first-stage job queues the call's primary key and reloads the model on the worker. Drain pending v0.1.0 processing jobs before upgrading to v0.1.1 because their serialized representation changed. Non-ORM storage needs a custom `ProcessingJob`.

See [usage](docs/usage.md) for jobs, events and error handling.

## Advanced usage

Use `Retry(ctx, &call)` to retry a stored call. Replace models with `NewWithModel`, profiles with `cfg.Webhook.WebhookProfile`, and the first-stage processing job with `cfg.ProcessingJob`. The selected call type is preserved through storage, duplicate lookup, events and both queue stages.

Named `SigningSecrets` create explicit Connect endpoints. See [advanced usage](docs/advanced-usage.md) for these options and typed payload access. The [documentation](https://spatie.be/docs/laravel-stripe-webhooks-go/v1/introduction) follows the PHP package's sections.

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
