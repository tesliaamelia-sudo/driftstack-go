// Example: run an AI task from code — start an agent session, send it a
// task, read the outcome, and close the session.
//
// The flow:
//  1. create the session (Mode "ai") and wait until its browser is ready;
//  2. send the task with a fresh idempotency key, printing live progress;
//  3. branch on the result's Kind — and, if the agent stopped before a
//     purchase, a payment or an account deletion, approve it by sending the
//     next message with the approvals;
//  4. close the session with defer, whatever happened.
//
// Run with:
//
//	DRIFTSTACK_API_KEY=ds_live_... DRIFTSTACK_PROXY_ID=<proxy id> go run ./examples/agent_chat
//
// Every agent session goes out through one of your saved proxies, so
// DRIFTSTACK_PROXY_ID is required. Leave it unset once to have the example list
// the ones you have (listing needs a key with the account_owner scope).
//
// Optional:
//
//	DRIFTSTACK_BYOK_ANTHROPIC_API_KEY=sk-ant-...  run the AI on your own Anthropic key
//	DRIFTSTACK_TASK='Open https://example.com and tell me the main heading.'
//	DRIFTSTACK_APPROVE_ACTIONS=yes                approve a purchase / payment /
//	                                              account deletion the agent stops on
//
// Deployments without an AI provider reject these calls with
// FeatureUnavailableError (exit code 2); a temporary AI outage (code
// "ai_provider_unavailable") exits 1.
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	driftstack "github.com/driftstackdev/driftstack-go"
)

const defaultTask = "Open https://example.com and tell me the main heading on the page."

func main() {
	os.Exit(run())
}

