package driftstack

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"
	"time"
)

// AgentSessionsResource provides typed access to /v1/agent-sessions
// and its control subresources. An agent session is a browser the AI drives
// for you: Create one, send it a task with Message, read the outcome, and
// Close it.
//
// Availability depends on the deployment's agent-runtime configuration.
// Unsupported deployments return a typed FeatureUnavailable error.
type AgentSessionsResource struct {
	client *Client
}

// LiveKitInfo is the live-video join info returned on session-create
// (when live video is available) and by the dedicated
// POST /v1/agent-sessions/:id/livekit-token endpoint (LivekitToken). Use
// with the official livekit-server-sdk-go consumer side.
//
// Token TTL is 24h; the token expires at ExpiresAt. Room name is always
// the agent_session id.
type LiveKitInfo struct {
	WSURL               string `json:"ws_url"`
	Room                string `json:"room"`
	Token               string `json:"token"`
	ParticipantIdentity string `json:"participant_identity"`
	ExpiresAt           string `json:"expires_at"`
}

// AgentSessionHistory is how much room an agent session's live history (what
// the agent works from) has. It holds at most EntriesMax entries (and 1 MiB);
// when a call does not fit, the oldest entries are dropped from it (the first
// task is kept) and the session goes on. Counts and one boolean; never a size
// and never an entry.
type AgentSessionHistory struct {
	// EntriesUsed is how many entries the live history holds. Once older
	// entries have been dropped (EntriesDropped), it is less than
	// TranscriptLength, which counts every entry ever written.
	EntriesUsed int `json:"entries_used"`
	// EntriesMax is the most entries a session's live history holds (256).
	EntriesMax int `json:"entries_max"`
	// EntriesLeft is EntriesMax less EntriesUsed, never below 0: the room
	// before older entries are next dropped. A RunSteps call needs 1 free
	// entry, a note in manual mode 1, and an AI Message 3. When a call does
	// not fit, the oldest entries are dropped (the first task and the newest
	// entries are kept) and the session goes on. The session is closed with
	// ClosedReason "transcript-limit" only when one call needs more room than
	// that leaves, or when it has already dropped the most entries it can
	// (4,096).
	EntriesLeft int `json:"entries_left"`
	// NearlyFull is true when fewer than 32 entries are left, or when the
	// history is close to its size limit (a session with long entries can
	// reach that first). The next calls will drop the oldest entries from the
	// live history (the first task is kept) and the session goes on; you need
	// do nothing.
	NearlyFull bool `json:"nearly_full"`
	// EntriesDropped is how many of the oldest entries have been dropped from
	// the live history so the session could go on (0 until the first time it
	// was full). They are not lost: Transcript still returns them under their
	// own numbers. The agent no longer works from them, except the first task,
	// which is always kept. Nil from servers that close a full session
	// instead.
	EntriesDropped *int `json:"entries_dropped,omitempty"`
}

// AgentResponseWarning is a non-fatal warning beside a result: Warning on a
// Message or RunSteps answer ("history_nearly_full": the answer's
// Session.History.NearlyFull is true), and ConflictError.Warning for a session
// closed because its history could not take a call ("history_full"). Code is
// an open set: match the
// codes you know and show Message for any other.
type AgentResponseWarning struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// AgentSessionTimings is AgentSession.Timings: how the session's start was
// spent, so a caller can tell the time on its own side from the time on ours.
// Timestamps are ISO-8601; durations are whole milliseconds counted from
// RequestedAt.
type AgentSessionTimings struct {
	// RequestedAt is when the server accepted the create request (equals
	// CreatedAt).
	RequestedAt string `json:"requested_at"`
	// AllocatedAt is when the session was picked up and its browser began
	// starting; time spent waiting for a place counts before this. Nil until
	// then, and on a session that was never picked up.
	AllocatedAt *string `json:"allocated_at"`
	// DeviceReadyAt is when the session's browser was reported ready (the
	// same instant as ReadyAt). Nil until then, and on a session that failed
	// to start.
	DeviceReadyAt *string `json:"device_ready_at"`
	// AllocationMs is the milliseconds from RequestedAt to AllocatedAt; nil
	// while AllocatedAt is nil.
	AllocationMs *int `json:"allocation_ms"`
	// ReadyMs is the milliseconds from RequestedAt to DeviceReadyAt; nil while
	// DeviceReadyAt is nil. ReadyMs - AllocationMs is the time spent starting
	// the browser.
	ReadyMs *int `json:"ready_ms"`
}

// AgentSession is the read envelope returned by Create / Get / and as
// the .Session field of every Message response.
type AgentSession struct {
	ID                  string  `json:"id"`
	AccountID           string  `json:"account_id"`
	DriftstackSessionID *string `json:"driftstack_session_id"`
	Status              string  `json:"status"`
	ClosedReason        *string `json:"closed_reason"`
	// ClosedReasonDetail is ClosedReason as one plain sentence you can show a
	// person; nil while the session has not ended (and on older servers). A
	// closed session whose reason has no sentence of its own gets a generic
	// one. The wording may change: branch on ClosedReason, show this.
	ClosedReasonDetail *string `json:"closed_reason_detail,omitempty"`
	// CustomerCloseReason is the reason your own DELETE stated when it closed
	// the session (user_stop, new_chat, opened_other_chat, chat_deleted,
	// signed_out, switched_account, app_quit); nil while it runs, when it ended
	// another way, when no reason was stated, and on older servers. Read a value
	// you do not recognise as nil.
	CustomerCloseReason *string `json:"customer_close_reason,omitempty"`
	// CloseConditions lists the conditions this server's Close can
	// close under; "only_if_stale" when CloseOptions.OnlyIfStale is honoured.
	// Nil on older servers, which ignore that option and close anyway.
	CloseConditions    []string `json:"close_conditions,omitempty"`
	ProvisioningDetail *string  `json:"provisioning_detail,omitempty"`
	// Ready is whether the session's browser has finished starting: true once
	// the session has reported it ready. Status reads "active" from
	// the moment the session is created, before that. Wait for IsReady before
	// sending the first message (a message sent earlier waits, then may be
	// refused with SessionNotReadyError). A VPN session can take longer to
	// become ready. A session that closes while Ready is false failed to start;
	// ClosedReason says why. nil when an older server does not send it — that
	// server does not hold messages either, so IsReady reads nil as ready.
	Ready *bool `json:"ready,omitempty"`
	// ReadyAt is when the session reported its browser ready (ISO-8601); nil
	// until then, on a session that never became ready, on one that never
	// reports, and from an older server.
	ReadyAt *string `json:"ready_at,omitempty"`
	// Timings says how the session's start was spent, from timestamps the
	// server records on its own clock; nil from an older server.
	Timings              *AgentSessionTimings `json:"timings,omitempty"`
	TokenBudgetTotal     int                  `json:"token_budget_total"`
	TokenBudgetRemaining int                  `json:"token_budget_remaining"`
	// TranscriptLength is how many entries the session has written in all,
	// including entries since dropped from its live history
	// (History.EntriesDropped): it never goes down. The newest entry is number
	// TranscriptLength-1 on Transcript.
	TranscriptLength int `json:"transcript_length"`
	// History is how much room the session's live history has; nil on a closed
	// session, in the rows of List (use Get), when the server cannot count the
	// history, and from an older server. On the Session of a Message or
	// RunSteps answer it already counts
	// that call's own entries.
	History *AgentSessionHistory `json:"history,omitempty"`
	// ClosedAt is the ISO-8601 time the session left "active"; nil while
	// active. Distinct from UpdatedAt, which moves on every message.
	ClosedAt *string `json:"closed_at"`
	// CreatedByUserID is the team member who created the session; nil when
	// the API key is not tied to one.
	CreatedByUserID *string `json:"created_by_user_id"`
	// Mode is how the session is driven: "ai" (the default) for a session
	// your program runs. "manual" and "pair" sessions are driven by a person
	// in the Driftstack desktop app.
	Mode string `json:"mode"`
	// Model is the Claude model the AI runs for this session (set at create;
	// defaults to "claude-sonnet-5-5").
	Model string `json:"model"`
	// TurnModel is the model that ran this session's latest AI turn, for
	// example "claude-sonnet-5" or "gpt-5.6-luna". It can differ from Model,
	// which is the Claude model the session was created with: a session on the
	// standard model has its turns run by that model. Nil until the session's
	// first AI turn has used the model, and from older servers.
	TurnModel *string `json:"turn_model,omitempty"`
	// TurnProvider is the provider of the model that ran this session's latest
	// AI turn: "anthropic" or "openai". Nil exactly when TurnModel is nil. New
	// values may be added. Nil from older servers.
	TurnProvider *string `json:"turn_provider,omitempty"`
	// StopOnExitIPChange is whether the session stops when its exit IP
	// changes (set at create; default false).
	StopOnExitIPChange bool `json:"stop_on_exit_ip_change"`
	// TypingSpeedMultiplier is the typing speed this session types at, fixed
	// when it started (1 natural, 3 the slowest). Nil when the phone it runs
	// on did not take the profile's typing-speed setting, or the server has
	// none; then TypingSpeedNote says why, when the profile asked for slower.
	TypingSpeedMultiplier *float64 `json:"typing_speed_multiplier,omitempty"`
	TypingSpeedNote       string   `json:"typing_speed_note,omitempty"`
	// NetworkDetail says whether the create asked for this session's network
	// request detail (CreateAgentSessionRequest.NetworkDetail), whether it is
	// served, and why not. Set on Get and on the Create answer only; nil on
	// list rows, other calls' answers and from older servers.
	NetworkDetail *AgentSessionNetworkDetail `json:"network_detail,omitempty"`
	// IdleTimeoutSeconds is the idle timeout chosen at create with
	// CreateAgentSessionRequest.IdleTimeoutSeconds, in seconds. Nil when the
	// session uses its mode's default.
	IdleTimeoutSeconds *int `json:"idle_timeout_seconds,omitempty"`
	// ProfileID — the saved profile this session runs ("prof_…"), or nil for
	// a session with no profile. Lets a second computer show a profile as
	// running. Absent from older servers.
	ProfileID *string `json:"profile_id"`
	// Archetype — the device profile this session runs (an id from
	// client.Archetypes), fixed for the session's lifetime. Nil on a session
	// created before the server recorded it, and from older servers.
	Archetype *string `json:"archetype,omitempty"`
	// ArchetypeSource — where that device came from: "explicit" (the create's
	// Archetype), "profile" (the profile it runs) or "random" (the create named
	// neither, so the session runs as a fresh visitor on a random current
	// iPhone the plan includes; drawn once at create, never changed). Nil on a
	// session created before the server recorded it, and from older servers.
	ArchetypeSource *string `json:"archetype_source,omitempty"`
	// ResumedFrom is the ended session this one was reopened from (Reopen),
	// or nil for a session that was created. An id only: a reopened session
	// has the ended one's configuration and none of its history. Nil from
	// older servers.
	ResumedFrom *string `json:"resumed_from,omitempty"`
	// Region is the region the machine this session is or was placed on is
	// listed in now (its current stored region label, not a value stored with
	// the session): "us", "eu", or "unk" when the session is not placed yet
	// or its region is not known.
	// Says nothing else about the machine. Only on your own session answers
	// (Create, Reopen, Get, each row of List), and only where the deployment
	// has it on for your account; nil otherwise and from older servers. Read a
	// value you do not recognise as "unk".
	Region *string `json:"region,omitempty"`
	// PairModeState is nil unless the session is a desktop-app "pair"
	// session, where it says whether a person has taken over from the AI.
	//
	// Deprecated: not part of the public API — it describes the desktop
	// app's takeover state, and a program's own sessions are "ai". It may be
	// removed in a later release.
	PairModeState map[string]any `json:"pair_mode_state,omitempty"`
	CreatedAt     string         `json:"created_at"`
	UpdatedAt     string         `json:"updated_at"`
	// LiveKit is the live-video join info, returned on create when live video
	// is available for the session; nil otherwise. Mint one at any time with
	// LivekitToken.
	LiveKit *LiveKitInfo `json:"livekit,omitempty"`
	// Liveness says whether the browser behind this session is still
	// reporting in. Distinct from Status, which stays "active" until close
	// even if the browser has stopped. nil when nothing has been reported —
	// treat nil as "unknown", never "dead".
	Liveness *SessionLiveness `json:"liveness,omitempty"`
	// CapabilityReport is the latest report of what this live session can
	// do; nil when no report has arrived.
	CapabilityReport *AgentSessionCapabilityReport `json:"capability_report,omitempty"`
	// ProxyID is the id of the account proxy this session's traffic goes out
	// through: the create's proxy_id, or the one a successful
	// POST /v1/agent-sessions/{id}/egress moved it to — never what a profile
	// has been set to use since. Every agent session created since proxy_id
	// became required has one; nil only on an older session created without a
	// proxy of yours, and when an older server does not send the field.
	ProxyID *string `json:"proxy_id,omitempty"`
	// UploadMaxFileBytes is the largest file, in bytes, one upload to this
	// session can carry right now. Each session takes a file up to its own size,
	// so this can be smaller than the 64 MiB per-file maximum. Set by Get while
	// the session is running and has reported it; nil means not known.
	UploadMaxFileBytes *int64 `json:"upload_max_file_bytes,omitempty"`
	// Viewport is the phone's page viewport for this session in the phone's
	// CSS pixels (window.innerWidth x window.innerHeight, for example 402 x 714):
	// the coordinate space taps and clicks on the live screen are given in. Fixed
	// for the session's lifetime; each side is a whole number from 1 to 4096.
	// Set only by Get; nil until it is known (normally as the session starts),
	// after the session has ended, and from an older server.
	Viewport *AgentSessionViewport `json:"viewport,omitempty"`
	// The structured reason a session degraded or failed. nil when nothing has
	// gone wrong. Carries Severity, CustomerActionable and Retryable, which is
	// what a caller needs to decide whether to surface the failure to a human or
	// simply try again — none of which was reachable from Go before.
	ErrorEvent *AgentSessionErrorEvent `json:"error_event,omitempty"`
	// Humanize (B-3589) — only on the create answer, and only where the
	// deployment offers human-like timing and the create asked for it. Nil on
	// every other answer and from older servers.
	Humanize *AgentSessionHumanize `json:"humanize,omitempty"`
}

