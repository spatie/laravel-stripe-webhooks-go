package stripewebhooks_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"strings"
	"testing"
	"time"

	sw "github.com/spatie/laravel-stripe-webhooks-go"
	wc "github.com/spatie/laravel-webhook-client-go"
	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/eventtest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/queuetest"
	"go.laravel.com/web"
	"go.laravel.com/webtest"
)

var requestTime = time.Unix(1700000000, 0)

func app(t testing.TB, pkg laravel.Package, options ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	defaults := []laraveltest.Option{laraveltest.Env(map[string]string{
		"DATABASE_URL": "sqlite::memory:", "STRIPE_WEBHOOK_SECRET": "whsec_test",
	}), laraveltest.RefreshDatabase}
	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{pkg}, Drivers: []db.Driver{sqlite.Driver},
		Migrations: []db.Migration{{Name: "0001_queue_tables", Run: queue.CreateTables}},
	}, append(defaults, options...)...)
	client.TravelTo(requestTime)
	return client
}

func signAt(body, secret string, timestamp int64) string {
	mac := hmac.New(sha256.New, []byte(secret))
	fmt.Fprintf(mac, "%d.%s", timestamp, body)
	return fmt.Sprintf("t=%d,v1=%s", timestamp, hex.EncodeToString(mac.Sum(nil)))
}

func post(client *laraveltest.Client, path, body, secret string) *webtest.Response {
	return client.WithHeader("Stripe-Signature", signAt(body, secret, requestTime.Unix())).PostBody(path, "application/json", []byte(body))
}

func stored(t testing.TB, client *laraveltest.Client, id string) wc.WebhookCall {
	t.Helper()
	call, err := model.Query[wc.WebhookCall]().WhereEq("name", "stripe").WhereEq("payload->id", id).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return call
}

type PaidJob struct {
	Call wc.WebhookCall `json:"call" queue:"model"`
}

func (j PaidJob) Handle(ctx context.Context) error {
	return model.Update(ctx, &j.Call, db.Values{"url": "paid:" + fmt.Sprint(j.Call.Payload.V["account"])})
}

type FallbackJob struct {
	Call wc.WebhookCall `json:"call" queue:"model"`
}

func (j FallbackJob) Handle(ctx context.Context) error {
	return model.Update(ctx, &j.Call, db.Values{"url": "fallback:" + fmt.Sprint(j.Call.Payload.V["type"])})
}

func TestSignedDeliveryRunsBothRegisteredQueueStagesAndFiltersDuplicates(t *testing.T) {
	pkg := sw.New(func(cfg *sw.Config) {
		cfg.Connection, cfg.Queue = "database", "payments"
		cfg.Webhook.StoreHeaders = []string{"X-Trace"}
		paid := wc.NewQueuedJob(func(call wc.WebhookCall) PaidJob { return PaidJob{Call: call} })
		cfg.Jobs["invoice_paid"] = &paid
		cfg.Jobs["customer.updated"] = nil
		fallback := wc.NewQueuedJob(func(call wc.WebhookCall) FallbackJob { return FallbackJob{Call: call} })
		cfg.DefaultJob = &fallback
	})
	client := app(t, pkg, laraveltest.Queue("database"))
	events := eventtest.New(client, eventtest.Only(sw.Event[wc.WebhookCall]{}))
	other := wc.WebhookCall{Name: "other-provider", URL: "/other", Payload: db.NewJSON(map[string]any{"id": "evt_shared"})}
	if err := model.Create(client.Context(), &other); err != nil {
		t.Fatal(err)
	}
	body := "{\n  \"id\":\"evt_shared\", \"type\":\"invoice.paid\", \"account\":\"acct_731\"\n}"
	client.WithHeader("X-Trace", "trace-19").WithHeader("Stripe-Signature", signAt(body, "whsec_test", requestTime.Unix())).PostBody("/stripe-webhooks?id=query-id", "application/json", []byte(body)).AssertOK().AssertSee("ok")
	post(client, "/stripe-webhooks?id=different-query-id", body, "whsec_test").AssertOK()
	post(client, "/stripe-webhooks", `{"id":"evt_shared","type":"charge.failed"}`, "whsec_test").AssertOK()
	post(client, "/stripe-webhooks", `{"id":"evt_other","type":"charge.failed"}`, "whsec_test").AssertOK()
	post(client, "/stripe-webhooks", `{"id":"evt_event_only","type":"customer.updated"}`, "whsec_test").AssertOK()
	client.AssertDatabaseCount("webhook_calls", 4)
	client.AssertDatabaseCount("jobs", 3)
	client.AssertDatabaseHas("jobs", db.Values{"queue": "payments"})
	current := stored(t, client, "evt_shared")
	payload := maps.Clone(current.Payload.V)
	payload["account"] = "acct_current"
	if err := model.Update(client.Context(), &current, db.Values{"payload": db.NewJSON(payload)}); err != nil {
		t.Fatal(err)
	}
	client.Command("queue:work --queue=payments --stop-when-empty").AssertSuccessful()
	client.AssertDatabaseCount("jobs", 0)
	client.AssertDatabaseCount("failed_jobs", 0)
	paid, err := model.Query[wc.WebhookCall]().WhereEq("name", "stripe").WhereEq("payload->id", "evt_shared").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if paid.URL != "paid:acct_current" || paid.Payload.V["type"] != "invoice.paid" || paid.Headers.V.Get("X-Trace") != "trace-19" || paid.Exception != nil {
		t.Fatalf("incorrect paid call: %+v", paid)
	}
	if call := stored(t, client, "evt_other"); call.URL != "fallback:charge.failed" {
		t.Fatalf("fallback call = %+v", call)
	}
	if call := stored(t, client, "evt_event_only"); strings.HasPrefix(call.URL, "fallback:") {
		t.Fatalf("nil job used fallback: %+v", call)
	}
	events.AssertDispatchedTimes[sw.Event[wc.WebhookCall]](3)
	events.AssertDispatched(func(e sw.Event[wc.WebhookCall]) bool {
		return e.Name() == "stripe-webhooks::invoice.paid" && e.Call.ID == paid.ID && e.Call.Payload.V["account"] == "acct_current"
	})
}

