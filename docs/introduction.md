---
title: Introduction
weight: 1
---

[Stripe](https://stripe.com) can notify your application of events using webhooks. This package can help you handle those webhooks in Laravel Go. Out of the box it verifies the Stripe signature of incoming requests. All accepted valid calls are logged to the database. You can define jobs or events that should be dispatched when specific event types hit your app.

This package will not handle what should be done after the webhook request has been validated and the right job or event is called. You should still code up any work regarding payments yourself.

Before using this package we highly recommend reading [Stripe's webhook documentation](https://docs.stripe.com/webhooks).

Storage, response policies and native queue dispatch build on [Webhook Client Go](https://github.com/spatie/laravel-webhook-client-go). Signature verification is local and does not call Stripe's API.

Start with [installation and setup](installation-and-setup.md), then read [usage](usage.md).