// AgentSessionHumanize says whether human-like timing was asked for and
// applied: Requested is true for a create that sent humanize: true; Applied is
// true when the phone the session runs on applies it; Note says why not when it
// was asked for and not applied (the session then runs with its usual timing).
type AgentSessionHumanize struct {
	Requested bool    `json:"requested"`
	Applied   bool    `json:"applied"`
	Note      *string `json:"note,omitempty"`
}

// IsReady reports whether the session's browser has finished starting: Ready,
// or true when the server did not say (an older server, which does not hold
// messages for a session that is still starting).
func (s *AgentSession) IsReady() bool {
	return s.Ready == nil || *s.Ready
}

// AgentSessionCapabilityReport is the latest report of what a session can do.
// Pointer fields are the ones the API models as nullable: nil means "not
// reported", which is distinct from a zero value.
type AgentSessionCapabilityReport struct {
	Timestamp            string `json:"timestamp"`
	ManualInputAvailable *bool  `json:"manual_input_available"`
	// "provisioning" | "live" | "blank" | "failed", or nil when unreported.
	StreamingState *string `json:"streaming_state"`
	// "live" | "dead_proxy" | "default_connection_down", or nil when
	// unreported. "default_connection_down" appears only on a session created
	// before proxy_id became required, with no proxy of its own: the
	// connection Driftstack provided then stopped. Every agent session now runs
	// through one of your proxies.
	EgressState *string `json:"egress_state"`
	// "socks5" | "openvpn" | "wireguard".
	ProxyKind         string `json:"proxy_kind"`
	ProxyUDPSupported bool   `json:"proxy_udp_supported"`
	// "h2-only" | "h2-and-h3".
	TransportModeRequested string `json:"transport_mode_requested"`
	TransportModeActive    string `json:"transport_mode_active"`
	SafeguardsPassed       bool   `json:"safeguards_passed"`
	// The live exit identity this session's traffic leaves through, and the
	// IPs its WebRTC candidates surface. Pointer/slice fields are nil when NOT
	// OBSERVED (not reported yet), distinct from a zero value.
	ExitIP             *string  `json:"exit_ip"`
	ExitCountry        *string  `json:"exit_country"`
	ExitTimezone       *string  `json:"exit_timezone"`
	WebRTCCandidateIPs []string `json:"webrtc_candidate_ips"`
	ObservedAt         *string  `json:"observed_at"`
}

// AgentSessionViewport is AgentSession.Viewport: width and height in the
// phone's CSS pixels, each a whole number from 1 to 4096.
type AgentSessionViewport struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

// AgentSessionErrorEvent is the structured failure report for a session.
//
// Severity is "info" | "warn" | "error" | "fatal". CustomerActionable says
// whether a human can do anything about it; Retryable says whether the same
// call is worth repeating. Detail is nil when the server has nothing to add
// beyond Summary.
type AgentSessionErrorEvent struct {
	Timestamp          string  `json:"timestamp"`
	Code               string  `json:"code"`
	Severity           string  `json:"severity"`
	Summary            string  `json:"summary"`
	Detail             *string `json:"detail"`
	CustomerActionable bool    `json:"customer_actionable"`
	Retryable          bool    `json:"retryable"`
}

// SessionLiveness is the reported liveness of the browser behind an agent
// session. State is its latest state ("active" | "provisioning" | "idle" |
// "terminating") or nil when the server reports null (seen but no live state).
// Fresh is whether that report is recent enough to trust.
type SessionLiveness struct {
	State *string `json:"state"`
	Fresh bool    `json:"fresh"`
}

// AgentSessionNetworkDetail is the network_detail echo on an agent session.
// Reason is nil when Served is true; otherwise "not_requested",
// "mode_off" (the deployment is not recording request detail for this
// session) or "not_recorded" (asked, but the browser has sent no request
// detail yet).
type AgentSessionNetworkDetail struct {
	Requested bool    `json:"requested"`
	Served    bool    `json:"served"`
	Reason    *string `json:"reason"`
}

// CreateAgentSessionRequest is the optional body for Create.
type CreateAgentSessionRequest struct {
	DriftstackSessionID string `json:"driftstack_session_id,omitempty"`
	// TokenBudget is the tokens the AI may spend over the whole session.
	// Zero omits it (default 500,000 on your own Anthropic key, 100,000 on
	// Driftstack's included AI; at most 10,000,000). Count about 25,000 per
	// turn on a complex page: a 10-page form wizard needs roughly 750,000.
	// AddTokens gives a running session more. When it runs out the session
	// closes with ClosedReason "budget-exhausted".
	TokenBudget int `json:"token_budget,omitempty"`
	// Mode is how the session is driven. Empty string
	// omits the field on the wire so the server applies its default
	// ('ai': the AI plans and runs each message). "manual" records messages
	// for a person driving the browser; "pair" lets a person take over.
	Mode string `json:"mode,omitempty"`
	// Model is the Claude model named for the session. Empty string omits the
	// field: the session's model then reads "claude-sonnet-5-5" and the server
	// applies the account's standard model (see the create request).
	// Valid: "claude-sonnet-5-5" | "claude-haiku-5-5" | "claude-fable-5-1" |
	// "claude-opus-5-5" | "claude-opus-5" | "claude-sonnet-5" |
	// "claude-opus-4-8" | "claude-opus-4-7" | "claude-sonnet-4-6" |
	// "claude-haiku-4-5". Opus models and Claude Fable
	// 5.1 run only on your own Anthropic key: when the session would run on
	// Driftstack's included AI, Create returns a 403 *ForbiddenError whose
	// RequiresOwnKey() is true.
	Model string `json:"model,omitempty"`
	// Archetype is the device profile to run: an id from client.Archetypes.List.
	// Empty string omits it: the session runs the profile's device when
	// ProfileID names one, else a random current iPhone your plan includes
	// (ArchetypeSource "random" on the session), different from one session to
	// the next. An id your plan does not include is refused with a 403
	// (device_not_on_plan). An explicit value wins over the profile's.
	Archetype string `json:"archetype,omitempty"`
	// Attach a saved profile (persistent browser identity) so the session
	// resumes its stored state + saves back on end. Must be an owned profile id
	// (unknown/not-owned → 404); a profile can have one live session at a time
	// (409 *ProfileInUseError otherwise), and a profile whose device is not
	// offered right now is refused (409 *DeviceUnavailableError). Empty string
	// omits it (stateless session).
	ProfileID string `json:"profile_id,omitempty"`
	// REQUIRED. The id of one of your saved proxies (client.Egress.ListProxies
	// lists them; it needs a key with the account_owner scope): every session's
	// traffic goes out through a proxy you chose. Left empty, the create is
	// refused with a 422 *ProxyRequiredError and nothing is created. Must be an
	// owned proxy id (a team admin may also use one saved on their own account;
	// unknown/not-owned → 404).
	// The proxy is tested before launch (422 *ProxyValidationFailedError when
	// it fails).
	ProxyID string `json:"proxy_id,omitempty"`
	// SkipProxyProbe skips the pre-launch proxy test for this launch only —
	// for a proxy you know works but the test reports as unreachable.
	SkipProxyProbe bool `json:"skip_proxy_probe,omitempty"`
	// ContinueFromAgentSessionID carries a CLOSED session's conversation into
	// the new one, so the agent still has it. Unknown or not owned → 404; not
	// closed yet → 409. Empty string omits it.
	ContinueFromAgentSessionID string `json:"continue_from_agent_session_id,omitempty"`
	// A start page for the browser. Must be an absolute http(s) URL; file:,
	// javascript:, data: schemes are rejected (400). For an AI task, also put
	// the URL in your message. Empty string omits it.
	InitialURL string `json:"initial_url,omitempty"`
	// Explicit geolocation override. By default the device's
	// navigator.geolocation derives from the proxy exit IP (coherent with the
	// session's apparent network location) — omit this for most sessions.
	// Supply it only when you know the proxy's true physical location better
	// than IP geolocation; coordinates diverging from the exit country make
	// the fingerprint internally inconsistent (a detection signal).
	// Explicit geolocation is not applied yet; the session uses the proxy exit location.
	Geolocation *SessionGeolocation `json:"geolocation,omitempty"`
	// End the session if its exit IP changes mid-run. When true, the first
	// exit IP seen for the session is remembered and the session stops the
	// moment a later report shows a different one (ClosedReason
	// "exit_ip_changed"). Omit (false) → default.
	StopOnExitIPChange bool `json:"stop_on_exit_ip_change,omitempty"`
	// NetworkDetail asks for this session's network request detail (headers,
	// timing, sizes and redirects of each request in its network log). Omit
	// (false) → not asked. Where the deployment does not offer request detail,
	// true is refused with a 400 (code "network_detail_not_offered") and
	// nothing is created. AgentSession.NetworkDetail says whether it is served.
	NetworkDetail bool `json:"network_detail,omitempty"`
	// IdleTimeoutSeconds sets a shorter idle timeout for this session, in
	// whole seconds: it closes (ClosedReason "idle_timeout") after this long
	// with nothing reaching its browser, instead of its mode's default (about
	// 5 minutes for "ai" and "pair", 30 minutes for "manual"). From 120 up to
	// that default: it can only shorten it. What counts: a step being sent or
	// ending (each step of RunSteps, each step an AI turn runs), a paused
	// session resuming, and live-view or manual input; reading the session (Get, List, the transcript stream)
	// does not. The clock starts when the session is created, not when it is
	// ready. A server that has it switched off (or that predates it)
	// ignores it, as it ignores any field it does not know, and names it in
	// the x-driftstack-unknown-fields response header; the session uses the
	// default idle timeout. Nil sends none.
	IdleTimeoutSeconds *int `json:"idle_timeout_seconds,omitempty"`
}

// SessionGeolocation is the explicit per-session geolocation override.
// Latitude -90..90, Longitude -180..180; Accuracy is meters (nil → device
// default).
type SessionGeolocation struct {
	Latitude  float64  `json:"latitude"`
	Longitude float64  `json:"longitude"`
	Accuracy  *float64 `json:"accuracy,omitempty"`
}