func TestSignatureHTTPValidationUsesRawBytesNativeClockAndNamedSecrets(t *testing.T) {
	for _, test := range []struct {
		name, path, body, secret string
		offset                   int64
		status, count            int
	}{
		{"valid", "/stripe-webhooks", signedBody, "whsec_fixture", 0, 200, 1},
		{"changed bytes", "/stripe-webhooks", strings.ReplaceAll(signedBody, ", ", ","), "whsec_fixture", 0, 500, 0},
		{"old boundary", "/stripe-webhooks", signedBody, "whsec_fixture", -300, 200, 1},
		{"too old", "/stripe-webhooks", signedBody, "whsec_fixture", -301, 500, 0},
		{"future boundary", "/stripe-webhooks", signedBody, "whsec_fixture", 300, 200, 1},
		{"too future", "/stripe-webhooks", signedBody, "whsec_fixture", 301, 500, 0},
		{"connect", "/stripe-webhooks/connect", signedBody, "whsec_connect", 0, 200, 1},
		{"wrong endpoint", "/stripe-webhooks/connect", signedBody, "whsec_fixture", 0, 500, 0},
		{"unknown endpoint", "/stripe-webhooks/unknown", signedBody, "whsec_fixture", 0, 404, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := app(t, sw.New(func(cfg *sw.Config) {
				cfg.Webhook.SigningSecret = "whsec_fixture"
				cfg.SigningSecrets["connect"] = "whsec_connect"
			}))
			signature := signAt(signedBody, test.secret, requestTime.Unix()+test.offset)
			client.WithHeader("Stripe-Signature", signature).PostBody(test.path, "application/json", []byte(test.body)).AssertStatus(test.status)
			client.AssertDatabaseCount("webhook_calls", test.count)
		})
	}
}

func TestMissingTypeIsSavedWithoutEventsAndReplayUsesTheCorrectedStoredCall(t *testing.T) {
	client := app(t, sw.New(), laraveltest.Queue("database"))
	events := eventtest.New(client, eventtest.Only(sw.Event[wc.WebhookCall]{}))
	post(client, "/stripe-webhooks", `{"id":"evt_retry"}`, "whsec_test").AssertOK()
	client.Command("queue:work --stop-when-empty").AssertSuccessful()
	call := stored(t, client, "evt_retry")
	if call.Exception == nil || !strings.Contains(call.Exception.V.Message, sw.ErrMissingType.Error()) {
		t.Fatalf("missing exception: %+v", call)
	}
	events.AssertNothingDispatched()
	payload := maps.Clone(call.Payload.V)
	payload["type"] = "invoice.created"
	if err := model.Update(client.Context(), &call, db.Values{"payload": db.NewJSON(payload)}); err != nil {
		t.Fatal(err)
	}
	if err := sw.Retry(client.Context(), &call); err != nil {
		t.Fatal(err)
	}
	client.Command("queue:work --stop-when-empty").AssertSuccessful()
	client.AssertDatabaseCount("webhook_calls", 1)
	if call := stored(t, client, "evt_retry"); call.Exception != nil {
		t.Fatalf("replay exception: %+v", call.Exception)
	}
	events.AssertDispatchedTimes[sw.Event[wc.WebhookCall]](1)
}

