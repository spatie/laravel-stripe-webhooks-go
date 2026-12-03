package stripewebhooks

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	webhookclient "github.com/spatie/laravel-webhook-client-go"
	laravel "go.laravel.com"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

var ErrMissingType = errors.New("stripe webhooks: payload did not contain a non-empty event type")

// CallModel extends Webhook Client storage with Stripe payload and duplicate access.
type CallModel[T any] interface {
	webhookclient.WebhookCallModel[T]
	Payload(T) map[string]any
	HasEvent(context.Context, string) (bool, error)
}

// DatabaseCallModel uses Webhook Client's default table and model.
type DatabaseCallModel struct {
	webhookclient.DatabaseWebhookCallModel
}

func (DatabaseCallModel) Payload(call webhookclient.WebhookCall) map[string]any {
	return call.Payload.V
}

func (DatabaseCallModel) HasEvent(ctx context.Context, id string) (bool, error) {
	_, err := model.Query[webhookclient.WebhookCall]().WhereEq("name", "stripe").WhereEq("payload->id", id).First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// Profile filters sequential duplicates using the selected model's lookup.
// The signed body's id takes precedence over a query parameter, as in PHP.
func Profile(hasEvent func(context.Context, string) (bool, error)) func(*web.Request) (bool, error) {
	return func(r *web.Request) (bool, error) {
		payload, err := r.Bind[map[string]any]()
		if err != nil {
			return false, err
		}
		value, present := payload["id"]
		if !present {
			value = r.URL.Query().Get("id")
		}
		id, _ := value.(string)
		if id == "" {
			return true, nil
		}
		exists, err := hasEvent(r, id)
		return !exists, err
	}
}

// Event is dispatched before the mapped job, even when no job matches Type.
type Event[T any] struct {
	Type string `json:"type"`
	Call T      `json:"call"`
}

func (e Event[T]) Name() string { return "stripe-webhooks::" + e.Type }

type service[T any] struct {
	processor  *webhookclient.Processor[T]
	model      CallModel[T]
	jobs       map[string]*webhookclient.QueuedJob[T]
	defaultJob *webhookclient.QueuedJob[T]
}

// ProcessStripeWebhookJob is the replaceable native first-stage processing job.
// Call is serialized as the application's selected type, not a live request.
type ProcessStripeWebhookJob[T any] struct {
	Call T `json:"call"`
}

func (j ProcessStripeWebhookJob[T]) Handle(ctx context.Context) error {
	s := laravel.ServicesOf[*service[T]](ctx)
	err := s.process(ctx, j.Call)
	return errors.Join(err, s.model.SaveException(ctx, &j.Call, err))
}

func (s *service[T]) process(ctx context.Context, call T) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	kind, _ := s.model.Payload(call)["type"].(string)
	if kind == "" {
		return ErrMissingType
	}
	if err := event.Dispatch(ctx, Event[T]{Type: kind, Call: call}); err != nil {
		return err
	}
	if job, ok := s.jobs[strings.ReplaceAll(kind, ".", "_")]; ok {
		if job != nil {
			return job.Dispatch(ctx, call)
		}
		return nil
	}
	if s.defaultJob != nil {
		return s.defaultJob.Dispatch(ctx, call)
	}
	return nil
}