// AgentUsage is the per-turn usage/cost block attached by the server on
// every Claude-backed message response (DecomposerKind == "claude");
// deterministic turns set DecomposerKind == "deterministic" with the
// token/cost fields absent (nil). Surface it as a
// "$0.0023 · 145 tok · <model>" badge; render "—" when the pointer
// fields are nil. Mirrors the TS SDK's AgentUsage field-for-field.
//
// AnthropicInputTokens is the prompt size (uncached + cache write +
// cache read) of ONE call, the one that made the turn's first plan; it
// is not the turn. The Turn* fields
// add up every model call of the turn (Claude turns only; nil on older
// servers). TurnBudgetDebitedTokens is what the turn took from the
// session's token_budget, the per-turn cost figure to read.
type AgentUsage struct {
	DecomposerKind          string  `json:"decomposer_kind"`
	AnthropicInputTokens    *int    `json:"anthropic_input_tokens,omitempty"`
	AnthropicOutputTokens   *int    `json:"anthropic_output_tokens,omitempty"`
	CostUSDCents            *int    `json:"cost_usd_cents,omitempty"`
	Model                   *string `json:"model,omitempty"`
	TurnModelCalls          *int    `json:"turn_model_calls,omitempty"`
	TurnInputTokens         *int    `json:"turn_input_tokens,omitempty"`
	TurnCacheReadTokens     *int    `json:"turn_cache_read_tokens,omitempty"`
	TurnCacheWriteTokens    *int    `json:"turn_cache_write_tokens,omitempty"`
	TurnOutputTokens        *int    `json:"turn_output_tokens,omitempty"`
	TurnBudgetDebitedTokens *int    `json:"turn_budget_debited_tokens,omitempty"`
}

// AgentMessageResponse is the discriminated turn-result. Branch on
// Kind: "plan-executed" (Intents + Results + OK populated),
// "clarify" (ClarifyingQuestion populated), "refuse"
// (RefuseReason populated), or "stopped" (the turn was stopped with
// Stop: Intents + Results are the steps that ran, Notice says how far it
// got, StoppedDuring what it was doing). A "manual"-mode session answers
// "logged-manual" with only Session set. Treat any other Kind as a result
// this SDK version does not know.
//
// On "plan-executed", Answer is what you asked for (when you asked for
// information), AnswerUnavailable says why there is none when one could not be
// produced, Notice, when set, says why the task is not finished yet, and
// NoticeReason says the same in one word you can switch on.
// OK is true when the last planned steps ran cleanly; it does not by itself
// mean the task is finished. It is false when a step failed (a tap that changed
// nothing on the page is a failed step, Diagnosis.Category "no_effect"), when a
// step is waiting for approval, and whenever NoticeReason is "no_progress" —
// the turn stopped because nothing was changing, so it did not succeed. A
// planned step that would have acted on the page but could not be sent is a
// failed step too (Diagnosis.Category "invalid_request"), and OK stays false
// after it unless a later step acts on the page: a screenshot, a read or a
// pause after it does not make up for it, so the last entry of Results can
// then be a success. OK is false, too, when the turn delivered nothing — no
// step that changed the page or scrolled it, no screenshot and no Answer —
// unless the message only asked to wait, and when an English message asks for
// more things to be done than distinct steps that changed the page ran: every
// entry of Results can then be a success, and there is no failed step to find
// — read Notice, or AnswerUnavailable when the answer asked for could not be
// read. Read typed steps with ParsedResults.
type AgentMessageResponse struct {
	Kind    string       `json:"kind"`
	Session AgentSession `json:"session"`
	// Warning is set only while this session's history is nearly full (Code
	// "history_nearly_full"; Session.History has the numbers). Nil otherwise,
	// and from an older server.
	Warning *AgentResponseWarning `json:"warning,omitempty"`
	// Intents are every step the turn attempted, in order, across every plan
	// it made. Read each step's outcome from Results, which carries the step it
	// ran; the two need not line up by index — Intents is longer when a plan
	// was abandoned part-way, because the steps that did not run have no
	// result. Decode them with ParsedIntents.
	Intents []json.RawMessage `json:"intents,omitempty"`
	// Results are every step that ran, in order. Decode them with
	// ParsedResults.
	Results            []json.RawMessage `json:"results,omitempty"`
	OK                 bool              `json:"ok,omitempty"`
	ClarifyingQuestion string            `json:"clarifying_question,omitempty"`
	// RefuseReason says why the message was refused. On a "refuse" no step was
	// planned or run and nothing on the page was read back; the session stays
	// active, and it is a normal answer, not an error. The turn is still
	// recorded: the refusal is added to the transcript, and the tokens used to
	// read the message are charged to the session's token budget like any
	// other turn (not when the AI was briefly unavailable or the session
	// stopped answering). It happens when the message asks for something the
	// Acceptable Use Policy does not allow (refused the same way every time),
	// when the AI declines it on its own judgement (which can vary: sending it
	// again, or rewording it to say plainly what to read or do, usually
	// works), or when the AI was briefly unavailable (send it again). No step
	// ran, so resending cannot repeat anything on the page, but each resend is
	// a new turn and is charged the same way; use a new idempotency key. When
	// the refusal was not the agent's choice,
	// NoticeReason says why in one word (see there).
	RefuseReason string `json:"refuse_reason,omitempty"`
	// Answer is the agent's answer to the question the turn asked, read back
	// from the page; empty when the turn only acted (navigate, tap,
	// screenshot) or no answer could be read.
	Answer string `json:"answer,omitempty"`
	// AnswerUnavailable says why there is no Answer, when the message asked
	// for information and none could be produced: one sentence, in plain
	// words. Never set together with Answer, and empty on a message that only
	// asked for actions. Open text: show it, do not match on it.
	AnswerUnavailable string `json:"answer_unavailable,omitempty"`
	// Notice is set on a "plan-executed" turn that ended before the task was
	// finished — it reached a limit on steps, time or budget, stopped rather
	// than repeat itself, or the session stopped answering automated steps —
	// or when the agent asked you something part-way through; when it asks for
	// "continue", send that as the next message. On a "stopped" turn it is one
	// sentence saying how far it got.
	Notice string `json:"notice,omitempty"`
	// NoticeReason is the same ending as Notice, in one word to switch on. Set
	// on a "plan-executed" turn whenever Notice is, and never without it:
	//
	//	"step_limit"     the task needs more steps than one message runs; send "continue"
	//	"time_limit"     the message was taking too long; send "continue"
	//	"budget_low"     too little of the session's AI budget is left; AddTokens first, then send "continue" (a message sent before is refused)
	//	"no_progress"    the page stopped changing and the next step would repeat; ask a person (OK is false)
	//	"repeated_step"  the next step would repeat an action that already ran; check, then "continue"
	//	"ai_unavailable" the next steps could not be worked out just now; send "continue" to try again
	//	"page_unreadable" the page could not be read to plan the next step; send "continue" to try again
	//	"session_unresponsive" this session stopped answering automated steps (the live view may still show the page); end the session and launch a new one ("continue" will not help)
	//	"question"       the agent asked you something part-way; Notice is the question, answer it
	//	"declined"       the agent stopped rather than carry on; a person should decide
	//
	// Five say the session is PAUSED, and nothing carries on until
	// it is resumed (Resume, or the live view's Resume button):
	//
	//	"challenge_solver_pending"   not sent: Driftstack does not solve checks; if you ever see it, treat it as a check that needs a person
	//	"challenge_customer_handoff" a verification check needs a person; solve it in the live view, resume, send "continue"
	//	"verification_email"         the site sent a code by email; enter it in the live view, resume, send "continue"
	//	"verification_sms"           the site sent a code by text message; the same
	//	"unexplained_pause"          the session is paused and no check is showing, or the reason could not be confirmed; open the live view, resume, send "continue"
	//
	// The set is OPEN: a turn can end a way this SDK version has never heard
	// of, so a default branch that shows Notice is required, not optional.
	// Empty on older servers.
	//
	// On a "refuse" turn NoticeReason is set only when the refusal was not the
	// agent's choice, and Notice is empty there (RefuseReason is the
	// sentence): "session_unresponsive" — this session stopped answering
	// automated steps (the live view may still show the page) before anything
	// was planned, so nothing was done with the message; end the session and
	// launch a new one. "budget_low" — too little of the session's token
	// budget is left for the message (nothing was charged); add the tokens
	// RefuseReason names, or start a new session. Empty on every other
	// refusal.
	NoticeReason string `json:"notice_reason,omitempty"`
	// OwnKeyFallbackReason is set only when the account's AI source is
	// automatic and this turn ran on your own Anthropic key instead of the
	// plan's AI credits, on a "plan-executed", "clarify", "refuse" or
	// "stopped" turn. It says why, in one word; your own key paid for the turn:
	//
	//	"no_credits"      the AI credits are used up
	//	"credits_pending" this period's AI credits are on their way
	//	"debt"            the account owes AI credits
	//	"tasks_in_flight" the plan's AI tasks at once were all running on credits
	//	"credits_skipped" an earlier message did not fit in the AI credits, so
	//	                  this session skips them for a while
	//
	// The set is OPEN: for a value this SDK version does not know, say the turn
	// ran on your own key. Empty on every other turn, and on older servers.
	OwnKeyFallbackReason string `json:"own_key_fallback_reason,omitempty"`
	// StoppedDuring is what a "stopped" turn was doing when it noticed the
	// stop: "planning", "executing", "reading_page" or "answering".
	StoppedDuring string `json:"stopped_during,omitempty"`
	// Usage is the per-turn usage/cost block (nil on older servers or
	// turns that omit it).
	Usage *AgentUsage `json:"usage,omitempty"`
}

// AgentMessageStillRunning is the 202 body of a plain (non-streamed)
// POST /v1/agent-sessions/{id}/message whose turn has started and has not
// ended near the gateway's 60-second limit (the OpenAPI
// AgentMessageStillRunning; available when enabled for your account). The
// turn goes on: nothing failed and nothing was refused.
//
// Message never returns this: it reads the event stream, which never gets
// this answer. The type is for code that calls the route over plain HTTP.
// Send the same request again with the same Idempotency-Key at most once
// every RetryAfterSeconds, never faster.
type AgentMessageStillRunning struct {
	// Kind is always "still-running".
	Kind string `json:"kind"`
	// Code is always "message_still_running".
	Code      string `json:"code"`
	SessionID string `json:"session_id"`
	// ElapsedMs is the milliseconds since the message reached the server.
	ElapsedMs int `json:"elapsed_ms"`
	// TranscriptLengthAtStart is the session's transcript_length before this
	// message; this turn's transcript entries are numbered from it on.
	TranscriptLengthAtStart int `json:"transcript_length_at_start"`
	// FinalResult is "same_idempotency_key" (send the same request again
	// with the same key for the stored answer) or "transcript_only" (no key
	// was sent; read the session transcript).
	FinalResult string `json:"final_result"`
	// RetryAfterSeconds is set only when FinalResult is
	// "same_idempotency_key": the same number as the Retry-After header, the
	// earliest a same-key retry is worth sending. Nil otherwise.
	RetryAfterSeconds *int `json:"retry_after_seconds,omitempty"`
	// Detail says what to do next, in plain sentences. Open text: show it,
	// do not match on it.
	Detail string `json:"detail"`
}

// AgentStepsStillRunning is the 202 body of a plain (non-streamed)
// POST /v1/agent-sessions/{id}/steps whose steps have started and have not
// ended near the gateway's 60-second limit (the OpenAPI
// AgentStepsStillRunning). The steps go on: nothing failed and nothing was
// refused.
//
// RunSteps never returns this: it reads the event stream, which never gets
// this answer. The type is for code that calls the route over plain HTTP.
// Send the same request again with the same Idempotency-Key at most once
// every RetryAfterSeconds, never faster.
type AgentStepsStillRunning struct {
	// Kind is always "still-running".
	Kind string `json:"kind"`
	// Code is always "steps_still_running".
	Code      string `json:"code"`
	SessionID string `json:"session_id"`
	// StepsTotal is how many steps the call sent (1 or more).
	StepsTotal int `json:"steps_total"`
	// StepsCompleted is how many of them have ended so far.
	StepsCompleted int `json:"steps_completed"`
	// RunningStepIndex is the index (from 0) of the step running now. Nil
	// when no step is between its start and its end at this moment.
	RunningStepIndex *int `json:"running_step_index,omitempty"`
	// ResultsSoFar is set on the first answer only: the result rows of the
	// steps that have ended, as a finished call would list them. Nil on the
	// answer to a same-key retry.
	ResultsSoFar []AgentIntentResult `json:"results_so_far,omitempty"`
	// ElapsedMs is the milliseconds since the call reached the server.
	ElapsedMs int `json:"elapsed_ms"`
	// EndsWithinSeconds is an upper bound, not an estimate: the steps have
	// ended by then at the latest.
	EndsWithinSeconds int `json:"ends_within_seconds"`
	// TranscriptLengthAtStart is the session's transcript_length before
	// this call.
	TranscriptLengthAtStart int `json:"transcript_length_at_start"`
	// FinalResult is "same_idempotency_key" (send the same request again
	// with the same key for the stored result) or "transcript_only" (no key
	// was sent; the per-step results cannot be read later).
	FinalResult string `json:"final_result"`
	// RetryAfterSeconds is set only when FinalResult is
	// "same_idempotency_key": the same number as the Retry-After header, the
	// earliest a same-key retry is worth sending. Nil otherwise.
	RetryAfterSeconds *int `json:"retry_after_seconds,omitempty"`
	// Detail says what to do next, in plain sentences. Open text: show it,
	// do not match on it.
	Detail string `json:"detail"`
}