func TestCanceledProcessingDoesNotDispatchEvents(t *testing.T) {
	client := app(t, sw.New(), laraveltest.Queue("database"))
	events := eventtest.New(client, eventtest.Only(sw.Event[wc.WebhookCall]{}))
	post(client, "/stripe-webhooks", `{"id":"evt_canceled","type":"invoice.paid"}`, "whsec_test").AssertOK()
	call := stored(t, client, "evt_canceled")
	ctx, cancel := context.WithCancel(client.Context())
	cancel()
	err := (sw.ProcessStripeWebhookJob[wc.WebhookCall]{Call: call}).Handle(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v", err)
	}
	events.AssertNothingDispatched()
}

func TestListenerFailureStopsMappedJobAndIsRecorded(t *testing.T) {
	listenerError := errors.New("listener refused invoice")
	withListener := laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Listeners = []laravel.Listener{laravel.Listen(func(context.Context, sw.Event[wc.WebhookCall]) error { return listenerError })}
	})
	client := app(t, sw.New(func(cfg *sw.Config) {
		job := wc.NewQueuedJob(func(call wc.WebhookCall) PaidJob { return PaidJob{Call: call} })
		cfg.Jobs["invoice.paid"] = &job
	}), withListener)
	post(client, "/stripe-webhooks", `{"id":"evt_listener","type":"invoice.paid"}`, "whsec_test").AssertStatus(500)
	call := stored(t, client, "evt_listener")
	if call.Exception == nil || !strings.Contains(call.Exception.V.Message, listenerError.Error()) || strings.HasPrefix(call.URL, "paid:") {
		t.Fatalf("call = %+v", call)
	}
}

func TestEnvironmentOverridesAndReusableRegistration(t *testing.T) {
	pkg := sw.New(func(cfg *sw.Config) { cfg.Path = "/custom-stripe" })
	for _, secret := range []string{"first", "second"} {
		client := app(t, pkg, laraveltest.Env(map[string]string{"STRIPE_WEBHOOK_SECRET": secret}))
		post(client, "/custom-stripe", `{"id":"evt_one","type":"invoice.paid"}`, secret).AssertOK()
		client.AssertDatabaseCount("webhook_calls", 1)
	}
	client := app(t, sw.New(), laraveltest.Env(map[string]string{"STRIPE_SIGNATURE_VERIFY": "false"}))
	client.PostJSON("/stripe-webhooks", map[string]any{"id": "evt_local", "type": "invoice.paid"}).AssertOK()
	client.AssertDatabaseCount("webhook_calls", 1)
}

func TestDefaultProfileUsesQueryIDOnlyWhenBodyHasNoID(t *testing.T) {
	client := app(t, sw.New())
	post(client, "/stripe-webhooks?id=query-event", `{"type":"invoice.paid"}`, "whsec_test").AssertOK()
	post(client, "/stripe-webhooks?id=query-event", `{"type":"invoice.paid"}`, "whsec_test").AssertOK()
	post(client, "/stripe-webhooks?id=query-event", `{"id":"body-event","type":"invoice.paid"}`, "whsec_test").AssertOK()
	client.AssertDatabaseCount("webhook_calls", 2)
}

type CustomCall struct {
	ID        int64   `json:"id"`
	EventID   string  `json:"event_id"`
	Kind      string  `json:"kind"`
	Account   string  `json:"account"`
	Exception *string `json:"exception"`
	Runs      int     `json:"runs"`
	Before    bool    `json:"before"`
	After     bool    `json:"after"`
}

func (CustomCall) TableName() string { return "custom_stripe_calls" }

type CustomModel struct{}