func run() int {
	apiKey := os.Getenv("DRIFTSTACK_API_KEY")
	if apiKey == "" {
		fmt.Fprintln(os.Stderr, "DRIFTSTACK_API_KEY not set")
		return 1
	}
	// Your own Anthropic key, optional. Empty means "none": the SDK sends the
	// x-byok-anthropic-api-key header only for a non-empty key.
	byokKey := os.Getenv("DRIFTSTACK_BYOK_ANTHROPIC_API_KEY")
	// Ask for what you want back ("…and tell me …"): a task that asks for
	// information comes back with an Answer. Put the start URL in the task.
	task := os.Getenv("DRIFTSTACK_TASK")
	if task == "" {
		task = defaultTask
	}
	approveActions := os.Getenv("DRIFTSTACK_APPROVE_ACTIONS") == "yes"

	client := driftstack.New(apiKey)
	ctx := context.Background()

	// The saved proxy this session goes out through (an id from
	// client.Egress.ListProxies). Required: a session is never created without one.
	proxyID := os.Getenv("DRIFTSTACK_PROXY_ID")
	if proxyID == "" {
		fmt.Fprintln(os.Stderr, "Set DRIFTSTACK_PROXY_ID to one of your saved proxies:")
		saved, err := client.Egress.ListProxies(ctx)
		var forbidden *driftstack.ForbiddenError
		if errors.As(err, &forbidden) {
			// A read + write key may create sessions but not list proxies.
			fmt.Fprintln(os.Stderr, "  (listing them needs a key with the account_owner scope: run GET /v1/account/me/proxies with one, or this example with one once)")
			return 1
		}
		if err != nil {
			return reportError(err)
		}
		// A team member's narrow row (NarrowedBy "team_member", or empty on a
		// MemberView row) cannot carry a session: the create refuses it with 403.
		usable := 0
		for _, p := range saved.Data {
			if p.MemberView && p.NarrowedBy != "key_scope" {
				continue
			}
			usable++
			fmt.Fprintf(os.Stderr, "  %s  %s\n", p.ID, p.Label)
		}
		if usable == 0 && len(saved.Data) > 0 {
			fmt.Fprintln(os.Stderr, "  (none of these can carry a session: a team member's view of the team's proxies)")
		}
		if len(saved.Data) == 0 {
			fmt.Fprintln(os.Stderr, "  (none saved yet: save one with client.Egress.CreateProxy, or add one in the desktop app and test it)")
		}
		return 1
	}

	session, err := client.AgentSessions.Create(ctx, &driftstack.CreateAgentSessionRequest{
		Mode:        "ai",
		ProxyID:     proxyID,
		TokenBudget: 100_000,
	}, &driftstack.CreateOptions{IdempotencyKey: newKey(), ByokAPIKey: byokKey})
	if err != nil {
		return reportError(err)
	}
	sessionID := session.ID
	fmt.Printf("Created agent session %s\n", sessionID)
	// Always close: an open session keeps counting toward your plan's limit.
	defer func() {
		if err := client.AgentSessions.Close(ctx, sessionID); err != nil {
			fmt.Fprintf(os.Stderr, "Could not close the session: %v\n", err)
			return
		}
		fmt.Println("Closed.")
	}()

	// A runaway task is stopped after ten minutes; Message then returns Kind "stopped".
	stopTimer := time.AfterFunc(10*time.Minute, func() {
		_, _ = client.AgentSessions.Stop(ctx, sessionID)
	})
	defer stopTimer.Stop()

	ready, err := waitUntilReady(ctx, client, session)
	if err != nil {
		return reportError(err)
	}
	if ready.Status != "active" {
		reason := "none"
		if ready.ClosedReason != nil {
			reason = *ready.ClosedReason
		}
		fmt.Fprintf(os.Stderr, "The session did not start: status=%s closed_reason=%s\n", ready.Status, reason)
		return 1
	}

	send := func(text string, approvals []driftstack.ConsequentialActionApproval) (*driftstack.AgentMessageResponse, error) {
		return client.AgentSessions.Message(ctx, sessionID, text, &driftstack.MessageOptions{
			ByokAPIKey: byokKey,
			// One key per logical turn. Reuse a key only to retry the same
			// turn after the connection dropped with no response.
			IdempotencyKey:              newKey(),
			ApproveConsequentialActions: approvals,
			OnStep: func(step driftstack.AgentStepEvent) {
				fmt.Printf("  step %d: %s\n", step.Index+1, step.Result.Kind)
			},
			OnEvent: func(name string, data json.RawMessage) {
				// The set of event names is open: ignore the ones you do not use.
				if name != "step_start" {
					return
				}
				var start struct {
					Label string `json:"label"`
				}
				if json.Unmarshal(data, &start) == nil && start.Label != "" {
					fmt.Printf("  … %s\n", start.Label)
				}
			},
		})
	}

	fmt.Printf("→ %s\n", task)
	resp, err := send(task, nil)
	if err != nil {
		return reportError(err)
	}
	results, err := resp.ParsedResults()
	if err != nil {
		return reportError(err)
	}

	// Whether the agent stops before a purchase, a payment or an account
	// deletion depends on the account's purchase_check_mode: "always" stops
	// before every one it recognises; "smart" lets through only a one-off
	// purchase or payment you asked for with the amount named (deletions,
	// subscriptions, anything recurring, another currency or a higher amount
	// still stop); "never" does not stop to ask (past a per-task limit on such
	// steps the turn ends with a failed step). When it does stop, approve by
	// sending the very next message with the approvals.
	var pending []driftstack.ConsequentialActionApproval
	for _, r := range results {
		if r.Kind == "confirmation_required" {
			pending = append(pending, driftstack.ApprovalFor(r))
		}
	}
	if resp.Kind == "plan-executed" && len(pending) > 0 && approveActions {
		fmt.Println("Approving and continuing…")
		if resp, err = send(task, pending); err != nil {
			return reportError(err)
		}
		if results, err = resp.ParsedResults(); err != nil {
			return reportError(err)
		}
	}
	printOutcome(resp, results)
	return 0
}

// waitUntilReady polls until the session's browser is ready (or two minutes pass).
func waitUntilReady(ctx context.Context, client *driftstack.Client, session *driftstack.AgentSession) (*driftstack.AgentSession, error) {
	deadline := time.Now().Add(2 * time.Minute)
	// Status reads "active" from the start; IsReady says when the browser can work.
	for !session.IsReady() && session.Status != "closed" && time.Now().Before(deadline) {
		time.Sleep(2 * time.Second)
		next, err := client.AgentSessions.Get(ctx, session.ID)
		if err != nil {
			return nil, err
		}
		session = next
	}
	return session, nil
}