// AgentIntent is one step the agent planned. Kind is "navigate", "interact",
// "wait", "capture", "scroll", "behavioral_pause", "back", "extract" or
// "tap_at"; only the fields for that kind are set. The set of kinds is open:
// treat one you do not recognise as a step you cannot describe, not as an
// error.
//
// AgentIntent cannot be compared with == or used as a map key, because Frame
// is a slice: compare the fields you need (slices.Equal for Frame), or whole
// values with reflect.DeepEqual.
type AgentIntent struct {
	Kind string `json:"kind"`
	// navigate
	URL string `json:"url,omitempty"`
	// interact: Action is "tap" | "type" | "scroll" | "swipe" | "press".
	// Sensitive is true on a "type" step whose value (a card number, a
	// one-time code, a PIN) is withheld from the response.
	// On a "type" step Value is added to what the field holds, and an empty
	// Value clears the field instead (send an empty one, then the new text,
	// to replace what it held).
	// ValueOmitted is true on a "type" step read back from a STORED copy (a
	// transcript, a replayed turn, a saved chat) whose typed value Driftstack
	// does not keep: Value is then empty but the step did type something — it
	// is NOT a clear. A clear stored as a clear has ValueOmitted false.
	Action       string `json:"action,omitempty"`
	Selector     string `json:"selector,omitempty"`
	Value        string `json:"value,omitempty"`
	ValueOmitted bool   `json:"value_omitted,omitempty"`
	Sensitive    bool   `json:"sensitive,omitempty"`
	// Double, only on a "tap" step, performs a double tap, as on an iPhone:
	// it selects a word in a text field. Only on a text field: an editable
	// input of type text, search, email, url, tel, password or number (or
	// none), a textarea, or an editable area, not inside a link or a button.
	// On any other element (a date, time, file, colour or range input, a
	// drop-down or list, a field inside a link), on a field the session cannot
	// confirm is a text field, on a step that would need approval (even one an
	// earlier approval covers), or on a session whose browser cannot
	// double-tap, the step is not run and nothing is sent. False (the default)
	// is one tap.
	Double bool `json:"double,omitempty"`
	// TextMatch, a preview only on an account the preview is switched on for
	// and only on a "tap" or a "type" with no Selector: the visible label of
	// the control to act on (1 to 120 characters; matched exactly, ignoring
	// case and runs of white space, among the controls the page shows). No
	// match fails the step with "text_match_not_found", several with
	// "text_match_ambiguous".
	TextMatch string `json:"text_match,omitempty"`
	// wait: Condition is "idle" | "selector_visible" (Selector for the latter)
	// — or "url_matches", a preview only on an account the preview is switched
	// on for (on any other the step is not run, as before): the wait ends once
	// the page address contains URL, exactly as written (case counts; plain
	// text, never a pattern; as the browser writes the address: printable
	// ASCII, a space or any other character percent-encoded; 1 to 4,096 characters;
	// never beside Selector or Frame).
	Condition string `json:"condition,omitempty"`
	// TimeoutMs is how long a "wait" waits — and, on a server whose step
	// element timeout is switched on, how long a "tap" or "type" interact by
	// Selector, or an "extract" by Selector on the page itself (no Frame),
	// waits for its element to appear: 0 to 30000 milliseconds, never beside
	// TextMatch. On any other interact or extract it is a 400 naming
	// steps.<i>.timeoutMs; where the switch is off the server drops it, as any
	// field a step's kind does not take. Nil sends none.
	TimeoutMs *int `json:"timeoutMs,omitempty"`
	// capture: "screenshot" | "dom_snapshot" | "pdf".
	Capture string `json:"capture,omitempty"`
	// Frame, only on a "dom_snapshot" capture, a whole-page "extract"
	// (Body true, no Selector) or an "interact" that types — and, on a session
	// whose device can act inside a frame, an "interact" that taps and a
	// "selector_visible" "wait" (never a scroll or a key press), and on one
	// whose device can read an element inside a frame, an "extract" with a
	// Selector (and an Attribute): the embedded document (an iframe) that was
	// read, typed or tapped into, or waited in instead of the page, as a path
	// of positions — its place among the page's
	// frames, then its place inside that frame for a nested one, outermost
	// first. Positions follow the order the browser created the frames, which
	// is not always the order of the iframe tags in the markup. Empty: the
	// page itself. Frame holds a path of positions only; a path that names a
	// frame inside a shadow root is in FramePath, and Frame is then empty.
	Frame []int `json:"frame,omitempty"`
	// FramePath is the same path, level by level, including a level that is
	// not a position: a frame whose iframe sits inside a shadow root (a web
	// component's own markup) has none, and is named instead by the selector
	// of its iframe element — " >>> " steps into a shadow root, as in
	// FrameBySelector("checkout-form >>> iframe"). Only a session whose browser
	// can enter such a frame runs one; ListFrames lists numbered frames only
	// for now. In a step you send with RunSteps, a level may also find its
	// frame by its address or name when the step runs — FrameBySrc and
	// FrameByName — on a session whose browser can find a frame that way. On an
	// answer it is set only for such a path, and Frame is then empty; a path
	// of positions is in Frame alone, exactly as before FramePath existed. On
	// a step you send, set Frame or FramePath (FramePath is sent when it is
	// set; both set to different paths is an encoding error). Encoded as the
	// one "frame" field (see FrameLevel).
	FramePath []FrameLevel `json:"-"`
	// scroll: Direction is "up" | "down" — or "left" | "right" (a page wider
	// than the screen), a preview only on an account the preview is switched
	// on for (on any other the step is not run, as before). AmountPx is how
	// far in pixels (600 when absent); Amount, a preview as left/right are
	// (any other account gets a 400 naming steps.<i>.amount), says how far in
	// words instead — "one_screen" (a little less than one screen), "to_top"
	// (with "up" only) or "to_bottom" (with "down" only) — and is never set
	// beside AmountPx.
	Direction string `json:"direction,omitempty"`
	AmountPx  *int   `json:"amount_px,omitempty"`
	Amount    string `json:"amount,omitempty"`
	// behavioral_pause
	DurationMs       *int `json:"duration_ms,omitempty"`
	ReadingWordCount *int `json:"reading_word_count,omitempty"`
	// extract: the text of one element (Selector) or of the whole page (Body
	// true) — exactly one of the two. Attribute, with Selector only, reads that
	// attribute of the element ("href", "src", a "data-…" value) instead of its
	// text. Property, with Selector only and never with Attribute or Body,
	// reads what the element holds NOW — one of "value", "checked",
	// "selected", "selectedIndex", "outerHTML", "innerHTML", "textContent",
	// "name", "id", "type", "autocomplete", "placeholder", "disabled",
	// "readOnly", "required", "innerText", "href", "src" — into the result's
	// Value; any other name is a 400. Only on a session whose browser can read
	// a live property (for "innerText", "href" and "src", one that says it
	// reads those too; "href" and "src" are the resolved, absolute address); on
	// any other the step fails unsent.
	Body      bool   `json:"body,omitempty"`
	Attribute string `json:"attribute,omitempty"`
	Property  string `json:"property,omitempty"`
	// All, with Selector only (and optionally Attribute), never with Body or
	// Property, reads EVERY element the selector matches, in page order, into
	// the result's Values (at most 200) instead of the first match's text into
	// the Summary. A step you send with RunSteps only.
	All bool `json:"all,omitempty"`
	// Index, with Selector only (and optionally Attribute), never with All,
	// Body or Property, reads the element at that position among every match,
	// counting from 0 in page order, as a read of one element (0 to 999; a
	// position the selector does not reach fails the step). Nil reads the
	// first match. A step you send with RunSteps only. On an interact "tap" or
	// "type" with a Selector and no Frame (a preview, only on an account the
	// preview is switched on for): act on the match at that position, the
	// same position an extract reads; if the list changes before the step
	// acts it fails with nothing done (read the list again first).
	Index *int `json:"index,omitempty"`
	// tap_at: the point tapped, in viewport pixels from the top-left corner.
	X *int `json:"x,omitempty"`
	Y *int `json:"y,omitempty"`
	// dialog: answers the dialog the page has open (an alert, a confirm, a
	// prompt, a page asking whether to leave it, or "http_auth", the browser's
	// sign-in sheet for a site that asks for an HTTP sign-in). Action is "accept"
	// (OK; Sign In) or "dismiss" (Cancel). Text, with "accept" only, is typed
	// into a prompt's field first (at most 1,000 UTF-16 code units); nil sends
	// none, and a pointer to "" types an empty answer. On an "http_auth" sheet
	// Text is the sign-in: "username:password" (split at the first colon outside
	// a placeholder), each part a whole "{{credential:<name>}}" or literal text —
	// e.g. "{{credential:username}}:{{credential:password}}" — or one placeholder
	// whose saved value is "username:password". POST /steps answers 400 for Text
	// on a "dismiss" or for an open dialog that is neither a prompt nor a sign-in
	// sheet. Only on a session whose browser can answer dialogs; on any other the
	// step fails unsent. Text is never stored or returned: a step read back from
	// any answer carries "{{prompt text not stored}}" in its place, and is never
	// answered again.
	Text *string `json:"text,omitempty"`
}

// AgentDialogStepResult is what a "dialog" step did. Handled is true when a
// dialog was open and was answered, and false when none was open, so nothing
// was answered (the step still succeeded). Kind is the dialog answered
// ("alert", "confirm", "prompt", "beforeunload" or "http_auth") when the
// session knew it, and empty otherwise. Action is the answer given: "accept"
// or "dismiss". It never carries the text typed into a prompt.
type AgentDialogStepResult struct {
	Handled bool   `json:"handled"`
	Kind    string `json:"kind,omitempty"`
	Action  string `json:"action"`
}

// AgentFailureDiagnosis is the machine-readable companion to a failed step's
// Reason. Category is an open set ("element_not_found", "page_load_failed",
// "condition_not_met", "capture_failed", "scroll_failed", "session_error",
// "invalid_request", "result_too_large", "element_covered",
// "target_unverified", "credential_site_not_allowed", "session_unresponsive",
// "no_effect", "dialog_open", "unknown", and more over time): treat a value you
// do not recognise as "unknown".
// "dialog_open" means the page has a JavaScript dialog open (an alert, a
// confirm, a prompt or a leave-page prompt) that is still waiting for an
// answer, so the step could not run; the session is healthy. A tap or typing
// WAS delivered (the dialog is what it opened) and is not to be repeated
// (Retryable false); a read, a wait or a navigation never ran and can be sent
// again once the dialog is answered (Retryable true). Reason never carries the
// dialog's text.
// "no_effect" means a tap WAS made and nothing on the page changed in
// response: whatever the step was for did not happen; look at the page and try
// something else.
// "credential_site_not_allowed" means a saved credential was not typed because
// the page was not an https:// page on a website the credential is saved for.
// "session_unresponsive" means this session stopped answering automated steps
// (the live view may still show the page), so the step was not sent; it is
// never retryable — end the session and launch a new one. Retryable true
// means replaying the same step automatically is safe; false means never
// auto-replay — the request may need correcting, or the step's outcome is
// unknown and the page must be checked.
type AgentFailureDiagnosis struct {
	Category  string `json:"category"`
	Retryable bool   `json:"retryable"`
}