func (CustomModel) StoreWebhook(ctx context.Context, r *web.Request, _ wc.WebhookConfig, _ []wc.Attachment) (CustomCall, error) {
	input, err := r.Bind[map[string]any]()
	if err != nil {
		return CustomCall{}, err
	}
	call := CustomCall{EventID: fmt.Sprint(input["id"]), Kind: fmt.Sprint(input["type"]), Account: fmt.Sprint(input["account"])}
	err = model.Create(ctx, &call)
	return call, err
}
func (CustomModel) SaveException(ctx context.Context, call *CustomCall, failure error) error {
	var message *string
	if failure != nil {
		value := failure.Error()
		message = &value
	}
	return model.Update(ctx, call, db.Values{"exception": message})
}
func (CustomModel) Payload(call CustomCall) map[string]any {
	return map[string]any{"id": call.EventID, "type": call.Kind, "account": call.Account}
}
func (CustomModel) HasEvent(ctx context.Context, id string) (bool, error) {
	_, err := model.Query[CustomCall]().WhereEq("event_id", id).First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

type CustomJob struct {
	Call CustomCall `json:"call" queue:"model"`
}

func (j CustomJob) Handle(ctx context.Context) error {
	return model.Update(ctx, &j.Call, db.Values{"runs": j.Call.Runs + 1})
}

type CustomProcessing struct {
	Call CustomCall `json:"call" queue:"model"`
}

func (j CustomProcessing) Handle(ctx context.Context) error {
	if err := model.Update(ctx, &j.Call, db.Values{"before": true}); err != nil {
		return err
	}
	if err := (sw.ProcessStripeWebhookJob[CustomCall]{Call: j.Call}).Handle(ctx); err != nil {
		return err
	}
	return model.Update(ctx, &j.Call, db.Values{"after": true})
}

func TestCustomModelProfileResponseAndJobsSurviveSerializationAndReplay(t *testing.T) {
	pkg := sw.NewWithModel(CustomModel{}, func(cfg *sw.ModelConfig[CustomCall]) {
		cfg.WithoutMigration = true
		cfg.ConfigureClient = func(client *wc.Config) { client.DeleteAfterDays = nil }
		cfg.Webhook.SignatureValidator = func(r *web.Request, _ wc.WebhookConfig) (bool, error) {
			return r.Header.Get("X-Sender") == "trusted", nil
		}
		duplicates := cfg.Webhook.WebhookProfile
		cfg.Webhook.WebhookProfile = func(r *web.Request) (bool, error) {
			input, err := r.Bind[map[string]any]()
			if err != nil || input["type"] != "invoice.paid" {
				return false, err
			}
			return duplicates(r)
		}
		cfg.Webhook.WebhookResponse = func(*web.Request, wc.WebhookConfig) (*web.Response, error) {
			return web.Text("custom accepted").WithStatus(202), nil
		}
		job := wc.NewQueuedJob(func(call CustomCall) CustomJob { return CustomJob{Call: call} })
		cfg.Jobs["invoice.paid"] = &job
		processing := wc.NewQueuedJob(func(call CustomCall) CustomProcessing { return CustomProcessing{Call: call} })
		cfg.ProcessingJob = &processing
	})
	withSchema := laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Migrations = append(options.Migrations, db.Migration{Name: "0002_custom_stripe", Run: func(ctx context.Context) error {
			return db.From(ctx).Schema().Create(ctx, "custom_stripe_calls", func(table *db.Blueprint) {
				table.ID()
				table.String("event_id")
				table.String("kind")
				table.String("account")
				table.Text("exception").Nullable()
				table.Integer("runs")
				table.Boolean("before")
				table.Boolean("after")
			})
		}})
	})
	client := app(t, pkg, withSchema, laraveltest.Queue("database"))
	events := eventtest.New(client, eventtest.Only(sw.Event[CustomCall]{}))
	client.WithHeader("X-Sender", "trusted").PostJSON("/stripe-webhooks", map[string]any{"id": "evt_custom", "type": "invoice.paid", "account": "acct_custom"}).AssertStatus(202).AssertSee("custom accepted")
	client.WithHeader("X-Sender", "trusted").PostJSON("/stripe-webhooks", map[string]any{"id": "evt_custom", "type": "invoice.paid"}).AssertStatus(202)
	client.WithHeader("X-Sender", "trusted").PostJSON("/stripe-webhooks", map[string]any{"id": "evt_ignored", "type": "ignored"}).AssertStatus(202)
	client.AssertDatabaseCount("custom_stripe_calls", 1)
	client.Command("queue:work --stop-when-empty").AssertSuccessful()
	call, err := model.Query[CustomCall]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if call.Runs != 1 || !call.Before || !call.After || call.Exception != nil || call.Account != "acct_custom" {
		t.Fatalf("custom call = %+v", call)
	}
	events.AssertDispatched(func(e sw.Event[CustomCall]) bool { return e.Call.ID == call.ID && e.Call.Account == "acct_custom" })
	if err := sw.Retry(client.Context(), &call); err != nil {
		t.Fatal(err)
	}
	client.Command("queue:work --stop-when-empty").AssertSuccessful()
	client.AssertDatabaseHas("custom_stripe_calls", db.Values{"id": call.ID, "runs": 2})
	client.AssertDatabaseCount("jobs", 0)
	client.AssertDatabaseCount("failed_jobs", 0)
	client.Command("webhook-client:prune").AssertSuccessful()
}

func TestPerJobQueueOverridesThePackageDefault(t *testing.T) {
	client := app(t, sw.New(func(cfg *sw.Config) {
		cfg.Queue = "stripe"
		job := wc.NewQueuedJob(func(call wc.WebhookCall) PaidJob { return PaidJob{Call: call} })
		job.Queue = "invoices"
		cfg.Jobs["invoice.paid"] = &job
	}))
	queued := queuetest.New(client, queuetest.Only(PaidJob{}))
	post(client, "/stripe-webhooks", `{"id":"evt_queue","type":"invoice.paid"}`, "whsec_test").AssertOK()
	queued.AssertPushed(func(job queuetest.Job[PaidJob]) bool {
		return job.Queue == "invoices" && job.Job.Call.Payload.V["id"] == "evt_queue"
	})
}
