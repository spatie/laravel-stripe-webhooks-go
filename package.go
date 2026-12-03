package stripewebhooks

import (
	"context"
	"fmt"
	"strings"

	webhookclient "github.com/spatie/laravel-webhook-client-go"
	laravel "go.laravel.com"
)

// Config configures the default Webhook Client model.
type Config = ModelConfig[webhookclient.WebhookCall]

// ModelConfig keeps the application's call type intact through events and jobs.
// Configure it before registration and treat maps and policies as immutable afterward.
type ModelConfig[T any] struct {
	Path           string
	Webhook        webhookclient.WebhookConfig
	SigningSecrets map[string]string
	// A nil mapped job emits the event without using DefaultJob.
	Jobs             map[string]*webhookclient.QueuedJob[T]
	DefaultJob       *webhookclient.QueuedJob[T]
	ProcessingJob    *webhookclient.QueuedJob[T]
	Connection       string
	Queue            string
	WithoutMigration bool
	ConfigureClient  func(*webhookclient.Config)
}

// Package installs Stripe routes, native jobs and Webhook Client storage.
type Package[T any] struct {
	model     CallModel[T]
	configure []func(*ModelConfig[T])
}

// New installs the default stored call model.
func New(configure ...func(*Config)) *Package[webhookclient.WebhookCall] {
	return NewWithModel(DatabaseCallModel{}, configure...)
}

// NewWithModel replaces storage, payload access and duplicate lookup together.
// Set WithoutMigration when the model owns its schema.
func NewWithModel[T any](storage CallModel[T], configure ...func(*ModelConfig[T])) *Package[T] {
	return &Package[T]{model: storage, configure: configure}
}

func (p *Package[T]) Register(app *laravel.Registrar) error {
	if p.model == nil {
		return fmt.Errorf("stripe webhooks: model is required")
	}
	validator := SignatureValidator{SkipVerification: !app.Env().Bool("STRIPE_SIGNATURE_VERIFY", true)}
	webhook := webhookclient.NewWebhookConfig("stripe", app.Env().String("STRIPE_WEBHOOK_SECRET", ""))
	webhook.SignatureHeaderName = "Stripe-Signature"
	webhook.SignatureValidator = validator.IsValid
	webhook.WebhookProfile = Profile(p.model.HasEvent)
	cfg := ModelConfig[T]{
		Path: "/stripe-webhooks", Webhook: webhook,
		SigningSecrets: make(map[string]string), Jobs: make(map[string]*webhookclient.QueuedJob[T]),
		Connection: app.Env().String("STRIPE_WEBHOOK_CONNECTION", ""),
		Queue:      app.Env().String("STRIPE_WEBHOOK_QUEUE", ""),
	}
	for _, change := range p.configure {
		change(&cfg)
	}
	if cfg.Path == "" || !strings.HasPrefix(cfg.Path, "/") || cfg.Webhook.Name != "stripe" {
		return fmt.Errorf("stripe webhooks: absolute path and webhook name stripe are required")
	}
	jobs := make(map[string]*webhookclient.QueuedJob[T], len(cfg.Jobs))
	for name, job := range cfg.Jobs {
		key := strings.ReplaceAll(name, ".", "_")
		if _, exists := jobs[key]; exists {
			return fmt.Errorf("stripe webhooks: duplicate job mapping %q", key)
		}
		jobs[key] = nil
		if job != nil {
			configured := inheritQueue(*job, cfg.Connection, cfg.Queue)
			configured.Register(app)
			jobs[key] = &configured
		}
	}
	var defaultJob *webhookclient.QueuedJob[T]
	if cfg.DefaultJob != nil {
		job := inheritQueue(*cfg.DefaultJob, cfg.Connection, cfg.Queue)
		job.Register(app)
		defaultJob = &job
	}
	processing := webhookclient.NewQueuedJob(func(call T) ProcessStripeWebhookJob[T] {
		return ProcessStripeWebhookJob[T]{Call: call}
	})
	if cfg.ProcessingJob != nil {
		processing = *cfg.ProcessingJob
	}
	processing = inheritQueue(processing, cfg.Connection, cfg.Queue)
	processor := webhookclient.NewProcessor(cfg.Webhook, p.model, processing)
	service := &service[T]{processor: processor, model: p.model, jobs: jobs, defaultJob: defaultJob}
	app.Services(service)
	endpoints := []webhookclient.Endpoint{processor.Endpoint(cfg.Path)}
	for name, secret := range cfg.SigningSecrets {
		if name == "" || strings.IndexFunc(name, func(r rune) bool {
			return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_')
		}) >= 0 || strings.TrimSpace(secret) == "" {
			return fmt.Errorf("stripe webhooks: named secrets require a non-empty secret and an alphanumeric, hyphen or underscore key")
		}
		endpointConfig := cfg.Webhook
		endpointConfig.SigningSecret = secret
		endpoint := webhookclient.NewProcessor(endpointConfig, p.model, processing)
		endpoints = append(endpoints, endpoint.Endpoint(strings.TrimRight(cfg.Path, "/")+"/"+name))
	}
	return webhookclient.New(func(client *webhookclient.Config) {
		client.SigningSecret = cfg.Webhook.SigningSecret
		client.Endpoints = endpoints
		client.WithoutMigration = cfg.WithoutMigration
		if cfg.ConfigureClient != nil {
			cfg.ConfigureClient(client)
		}
	}).Register(app)
}

func inheritQueue[T any](job webhookclient.QueuedJob[T], connection, queue string) webhookclient.QueuedJob[T] {
	if job.Connection == "" {
		job.Connection = connection
	}
	if job.Queue == "" {
		job.Queue = queue
	}
	return job
}

// Retry dispatches the original stored call without repeating HTTP authentication.
func Retry[T any](ctx context.Context, call *T) error {
	return laravel.ServicesOf[*service[T]](ctx).processor.Dispatch(ctx, call)
}

var _ laravel.Package = (*Package[webhookclient.WebhookCall])(nil)