// AgentStepWarning is something worth knowing about a step that SUCCEEDED;
// a nil Warning means there is nothing to report. Kind is an open set — treat
// a value you do not recognise as a note and read the step's Summary. Today's
// kinds are "http_error_status": a navigation reached the site and the site
// answered with an HTTP status of 400 or above, carried in Status. The step
// still succeeded: the page that loaded may be an error page, a page asking to
// sign in or to complete a verification step, or the whole page served under
// that status, and Summary says what the site answered. And "effect_unknown":
// a tap was made, and whether it changed anything on the page could not be
// checked — do not count the step as having done what it was for until the
// page shows it. (A tap known to have changed nothing is a "failure" with
// Diagnosis.Category "no_effect", never a success.) And "dialog_opened": a tap
// was made, and the page opened a JavaScript dialog after it, where none was
// open before; Dialog is which one ("alert", "confirm", "prompt",
// "beforeunload" or "http_auth") when the session reported it. Do not tap again: answer the
// dialog with a "dialog" step. Summary never carries the dialog's text. And
// "page_still_loading": a "wait" for "idle" ran out its time while the page
// was still busy loading, and a look right after it found the page's content
// already showing, so the steps after it ran (a page with nothing on it is
// still a "failure").
type AgentStepWarning struct {
	Kind   string `json:"kind"`
	Status *int   `json:"status,omitempty"`
	Dialog string `json:"dialog,omitempty"`
}

// AgentIntentResult is the outcome of one step. Kind is "success" (Summary,
// CaptureID for a capture, Warning when there is something worth knowing,
// Value with ValueTruncated for an "extract" with a Property, and Values with
// Truncated for an "extract" with All),
// "failure" (Reason, and Diagnosis on current servers) or
// "confirmation_required": the account's purchase check (purchase_check_mode)
// held a purchase, a payment or an account deletion, and the agent is waiting
// for your approval (Category, MatchedText). Approve it by sending the next
// message with
// ApproveConsequentialActions: []ConsequentialActionApproval{ApprovalFor(r)}.
// Kind and Category are open sets. It holds an AgentIntent, so like that type
// it cannot be compared with == or used as a map key.
type AgentIntentResult struct {
	Kind      string            `json:"kind"`
	Intent    AgentIntent       `json:"intent"`
	Summary   string            `json:"summary,omitempty"`
	CaptureID string            `json:"captureId,omitempty"`
	Warning   *AgentStepWarning `json:"warning,omitempty"`
	// Value is what an "extract" with a Property read, as JSON: a string, a
	// number ("selectedIndex"), true or false ("checked", "selected",
	// "disabled", "readOnly", "required"), or null when the element has no
	// such property. Nil on every other step — and on a replay of an
	// Idempotency-Key: Driftstack returns the value once and never stores it.
	// ValueTruncated is true when a string was cut to its first 100,000
	// UTF-16 code units.
	Value          json.RawMessage `json:"value,omitempty"`
	ValueTruncated *bool           `json:"value_truncated,omitempty"`
	// TextTruncated is true on an "extract" whose text comes back in Summary (a
	// read of text or of an attribute) when that text was cut; nil otherwise.
	TextTruncated *bool `json:"text_truncated,omitempty"`
	// ShowsPlaceholder is true only on an "extract" whose read — Value, or the
	// text in Summary — has a saved credential or session secret Driftstack
	// typed replaced by its placeholder ("{{credential:cred_…}}"). The field
	// holds the real value; do not compare the placeholder, or its digits,
	// with what you expected. Nil otherwise, including for a placeholder the
	// page wrote itself.
	ShowsPlaceholder *bool `json:"shows_placeholder,omitempty"`
	// Values is what an "extract" with All read: one entry per element the
	// selector matched, in page order, at most 200 — its text, or its
	// Attribute (nil for an element without it). Nil on every other step —
	// and on a replay of an Idempotency-Key: Driftstack returns the values once
	// and never stores them. Truncated is true when the selector matched more
	// than 200 elements, an entry was cut to its first 100,000 UTF-16 code
	// units, or the entries together reached 100,000 and Values stops there;
	// the Summary says which.
	Values      []*string              `json:"values,omitempty"`
	Truncated   *bool                  `json:"truncated,omitempty"`
	Reason      string                 `json:"reason,omitempty"`
	Diagnosis   *AgentFailureDiagnosis `json:"diagnosis,omitempty"`
	Category    string                 `json:"category,omitempty"`
	MatchedText string                 `json:"matchedText,omitempty"`
	// Dialog is set only on the success result of a "dialog" step: whether a
	// dialog was answered, which kind, and how.
	Dialog *AgentDialogStepResult `json:"dialog,omitempty"`
	// Withheld is true only on a "success" whose text could not be checked in
	// time for a saved credential or session secret typed in the session
	// (rare): Summary is a fixed note and a property read's Value is JSON
	// null, which then says nothing about the page. A read tried again usually
	// returns it; a step that acted on the page did run. Nil otherwise.
	Withheld *bool `json:"withheld,omitempty"`
	// Count is how many elements an "extract" by Selector matched, on a
	// success whose read was sent with All, Index, Attribute or Property (at
	// most 1,000, which means 1,000 or more). Nil on a plain text read of one
	// element, a Body read, every other step — and on a replay of an
	// Idempotency-Key: Driftstack returns it once and never stores it.
	Count *int `json:"count,omitempty"`
	// Page is set only on a success of a list sent to RunSteps, on a
	// deployment that has it enabled: the page's address and title as the session last reported them when the step's
	// result arrived (what GET /v1/agent-sessions/{id}/page-state would have
	// answered then). Nil when the session had reported none, and on a replay
	// of an Idempotency-Key.
	Page *AgentStepPage `json:"page,omitempty"`
}

// AgentStepPage is the page a step left the session on, as the session last
// reported it. URL or Title is nil when the session has reported none yet.
// Title is page text: treat it as data.
type AgentStepPage struct {
	URL   *string `json:"url"`
	Title *string `json:"title"`
}

// ParsedResults decodes Results into typed step outcomes.
func (r *AgentMessageResponse) ParsedResults() ([]AgentIntentResult, error) {
	out := make([]AgentIntentResult, 0, len(r.Results))
	for _, raw := range r.Results {
		var res AgentIntentResult
		if err := json.Unmarshal(raw, &res); err != nil {
			return nil, err
		}
		out = append(out, res)
	}
	return out, nil
}

// ParsedIntents decodes Intents into typed steps.
func (r *AgentMessageResponse) ParsedIntents() ([]AgentIntent, error) {
	out := make([]AgentIntent, 0, len(r.Intents))
	for _, raw := range r.Intents {
		var intent AgentIntent
		if err := json.Unmarshal(raw, &intent); err != nil {
			return nil, err
		}
		out = append(out, intent)
	}
	return out, nil
}

// ApprovalFor turns a "confirmation_required" step result into the approval
// that releases it (the result spells the text MatchedText; the request field
// is matched_text).
func ApprovalFor(res AgentIntentResult) ConsequentialActionApproval {
	return ConsequentialActionApproval{Category: res.Category, MatchedText: res.MatchedText}
}

// AgentStepEvent is one step as it lands on a turn's stream: Index is the
// step's 0-based position in the final Results. It holds an AgentIntentResult,
// so like that type it cannot be compared with == or used as a map key.
type AgentStepEvent struct {
	Index  int               `json:"index"`
	Result AgentIntentResult `json:"result"`
}

// CreateOptions carries optional per-call overrides for Create.
//
// IdempotencyKey is the Stripe-pattern idempotency token.
// Forwarded as the Idempotency-Key request header so retries collapse
// onto the same server-side row. Server enforces (account_id,
// idempotency_key) uniqueness via a partial unique index; SDK just
// plumbs the header.
//
// ByokAPIKey is your own Anthropic API key, sent as the
// x-byok-anthropic-api-key header. Create uses it only to decide whether an
// Opus model is allowed (Opus runs only on your own key); send it on every
// Message too. NEVER logged.
type CreateOptions struct {
	IdempotencyKey string
	ByokAPIKey     string
}

