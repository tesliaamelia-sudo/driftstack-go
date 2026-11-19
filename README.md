# Driftstack Go SDK

iPhone Safari browser automation, called from Go. Single-package, zero non-stdlib runtime dependencies, context-aware throughout.

> **Status:** published as a tagged pre-1.0 module. Commit `go.mod` and `go.sum` for reproducible deployments.

> **Where this module lives.** `github.com/driftstackdev/driftstack-go` is the
> module path and where `go get` installs it from, starting with v0.5.0
> (published 2026-09-30). v0.4.0 and earlier were published from
> `packages/sdk-go` of the `driftstack-api` repository and stay installable at
> that path, which receives no new versions; the 0.5.0 entry in the CHANGELOG
> has the steps to move. Development continues in `packages/sdk-go` of
> `driftstack-api`; every publication goes to
> [github.com/driftstackdev/driftstack-go](https://github.com/driftstackdev/driftstack-go).

## Install

```bash
go get github.com/driftstackdev/driftstack-go@latest
```

Requires Go 1.22+ (the module's `go.mod` declares `go 1.22`; uses `errors.As`, `context.Cancel*`, and the `slices` package).

### Versions

Install normally. The version you `go get` is written into your `go.mod` and
does not move until you run `go get -u` — which is what you want, because while
the module is `0.x` a minor version can change the surface and a patch never
does. Read the CHANGELOG before moving to a new minor. `go.sum` already makes
the build reproducible, so there is nothing further to pin.

## Quickstart

An agent session is an iPhone Safari browser in the cloud that an AI drives
for you. Every agent session goes out through one of your saved proxies, so
the create names its id (list them with `client.Egress.ListProxies`, using a key with the
`account_owner` scope).

```go
package main

import (
    "context"
    "log"
    "time"

    driftstack "github.com/driftstackdev/driftstack-go"
)

func main() {
    client := driftstack.New("ds_live_…")
    defer client.Close()

    ctx := context.Background()
    agent, err := client.AgentSessions.Create(ctx, &driftstack.CreateAgentSessionRequest{
        Mode:    "ai",
        ProxyID: "<proxy id>",
    }, nil)
    if err != nil {
        log.Fatal(err)
    }
    defer client.AgentSessions.Close(context.Background(), agent.ID)

    // Wait up to two minutes for its browser: Status is "active" from the
    // start, so read IsReady.
    for i := 0; i < 60; i++ {
        s, err := client.AgentSessions.Get(ctx, agent.ID)
        if err != nil {
            log.Fatal(err)
        }
        if s.Status == "closed" {
            reason := "unknown"
            if s.ClosedReason != nil {
                reason = *s.ClosedReason
            }
            log.Fatal("The session did not start: " + reason)
        }
        if s.IsReady() {
            break
        }
        time.Sleep(2 * time.Second)
    }
    reply, err := client.AgentSessions.Message(ctx, agent.ID,
        "Open https://example.com and tell me the page title.",
        &driftstack.MessageOptions{IdempotencyKey: "quickstart-" + time.Now().Format(time.RFC3339Nano)})
    if err != nil {
        log.Fatal(err)
    }
    log.Printf("%s: %s", reply.Kind, reply.Answer)
}
```

### AI or manual: the `Mode` field

`Mode` is optional (left empty it is not sent) and the server defaults it to
`"ai"`: the AI drives the browser, and the session refuses taps and typing from
the desktop app (`409`, "input-event requires mode='manual' or 'pair'"). You
can **Watch** it in the app, but tapping the screen does nothing until someone
switches it to Manual in the session window. A program that starts a session
for a person to drive themselves should create it in `manual` mode:

```go
session, err := client.AgentSessions.Create(ctx, &driftstack.CreateAgentSessionRequest{
    Mode:    "manual",
    ProxyID: "<proxy id>",
}, nil)
// Open it in the desktop app (Sessions → Watch, or driftstack://session/open?session_id=<id>) and tap.
```

`manual` works on every plan, the trial included. A manual session runs no AI
turns: `Message` records your note and answers `Kind == "logged-manual"`.

## Resources

The endpoints a program calls are typed methods on resource accessors. All take `context.Context` first.

| Accessor                  | Methods                                                                                                                                                                                                         |
| ------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `client.Sessions`         | `Create`, `List`, `Iterate`, `Get`, `Navigate`, `Interact`, `Wait`, `GetState`, `Capture`, `Extract`, `Destroy`; `Search` and `Login` are not available yet                                                     |
| `client.AgentSessions`    | `Create`, `Get`, `List`, `Iterate`, `Message`, `GetCapture`, `Transcript`, `Stop`, `Close`, `LivekitToken`, `Resume`; `SetEgress` is not available yet (run AI tasks in a browser — see "Run an AI task" below) |
| `client.Archetypes`       | `List` (the device + iOS + Safari combinations you can choose from)                                                                                                                                             |
| `client.Egress`           | `ListProxies`, `CreateProxy`, `UpdateProxy`, `DeleteProxy`, `TestProxy` (reusable proxy CRUD); `AttachToSession` and `GetSessionProxy` are retired (they answer 410; set the proxy when you create the session) |
| `client.Profiles`         | `Create`, `List`, `Iterate`, `Get`, `Update`, `Delete`, `ListTrash`, `Restore`, `Purge`, `Launch`, `Clone`, `Export`, `Import`, `Trim`, `Activity`                                                              |
| `client.ProfileSnapshots` | `Capture`, `ListForProfile`, `List`, `Iterate`, `Get`, `Restore`, `Delete`                                                                                                                                      |
| `client.Recipes`          | `Create`, `List`, `Iterate`, `Get`, `Delete`, `Suggest` (snapshot and manage an agent-session's intent_log; no execute method)                                                                                  |
| `client.Usage`            | `CurrentPeriod`, `Series`                                                                                                                                                                                       |
| `client.Webhooks`         | `Create`, `List`, `Get`, `Update`, `Delete`, `ListDeliveries`, `IterateDeliveries`, `ReplayDelivery`, `RotateSecret`, `SendTest`                                                                                |
| `client.Account`          | `Whoami` (the account, key, tier and scopes behind this key), `RateLimits`, `GetBundledLlmStatus`; `Me` is deprecated                                                                                           |

API keys, team members, billing and orders, sign-in, two-factor, email
preferences, legal acceptance and the audit log are managed in the
[Driftstack dashboard](https://app.driftstack.io), not through this module.

Discriminated-union builders (`NewTapAction`, `NewSelectorCondition`, etc.) live in `types.go` for `Interact` and `Wait` requests.

## Error handling

Every server `application/problem+json` response maps to a typed Go error. Use `errors.As` for the structured payload, `errors.Is` for category matching.

```go
import "errors"

s, err := client.AgentSessions.Create(ctx,
    &driftstack.CreateAgentSessionRequest{Mode: "ai", ProxyID: os.Getenv("DRIFTSTACK_PROXY_ID")},
    nil)
if err != nil {
    var rl *driftstack.RateLimitError
    if errors.As(err, &rl) {
        time.Sleep(time.Duration(rl.RetryAfterSeconds) * time.Second)
        return
    }

    var cle *driftstack.ConcurrencyLimitError
    if errors.As(err, &cle) {
        log.Printf("at concurrent ceiling: %d/%d", cle.CurrentSessions, cle.Limit)
        return
    }

    if errors.Is(err, driftstack.ErrAuth) {
        log.Fatal("API key bad")
    }
    log.Fatal(err)
}
```

The full hierarchy lives in `errors.go`; the URI → type mapping is in `error_mapping.go`.

## Retry

Default: 3 retries with exponential backoff and full jitter, only for a request that is safe to send again (GET, PUT, DELETE, or a POST/PATCH with a non-blank idempotency key); the streamed `Message`, `RunSteps` and `Transcript` calls are always sent once. Honours `Retry-After` on `*RateLimitError`. Retryable: `*TransportError`, `*RateLimitError`, `*InternalError` — the plain 500 — `*SessionNotReadyError` and `*MaintenanceError`. Other typed errors propagate immediately, and so do the other 5xx kinds such as `*DriverError` (502), where retrying an idempotent call would not help. This is the same set the TypeScript and Python SDKs retry; `IsRetryable` is the exported predicate the loop uses.

```go
client := driftstack.New(
    "ds_live_…",
    driftstack.WithRetry(driftstack.RetryConfig{
        MaxRetries:        5,
        InitialDelay:      500 * time.Millisecond,
        MaxDelay:          10 * time.Second,
        BackoffMultiplier: 2.0,
    }),
)

// Disable entirely:
client := driftstack.New("…", driftstack.WithRetry(driftstack.RetryConfig{Disabled: true}))
```

`context.Cancel` aborts the retry loop between attempts; the in-flight request is cancelled by the inner `http.NewRequestWithContext` chain.

For a streamed browser turn, set
`&driftstack.MessageOptions{IdempotencyKey: "…"}` and reuse the key only for
an ambiguous retry of the exact same session/message/approvals/BYOK request. A
completed turn replays without executing its browser actions again; changed or
still-running turns fail closed.

A turn is never retried automatically. A refusal raised **before the turn did
any work** gives the key back, so the **same** key runs the turn once the cause
is gone: a 409 `TurnInProgress()`, a 429, a 402, a 403 about the plan's AI or
the model (`RequiresOwnKey()`), and a 502 whose `KeyRejected()` is false. So
does a `*ConflictError` whose `IdempotencyStatus()` is `"in_progress"` — the
first attempt is still being resolved. Every other answer is final for its key:
a completed turn, a failure after the turn started, a rejected own key
(`KeyRejected()`), a 500, a `"refuse"` result, and the 409 for a closed or
paused session. Those need a **new** key.

## Run an AI task

```go
// Every agent session goes out through one of your saved proxies: set ProxyID.
// client.Egress.ListProxies lists them. Left empty, Create returns a
// *ProxyRequiredError and nothing is created.
session, err := client.AgentSessions.Create(ctx,
    &driftstack.CreateAgentSessionRequest{Mode: "ai", ProxyID: os.Getenv("DRIFTSTACK_PROXY_ID")},
    &driftstack.CreateOptions{IdempotencyKey: newKey()})
if err != nil {
    return err
}
defer client.AgentSessions.Close(ctx, session.ID)
// Poll Get until session.IsReady() before sending (Status is "active" from the start).

resp, err := client.AgentSessions.Message(ctx, session.ID,
    "Open https://example.com and tell me the main heading.",
    &driftstack.MessageOptions{
        IdempotencyKey: newKey(),
        OnStep: func(step driftstack.AgentStepEvent) { // live progress
            fmt.Println(step.Index, step.Result.Kind)
        },
    })
if err != nil {
    return err
}
if resp.Kind == "plan-executed" {
    fmt.Println(resp.Answer, resp.Notice) // Notice set = the task is not finished yet
    results, _ := resp.ParsedResults()
    for _, r := range results {
        if r.Kind == "confirmation_required" {
            // To approve it, send the next message with
            // ApproveConsequentialActions: []driftstack.ConsequentialActionApproval{driftstack.ApprovalFor(r)}.
        }
    }
}
```

`OnEvent` receives the other progress events (`phase`, `plan`, `step_start`,
`answer`, `notice`; ignore names you do not recognise). When you asked for
information and none could be produced, `resp.AnswerUnavailable` says why.

When a turn ends before the task is finished, `resp.Notice` is the sentence to
show a person and `resp.NoticeReason` is the one word to switch on:
`step_limit`, `time_limit`, `budget_low`, `no_progress`, `repeated_step`,
`ai_unavailable`, `question` or `declined` — or, from a newer server, a value
this SDK has never heard of, so show `Notice` in the default branch.

A `capture` step's result carries a `CaptureID`; fetch the image as soon as the
turn ends, because screenshots are kept only briefly:

```go
results, _ := resp.ParsedResults()
for _, r := range results {
    if r.Kind == "success" && r.CaptureID != "" {
        shot, err := client.AgentSessions.GetCapture(ctx, session.ID, r.CaptureID)
        if err != nil {
            return err
        }
        name := "shot.png"
        if shot.ContentType == "image/jpeg" {
            name = "shot.jpg"
        }
        if err := os.WriteFile(name, shot.Bytes, 0o600); err != nil {
            return err
        }
    }
}
```

`Transcript` reads the conversation so far and then follows it live, so return
`false` when you have what you need (that closes the connection). To read only
what is there now:

```go
s, err := client.AgentSessions.Get(ctx, session.ID)
if err != nil {
    return err
}
if s.TranscriptLength > 0 {
    err = client.AgentSessions.Transcript(ctx, session.ID, nil,
        func(e driftstack.AgentTranscriptEvent) (bool, error) {
            fmt.Println(e.Index, e.Entry.Role, e.Entry.Body)
            return e.Index < s.TranscriptLength-1, nil
        })
}
```

Set `TranscriptOptions.LastEventID` (the last `Index` you saw) to carry on from
there. On a long session one call may stop before the end with a
`*TransportError`: the stream passed the SDK's 8 MiB response limit, or the
server closed it because the reader fell behind (a `transcript.error` event).
Call `Transcript` again with `LastEventID` set to the last `Index` you
received; nothing is lost or repeated.

AI refusals are typed: `*ForbiddenError` with `RequiresOwnKey()` (an Opus model
needs your own Anthropic key), `*ConflictError` with `TurnInProgress()` /
`SessionStatus()` / `ClosedReason()`, `*RateLimitError` (the message rate, or
too many AI turns running at once — wait `RetryAfterSeconds`, then send the
same request again, the same idempotency key and all), and the
`ErrBundledLlmBudgetExhausted`, `ErrBundledLlmConsentRequired` and
`ErrByokAnthropicRequired` sentinels — the last with `KeyRejected()`,
`KeySource()` and `KeyRejectedReason()` when Anthropic refused your own key. On
`Stop`, `(*FeatureUnavailableError).StopUnconfirmed()` means the stop could not
be confirmed: call `Stop` again. See
[`examples/agent_chat`](examples/agent_chat/main.go) for the complete flow.

## Webhook signature verification

Stripe-style HMAC-SHA256 over `<unix_seconds>.<raw_body>`. Constant-time comparison via `hmac.Equal`. 5-minute default tolerance.

```go
http.HandleFunc("/driftstack-webhook", func(w http.ResponseWriter, r *http.Request) {
    body, _ := io.ReadAll(r.Body)
    if !driftstack.VerifyWebhookSignature(body, r.Header.Get("X-Driftstack-Signature"), os.Getenv("DRIFTSTACK_WEBHOOK_SECRET")) {
        http.Error(w, "", http.StatusUnauthorized)
        return
    }
    // ... process event ...
    w.WriteHeader(http.StatusNoContent)
})
```

A complete stdlib-only receiver lives in [`examples/webhook_receiver`](examples/webhook_receiver/main.go).

## Examples

- [`quickstart`](examples/quickstart/main.go) — run an agent session through one of your saved proxies: create, wait until it is ready, give it a task, close.
- [`agent_chat`](examples/agent_chat/main.go) — run an AI task: create, wait until ready, send a task with live progress, handle each result kind (answer, notice, approvals), close.
- [`claude_tool_loop`](examples/claude_tool_loop/main.go) — an outside model drives a session: Claude tool use with two tools (run steps, read the page state); the program creates and closes the session.
- [`openai_tool_loop`](examples/openai_tool_loop/main.go) — the same loop with OpenAI function calling.
- [`profile_management`](examples/profile_management/main.go) — persistent profiles: create, update, clone, iterate, delete.
- [`pagination`](examples/pagination/main.go) — cursor pagination over list endpoints.
- [`billing_flow`](examples/billing_flow/main.go) — billing state, checkout session, portal session.
- [`crypto_checkout`](examples/crypto_checkout/main.go) — crypto checkout + order lifecycle (idempotency-key pattern).
- [`egress_flow`](examples/egress_flow/main.go) — per-session SOCKS5 proxy config.
- [`egress_openvpn`](examples/egress_openvpn/main.go) — OpenVPN egress variant.
- [`error_handling`](examples/error_handling/main.go) — `errors.As` + `errors.Is` patterns and a custom retry loop.
- [`webhook_receiver`](examples/webhook_receiver/main.go) — stdlib HTTP receiver verifying signatures + dispatching by event type.
- [`goroutine_pool`](examples/goroutine_pool/main.go) — fan out N concurrent agent sessions with a worker pool, each through your saved proxy.
- [`scraping_pipeline`](examples/scraping_pipeline/main.go) — small target-list → agent-session-per-target → answer + screenshot pipeline.

## Configuration

```go
client := driftstack.New(
    apiKey,
    driftstack.WithBaseURL("https://api.driftstack.dev"),  // default
    driftstack.WithTimeout(30 * time.Second),              // default
    driftstack.WithRetry(driftstack.DefaultRetry()),
    driftstack.WithHTTPClient(myCustom *http.Client),      // BYO transport
)
```

## Development

```bash
cd packages/sdk-go
go build ./...
go test ./...
go vet ./...
```

The OpenAPI 3.1 spec produced by the server is at `packages/sdk-python/openapi.json`. Types in `types.go` are hand-maintained against it (oapi-codegen is not used: current versions don't support OpenAPI 3.1 nullable shorthand).

## License

MIT.