func printOutcome(resp *driftstack.AgentMessageResponse, results []driftstack.AgentIntentResult) {
	switch resp.Kind {
	case "plan-executed":
		for _, r := range results {
			switch r.Kind {
			case "success":
				// A Warning means the step worked and there is something worth
				// knowing, such as the site answering a navigation with 404 or 403.
				mark := "✓"
				if r.Warning != nil {
					mark = "⚠"
				}
				fmt.Printf("  %s %s\n", mark, r.Summary)
			case "failure":
				// Treat a category you do not recognise as "unknown". Never
				// replay a step whose Retryable is false without checking first.
				category := "unknown"
				if r.Diagnosis != nil {
					category = r.Diagnosis.Category
				}
				fmt.Printf("  ✗ %s (%s)\n", r.Reason, category)
			case "confirmation_required":
				fmt.Printf("  ⏸ waiting for approval: %s (%q)\n", r.Category, r.MatchedText)
			default:
				fmt.Printf("  ? %s\n", r.Kind)
			}
		}
		if resp.Answer != "" {
			fmt.Printf("Answer: %s\n", resp.Answer)
		} else if resp.AnswerUnavailable != "" {
			// A turn can run cleanly and still have no Answer — the steps ran,
			// the page could not be read back. Without this branch an
			// unattended job prints its steps and then nothing, which reads
			// exactly like an answer nobody bothered to look at.
			fmt.Printf("No answer: %s\n", resp.AnswerUnavailable)
		}
		// OK alone does not mean finished: a Notice says why the task is not
		// done yet (send "continue" as the next message when it asks for that).
		// NoticeReason is the one word an unattended job switches on; the
		// sentence is what a person reads. A reason this example has never
		// heard of still shows its sentence.
		if resp.Notice != "" {
			reason := resp.NoticeReason
			if reason == "" {
				reason = "no reason given"
			}
			fmt.Printf("Not finished (%s): %s\n", reason, resp.Notice)
		}
		if resp.OK && resp.Notice == "" {
			fmt.Println("Done.")
		} else {
			fmt.Println("The task did not finish.")
		}
	case "clarify":
		fmt.Printf("The agent asks: %s (reply with another message)\n", resp.ClarifyingQuestion)
	case "refuse":
		fmt.Printf("Refused: %s\n", resp.RefuseReason)
	case "stopped":
		fmt.Printf("Stopped: %s\n", resp.Notice)
	case "logged-manual":
		fmt.Println("Recorded without running (manual mode).")
	default:
		// A kind newer than this example: log it rather than fail.
		fmt.Printf("Unrecognised result kind %q\n", resp.Kind)
	}
}

// reportError maps the AI-specific errors to a message and an exit code.
func reportError(err error) int {
	var forbidden *driftstack.ForbiddenError
	var rateLimit *driftstack.RateLimitError
	var conflict *driftstack.ConflictError
	var unavailable *driftstack.FeatureUnavailableError
	switch {
	case errors.As(err, &unavailable) && unavailable.Problem["code"] == "ai_provider_unavailable":
		// Temporary: nothing ran, and the key you sent keeps this answer.
		wait, _ := unavailable.Problem["retry_after_seconds"].(float64)
		fmt.Fprintf(os.Stderr, "The AI service is temporarily unavailable, so nothing ran. Wait %.0fs, then send again with a new idempotency key.\n", wait)
		return 1
	case errors.Is(err, driftstack.ErrProxyRequired):
		fmt.Fprintf(os.Stderr, "%v Set DRIFTSTACK_PROXY_ID to the id of one of your saved proxies.\n", err)
		return 1
	case errors.Is(err, driftstack.ErrFeatureUnavailable):
		fmt.Fprintf(os.Stderr, "AI tasks are unavailable on this deployment: %v\nUse a deployment with bundled Anthropic access or provide a valid BYOK Anthropic key.\n", err)
		return 2
	case errors.As(err, &forbidden) && forbidden.RequiresOwnKey():
		fmt.Fprintf(os.Stderr, "%s runs only on your own Anthropic key: set DRIFTSTACK_BYOK_ANTHROPIC_API_KEY or pick another model.\n", forbidden.Model())
	case errors.Is(err, driftstack.ErrByokAnthropicRequired),
		errors.Is(err, driftstack.ErrBundledLlmConsentRequired),
		errors.Is(err, driftstack.ErrBundledLlmBudgetExhausted):
		fmt.Fprintf(os.Stderr, "No AI key or budget is available: %v\n", err)
	case errors.As(err, &rateLimit):
		fmt.Fprintf(os.Stderr, "Too many requests or AI tasks at once. Wait %ds, then send again with a new idempotency key.\n", rateLimit.RetryAfterSeconds)
	case errors.Is(err, driftstack.ErrConcurrencyLimit):
		fmt.Fprintf(os.Stderr, "Concurrency limit reached: %v\n", err)
	case errors.As(err, &conflict) && conflict.TurnInProgress():
		fmt.Fprintln(os.Stderr, "Another message is still running on this session.")
	case errors.As(err, &conflict) && conflict.SessionStatus() != "":
		fmt.Fprintf(os.Stderr, "The session is %s; start a new one.\n", conflict.SessionStatus())
	default:
		fmt.Fprintf(os.Stderr, "Request failed: %v\n", err)
	}
	return 1
}

// newKey returns a random idempotency key.
func newKey() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b[:])
}