// Create starts a new agent session. The returned session's Status is "active"
// while its browser is still starting: poll Get until IsReady() before sending
// a message. A session that closes while it is not ready could not start —
// read ClosedReason.
//
// Pass `nil` for opts to skip the Idempotency-Key and key headers.
//
// Errors: 429 *ConcurrencyLimitError (your plan's concurrent-session limit),
// 409 *ProfileInUseError / *DeviceUnavailableError / *StorageQuotaExceededError, 422
// *ProxyValidationFailedError, 403 *ForbiddenError (no AI on the plan, or an
// Opus model without your own key — RequiresOwnKey), 404 *NotFoundError,
// 503 *FeatureUnavailableError with Problem["code"] == "dispatch_no_live_node"
// (no machine could take a new session just then; nothing was created and
// nothing is stored under the idempotency key, so wait
// Problem["retry_after_seconds"] — also the Retry-After header — and call
// Create again with the same key), 503 *MaintenanceError (every machine that
// could run the session is in a booked maintenance window; nothing was
// created, so call Create again with the same key after Until).
func (r *AgentSessionsResource) Create(ctx context.Context, body *CreateAgentSessionRequest, opts *CreateOptions) (*AgentSession, error) {
	var out AgentSession
	if body == nil {
		body = &CreateAgentSessionRequest{}
	}
	req := requestOptions{
		method: "POST",
		path:   "/v1/agent-sessions",
		body:   body,
		out:    &out,
	}
	if opts != nil {
		headers := map[string]string{}
		if opts.IdempotencyKey != "" {
			headers["Idempotency-Key"] = opts.IdempotencyKey
		}
		if opts.ByokAPIKey != "" {
			headers["x-byok-anthropic-api-key"] = opts.ByokAPIKey
		}
		if len(headers) > 0 {
			req.headers = headers
		}
	}
	if err := r.client.do(ctx, req); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get reads agent session state.
func (r *AgentSessionsResource) Get(ctx context.Context, agentSessionID string) (*AgentSession, error) {
	var out AgentSession
	if err := r.client.do(ctx, requestOptions{
		method: "GET",
		path:   "/v1/agent-sessions/" + url.PathEscape(agentSessionID),
		out:    &out,
	}); err != nil {
		return nil, err
	}
	return &out, nil
}

// AgentSessionsListPage is the GET /v1/agent-sessions envelope — newest
// first, cursor-paginated (the standard { data, has_more, next_cursor }
// shape shared by recipes / crypto-orders). Was a non-paginated { data }
// hard-capped at 100, leaving older sessions unreachable.
type AgentSessionsListPage struct {
	Data       []AgentSession `json:"data"`
	HasMore    bool           `json:"has_more"`
	NextCursor *string        `json:"next_cursor"`
}

// ListAgentSessionsQuery holds the pagination knobs for List / Iterate.
type ListAgentSessionsQuery struct {
	Limit  int
	Cursor string
	// Status, when set, lists only the sessions with that status:
	// "provisioning", "active", "paused" or "closed"; or "open" for every
	// session that has not ended. Empty lists every session. Any other value
	// is refused by the server with a 400 (*ValidationError) naming `status`.
	// Keep the same Status when you page with Cursor.
	Status string
}

// List returns a page of the account's agent sessions, newest first. Pass nil
// for defaults; pass a Cursor (the prior page's NextCursor) to page. Mirrors
// the TS + Python SDK list().
func (r *AgentSessionsResource) List(ctx context.Context, query *ListAgentSessionsQuery) (*AgentSessionsListPage, error) {
	var out AgentSessionsListPage
	q := url.Values{}
	if query != nil {
		if query.Limit > 0 {
			q.Set("limit", strconv.Itoa(query.Limit))
		}
		if query.Cursor != "" {
			q.Set("cursor", query.Cursor)
		}
		if query.Status != "" {
			q.Set("status", query.Status)
		}
	}
	if err := r.client.do(ctx, requestOptions{
		method: "GET",
		path:   "/v1/agent-sessions",
		query:  q,
		out:    &out,
	}); err != nil {
		return nil, err
	}
	return &out, nil
}

// Iterate yields every agent session across cursor pages (newest first). The
// callback returns false to stop early; an error from it is propagated back.
// Replaces the old hard 100-cap — a busy account can now reach its full
// AI-session history.
func (r *AgentSessionsResource) Iterate(ctx context.Context, query *ListAgentSessionsQuery, fn func(*AgentSession) (bool, error)) error {
	cursor := ""
	limit := 0
	status := ""
	if query != nil {
		limit = query.Limit
		cursor = query.Cursor
		status = query.Status
	}
	for {
		page, err := r.List(ctx, &ListAgentSessionsQuery{Limit: limit, Cursor: cursor, Status: status})
		if err != nil {
			return err
		}
		for i := range page.Data {
			cont, err := fn(&page.Data[i])
			if err != nil {
				return err
			}
			if !cont {
				return nil
			}
		}
		next, done, err := advanceCursor(cursor, page.NextCursor)
		if err != nil {
			return err
		}
		if done {
			return nil
		}
		cursor = next
	}
}

// ConsequentialActionApproval approves an action a previous turn stopped on
// (a "confirmation_required" step result), so the paused steps continue.
// Category + MatchedText echo the result's fields; ApprovalFor builds one.
type ConsequentialActionApproval struct {
	Category    string `json:"category"`
	MatchedText string `json:"matched_text"`
}

// MessageOptions carries optional per-call overrides for Message.
//
// ByokAPIKey is your own Anthropic API key. Forwarded as the
// x-byok-anthropic-api-key request header so callers don't construct it by
// hand. It takes precedence over a stored key and over Driftstack's included
// AI. NEVER logged.
//
// ApproveConsequentialActions approves the actions the previous turn stopped
// on (omitted from the request body when empty). Send it as the very next
// message on the session: the paused steps then continue from where they
// stopped, without planning again. Any other message in between discards the
// paused steps, and the agent plans afresh.
type MessageOptions struct {
	ByokAPIKey string
	// IdempotencyKey identifies one logical turn. Reuse it after a lost or
	// ambiguous stream so the server replays the durable terminal result instead
	// of executing browser actions twice.
	//
	// A refusal raised BEFORE the turn did any work gives the key back, so the
	// same key runs the turn once the cause is gone: a *ConflictError whose
	// TurnInProgress() is true, a *RateLimitError (the message rate, or too
	// many AI turns running at once), ErrBundledLlmConsentRequired,
	// ErrBundledLlmBudgetExhausted, a *ForbiddenError about the plan's AI or
	// the model (RequiresOwnKey()), and a *ByokAnthropicRequiredError whose
	// KeyRejected() is false. Fix the cause or wait, then send the same request
	// again with the SAME key. So is a *ConflictError whose
	// IdempotencyStatus() is "in_progress": the first attempt is still being
	// resolved, and the same key replays its result.
	//
	// Every other answer is final for that key and sending it again replays it
	// — every completed turn, every failure after the turn started, a rejected
	// own key (KeyRejected()), a 500, a "refuse" result, and the 409 for a
	// session that is closed or paused. To send one of those again, fix the
	// cause and use a NEW key. Change it too when the session, message or
	// approvals change.
	IdempotencyKey              string
	ApproveConsequentialActions []ConsequentialActionApproval
	// Timeout is the absolute heartbeat-stream backstop. Zero uses
	// AgentMessageStreamTimeout (50 minutes). An earlier caller context wins.
	Timeout time.Duration
	// OnStep, when set, is called with each step as it lands, before Message
	// returns. Best-effort: a malformed step frame is skipped.
	OnStep func(step AgentStepEvent)
	// OnEvent, when set, is called for every OTHER progress event on the
	// turn's stream, by name, with its JSON payload — today "phase", "plan",
	// "step_start", "answer" and "notice" (whose data carries the same Notice
	// and NoticeReason the final result does). The set of names is open: ignore the
	// ones you do not recognise. The final result is always Message's return
	// value, never one of these.
	OnEvent func(name string, data json.RawMessage)
}

// Message sends one message — a task or a question — and waits for the
// outcome. The call streams, so it can take several minutes; it returns when
// the turn ends. Branch on the response's Kind.
//
// Pass `nil` for opts when no key, idempotency key or approval is needed.
//
// Errors you should expect: 409 *ConflictError (TurnInProgress(): another
// message is still running — wait, or Stop it; SessionStatus(): the session
// is not active — "closed", with ClosedReason() saying why, so start a new
// one, or "paused"), 429 *RateLimitError (the message rate, or too many AI
// turns running at once: across your sessions, or on Driftstack's included AI
// — no step ran; wait RetryAfterSeconds, then send the same request again,
// the same idempotency key and all; IsRetryable is true), 403 *ForbiddenError (no AI on the
// plan, or RequiresOwnKey()), 402 *BundledLlmBudgetExhaustedError /
// *BundledLlmConsentRequiredError (the included AI's budget is used up, or the
// account has not opted in), and 502 *ByokAnthropicRequiredError: the turn has
// no AI key (a plan that runs AI only on its own key is answered this way
// too), or Anthropic refused your key (KeyRejected(); KeySource() and
// KeyRejectedReason() say which key and why). No step ran, and it is not
// retryable: fix the key first.
//
// A 503 *FeatureUnavailableError with Problem["code"] == "ai_provider_unavailable"
// means Driftstack's included AI is temporarily unavailable: nothing ran; wait
// Problem["retry_after_seconds"], then send the message again with a new
// idempotency key (the one you sent keeps this answer).
//
// A 503 *FeatureUnavailableError without a code on a message sent WITH an
// idempotency key means this deployment cannot record keys at all, so
// nothing ran. It is NOT transient: the same key fails the same way for as
// long as the deployment is in that state, and a retry loop never ends. The same message without an
// idempotency key runs the turn — send it that way only if running the task
// twice would be safe, because that is the protection you are giving up.
func (r *AgentSessionsResource) Message(ctx context.Context, agentSessionID, userMessage string, opts *MessageOptions) (*AgentMessageResponse, error) {
	var out AgentMessageResponse
	body := map[string]any{"user_message": userMessage}
	// Re-send approved consequential actions in the wire's snake_case shape
	// so the paused steps continue. Omitted when empty (matches the route's
	// optional schema + the TS/Python SDKs).
	if opts != nil && len(opts.ApproveConsequentialActions) > 0 {
		body["approve_consequential_actions"] = opts.ApproveConsequentialActions
	}
	req := requestOptions{
		method:        "POST",
		path:          "/v1/agent-sessions/" + url.PathEscape(agentSessionID) + "/message",
		body:          body,
		out:           &out,
		eventStream:   true,
		streamTimeout: AgentMessageStreamTimeout,
	}
	if opts != nil && opts.Timeout > 0 {
		req.streamTimeout = opts.Timeout
	}
	if opts != nil {
		headers := map[string]string{}
		if opts.ByokAPIKey != "" {
			headers["x-byok-anthropic-api-key"] = opts.ByokAPIKey
		}
		if opts.IdempotencyKey != "" {
			headers["Idempotency-Key"] = opts.IdempotencyKey
		}
		if len(headers) > 0 {
			req.headers = headers
		}
		if opts.OnStep != nil || opts.OnEvent != nil {
			req.onFrame = progressDispatcher(opts.OnStep, opts.OnEvent)
		}
	}
	if err := r.client.doEventStream(ctx, req); err != nil {
		return nil, err
	}
	return &out, nil
}

// RunStepsOptions are RunSteps's optional settings. IdempotencyKey, Timeout,
// OnStep and OnEvent work as on MessageOptions; a key used for a message cannot
// be reused for a list of steps. ApproveConsequentialActions approves a step a
// previous RunSteps call stopped at (a "confirmation_required" result): it
// counts only when that call is the session's latest and steps is the rest of
// its list from the stopped step on; otherwise the step stops again.
type RunStepsOptions struct {
	IdempotencyKey              string
	ApproveConsequentialActions []ConsequentialActionApproval
	Timeout                     time.Duration
	OnStep                      func(step AgentStepEvent)
	OnEvent                     func(name string, data json.RawMessage)
}

// RunSteps runs a list of up to 8 steps you write, as written — no AI
// planning, no read-back, and none of the AI budget used. The steps are the
// vocabulary a message's Intents use, and they go through the same checks. A
// step this session cannot run (one outside the vocabulary, an address on a
// private network — for a step you send here, as for a tab open, a
// name only a private network answers included: one with no dot
// such as http://intranet/, one ending .lan, .corp, .svc or another
// private-use suffix, a nip.io-style name for a private address or for none —
// or with a user name or password, a key no iPhone keyboard
// has, a native list, a frame the page did not list or this device cannot act
// in) is a failed step in Results whose Reason says why;
// nothing after it is sent, and the steps after it are listed in Intents with
// no result. A "type" step with text adds to what the field holds; one with an
// empty Value clears it (RunSteps always sends a type step's value, empty
// included). A wait that times out does not stop the run. More than 8 steps is
// a 400 *ValidationError; nothing is cut.
//
// The response's Kind is "plan-executed" or "stopped". Pass nil for opts when
// none is needed. Errors you should expect: 409 *ConflictError (a person has
// control or the session is in manual mode — nothing ran; TurnInProgress();
// SessionStatus()), 429 *RateLimitError, 403 *ForbiddenError (the key lacks
// write), 404 *NotFoundError.
func (r *AgentSessionsResource) RunSteps(ctx context.Context, agentSessionID string, steps []AgentIntent, opts *RunStepsOptions) (*AgentMessageResponse, error) {
	var out AgentMessageResponse
	wire := make([]map[string]any, 0, len(steps))
	for _, step := range steps {
		encoded, err := json.Marshal(step)
		if err != nil {
			return nil, err
		}
		var fields map[string]any
		if err := json.Unmarshal(encoded, &fields); err != nil {
			return nil, err
		}
		// An empty Value is omitted by its tag, and a type step without one is
		// not a clear: send it, so an empty type step clears the field.
		if step.Kind == "interact" && step.Action == "type" {
			fields["value"] = step.Value
		}
		wire = append(wire, fields)
	}
	body := map[string]any{"steps": wire}
	if opts != nil && len(opts.ApproveConsequentialActions) > 0 {
		body["approve_consequential_actions"] = opts.ApproveConsequentialActions
	}
	req := requestOptions{
		method:        "POST",
		path:          "/v1/agent-sessions/" + url.PathEscape(agentSessionID) + "/steps",
		body:          body,
		out:           &out,
		eventStream:   true,
		streamTimeout: AgentMessageStreamTimeout,
	}
	if opts != nil {
		if opts.Timeout > 0 {
			req.streamTimeout = opts.Timeout
		}
		if opts.IdempotencyKey != "" {
			req.headers = map[string]string{"Idempotency-Key": opts.IdempotencyKey}
		}
		if opts.OnStep != nil || opts.OnEvent != nil {
			req.onFrame = progressDispatcher(opts.OnStep, opts.OnEvent)
		}
	}
	if err := r.client.doEventStream(ctx, req); err != nil {
		return nil, err
	}
	return &out, nil
}

// progressDispatcher routes one progress frame to the caller's callbacks.
func progressDispatcher(onStep func(AgentStepEvent), onEvent func(string, json.RawMessage)) func(string, []byte) {
	return func(name string, data []byte) {
		if name == "step" {
			if onStep == nil {
				return
			}
			var step AgentStepEvent
			if err := json.Unmarshal(data, &step); err != nil {
				return
			}
			onStep(step)
			return
		}
		if onEvent != nil && json.Valid(data) {
			onEvent(name, json.RawMessage(append([]byte(nil), data...)))
		}
	}
}

// AgentCapture is a screenshot fetched with GetCapture. ContentType is
// "image/png" or "image/jpeg" — which one this screenshot is — and Bytes is the
// image itself; write it to a file as-is.
type AgentCapture struct {
	ContentType string
	Bytes       []byte
}

// GetCapture fetches a screenshot the agent took. A "capture" step's result
// carries a CaptureID; this returns the image behind it.
//
// Screenshots are kept only briefly — at most the 20 most recent per session,
// and they can be removed once 30 minutes pass without a new one in that
// session — so fetch one as soon as its turn ends.
//
// Errors: 404 *NotFoundError — the session is unknown, or no screenshot with
// this id is kept for it any more.
func (r *AgentSessionsResource) GetCapture(ctx context.Context, agentSessionID, captureID string) (*AgentCapture, error) {
	var raw rawBody
	if err := r.client.do(ctx, requestOptions{
		method: "GET",
		path:   "/v1/agent-sessions/" + url.PathEscape(agentSessionID) + "/captures/" + url.PathEscape(captureID),
		rawOut: &raw,
	}); err != nil {
		return nil, err
	}
	return &AgentCapture{ContentType: raw.contentType, Bytes: raw.bytes}, nil
}

// AgentTranscriptEntry is one entry of a session's conversation. Role is who
// wrote it: "user" (a message you sent), "agent" (the AI's outcome) or
// "operator" (a message recorded by a "manual"-mode session); an open set.
// Body is always plain text, never JSON. Intents is set on an agent entry
// whose plan ran; sensitive typed values are withheld from it.
type AgentTranscriptEntry struct {
	Role string `json:"role"`
	Body string `json:"body"`
	// At is the ISO-8601 time the entry was written.
	At      string        `json:"at"`
	Intents []AgentIntent `json:"intents,omitempty"`
	// Origin is "steps" on the one entry a RunSteps call writes (steps you
	// sent and ran as written, not planned by the agent); empty otherwise.
	Origin string `json:"origin,omitempty"`
}

// AgentTranscriptEvent is one item handed to Transcript's callback: the
// entry and its number in the conversation, counted from 0. The number is
// absolute: it never changes, also after older entries were dropped from the
// session's live history (History.EntriesDropped). Pass the last Index you
// saw as TranscriptOptions.LastEventID to carry on from there.
type AgentTranscriptEvent struct {
	Index int                  `json:"index"`
	Entry AgentTranscriptEntry `json:"entry"`
}

// TranscriptOptions carries optional per-call overrides for Transcript.
type TranscriptOptions struct {
	// LastEventID resumes after this entry index (the Index of the last event
	// you saw): the stream starts with the entry after it, so nothing is
	// repeated. A pointer because 0 is an index: nil replays from the
	// beginning, and a pointer to 0 resumes after entry 0.
	LastEventID *int
	// Timeout is the absolute limit on how long one call may stay open. Zero
	// uses AgentMessageStreamTimeout (50 minutes), the same as Message. It is
	// not an idle timeout. An earlier caller context wins.
	Timeout time.Duration
}

// Transcript reads a session's conversation, then follows it live. fn is
// called with every entry the session has written, oldest first (entries
// dropped from its live history included, under their own numbers), and then
// with each new entry as it is written — so the call does not return by itself
// while the session is open. Return false from fn to stop (Transcript
// then returns nil), or an error to stop with that error; cancelling ctx stops
// it too. Each of these closes the connection.
//
// To read only what is there now, read TranscriptLength with Get first and
// return false at Index == TranscriptLength-1 (skip the call when it is 0).
//
// The call also returns nil when the server closes the stream (your key lost
// access, or the connection was recycled); call again with LastEventID to
// carry on. When the time limit passes it returns context.DeadlineExceeded.
//
// One call may not return a long session's whole history. It returns a
// *TransportError when the stream passes the SDK's 8 MiB response limit, or
// when the server closes the stream because the reader fell behind (a
// transcript.error event; the message names its code). In both cases call
// again with LastEventID set to the last Index you received: nothing is lost
// or repeated.
//
// Entries are returned as the session recorded them: Body is free text, and
// may contain whatever was sent to the agent. Treat the transcript as
// sensitive.
//
// Pass nil for opts to replay from the beginning with the default limit.
//
// Errors: 404 *NotFoundError; 429 *RateLimitError — an account may hold at most
// 10 transcript streams open at once, and at most 4 may be sending a rolled-off
// history at the same moment (16 per server); wait RetryAfterSeconds and call again.
func (r *AgentSessionsResource) Transcript(ctx context.Context, agentSessionID string, opts *TranscriptOptions, fn func(AgentTranscriptEvent) (bool, error)) error {
	req := requestOptions{
		method:        "GET",
		path:          "/v1/agent-sessions/" + url.PathEscape(agentSessionID) + "/transcript",
		eventStream:   true,
		streamTimeout: AgentMessageStreamTimeout,
		onOpenFrame: func(name string, data []byte) (bool, error) {
			// The set of event names is open: anything that is not a transcript
			// entry, or does not decode as one, is skipped, never an error. The
			// one exception is transcript.error: the server closes the stream
			// right after it, so it ends the call with a *TransportError.
			if name == "transcript.error" {
				return false, transcriptClosedByServer(data)
			}
			if name != "transcript.entry" {
				return true, nil
			}
			var event struct {
				Index *int                  `json:"index"`
				Entry *AgentTranscriptEntry `json:"entry"`
			}
			if err := json.Unmarshal(data, &event); err != nil || event.Index == nil || event.Entry == nil {
				return true, nil
			}
			return fn(AgentTranscriptEvent{Index: *event.Index, Entry: *event.Entry})
		},
	}
	if opts != nil {
		if opts.Timeout > 0 {
			req.streamTimeout = opts.Timeout
		}
		if opts.LastEventID != nil {
			req.headers = map[string]string{"Last-Event-ID": strconv.Itoa(*opts.LastEventID)}
		}
	}
	return r.client.doEventStream(ctx, req)
}

// transcriptClosedByServer turns a transcript.error frame into the error
// Transcript returns. The server sends that frame, then closes the stream
// itself (Code is "stalled", "live_queue_full", "backlog", "access_ended",
// "server_error" or "shutdown"; the set is open). Frames reach here only on a 2xx event-stream
// response, so Status is 200.
func transcriptClosedByServer(data []byte) error {
	var fields struct {
		Code   *string `json:"code"`
		Detail *string `json:"detail"`
	}
	_ = json.Unmarshal(data, &fields)
	code := "unknown"
	if fields.Code != nil {
		code = *fields.Code
	}
	detail := ""
	if fields.Detail != nil {
		detail = " " + *fields.Detail
	}
	return &TransportError{apiError: apiError{
		Status: 200,
		Message: "the server closed the transcript stream (code: " + code + ")." + detail +
			" Call Transcript again with LastEventID set to the last Index you received.",
	}}
}

// CloseOptions says why a session is being closed. Reason is one of
// user_stop, new_chat, opened_other_chat, chat_deleted, signed_out,
// switched_account or app_quit; the server refuses any other value with a
// 400 and closes nothing. It is stored as the session's CustomerCloseReason by
// the call that actually closes it. Empty = no reason stated.
//
// OnlyIfStale closes the session only when the machine running it
// reported it and then went quiet for more than 35 seconds. Otherwise the
// server answers 409 (Problem["code"] == "session_not_stale",
// Problem["liveness"] "fresh" or "unknown") and nothing is closed. A server
// older than the option IGNORES it and closes the session anyway: set it only
// when the session you just read has CloseConditions including
// "only_if_stale".
type CloseOptions struct {
	Reason      string
	OnlyIfStale bool
}

// Close ends the agent session and its browser (idempotent). Close every
// session you start — an open session keeps counting toward your plan's
// concurrent-session limit. Pass a CloseOptions to state why; with none (or
// an empty Reason) the request is the one this method always sent, and a
// server older than the parameter ignores it.
func (r *AgentSessionsResource) Close(ctx context.Context, agentSessionID string, opts ...CloseOptions) error {
	var q url.Values
	for _, o := range opts {
		if o.Reason != "" {
			if q == nil {
				q = url.Values{}
			}
			q.Set("reason", o.Reason)
		}
		if o.OnlyIfStale {
			if q == nil {
				q = url.Values{}
			}
			q.Set("only_if_stale", "1")
		}
	}
	return r.client.do(ctx, requestOptions{
		method: "DELETE",
		path:   "/v1/agent-sessions/" + url.PathEscape(agentSessionID),
		query:  q,
	})
}

// LivekitToken mints a fresh live-video token for the agent session's
// video room. Use this when the LiveKit field on the created session is
// absent OR when the 24h token TTL has expired. Returns the same 5-field
// LiveKitInfo shape that AgentSession.LiveKit carries; one type, two paths.
//
// Errors (mapped to typed Driftstack errors):
//   - 403 — session is closed; cannot mint
//   - 404 — session unknown (or cross-account; existence not leaked)
//   - 503 — live video is not available for this session right now; try
//     again later, or contact support if it persists
func (r *AgentSessionsResource) LivekitToken(ctx context.Context, agentSessionID string) (*LiveKitInfo, error) {
	var out LiveKitInfo
	req := requestOptions{
		method: "POST",
		path:   "/v1/agent-sessions/" + url.PathEscape(agentSessionID) + "/livekit-token",
		out:    &out,
	}
	if err := r.client.do(ctx, req); err != nil {
		return nil, err
	}
	return &out, nil
}

// AgentSessionEgressResult is the discriminated result of an egress
// swap. Only Status "ok" means the egress changed; every other
// status leaves the session exactly as it was, with Reason saying why.
// ApplyPoint is present on success and is nil when the session accepted
// the swap without confirming when it takes effect — treat nil as
// possibly-immediate.
type AgentSessionEgressResult struct {
	Status     string  `json:"status"`
	ApplyPoint *string `json:"apply_point,omitempty"`
	Reason     string  `json:"reason,omitempty"`
}

// SetEgress moves a RUNNING session onto a different egress without
// restarting it.
//
// NOT AVAILABLE YET: no session can change egress while it is running,
// so this currently returns Status "unavailable" for every call —
// create a new session with the proxyID you want instead. It is not in
// the API reference until it works. The shapes are stable and will not
// change when device support lands.
//
// The page keeps its tabs, cookies and scroll position; only the exit
// changes.
//
// proxyID must be a proxy on your own account that has been tested at
// least once: the swap carries the exit's MEASURED identity — IP,
// country, timezone — to the session so the page keeps seeing a
// consistent origin. An untested proxy has no measured identity to
// carry, and the response is status "unavailable" rather than a
// guessed one.
//
// applyPoint may be "" (defaults to "next_navigation", swapping on the
// next page load and leaving connections in flight alone) or
// "immediate", which swaps at once and may reset connections mid-page.
//
// Read Status before assuming anything moved: only "ok" means the
// egress changed.
func (r *AgentSessionsResource) SetEgress(ctx context.Context, agentSessionID, proxyID, applyPoint string) (*AgentSessionEgressResult, error) {
	var out AgentSessionEgressResult
	body := map[string]string{"proxy_id": proxyID}
	if applyPoint != "" {
		body["apply_point"] = applyPoint
	}
	req := requestOptions{
		method: "POST",
		path:   "/v1/agent-sessions/" + url.PathEscape(agentSessionID) + "/egress",
		body:   body,
		out:    &out,
	}
	if err := r.client.do(ctx, req); err != nil {
		return nil, err
	}
	return &out, nil
}

// ResumeAgentSessionRequest is the optional body for Resume. ChallengeID
// (from the session.challenge_detected webhook) targets a specific active
// challenge; leave it empty for a manual override resume.
type ResumeAgentSessionRequest struct {
	ChallengeID string `json:"challenge_id,omitempty"`
}

// ResumeAgentSessionResponse is the 202 acknowledgement returned by Resume.
type ResumeAgentSessionResponse struct {
	Status    string `json:"status"`
	SessionID string `json:"session_id"`
}

// Resume resumes an agent session that paused on a detected bot check (a
// CAPTCHA or challenge page), once you've resolved it (e.g. in the live
// view). The session's Status stays "active" while it is paused; the
// session.challenge_detected webhook tells you it happened. Pass a body with
// ChallengeID to target a specific challenge; pass nil for a manual override
// resume.
//
// Errors (mapped to typed Driftstack errors):
//   - 404 — session unknown (or cross-account; existence not leaked)
//   - 409 — session not active (terminal sessions can't be resumed)
func (r *AgentSessionsResource) Resume(ctx context.Context, agentSessionID string, body *ResumeAgentSessionRequest) (*ResumeAgentSessionResponse, error) {
	if body == nil {
		body = &ResumeAgentSessionRequest{}
	}
	var out ResumeAgentSessionResponse
	req := requestOptions{
		method: "POST",
		path:   "/v1/agent-sessions/" + url.PathEscape(agentSessionID) + "/resume",
		body:   body,
		out:    &out,
	}
	if err := r.client.do(ctx, req); err != nil {
		return nil, err
	}
	return &out, nil
}

// ReopenOptions carries optional per-call overrides for Reopen: the same
// Idempotency-Key and own-key headers as CreateOptions. Keys are shared with
// Create.
type ReopenOptions struct {
	IdempotencyKey string
	ByokAPIKey     string
}

// Reopen starts a NEW agent session with the configuration of one that has
// ended: the same proxy, profile, device, Mode, Model, token budget and
// StopOnExitIPChange, for the same account. Nothing of the ended session is
// carried — no transcript, steps, page or cookies: the new session starts
// empty with a full budget, and its ResumedFrom names the ended one.
//
// A session can be reopened once it has ended (any ClosedReason, an idle
// timeout included) and for 7 days after its ClosedAt. A reopen is a new
// session: it counts against your concurrent-session limit, your plan and the
// trial's session time, and gets every refusal Create does. Pass nil for opts
// to send neither header.
//
// Errors: 409 *ConflictError with Problem["code"] "session_not_ended" (still
// running) or "reopen_configuration_unavailable" (it ran without a proxy of
// yours, its profile was deleted, or a device or model it used is no longer
// offered), 410 *SessionDestroyedError with Problem["code"] ==
// "reopen_window_passed" (it ended more than 7 days ago), 404 *NotFoundError
// (unknown, or not yours), and the create's own: 429 *ConcurrencyLimitError,
// 429 *QuotaExceededError ("trial_session_time_used"), 402, 403, 422, and 503
// with "dispatch_no_live_node".
func (r *AgentSessionsResource) Reopen(ctx context.Context, agentSessionID string, opts *ReopenOptions) (*AgentSession, error) {
	var out AgentSession
	req := requestOptions{
		method: "POST",
		path:   "/v1/agent-sessions/" + url.PathEscape(agentSessionID) + "/reopen",
		body:   struct{}{},
		out:    &out,
	}
	if opts != nil {
		headers := map[string]string{}
		if opts.IdempotencyKey != "" {
			headers["Idempotency-Key"] = opts.IdempotencyKey
		}
		if opts.ByokAPIKey != "" {
			headers["x-byok-anthropic-api-key"] = opts.ByokAPIKey
		}
		if len(headers) > 0 {
			req.headers = headers
		}
	}
	if err := r.client.do(ctx, req); err != nil {
		return nil, err
	}
	return &out, nil
}

// AddTokens adds addTokens (a positive whole number) to a RUNNING session's
// token budget: TokenBudgetTotal and TokenBudgetRemaining both grow by it, in
// one step. The session keeps its page, cookies and transcript; if a turn
// stopped because the budget ran low, the next Message plans again with the
// new budget. Returns the session.
//
// Only a session that is still running can be topped up, and the new total
// may not pass 10,000,000 tokens. Top-ups sent at once never lose one another's
// tokens and together never pass that limit: near it, the one that would pass
// it is refused. A session the budget closed can be reopened with its
// topped-up total (Reopen). Allowed on your own Anthropic key and on
// Driftstack's included AI alike.
//
// Errors: 409 *ConflictError with Problem["code"] "session_not_running" (the
// session has ended — including one the budget closed, ClosedReason
// "budget-exhausted") or "token_budget_cap_exceeded" (Problem["max_add_tokens"]
// says how many can still be added), 400 *ValidationError (not a positive
// whole number, or over 10,000,000), 404 *NotFoundError (unknown, or not
// yours).
func (r *AgentSessionsResource) AddTokens(ctx context.Context, agentSessionID string, addTokens int) (*AgentSession, error) {
	var out AgentSession
	if err := r.client.do(ctx, requestOptions{
		method: "POST",
		path:   "/v1/agent-sessions/" + url.PathEscape(agentSessionID) + "/budget",
		body:   map[string]int{"add_tokens": addTokens},
		out:    &out,
	}); err != nil {
		return nil, err
	}
	return &out, nil
}

// StopAgentTurnResponse is returned by Stop. Status is "stop_requested"
// (202: a turn was running and has been asked to stop) or "no_turn_running"
// (200: there was nothing to stop).
type StopAgentTurnResponse struct {
	Status    string `json:"status"`
	SessionID string `json:"session_id"`
}

// Stop stops the session's running turn. It returns as soon as the stop is
// requested and does not wait for the turn to wind down: the turn ends on its
// own Message call, which returns Kind "stopped" (or, if it was already
// finishing, its ordinary result) — that response is the signal that the
// session will accept the next message. A step that was already running when
// the stop arrived is given a short, bounded time to finish so its result is
// known; nothing is started after it. Safe to call again. Because Message
// blocks, call Stop from another goroutine (a timer, for example).
//
// Errors (mapped to typed Driftstack errors):
//   - 404 — session unknown (or cross-account; existence not leaked)
//   - 503 *FeatureUnavailableError — when its StopUnconfirmed() is true, the
//     stop could not be confirmed just now and the turn may still be running:
//     call Stop again. (IsRetryable is false for this type, because the same
//     503 without the flag means AI is not enabled and calling again would not
//     help; the SDK does not retry Stop by itself.)
func (r *AgentSessionsResource) Stop(ctx context.Context, agentSessionID string) (*StopAgentTurnResponse, error) {
	var out StopAgentTurnResponse
	req := requestOptions{
		method: "POST",
		path:   "/v1/agent-sessions/" + url.PathEscape(agentSessionID) + "/stop",
		body:   struct{}{},
		out:    &out,
	}
	if err := r.client.do(ctx, req); err != nil {
		return nil, err
	}
	return &out, nil
}

// AgentSessionFrame is one embedded frame (iframe) of the session's page, as
// ListFrames answers it.
type AgentSessionFrame struct {
	// Path is the frame's position as the browser numbers it now, outermost
	// first ([0], or [0, 1] for a frame inside frame 0): the frame a step names.
	Path []int `json:"path"`
	// Address is the host and path of the document the frame holds (no query,
	// no fragment), or nil when it holds no web document or its address cannot
	// be shown as its own.
	Address *string `json:"address"`
	// URL is the same document's address with its query:
	// scheme://host[:port]/path?query, never the fragment. The value of every
	// credential-style query parameter (client_secret, token, password and the
	// like) reads "REDACTED"; names, order and every other value are kept. Nil
	// where Address is nil, except a frame on the top page's own host and path
	// whose URL differs from the page's (another query): Address is nil there
	// and URL is set. Several hosted fields from one provider
	// often share one host and path, and the query is what tells them apart:
	// take a FrameBySrc text from it. At most 1000 characters.
	URL *string `json:"url"`
	// URLMasked says a credential-style query parameter in URL reads "REDACTED".
	URLMasked bool `json:"url_masked"`
	// URLTruncated says URL was longer than 1000 characters and was cut (it
	// ends "…").
	URLTruncated bool `json:"url_truncated"`
	// Name is the frame's name (its window.name), on one line and cut to 60
	// characters (a longer one ends "…"), or nil when it has none.
	Name      *string `json:"name"`
	Displayed bool    `json:"displayed"`
	ZeroSize  bool    `json:"zero_size"`
}

// AgentSessionFrameList is what ListFrames answers.
type AgentSessionFrameList struct {
	Frames []AgentSessionFrame `json:"frames"`
	// Truncated says the browser stopped listing before the page's last frame.
	Truncated bool `json:"truncated"`
}

// AgentSessionFileHandle is the opaque reference to a file uploaded into a
// session. No file path is ever exposed.
type AgentSessionFileHandle struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Mime string `json:"mime"`
	Size int64  `json:"size"`
}

