---
title: Introduction
weight: 1
---

[Stripe](https://stripe.com) can notify your application of events using webhooks. This package is being ported to help you handle those webhooks in Laravel Go. It will verify the Stripe signature of incoming requests, log valid calls to the database, and dispatch jobs or events for the types your application handles.

This package will not handle what should be done after the webhook request has been validated and the right job or event is called. You should still code up any work regarding payments yourself.

Before using this package we highly recommend reading [Stripe's webhook documentation](https://docs.stripe.com/webhooks).

The port is not ready for application use. Signature verification is implemented and tested. Integration depends on the first release of [Webhook Client Go](https://github.com/spatie/laravel-webhook-client-go). There is no release or public spatie.be documentation yet.

Start with [installation and setup](installation-and-setup.md), then read [usage](usage.md).
