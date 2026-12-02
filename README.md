# Handle Stripe webhooks in a Laravel Go application

[![Latest version](https://img.shields.io/github/v/release/spatie/laravel-stripe-webhooks-go?style=flat-square)](https://github.com/spatie/laravel-stripe-webhooks-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/laravel-stripe-webhooks-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/laravel-stripe-webhooks-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/laravel-stripe-webhooks-go.svg)](https://pkg.go.dev/github.com/spatie/laravel-stripe-webhooks-go)

[Stripe](https://stripe.com) can notify your application of events using webhooks. This package is being ported from [Laravel Stripe Webhooks](https://github.com/spatie/laravel-stripe-webhooks). It will verify incoming requests, log valid calls to the database, and dispatch jobs or events for the event types your application handles.

The port is not ready for application use. Signature verification is implemented. Storage, duplicate filtering, Laravel registration and queue integration are waiting for [Laravel Webhook Client Go](https://github.com/spatie/laravel-webhook-client-go) v0.1.0. There is no Stripe Webhooks Go release yet.

This package will not handle what should be done after the webhook request has been validated and the right job or event is called. You should still code up any work regarding payments yourself.

Before using this package we highly recommend reading [Stripe's webhook documentation](https://docs.stripe.com/webhooks).

## Support us

[<img src="https://spatie.be/github-ad-image/laravel-stripe-webhooks-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/laravel-stripe-webhooks-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.1.0`. Installation instructions will be available after Webhook Client Go v0.1.0 is released and the integration is tested.

The module path is `github.com/spatie/laravel-stripe-webhooks-go`. Do not use an unreleased version to handle payments.

## Usage

The current implementation exposes `SignatureValidator.VerifyAt` for verifying the original body bytes and timestamped `Stripe-Signature` header. Its zero value enables verification with a five-minute tolerance. `SkipVerification` explicitly disables verification for local development only.

The [documentation source](docs/introduction.md) follows the PHP README's sections. It is not yet published on spatie.be.

## Advanced usage

The completed port will preserve custom stored models, processing jobs and profiles. It will use Webhook Client Go's released contracts rather than a second storage or queue implementation. See the [advanced usage notes](docs/advanced-usage.md).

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