// AgentSessionFileUpload is the 200 answer of
// POST /v1/agent-sessions/{id}/files. Status "ok" carries Handle; any other
// status has a nil Handle, and Reason, when set, says why.
type AgentSessionFileUpload struct {
	Handle *AgentSessionFileHandle `json:"handle"`
	// Status is "ok", "unavailable", "timeout" or "error".
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
	// Code is set only with Status "error", for a failure a program can act
	// on. Known values: "upload_origin_changed" — the session's page moved to another site after
	// this upload started, so the file was not kept; upload it again on the
	// page that needs it. "upload_no_origin" — the session's page has no web
	// address yet (its start page); open the page first, then upload. Nothing
	// was stored in either case. More codes may be added: branch on the ones
	// you know and show Reason otherwise. Empty for every other failure.
	Code string `json:"code,omitempty"`
}

// ListFrames returns the embedded frames (iframes) of the page the session's
// browser is on, as it numbers them now (GET /v1/agent-sessions/{id}/frames):
// each frame's Path is the frame a step names in RunSteps. A read; nothing on
// the page changes. The numbering is the page's at this moment, so list again
// after a step that changes the page — RunSteps itself refuses a path the page
// does not have when the step is sent. A 409 carries a reason:
// session_not_running, frames_unsupported, or frames_not_listed (try again).
func (r *AgentSessionsResource) ListFrames(ctx context.Context, agentSessionID string) (*AgentSessionFrameList, error) {
	var out AgentSessionFrameList
	req := requestOptions{
		method: "GET",
		path:   "/v1/agent-sessions/" + url.PathEscape(agentSessionID) + "/frames",
		out:    &out,
	}
	if err := r.client.do(ctx, req); err != nil {
		return nil, err
	}
	return &out, nil
}

