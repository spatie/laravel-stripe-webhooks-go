# Changelog

## 0.1.0

- Port Laravel Stripe Webhooks to Go using Webhook Client Go v0.1.0.
- Verify raw-body signatures with rotation support and timestamp checks.
- Store accepted calls, filter Stripe event IDs, emit typed events and dispatch registered native jobs.
- Support custom models, profiles, signature validators, responses and processing jobs, including serialized-worker replay.
- Add named Connect secrets, default jobs, per-event suppression and queue configuration.
- Port the PHP documentation sections with Go examples and document concurrency and queue-delivery limits.

All notable changes will be documented here.
