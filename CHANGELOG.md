# Changelog

## 0.1.1

- Reload the first-stage call through native Laravel queue model serialization instead of processing a stale snapshot.
- Use an existence query for duplicate detection without loading the complete stored payload.
- Update Webhook Client to v0.1.1 for correct empty attachment handling.
- Drain pending v0.1.0 processing jobs before upgrading workers. Non-ORM storage must provide a custom processing job.

## 0.1.0

- Port Laravel Stripe Webhooks to Go using Webhook Client Go v0.1.0.
- Verify raw-body signatures with rotation support and timestamp checks.
- Store accepted calls, filter Stripe event IDs, emit typed events and dispatch registered native jobs.
- Support custom models, profiles, signature validators, responses and processing jobs, including serialized-worker replay.
- Add named Connect secrets, default jobs, per-event suppression and queue configuration.
- Port the PHP documentation sections with Go examples and document concurrency and queue-delivery limits.

All notable changes will be documented here.