// AgentSessionSecret is a secret registered for one agent session with
// RegisterSecret. No field holds the value: it is write-only, and Driftstack
// puts it only into the step that types it.
type AgentSessionSecret struct {
	// Handle is "sec_<32 hex>". Write {{credential:<handle>}} in a message to
	// this session as the whole value of a step that types it.
	Handle string `json:"handle"`
	Label  string `json:"label"`
	// Sites are the websites it may be typed on (https:// pages on these hosts only).
	Sites             []string `json:"sites"`
	IncludeSubdomains bool     `json:"include_subdomains"`
	CreatedAt         string   `json:"created_at"`
	// ExpiresAt is when its time limit runs out: from then on it is never typed
	// or listed.
	ExpiresAt string `json:"expires_at"`
}

// RegisterAgentSessionSecretRequest is the body of RegisterSecret.
type RegisterAgentSessionSecretRequest struct {
	// Label is your own words for it, 1-120 characters. It is named in place of
	// the value when a step that would type it is refused, in a sentence the
	// model also reads, so put nothing secret in it.
	Label string `json:"label"`
	// Secret is the value: a password, a one-time code or a payment card
	// number, 1-4096 bytes of UTF-8.
	Secret string `json:"secret"`
	// Sites are 1-10 host names it may be typed on, such as "shop.example.com".
	Sites []string `json:"sites"`
	// IncludeSubdomains also allows subdomains of each site. Defaults to false.
	IncludeSubdomains *bool `json:"include_subdomains,omitempty"`
	// TTLSeconds is how long it may be typed, 60-86400. Defaults to 3600. One a
	// step has typed, or tried to, is kept past it, never typed again, until the
	// session ends, so it can still be hidden from the model.
	TTLSeconds *int `json:"ttl_seconds,omitempty"`
}

// RegisterSecret holds a value — a password, a one-time code or a payment card
// number — for this session only, and returns the handle to type it by: write
// {{credential:<handle>}} in a Message as the whole value of the step that
// types it. The value is put into the step only as it is sent to the browser,
// so the plan, the transcript and every response carry the handle, and it is
// typed only on an https:// page on one of Sites. Once typed it is on the page;
// where the page shows it again it is replaced by its placeholder in what the
// model is shown, the step results and the transcript, as for a saved
// credential (a card number however its digits are grouped, but not part of
// it, such as the last four digits).
//
// Held in server memory only, and dropped when the session ends, when you
// delete it, when the service restarts — register it again then — or when
// TTLSeconds runs out (default one hour); one a step has typed, or tried to, is
// kept past TTLSeconds, never typed again, only so it can still be hidden from
// the model. Not retried by the SDK on a network error: a retry could register
// it twice.
//
// Errors (mapped to typed Driftstack errors):
//   - 400 *BadRequestError — the detail names the field, never the value
//   - 404 — session unknown (or cross-account; existence not leaked)
//   - 409 *ConflictError — the session is not active, or already holds 20 secrets
func (r *AgentSessionsResource) RegisterSecret(ctx context.Context, agentSessionID string, body RegisterAgentSessionSecretRequest) (*AgentSessionSecret, error) {
	var out AgentSessionSecret
	req := requestOptions{
		method: "POST",
		path:   "/v1/agent-sessions/" + url.PathEscape(agentSessionID) + "/secrets",
		body:   body,
		out:    &out,
	}
	if err := r.client.do(ctx, req); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListSecrets returns the secrets this session holds now — handles, labels,
// sites and times; never a value.
func (r *AgentSessionsResource) ListSecrets(ctx context.Context, agentSessionID string) ([]AgentSessionSecret, error) {
	var out struct {
		Data []AgentSessionSecret `json:"data"`
	}
	req := requestOptions{
		method: "GET",
		path:   "/v1/agent-sessions/" + url.PathEscape(agentSessionID) + "/secrets",
		out:    &out,
	}
	if err := r.client.do(ctx, req); err != nil {
		return nil, err
	}
	return out.Data, nil
}

// DeleteSecret drops a secret now. A step of a turn already running that would
// type it is refused. A handle the session does not hold is a 404.
func (r *AgentSessionsResource) DeleteSecret(ctx context.Context, agentSessionID, handle string) error {
	return r.client.do(ctx, requestOptions{
		method: "DELETE",
		path:   "/v1/agent-sessions/" + url.PathEscape(agentSessionID) + "/secrets/" + url.PathEscape(handle),
	})
}
