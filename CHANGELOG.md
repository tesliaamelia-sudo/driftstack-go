# Changelog

All notable changes to the Driftstack Go SDK. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/); versioning
follows [SemVer](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- `DeleteProxy` takes an optional `*DeleteProxyOptions` (2026-11-02, B-4283): `IfUnused`
  deletes the proxy only if no profile (not counting the Trash) uses it, else the server answers
  409 `proxy_used_by_profiles` with `profiles_using` and nothing changes; `Force` always deletes
  and detaches. Both together is a 400. Without options the call is unchanged. A server older than
  `if_unused` ignores it and deletes anyway.
- `AgentMessageStillRunning` and `AgentStepsStillRunning`: the `202`
  `kind: "still-running"` body of a plain (non-streamed) `POST /message` or
  `POST /steps`, field for field as the published OpenAPI document has them.
  For code that calls those routes over plain HTTP: `Message` and `RunSteps`
  read the event stream, which never gets this answer, so they never return
  it. Types only; no behaviour change.
- `AgentSession.Viewport` (`*AgentSessionViewport`, json `viewport`, with
  `Width` and `Height` ints, each a whole number from 1 to 4096): the phone's page viewport for the
  session in its CSS pixels (window.innerWidth x window.innerHeight, for
  example 402 x 714), the coordinate space taps and clicks on the live screen
  are given in, fixed for the session's lifetime. Set only by `Get`; nil until
  the device has reported it (normally as the session starts), after the
  session has ended, and from an older server.

### Documentation

- **`device_not_served` on `AgentSessions.Create` / `Reopen`** (2026-11-02, B-4236): a 503
  `*FeatureUnavailableError` with `Problem["code"] == "device_not_served"` means no machine can
  run the session's device soon (none runs it, or every one that does is out of service with no
  known end). `IsRetryable` is false for it (`retryable: false`, no `until`, no `Retry-After`);
  nothing was created. Try again later, or use a profile with another device. A machine that runs
  the device in a maintenance window with a known end still answers `*MaintenanceError`
  (`IsRetryable` true, `until`, `Retry-After` at most an hour on this create). Before this change
  both cases could be a `*MaintenanceError`. No SDK code change.

- **`TrialEndedError` codes** (2026-10-20, B-414-c): the 402
  `https://errors.driftstack.dev/trial-ended` can carry, in `Problem["code"]`,
  `"trial_on_hold"` (the free trial is paused for a check; it has not ended,
  and the problem's title is `"Free trial on hold"`), `"trial_already_used"`
  (this email address, sign-in or desktop app already had a free trial) or
  `"trial_unavailable_email"` (free trials need a permanent email address),
  beside the paid-plan codes. `errors.Is(err, ErrTrialEnded)` is true for all
  of them; switch on `Problem["code"]` to tell them apart. The detail stays a
  sentence you can show. The type comment said only "the free trial has
  ended".

## [0.8.0] - 2026-10-23

v0.8.0 adds to v0.7.0 and removes no exported name, and every type that was
comparable in v0.7.0 still is. Upgrading can still reach a v0.7.0 program in
three ways: a struct of yours that embeds `AgentIntent` is now encoded and
decoded as `AgentIntent` alone (the first entry under **Changed**);
`AgentSessions.Close` and `Profiles.Delete` take an optional last argument,
which breaks a method value or an interface of yours that spells the old
signature, as new fields break unkeyed struct literals (**Upgrading from
v0.7.0**); and a session start refused for maintenance is a
`*MaintenanceError` that the client retries, not an `*UnknownError`
(**Changed**). Most of the rest of **Changed** is the API's own behaviour (some
step results and refusals carry a different category or code, the default
model, some waits), which reaches every SDK version, upgraded or not. Upgrade with
`go get github.com/driftstackdev/driftstack-go@v0.8.0`.

### Added

- `AccountProxyMetadata.LastCheck` (`*AccountProxyLastCheck`, json
  `last_check`): the last check of a saved proxy, whichever check ran it (a
  quick or full `TestProxy`, or the background re-check), with when it
  finished, whether the proxy was usable and why not, where it was measured,
  its timings and whether it is stale. Nil when none has run since the proxy's
  address, scheme or credentials last changed, and from an older server.

- **Profile typing speed** (2026-10-21): `Profile.TypingSpeed`, `CreateProfileRequest.TypingSpeed`,
  `UpdateProfileRequest.TypingSpeed` / `ClearTypingSpeed` and `AgentSession.TypingSpeedMultiplier` /
  `TypingSpeedNote`. Only on a server with the typing-speed setting on; elsewhere the fields are
  absent and a write that sends `typing_speed` is a 400 `typing_speed_not_available`.

- **`AccountProxyTestResult.InconclusiveKind`** (2026-10-22): a proxy test that reached no
  result at all now says which kind: `"no_answer"` (nothing came back from the proxy's address;
  check the host and port, and if your provider only lets listed IP addresses connect, switch it to
  username and password, as Driftstack does not publish addresses to allowlist) or `"own_side"` (the check
  could not tell: it failed on Driftstack's side, or nothing came back but not clearly enough to
  say the proxy gave no answer, for example a name with several addresses; it says nothing either
  way about the proxy). SOCKS5 quick check only; empty on
  every other result. Neither refuses a launch.

- **`TeamID` and `TeamName` on `AccountTeamMembership`** (2026-10-19): `Account.Me` team
  entries name the owner's team (`team_<uuid>` and its name). Both are `*string`: nil when the
  owner has no team record, when the name is blank, or when the server left the field out
  because it could not read it. Go cannot tell those apart here.
- **`AccountCredential.TeamUse`** (`Account.ListCredentials`, 2026-10-20): whether the owner
  ticked "Teammates may use" for a saved credential. Where a deployment enforces it, a teammate's
  AI task in the owner's workspace types only the credentials marked `true`; the owner's own
  tasks type every one. A `*bool`: nil when the deployment does not send it (it is sent only
  where the rule is enforced) and from an older server.
- **`ConcurrentSessionUsed`, `ConcurrentSessionUsedAgent` and `ConcurrentSessionUsedDirect`**
  on `AccountSelfProfile` (`Account.Me`, 2026-10-21): sessions in use against
  `ConcurrentSessionCap` as the server enforces it, the larger of the agent and direct
  counts (a session started with a proxy holds a slot in both, so they are never added),
  the same figure as the `concurrent_sessions` usage of `Account.Limits`. `nil` when a count
  could not be read and from an older server. `ConcurrentSessionActive` is unchanged
  (direct sessions only).
- **`CloseOptions.OnlyIfStale`** (2026-10-21): `Close` sends `?only_if_stale=1`, so the
  session is closed only when the machine running it reported it and then went quiet for more than 35
  seconds; otherwise a 409 with `Problem["code"] == "session_not_stale"` and `Problem["liveness"]`
  `"fresh"` or `"unknown"`, and nothing is closed. `AgentSession` gains `CloseConditions []string`:
  set the option only when it includes `"only_if_stale"` (an older server ignores it and closes
  anyway). Without it the request is unchanged.

- **`AgentIntent.Double`** (`RunSteps`) (2026-10-21): true on a "tap" step is a double tap, as
  on an iPhone, to select a word in a text field (an editable input of type text, search, email,
  url, tel, password or number, or none; a textarea; an editable area; not inside a link or a
  button). On any other element, on a field the session cannot confirm is a text field, on a step
  that would need approval, or on a session whose browser cannot double-tap, the step is not run and
  nothing is sent. False (the default, omitted on the wire) is one tap.

- **Profile transfer (B-1171, 2026-10-21):** `Profile.TransferredOutAt` is set
  on the original a transfer leaves in the sender's trash (a timestamp only), null otherwise. A
  transfer now also carries `folder`, `tags`, `icon` and `note`, and is recorded as the audit
  actions `profile.transferred_out` / `profile.transferred_in`. New problem codes:
  `transfer_recipient_not_found` (404 on transfer to an unknown account) and
  `restore_sent_profile_needs_confirm` (409 on restore, only where the deployment switched the
  check on). The `transfer_refused` 409's `detail` no longer starts with `transfer_refused: `.
  `Profiles.Restore(ctx, id, &RestoreProfileOptions{ConfirmCopy: true})` sends `confirm_copy: true` to restore a sent profile anyway (a plain `Restore(ctx, id)` sends no body, as before).
- **`"agent_sessions:tabs"`** can appear as `RateLimitBucket.BucketKey` in
  `Account.RateLimits` (2026-10-18): the tab calls
  (`POST /v1/agent-sessions/:id/tabs`) count against their own limit, with the
  same figures as `"agent_sessions:steps"`, instead of `"agent_sessions:message"`.
  Tab calls and `RunSteps` do not use up each other's rate. `BucketKey` is a
  `string`, so nothing to change unless you switch on it.
- **`NetworkDetail` on `CreateAgentSessionRequest` and `LaunchProfileRequest`** (2026-10-16): ask
  for a session's network request detail (headers, timing, sizes, redirects). Default false; where
  the deployment does not offer it, true is refused with a 400 (code `"network_detail_not_offered"`).
  `AgentSession.NetworkDetail` (an `*AgentSessionNetworkDetail`: `Requested`, `Served`, `Reason`) is set on `Get` and the `Create`
  answer.
- **`AgentIntentResult.Count` and `AgentIntentResult.Page`** (2026-10-15): a successful
  "extract" by Selector with All, Index, Attribute or Property carries `Count`, how many elements
  matched (at most 1,000); when enabled on the deployment, a successful row of `RunSteps` carries
  `Page` (an `*AgentStepPage`: `URL`, `Title`), the page the session last reported when that step's result arrived. Both are nil on a replay of an
  Idempotency-Key: Driftstack returns them once and never stores them.
- **`AgentMessageResponse.OwnKeyFallbackReason`** (2026-10-16). On an account
  whose AI source is automatic, a `plan-executed`, `clarify`, `refuse` or
  `stopped` turn says why it ran on your own Anthropic key instead of the
  plan's AI credits: `"no_credits"`, `"credits_pending"`, `"debt"`,
  `"tasks_in_flight"` or `"credits_skipped"`. Empty on every other turn. The set is open: match the
  values you know.

- **`MaintenanceError`** and **`ErrMaintenance`** (2026-10-14; HTTP 503,
  type `https://errors.driftstack.dev/maintenance`). A session start
  (`AgentSessions.Create`, `Sessions.Create`, `Profiles.Launch`) is refused this
  way when every machine that could run it is in a booked maintenance window.
  Nothing was created, and sessions already running are not affected. `Until`
  is when the window ends (ISO 8601, UTC) and `RetryAfterSeconds` how long
  until then (the `Retry-After` header carries the same); send the same request
  again then — the same idempotency key is safe to reuse. `Code` is
  `"maintenance"`; `Retryable` is true unless the server says otherwise, and
  `IsRetryable` returns true.

- **`Account.Limits`** (2026-10-13): `GET /v1/account/limits` in one read:
  each rate-limit bucket (`plan`, `override`, `effective`, `source`) and the
  counted limits (`concurrent_sessions`, `saved_profiles`,
  `profile_restores_30d`, `saved_proxies`) with `usage` and `remaining`.
  Always the key's own account. New types `GetAccountLimitsResponse`,
  `AccountLimitsBucket`, `AccountLimitsOverride`, `AccountLimitsCap`,
  `AccountLimitsCapOverride`, `LimitFigure`.

- **`AgentSessionHistory.EntriesDropped`, and a full history no longer closes
  the session (2026-10-15).** When a call does not fit in the session's
  history (256 entries or 1 MiB), the server now drops the oldest entries from
  the history the agent works from and the session goes on: the first task and
  the newest entries are kept. This replaces the close described in the
  2026-10-12 `History` entry below. Dropped entries are not lost: `Transcript`
  still hands them to your callback under their own numbers. An entry's
  `Index` never changes, and `TranscriptLength` counts every entry ever
  written, dropped ones included, so the newest entry is
  `TranscriptLength-1`; `History.EntriesUsed` counts only the live history, so
  it is no longer the same number as `TranscriptLength` once entries were
  dropped. The new field `EntriesDropped *int` says how many were (0 until the
  first drop; nil from servers that close instead). A session still closes
  with ClosedReason `"transcript-limit"` (and `ConflictError.Warning()` Code
  `"history_full"`) only when one call alone needs more room than the history
  has after a drop, or when it has already dropped the most it can (4,096
  entries or 16 MiB). `Transcript` skips the new `transcript.rolled_off`
  stream event, as it skips any frame that is not a `transcript.entry`.
  `Transcript` now returns a `*TransportError` on the new `transcript.error`
  stream event: the server sends it, then closes the stream itself (code
  `"stalled"`, `"live_queue_full"`, `"backlog"`, `"access_ended"`,
  `"server_error"` or `"shutdown"`; the message names it). A long session's replay can also pass the SDK's
  8 MiB response limit, which returns a `*TransportError` too. So one call may not return every entry: call
  `Transcript` again with `LastEventID` set to the last `Index` you received;
  nothing is lost or repeated. Doc comments updated to match.
- **`"agent_sessions:steps"`** can appear as `RateLimitBucket.BucketKey` in
  `Account.RateLimits` (2026-10-12): `AgentSessions.RunSteps` now counts
  against its own bucket instead of `"agent_sessions:message"`. A list of
  steps runs no AI, so steps and `Message` no longer use up each other's
  rate. It is 40, then 30 a minute, for each session your plan runs at once,
  and grows when your session limit is raised. `Message` stays on
  `"agent_sessions:message"`. `BucketKey` is a `string`, so nothing to change
  unless you switch on it.
- **Two more agent-session models (2026-10-12): `"claude-sonnet-5-5"` (Claude
  Sonnet 5.5) and `"claude-haiku-5-5"` (Claude Haiku 5.5).** Both run on your own
  key and on Driftstack's included AI. Every
  earlier id stays accepted.
- **`AgentSession.History`, and `Warning` on a message or steps answer
  (2026-10-12).** A session keeps at most 256 history entries (and 1 MiB); the
  call that does not fit closes it with ClosedReason `"transcript-limit"`.
  `History` (`EntriesUsed`, `EntriesMax`, `EntriesLeft`, `NearlyFull`) says how
  much is left: a `RunSteps` call needs 1 free entry and an AI `Message` 3. It
  is nil on a closed session and in the rows of `List` and `Iterate` (use `Get`). While
  `NearlyFull` is true (fewer than 32 entries left, or the history close to
  its size limit) `AgentMessageResponse.Warning` is set with Code
  `"history_nearly_full"`, and `ConflictError.Warning()` returns Code
  `"history_full"` when a message or steps call is refused by a session that closed this way. New types
  `AgentSessionHistory` and `AgentResponseWarning`. Nil on older servers.
- **`AccountProxyMetadata.Changes` and `AccountProxySaveChange`
  (2026-10-10).** `CreateProxy` and `UpdateProxy` now say what a save changed
  in the proxy you sent. Today that is DNS addresses removed from a WireGuard
  config because a session cannot use them (loopback, link-local or
  cloud-metadata, multicast, reserved): each entry has `Field`
  (`"wireguard.dns"`), `Action` (`"removed"`), `Count`, `ReasonCode` and a
  one-sentence `Note`. `Changes` is nil when the proxy was stored as sent, and
  on every `ListProxies` row. It is a `*[]AccountProxySaveChange`, so
  `AccountProxyMetadata` stays comparable; the new field breaks unkeyed struct
  literals of `AccountProxyMetadata` (use field names). A WireGuard `dns`
  address in `192.0.2.0/24` or `198.18.0.0/15` is now accepted when
  `allowed_ips` cover it. Works against the API from 2026-10-10.
- **`CreateAgentSessionRequest.IdleTimeoutSeconds` and
  `AgentSession.IdleTimeoutSeconds` (2026-10-12).** A shorter idle timeout chosen at
  create (a `*int`, 120 up to the mode's default; shorter only; nil sends
  none). Enabled on the server since 2026-10-12 (API changelog); any other value is
  a 400 `*ValidationError` naming `idle_timeout_seconds`. A server that has it
  switched off ignores it as an unknown field (named in the
  `x-driftstack-unknown-fields` response header) and the session uses the
  default idle timeout.
- **`ListAgentSessionsQuery.Status` (2026-10-12).** `List` and `Iterate` with
  `Status` set list only the sessions with that status: `"provisioning"`,
  `"active"`, `"paused"` or `"closed"`, or `"open"` for every session that has
  not ended; `Iterate` keeps it on every page. Empty lists every session. Any
  other value is a 400 `*ValidationError` naming `status`. The new field
  breaks unkeyed struct literals (`ListAgentSessionsQuery{50, ""}`); use
  field names (`ListAgentSessionsQuery{Limit: 50}`).
- **`ConcurrencyLimitError.OpenSessionIDs` and `OpenSessionIDsTruncated`
  (2026-10-12).** On an agent-session create refused at the concurrent-session
  limit, the ids of the sessions holding the slots (newest first, at most 100)
  and whether there were more, so a leftover from an earlier run can be closed
  with `AgentSessions.Close`. `OpenSessionIDs` is nil when the server did not
  send them (an older server, a key that cannot list sessions, or the ids could
  not be read), which is not an
  empty slice.
- **An `extract` step can read one match by its position: `AgentIntent.Index`.**
  In a step you send with `RunSteps`, `Index` (a `*int`, 0 to 999) with a
  `Selector` reads the element at that position among every match, counting
  from 0 in page order, as a read of one element; a position the selector does
  not reach fails the step (`element_not_found`). Never with `All` set to true,
  `Body` or a `Property` (a 400 naming the field); `All` set to false beside it
  is the same as no `All`. An `Index` of 0 is sent; nil sends none.
- **An `extract` step can read every match: `AgentIntent.All`.** In a step you
  send with `RunSteps`, `All: true` with a `Selector` (and optionally an
  `Attribute`; never with `Body` or a `Property`) reads every element the
  selector matches, in page order, instead of the first. The step result
  carries them in `AgentIntentResult.Values` (`[]*string`, one per element,
  nil for an element without the `Attribute`; at most 200) and `Truncated`
  (true when the selector matched more than 200, an entry was cut to its
  first 100,000 UTF-16 code units, or the entries together reached 100,000
  and `Values` stops there). Driftstack returns them once and never
  stores them: the transcript, a replay of an Idempotency-Key and the logs
  carry the step without them, and the `Summary` says only how many were read.
  `All` beside `Body` or a `Property` on an `extract` is a 400 naming the
  field; on any other step it is ignored.
- **`AccountSelfProfile.TrialStatus` (2026-10-09).** The free trial in
  one word (`*string`, wire `trial_status`): `active`, `on_hold` (paused for a
  check), `used`, `unavailable_email` or `ended`. Sent only while the server
  runs its free-trial checks, and always for a trial on hold, one ended for a
  disposable address (`unavailable_email`) or one ended for reuse (`used`);
  nil otherwise and from an older server.

- **The Trash: kept 7 days, counts toward no limit, restores are limited
  (2026-10-08).** A deleted profile stays in the trash for at least 7 days
  (it was 30), then it is removed for good at the next daily clean-up. Profiles in the trash count toward no limit:
  `Profiles.Delete` frees the slot at once, and `Permanent: true` and `Purge`
  are no longer needed to free one. What changed in the SDK:
  - `Profile.PurgesAt` (`*time.Time`, wire `purges_at`): on a profile in the
    trash, the earliest time the profile is permanently deleted (at least 7
    days after the delete; removal follows at the next daily clean-up); nil
    on a live profile and from a server older than the field.
  - `Profiles.Restore` needs a free slot, and each account may restore a
    limited number of profiles in any rolling 30 days (10% of the plan's
    profiles, never fewer than 3; Enterprise is a flat 100). Both refusals are a `*QuotaExceededError`
    (429). `QuotaExceededError` gains `Code`, `WindowDays` and
    `NextRestoreAt`, and the constants `QuotaCodeRestoreCap`,
    `QuotaCodeRestoreNeedsSlot` and `QuotaCodeOverPlanLimit`.
    `QuotaCodeRestoreNeedsSlot` (`RecordType` `"profile"`): the account's live
    profiles are at the plan's number; delete one or choose a bigger plan,
    then restore. `QuotaCodeRestoreCap` (`RecordType` `"profile_restore"`):
    the plan's restores are used up; `Limit`, `Current`, `WindowDays` (30) and
    `NextRestoreAt` (ISO 8601, when the next one is available) are set. A
    refused restore changes nothing and uses none of the plan's restores.
    Existing keyed `QuotaExceededError` literals compile unchanged.
  - The profile limit's refusal (create, clone, import, snapshot restore) no
    longer carries a code. `QuotaCodeProfileCapTrash` is declared and marked
    deprecated: it is no longer sent since 2026-10-08; profiles in the Trash
    count toward no limit. `QuotaExceededError.TrashCount` stays readable and
    is always 0; `Current` is the account's live profiles.
  - `AccountSelfProfile.ProfileRestoresUsed` and `ProfileRestoresLimit`:
    restores from the trash used in the rolling 30 days, and the number the
    plan allows. Both are 0 from a server older than the fields.
    `ProfileCount` and `ProfileCap` both count live profiles only.
- **`ListProfilesQuery.Status`: list the trash.**
  `Profiles.List(ctx, &ListProfilesQuery{Status: ProfileListTrashed})` lists
  the profiles in the trash (the same rows as `Profiles.ListTrash`), and
  `ProfileListActive` (or no `Status`, the default) the live ones. Each
  trashed profile carries `PurgesAt`, the earliest time it is permanently
  deleted. The
  trash comes
  back whole, in one page: `Limit` and `Cursor` are not applied, `HasMore` is
  false and `NextCursor` is nil. `Status` is a `ProfileListStatus`
  (`ProfileListActive`, `ProfileListTrashed`); `Profiles.Iterate` carries it to
  every page. A query with no `Status` is unchanged.
- **`PublicArchetype.Browser` and `PublicArchetype.BrowserVersion`: which
  browser an entry runs.** `GET /v1/archetypes` now names each entry's browser:
  `Browser` is currently `"safari"` or `"chrome"` (Chrome for iPhone), and
  `BrowserVersion` is that browser's version. `Browser` is an open string:
  treat a value you do not know as another browser. Both are empty from a
  server older than the fields, and such an entry is Safari. `SafariVersion` is
  unchanged and is set on every entry; on a Chrome entry it is the Safari
  release Chrome for iPhone is built on, never the Chrome version.
- **`AgentIntent.ValueOmitted` on a stored `type` step.** A `type` step read
  back from a session's transcript, the live transcript stream, a turn
  replayed under its `Idempotency-Key` or a recipe has no `Value` (Driftstack
  never stores a typed value) and has `ValueOmitted: true`, so it is never read
  as a clear. Only a saved credential's placeholder, or an empty value for a
  clear, is kept.
- **`Recipe.Notice`.** Set on the answer to a save when any step comes from the
  session's stored copy (the session ended, or the server restarted while it
  ran): those steps have no typed values, selector words cut to `…` and each
  address cut to its site, so they may need to be re-recorded.
- **`AgentSession.ClosedReasonDetail`: why a session ended, in a sentence.**
  `closed_reason` as one plain sentence you can show a person (for example
  "The browser running this session stopped unexpectedly. Reopen the session
  to continue."),
  `nil` while the session has not ended. A closed session whose reason has
  no sentence of its own gets a generic one. The wording may change: branch on
  `ClosedReason`. A `409` for a closed session carries it beside
  `closed_reason`: `(*ConflictError).ClosedReasonDetail()` returns it (empty
  for a paused session and from an older server).
- **`AgentSessions.AddTokens(ctx, id, addTokens)`: add tokens to a running
  session.** `POST /v1/agent-sessions/{id}/budget` adds `addTokens` to the
  session's `token_budget_total` and `token_budget_remaining` in one step, so a
  long job keeps its page, cookies and transcript instead of starting over.
  Only a running session can be topped up (`409`,
  `code: "session_not_running"` otherwise), and the total may not pass
  10,000,000 (`409`, `code: "token_budget_cap_exceeded"`, with
  `max_add_tokens`).

- **`AgentSessions.Reopen(ctx, id, opts)`: start a new session like an ended
  one.** `POST /v1/agent-sessions/{id}/reopen` starts a NEW agent session with
  the configuration of one that has ended — the same proxy, profile, device,
  mode, model, token budget and `stop_on_exit_ip_change` — and none of its
  history: the new session starts with an empty transcript and a full budget.
  Allowed once the session has ended and for 7 days after its `closed_at`; a
  running session answers `409` (`code: "session_not_ended"`), an older one
  `410` `*SessionDestroyedError` (`code: "reopen_window_passed"`). It is a new
  session for your plan's limits and billing, with every refusal `Create`
  gives. `ReopenOptions` carries `IdempotencyKey` and `ByokAPIKey`, as
  `CreateOptions` does. `AgentSession` gains `ResumedFrom` (`*string`): the
  ended session a reopened one came from, or nil.

- **WireGuard `mtu` and `persistent_keepalive`; VPN checks run the full check.**
  `AccountProxyVpnConfig` gains `MTU` and `PersistentKeepalive` (`*int`),
  and the `WireGuard` map on `AccountProxyInput` accepts `"mtu"` (1280–1500)
  and `"persistent_keepalive"` (0–65535); any other key is refused with a
  `400` naming it. `AccountProxyTestResult` gains `CheckRan` (`"full"` on a
  quick check of an OpenVPN or WireGuard proxy, which runs the full check
  because a VPN can only be checked by bringing its tunnel up). Saves now
  refuse a split-tunnel `allowed_ips`, an unbracketed IPv6 `endpoint`, an
  OpenVPN file with a bare `auth-user-pass` but not both credentials, and a
  VPN server name that resolves to a private address.

- **A site's HTTP sign-in sheet is a dialog: kind `"http_auth"`.** Additive.
  A site that answers with an HTTP Basic or Digest challenge (a 401) shows
  the browser's sign-in sheet, reported as an open dialog whose kind is
  `"http_auth"` and whose message is `Sign in to <host>`;
  `AgentDialogStepResult.Kind` and `AgentStepWarning.Dialog` may carry it.
  Answer it with a `"dialog"` step: `"dismiss"` is Cancel, and `"accept"` with
  `Text` set to `"<username>:<password>"` signs in — each part a whole
  `{{credential:<name>}}` or literal text, e.g.
  `"{{credential:username}}:{{credential:password}}"` — or to one saved
  credential's placeholder whose value is `username:password`. Over a plain
  `http` address a saved credential is not sent. The text is never stored or
  returned.

- **Delete a profile permanently in one call: `Profiles.Delete(ctx, id, &DeleteProfileOptions{Permanent: true})`.**
  Additive: `Delete` takes an optional `*DeleteProfileOptions`, so existing
  calls compile unchanged (a method value or an interface that spells the old signature is the exception: see **Upgrading from v0.7.0**) and still move the profile to the trash, where it
  is kept for 7 days and counts toward no limit. With `Permanent: true` the
  request carries `?permanent=true`: a live profile is moved to the trash and
  purged, a trashed one is purged, and it cannot be undone.
  A profile with a live session is refused with a 409 `*ConflictError` and
  nothing is deleted. `Purge` still does the same for a profile already in
  the trash. `QuotaExceededError` gains `TrashCount` (0 when the server does
  not send it); since 2026-10-08 it is always 0, see the Trash entry above.

- **A read that shows a saved credential's placeholder says so:
  `ShowsPlaceholder`.** Additive. `AgentIntentResult` gains
  `ShowsPlaceholder *bool` (`json:"shows_placeholder,omitempty"`). A field
  Driftstack typed a saved credential or a session secret into holds the real
  value, but an `"extract"` of it reads back the placeholder
  (`{{credential:cred_…}}`), because a saved value is never read back; such a
  result now has `ShowsPlaceholder` true. Check it before comparing a
  read-back with the value you expected — a card field that keeps only digits
  reads back the handle's digits, not the stored number. Nil on every other
  result, including a placeholder the page wrote itself.

- **A tap that opened a JavaScript dialog says so: the `"dialog_opened"` step
  warning.** Additive. `AgentStepWarning` gains `Dialog string`
  (`json:"dialog,omitempty"`). A tap that opened an alert, a confirm, a prompt
  or a leave-page prompt — none was open when it was sent, one is open after —
  is a `"success"` with `Warning.Kind == "dialog_opened"` and `Dialog` its
  kind (`"alert"`, `"confirm"`, `"prompt"` or `"beforeunload"`; empty when the
  session did not report it) instead of `"effect_unknown"`. Neither the
  warning nor `Summary` carries the dialog's text. Answer the dialog with a
  `"dialog"` step; do not tap again.

- **The upload answer's type, with its new `Code`: `AgentSessionFileUpload`
  and `AgentSessionFileHandle`.** Additive. The 200 answer of
  `POST /v1/agent-sessions/{id}/files` may carry a `Code`
  string with `Status` `"error"`. The known values: `upload_origin_changed` — the session's page moved to another
  site after the upload started, so the file was not kept; upload it again on
  the page that needs it. `upload_no_origin` — the session's page has no web
  address yet; open the page first, then upload. Nothing was stored in either
  case. More codes may be added, so branch on the ones you know and show
  `Reason` otherwise. Any other failure leaves `Code` empty.

- **`AgentSessionFrame.URL`, `URLMasked` and `URLTruncated`: a frame's address
  with its query.** Additive; `Address` is unchanged. `URL` is
  scheme://host[:port]/path?query (never the fragment), nil where `Address`
  is nil, except a frame on the top page's own host and path whose `URL`
  differs from the page's (another query): `Address` is nil there and `URL` is
  set. Several hosted fields from one provider often share one
  host and path and differ only in the query (`?componentName=cardNumber`
  against `?componentName=cardExpiry`), so `Address` alone shows them as one
  value; take a `FrameBySrc` text from `URL` to target one. The value of every
  credential-style query parameter (`client_secret`, `token`, `password` and
  the like) reads `REDACTED` (`URLMasked`). `URL` is at most 1000 characters
  (`URLTruncated` when cut). Driftstack does not store it.
- **Answering a JavaScript dialog: the `dialog` step.** Additive. A page's
  alert, confirm, prompt or leave-page prompt blocks every other step until it
  is answered. `AgentIntent` gains `Text *string` beside the existing `Action`
  (`"accept"` or `"dismiss"` on a `"dialog"` step; `Text`, at most 1,000
  characters, with `"accept"` only, is typed into a prompt first — a pointer,
  so an empty answer is sent and no answer is not), and `AgentIntentResult`
  gains `Dialog *AgentDialogStepResult` (`Handled`, `Kind` when known,
  `Action` — never the text). With no dialog open the step succeeds with
  `Handled` false. `Text` on a dismiss, or for an open dialog that is not a
  prompt, is a 400 on `RunSteps`. Only on a session whose browser can answer
  dialogs; on any other the step fails unsent. The text typed into a prompt is
  never stored or returned: every copy of the step after it is sent shows
  `{{prompt text not stored}}` in `Text`, and a step carrying that marker is
  never answered. An `"accept"` of a `confirm` or a leave-page prompt whose
  message names a purchase, a payment or an account deletion stops for
  approval (`confirmation_required`) like such a tap.

- **A step's frame can be found by its address or name when it runs:
  `FrameBySrc` and `FrameByName`.** Additive: `Frame []int` and every
  existing `FrameLevel` encode byte for byte as before. A frame's number goes
  stale when the page's scripts add or remove frames between `ListFrames` and
  the step, so a level of `FramePath` in a step sent with `RunSteps` may now be
  `FrameBySrc("js.example-pay.com")` (the frame whose address, or whose
  iframe's `src`, contains that text; 1 to 512 characters) or
  `FrameByName("card-number")` (the frame whose iframe's `name` is exactly that
  text; 1 to 256 characters), encoded as `{"src": …}` / `{"name": …}`.
  `FrameLevel` gains `Src` and `Name` and `IsQuery()`; an answer carrying such
  a level is read into `FramePath`. The browser finds the frame when the step
  runs, and exactly one frame must match: none, or more than one, and the step
  fails with nothing done. Only a session whose browser can find a frame this
  way runs such a step; on any other it fails unsent ("this browser cannot
  find a frame by its address or name yet"). A saved credential is never typed
  into a frame named this way.
- **`Archetype` on `CreateAgentSessionRequest`, and `Archetype` /
  `ArchetypeSource` on `AgentSession` and `ArchetypeSource` on `Session`.** A
  session created without a profile or archetype now runs as a fresh visitor
  on a random current iPhone the plan includes, a different one from session
  to session (until now every such session was the same default device); set
  `Archetype` to pin a device, or `ProfileID` to keep an identity between
  runs. The session says what it got: `Archetype` names the device and
  `ArchetypeSource` is `"explicit"`, `"profile"` or `"random"` (nil on
  sessions created before the server recorded it, and from older servers).

- **`AgentSessions.ListFrames(ctx, id)`: the embedded frames of the session's
  page, as its browser numbers them now** (`GET /v1/agent-sessions/{id}/frames`).
  Each `AgentSessionFrame` has the `Path` a step's `frame` names in
  `RunSteps`, the host and path of the document it holds (`Address`, never a
  query or fragment, or nil), its `Name` (one line, at most 60 characters) or
  nil, `Displayed` and `ZeroSize`;
  `AgentSessionFrameList.Truncated` says the browser stopped listing early. A
  read: nothing on the page changes. The server now checks a `RunSteps` frame
  step against the browser's own list for that call — any path it lists, with
  your selector as written — and a frame step after one that may change the
  page, or after a wait, against a fresh list right before it is sent. On a
  session whose browser can read an element inside a frame, an `extract` step
  with a `Selector` (and an `Attribute`) may carry `Frame` too.
- **An `extract` step can read what an element holds NOW: `AgentIntent.Property`.**
  One of `value`, `checked`, `selected`, `selectedIndex`, `outerHTML`,
  `innerHTML`, `textContent`, `name`, `id`, `type`, `autocomplete`,
  `placeholder`, `disabled`, `readOnly`, `required`, with a `Selector` only
  (never with an `Attribute` or `Body`; any other name is a 400). An attribute
  is what the page's markup said — `Attribute: "value"` on a field someone
  typed into reads the markup's starting value — and a property is what the
  field holds now. The step result carries it in `AgentIntentResult.Value`, a
  `json.RawMessage`: a string; a boolean for `checked`, `selected`,
  `disabled`, `readOnly`, `required`; a number for `selectedIndex`; `null`
  when the element has no such property; nil on every other step.
  `ValueTruncated` is true when a string was cut to its first 100,000 UTF-16
  code units. Driftstack returns the value once and never stores it: the
  transcript, a replay of an Idempotency-Key and the logs carry the step
  without it. Only on a session whose browser can read a live property; on any
  other the step fails unsent ("this browser cannot read a field’s live value
  yet").
- **A read by selector that matched no element is a failed step**
  (`element_not_found`, its reason naming the selector and, inside a frame,
  the frame), never a success with nothing in it.

- **`Diagnosis.Category == "dialog_open"`** (documented on
  `AgentFailureDiagnosis`; additive — `Category` is a `string` and the set was
  always open, so no code changes). A step a page's open JavaScript dialog (an
  alert, a confirm, a prompt or a leave-page prompt) stopped is a failed step
  with this category: the dialog is still waiting for an answer, so the step
  could not run, and the session is healthy. If the step was a tap or typing,
  that input WAS delivered — the dialog is what it opened — so `Retryable` is
  false and the step is not to be repeated; a read, a wait or a navigation
  never ran and carries `Retryable` true for once the dialog is answered. The
  turn stops on the row, and `Reason` says so in words; it never carries the
  dialog's text. Answer the dialog with a `"dialog"` step (see above), or in
  the live view, then continue. Sessions whose browser does not yet report an open
  dialog go on failing such a step the way they did before.

- **`AgentIntent.FramePath` and `FrameLevel`: a frame inside a shadow root,
  named by its iframe's selector.** Additive: `Frame` (`[]int`) is unchanged,
  and a program that sets or reads positions builds and runs as before. A frame
  whose iframe sits inside a shadow root (a web component's own markup) has no
  position among the page's frames, so on a session whose browser can enter
  such a frame a level of its path is a string: the selector of that iframe
  element, with `>>>` stepping into a shadow root, 1 to 1024 characters. The
  AI is shown such frames when it looks at the page, and a step you send with
  `RunSteps` may name one by that selector path; `ListFrames` lists numbered
  frames only for now. `FramePath` (`[]FrameLevel`) holds every path level
  by level — `FrameAt(0)`, `FrameBySelector("checkout-form >>> iframe")`;
  `IsSelector()` says a level is a selector. A
  step read from an answer holds its path in exactly one of them: `Frame` when
  every level is a position (read exactly as before), `FramePath` when a level
  is a selector, so editing `Frame` on a step you read and sending it back
  sends the edit. On a step you send, `FramePath` is sent when it is set, and
  `Frame` otherwise; both set to different paths, a negative position, or
  `FrameBySelector("")` is an encoding error rather than a path the server
  would read as another frame. A step naming a selector level the browser's own
  list of the page's frames does not hold, or any on a session whose browser
  cannot enter such a frame, is a failed row and nothing is sent. `FrameLevel` is comparable; `AgentIntent`
  already was not. As before, decoding into an `AgentIntent` that already
  holds values keeps the fields the JSON does not name.

- **Say why you close a session (2026-10-07): `AgentSessions.Close(ctx, id, driftstack.CloseOptions{Reason: "user_stop"})`,
  read back as `AgentSession.CustomerCloseReason`.** `Close` takes an optional
  `CloseOptions`, so existing calls compile unchanged and send the request they
  always sent (a method value or an interface that spells the old signature
  is the exception: see **Upgrading from v0.7.0**). `Reason` is one of
  `user_stop`, `new_chat`, `opened_other_chat`,
  `chat_deleted`, `signed_out`, `switched_account` or `app_quit`; any other
  value is refused with a 400 and the session is not closed. An empty `Reason`
  sends none, and a server older than the parameter ignores it. Only the call
  that actually closes the session records it. `AgentSession.CustomerCloseReason`
  (`*string`) is nil while the session runs, when it ended another way, when no
  reason was stated, and on older servers; read a value you do not recognise as
  nil.

- **`AgentUsage` adds up the whole turn: `TurnModelCalls`, `TurnInputTokens`,
  `TurnCacheReadTokens`, `TurnCacheWriteTokens`, `TurnOutputTokens` and
  `TurnBudgetDebitedTokens`** (all `*int`). `AnthropicInputTokens` is the
  prompt of one model call, the one that made the turn's first plan, not the
  turn; the `Turn*` fields count every model call of the turn.
  `TurnBudgetDebitedTokens` is what the turn took from the session's token
  budget, the per-turn cost figure to read. Set on turns the AI planned; nil
  on other turns and from an older server.

- **A `scroll` can go sideways or by a named amount (preview).** On an account
  the preview is switched on for, `Direction` also takes `"left"` and
  `"right"` (a page wider than the screen), and `AgentIntent.Amount` says how
  far in words instead of `AmountPx`: `"one_screen"` (a little less than one
  screen), `"to_top"` (with `"up"` only) or `"to_bottom"` (with `"down"`
  only). Never set both. On any other account a `"left"` or `"right"` scroll
  is not run, as before, and an `Amount` set to one of those words is refused
  with a 400 naming `steps.<i>.amount`.

- **A `wait` can end on the page address: `Condition` `"url_matches"`
  (preview).** On an account the preview is switched on for, a `wait` with
  `Condition: "url_matches"` ends once the page address contains `URL`,
  exactly as written (case counts; plain text, never a pattern; as the browser
  writes the address: printable ASCII, a space or any other character
  percent-encoded; 1 to 4,096 characters; never beside `Selector` or
  `Frame`). On any other account the step is not run, as before.

- **`AccountProxyMetadata.NarrowedBy` (new field).** A narrow proxy row
  (`MemberView` true) may say why it is narrow: `"team_member"` (a team
  member, who may not launch through the team's proxies) or `"key_scope"` (a
  key without `account_owner`; the ID still works as a `ProxyID`). Sent only
  when the server turns read-key listing on. Empty from a server that does not
  send it, which narrows rows for team members only: read empty as
  `"team_member"`. No method changed, and `ListProxies` still needs a key with
  the `account_owner` scope.

### Changed

- **A struct of yours that embeds `AgentIntent` (or `*AgentIntent`) is now encoded and decoded as
  `AgentIntent` alone, and your own fields are left out.** `AgentIntent` now
  has `MarshalJSON` and `UnmarshalJSON` methods (they write and read
  `FramePath`), and `encoding/json` uses a method promoted from an embedded
  field for the whole struct. Nothing stops compiling and no error is
  returned: ``struct { driftstack.AgentIntent; Extra string `json:"extra"` }``
  with `Kind` `"tap"` and `Selector` `"#a"` encodes as
  `{"kind":"tap","selector":"#a"}`, where v0.7.0 also wrote `"extra"`, and
  decoding `{"kind":"tap","extra":"x"}` into it leaves `Extra` empty. This
  reaches you only if you encode or decode such a struct yourself; the SDK's
  own methods send and read `AgentIntent` values directly. To keep your
  fields, give the field a name (`Step driftstack.AgentIntent`), which nests
  the step under that name, or write `MarshalJSON` and `UnmarshalJSON` for your
  struct that handle the two parts separately.

- **Step results while the browser cannot be reached** (2026-10-19): a step that
  needs something the browser must first say it can do (a read of a field's live value
  (`property`), emptying a field, answering a dialog or a sign-in prompt, a tap at a point), on the
  page itself, sent while the session's browser cannot be reached or has not yet said what it can
  do after reconnecting (an API restart, a reconnect, a shutdown), used to fail with
  `diagnosis.category` `invalid_request`, not retryable. It now fails as a step that could not be
  sent: `session_error`, `retryable: true` (`retryable: false` on an ended session), so wait about
  10 seconds and send it again. A list of steps that could not be checked for secrets in time
  because the server was busy or restarting is answered the same way. A program that branched on
  `invalid_request` for these cases now sees `session_error`; cap your retries.

- **More step results while the browser cannot be reached** (2026-10-20): the same
  answer (`session_error`, `retryable: true`; `retryable: false` on an ended session) now covers a
  swipe, a choice from a list, and a step that names an embedded `frame` (at `POST /steps` and while
  the steps run), which used to fail with `invalid_request` at that moment. A step naming a `frame`
  while the page's frames could not be listed yet, on a browser that can list them, now fails with
  `condition_not_met`, `retryable: true` (it was `invalid_request`). The frame list
  (`GET /v1/agent-sessions/{id}/frames`) answers `409` `frames_not_listed` (`retryable: true`)
  instead of `frames_unsupported` while the browser cannot be asked. A step wrong on its own is
  refused as before.

- **The default agent-session model is Claude Sonnet 5.5 (2026-10-12).** A
  session created with an empty `Model` now runs `"claude-sonnet-5-5"` (it was
  `"claude-sonnet-5"`). A session
  that names its model keeps it, and an existing session keeps the model it was
  created with.
- **An `idle` wait, and the wait before a list's first tap or type on a new
  page, count a page showing its content as loaded 3 seconds after its
  document was read.** Rolling out: on only for the accounts it has been
  turned on for so far; on every other account such a page counts as loaded
  only once it has finished loading, as before. A page whose document has been
  read and shows content, but which is still fetching other files (adverts,
  trackers), used to hold an `idle` wait until its time ran out (a `"failure"`,
  `condition_not_met`); it now settles 3 seconds after its document was read.
  A page with nothing in it yet still waits.
- **An `idle` wait that ran out its time on a page already showing its content
  is now a warned success, not a failure: the `"page_still_loading"` step
  warning.** Rolling out: on only for the accounts it has been turned on for
  so far; on every other account such a wait is still a `"failure"`. Such a
  step used to be a `"failure"` ("waited 5 s; the page is
  still loading", `condition_not_met`); it is now a `"success"` whose
  `Warning.Kind` is `"page_still_loading"`, and the steps after it ran. The
  `AgentStepWarning` doc comment names the kind (`Kind` stays a plain string).
  A program that counted that failure now sees a success: read the warning. A
  blank page, a verification check or an error page, and a wait that ran out while a new page was still loading in place of the one on screen (also when it is the same address, such as a reload or a form sent to its own address), or before the browser reported its last page load settling on the address it started loading (a load the site redirected elsewhere, at times a `back`), or in a session whose browser has reported no page loads, are still a `"failure"`.
- **A selector tap refused because its control is off the screen while an
  embedded frame covers the whole screen (a consent wall, for example) is
  `element_covered`, not `target_unverified`.** A control off to the side of
  the screen keeps its own off-to-the-side reason. Rolling out: on only for the
  accounts it has been turned on for so far; on every other account such a
  tap is still `target_unverified`. Its `Reason` is "nothing was
  tapped: a notice or overlay is covering the page; close it first". Both are
  not retryable; a program that branched on `target_unverified` for it now
  sees `element_covered`.
- **A selector that is a comma list and a `>>>` shadow path at once is refused
  before it is sent.** A step whose selector has a comma at its top level and
  a `>>>` (for example `host-a, host-b >>> button`), in `RunSteps` or an AI turn,
  now fails without being sent: `diagnosis.category` `invalid_request`,
  not retryable, and a `Reason` that is the step's name (`interact:tap`, `interact:type`,
  `extract`, `wait` and so on) followed by "a comma list cannot be combined with >>> yet: split it into separate steps, or use :is() without >>>". In a list of steps a
  refused step other than a `wait` ends the list, as any step that cannot be
  sent does. It used to be sent, and the browser took the shadow root of
  whatever the first part matched, so the list's other branches never
  applied. Split it into one step per branch, or write the alternatives as
  `:is(…)` without `>>>`. A comma inside any parentheses (`:is()`, `:not()`,
  `:has()` …), inside `[…]` or quotes, or escaped as `\,` is not a top-level
  comma and is unchanged. A `scroll` by selector on a browser that cannot
  scroll to a selector is a plain scroll and is not refused.
- **`index` on a step that is not an `extract` is a 400 on
  `RunSteps`.** It was dropped, so a tap, type, wait or scroll acted on the
  first match of its selector and reported success. It is now refused
  (`validation-failed`, `steps.<i>.index`) and nothing in the list runs.
  Only an `extract` reads a match by its position (`Index`).
- **Coming: a step field its kind does not take will be a 400 on
  `RunSteps`.** Nothing else changes yet: today the server drops a field a step's
  `Kind` does not take, and the step runs without it. A later server release
  will refuse it with a 400 (`validation-failed`) naming `steps.<i>.<field>`,
  announced in the API changelog first. `AgentIntent` sends only the fields
  you set (`omitempty`), so set only your step's own fields (`All` on a step
  that is not an `"extract"` is such a field; `Index` there is already
  refused, above). A key sent as JSON
  `null` is not set and stays accepted.
- **A `tap_at` in `RunSteps` needs no screenshot.** It is no longer refused
  with "no screenshot has been taken since the page last changed": the point
  is sent, with the session's own check that it lands on something on the
  screen.
- **A step result whose text could not be checked in time says so:
  `AgentIntentResult.Withheld`.** `*bool` (`json:"withheld,omitempty"`). Once
  a saved credential or session secret has been typed in a session, every step
  result is checked for it before it is returned; in the rare case that check
  does not finish in time, the result now carries `"withheld": true`, and a
  property read's `Value` is JSON `null` (with `ValueTruncated` false and no
  `ShowsPlaceholder`). It used to hold the note
  `(not shown: this text could not be checked in time)`, or keep a boolean or
  number as read. `Summary` is unchanged. Check `Withheld` before reading
  `Value`: that `null` says nothing about the page. A read tried again usually
  returns it.
- **A session start refused for maintenance is a `*MaintenanceError`, and the
  client retries it.** v0.7.0 has no type for the 503 the API sends when every
  machine that could run a new session is in a booked maintenance window, so
  it returns an `*UnknownError` (`Status` 503) that `IsRetryable` reports
  false. v0.8.0 returns a `*MaintenanceError` (see **Added**), `IsRetryable`
  reports true, and the client's own retry loop sends a request that carries
  an Idempotency-Key again, up to `RetryConfig.MaxRetries` times (3 by
  default, waiting under 2 seconds in all), before it returns the error; a request
  without a key is still sent once. A program that matched `*UnknownError`
  with `Status` 503 here: match `*MaintenanceError` or `ErrMaintenance`, and
  send the request again after `Until`.

### Deprecated

- **`ListArchetypesResponse.DefaultArchetypeID` and `PublicArchetype.IsDefault`.**
  There is no default device. `IsDefault` is false on every entry, and
  `DefaultArchetypeID` names one model open for new profiles (empty when none
  is) but is not what a create gets: ignore both. A profile created without
  an `Archetype` (`CreateProfileRequest`) gets a randomly chosen iPhone model
  from those your plan includes that are open for new profiles, and keeps it.
  Both fields stay and are still decoded.

### Fixed

- **The package Quickstart (`doc.go`, the pkg.go.dev landing page) runs as
  written on hosted Driftstack.** It called `client.Sessions.Create(ctx, nil)`,
  which hosted Driftstack refuses with a 422 `*ProxyRequiredError` (every
  session goes out through one of your saved proxies), and then
  `client.Sessions.Navigate`, which answers 503 on every hosted session. It now
  creates an agent session with `ProxyID`, waits for `IsReady`, runs a
  navigate and an extract with `AgentSessions.RunSteps`, and closes the session
  with a `defer` (returning on an error past that point, so the close runs).
  No code changed.

- **The README and the `quickstart`, `goroutine_pool`, `scraping_pipeline` and
  `agent_chat` examples wait for `IsReady()`.** They waited while `Status`
  was `"provisioning"`, which an agent session never reads (it is `"active"`
  from the moment it is created), so they went on at once without waiting
  for the browser. Code copied from them: wait for `IsReady()` instead, and
  stop when `Status` is `"closed"` (`ClosedReason` says why). The README's
  error example and `error_handling` now create an agent session with a
  `ProxyID` and an idempotency key. No code in the package changed.

### Documentation

- **`(*ByokAnthropicRequiredError).KeyRejectedReason()`** can be `"organization_disabled"`
  (2026-10-20): a message refused because Anthropic disabled the organization behind your own key,
  or because that account has no credit left (`"billing"`), now answers this 502 with
  `KeyRejected()` true instead of a 500 `*InternalError`. Resolve it with Anthropic or use a key
  from another organization. The field stays an open string.

- **`AgentSessions.Message` docs** (2026-10-13): a 503 `*FeatureUnavailableError` with
  `Problem["code"] == "ai_provider_unavailable"` is temporary (Driftstack's included AI is
  unavailable; nothing ran): wait `Problem["retry_after_seconds"]` and send the message again
  with a new idempotency key. The cannot-record-keys advice is for a 503 without a code only.
- **`FeatureUnavailableError` docs and the `agent_chat` example** (2026-10-18): the type
  doc names the 503s worth calling again (`dispatch_no_live_node` on Create, `StopUnconfirmed`,
  `ai_provider_unavailable`), and
  the example tells the user to wait and resend with a new idempotency key on
  `ai_provider_unavailable` instead of "AI tasks are unavailable on this deployment".

### Upgrading from v0.7.0

Two methods gained an optional last argument:

- **`AgentSessions.Close`** is now
  `Close(ctx context.Context, agentSessionID string, opts ...CloseOptions) error`.
- **`Profiles.Delete`** is now
  `Delete(ctx context.Context, profileID string, opts ...*DeleteProfileOptions) error`.

Every call compiles and behaves as before. What stops compiling is code that
spells the old signature: a method value stored in a variable or field of type
`func(context.Context, string) error` (`f = client.AgentSessions.Close`), or
an interface of your own with `Close(context.Context, string) error` or
`Delete(context.Context, string) error` that `*AgentSessionsResource` or
`*ProfilesResource` must satisfy (a test double, say). The compiler names each
such line. To fix one, add the optional argument to your type
(`func(context.Context, string, ...driftstack.CloseOptions) error`, or
`...*driftstack.DeleteProfileOptions` for `Delete`), or wrap the call in a
function of the old shape:
`func(ctx context.Context, id string) error { return client.AgentSessions.Close(ctx, id) }`.

A struct literal without field names, such as `ListAgentSessionsQuery{50, ""}`,
stops compiling for every struct that gained a field (among them
`ListAgentSessionsQuery`, `AccountProxyMetadata` and `AgentSession`): name the
fields. No type that was comparable in v0.7.0 stopped being comparable, and no
exported name was removed.

## [0.7.0] - 2026-10-04

v0.7.0 adds to v0.6.0 and removes nothing, and every type that was comparable
in v0.6.0 still is. Two additions change, with no compile error and no runtime
error, how a struct of yours that embeds `UpdateProfileRequest`, `Session` or
`CreateSessionResponse` is encoded to or decoded from JSON. If your program
has one, read **Changed** below first. Upgrade with
`go get github.com/driftstackdev/driftstack-go@v0.7.0`.

### Added

- **`AgentSessions.RunSteps(ctx, id, steps, opts)`: run steps you already
  know, without the AI** (`POST /v1/agent-sessions/{id}/steps`), with
  `RunStepsOptions`. `steps` is a list of up to 8 `AgentIntent`s, the
  vocabulary a message's `Intents` use; they run in order, as written, through
  the same checks a message's steps go through, with no planning, no read-back
  and none of the AI budget (no `Usage` and no `Answer` on the result). The
  response's `Kind` is `"plan-executed"` (`Intents`, `Results`, `OK`, and
  `Notice` / `NoticeReason` when the run ended early for a reason no step
  says) or `"stopped"` when you called `Stop`. A step the session cannot run —
  one outside the vocabulary, an address on a private network or carrying a
  user name or password, a key no iPhone keyboard has, a native list, a frame
  the page did not list or this device cannot act in — is a failed step in
  `Results` whose `Reason` says why; nothing after it is sent, and the steps
  after it are listed in `Intents` with no result. A `"type"` step with text
  adds to what the field holds; one with an empty `Value` clears it (`RunSteps`
  always sends a type step's value, empty included). A wait that times out
  does not stop the run. More than 8 steps is a 400 `*ValidationError`; nothing
  is cut. `RunStepsOptions.ApproveConsequentialActions` approves a step a
  previous call stopped at (`"confirmation_required"`); it counts only when
  that call is the session's latest and `steps` is the rest of its list from
  the stopped step on. `IdempotencyKey`, `Timeout`, `OnStep` and `OnEvent`
  work as on `MessageOptions`; a key used for a message cannot be reused here.
  It needs an account key with `write`, and shares the message rate limit and
  the running-turns limit with `Message`. A session a person has control of,
  or one in manual mode, returns a 409 `*ConflictError` and nothing runs. Pass
  nil for `opts` when none is needed.

- **`AgentTranscriptEntry.Origin`.** `"steps"` on the one transcript entry a
  `RunSteps` call writes (steps you sent and ran as written, not planned by
  the agent); empty on every other entry.

- **A turn's `Answer` can name the selector of any control on the page, and
  is no longer cut at 512 characters.** Asked "what is the selector of the Pay
  button?" or to list a page's buttons with their selectors, the answer quotes
  the selectors the agent was shown for the page it ended on (`#pay`).
  `Answer` is now at most 4,000 characters (it was cut at 512, which could stop
  inside a selector); a longer one is cut after its last whole line and ends
  with `… (the rest was cut for length)` on a line of its own. Its line breaks
  are kept, so a list asked for one control per line comes back one per line;
  the transcript entry holds the same text on one line. A CSS selector written
  in the message is used exactly as written.

- **`AgentIntent.Attribute`: an extract that reads one attribute of an
  element.** Additive. The server's step vocabulary has let an `extract` with a
  `Selector` read an attribute (`"href"`, `"src"`, a `"data-…"` value) instead
  of the element's text since the TypeScript and Python SDKs gained it; the Go
  struct had no field for it, so a Go program could not send such a step, and
  `ParsedIntents` dropped it from an answer. Set it on a step you send, and read
  it on one the answer describes.

- **`Session.ProxyID`: which of your saved proxies a session runs through.**
  Additive. `Sessions.Create`, `Sessions.Get`, `Sessions.List` and
  `Profiles.Launch` now report the saved proxy the session's traffic goes out
  through: the `ProxyID` the create named, or the proxy the launched profile
  is bound to (on a team, a session an admin started with a proxy saved on
  the admin's own account reports that admin's proxy). It is kept after the
  session ends. `nil` for a session started without a saved proxy, and when it
  is not reported: on a read by a team member without admin role, on a read
  that could not look it up at that moment, and on an older server.
  `Session.ProxyIDReported` tells those apart: true when the response carried
  the `proxy_id` key (so a nil `ProxyID` means no saved proxy), false when it
  did not (not reported; never read that as "no proxy"). `CreateSessionResponse`
  gains the same two fields. Both types now have their own `UnmarshalJSON` to
  set them, which changes how a struct that embeds either is decoded: see
  **Changed** below.
  Before this, a session started through a proxy did not say which one.

- **On a session whose device supports it, a tap or a wait can name a frame.**
  Additive, and nothing changes on any other session or in the types. On a
  session whose device can act inside an embedded frame (an iframe), `Frame`
  can be set on an `"interact"` step with `Action` `"tap"`, and on a `"wait"`
  with `Condition` `"selector_visible"` — the same path of positions as a
  read's. The tap's selector is matched, and the element is waited for, inside
  that frame. A `"scroll"` or `"press"` never carries `Frame`: both act on the
  page itself. Such a step succeeded only when the session confirmed it was
  done inside exactly that frame; one it did not confirm fails and is not tried
  again (`Diagnosis.Category` `"unknown"` for a tap, `"condition_not_met"` for
  a wait). A tap inside a frame that pays, buys or deletes an account asks for
  approval as one on the page does.

- **Session secrets: `AgentSessions.RegisterSecret(ctx, id, body)`,
  `ListSecrets(ctx, id)` and `DeleteSecret(ctx, id, handle)`.** Register a
  password, a one-time code or a payment card number for one agent session and
  get back a handle (`sec_…`); write `{{credential:<handle>}}` in a `Message` as
  the whole value of the step that types it. The plan, the transcript and every
  response carry the handle, and the value is typed only on an `https://` page
  on one of `Sites`. Once typed it is on the page; where the page shows it
  again it is replaced by its placeholder in what the model is shown, the step
  results and the transcript, as for a saved credential (a card number however
  its digits are grouped, but not part of it). `Label` appears in refusals the
  model reads, so put nothing secret in it. It is held in server memory only and
  dropped when the session ends, when deleted, when the service restarts, or
  when `TTLSeconds` runs out (default 3600); one a step has typed, or tried to,
  is kept past `TTLSeconds`, never typed again, only to keep hiding it from the
  model. New types `AgentSessionSecret` and
  `RegisterAgentSessionSecretRequest`. `RegisterSecret` is not retried on a
  network error, since a retry could register the value twice.

- **`CaptureRequest.FrameMatch` (`*FrameMatch`).** With `CaptureDOMSnapshot`,
  reads one embedded frame (an iframe) named by its address instead of the
  page: `Host` (required; exact, letter case aside, port not compared),
  `PathPrefix` (whole path segments) and `Query` (each parameter with exactly
  that value; at most 10). Exactly one frame must match. With none or several,
  nothing is read, the session stays ready, and `Capture` returns a 409
  `*ConflictError` whose `Problem["code"]` is `"frame_not_found"`,
  `"frame_match_ambiguous"` (`Problem["matched_frames"]` is the count) or
  `"frame_match_unconfirmed"`. A `Query` parameter whose value the browser
  removes before it reaches Driftstack (`client_secret`, `token`,
  `code_verifier`, ...; the full list is in the Sessions reference), or
  `FrameMatch` on a screenshot or a PDF, returns a 400 `*BadRequestError`. A
  session started with a `ProxyID` cannot run it yet, like every step-by-step
  operation.

- **A profile's proxy and launch settings can be set from Go:
  `DefaultProxyID`, `Geolocation` and `StopOnExitIPChange` on
  `CreateProfileRequest` and `UpdateProfileRequest`.** `Profile` already
  returned them. `DefaultProxyID` is one of your saved proxies for the profile
  to launch through (`Profile.ProxyChoice` then reads `"bound"`); a proxy that
  is not one of yours is a 404 `*NotFoundError`, and an `http` proxy, which
  cannot carry a session, is a 400 `*BadRequestError`. `Geolocation` and
  `StopOnExitIPChange` apply to a session created with the profile unless its
  create sets its own. On `UpdateProfileRequest`, `StopOnExitIPChange` is a
  `*bool`, so `false` can be sent.

- **`UpdateProfileRequest.ExpectedRevision` (`*int`).** Send the
  `Profile.Revision` you last read, and an update to a profile that another
  computer changed first is refused with a 409 `*ConflictError` whose
  `Problem["code"]` is `"stale_revision"` (`Problem["current_revision"]` is
  the revision now stored), and nothing changes. Leave it nil to write
  unconditionally, as before.

- **Clearing a profile setting: `ClearDescription`, `ClearFolder`,
  `ClearTags`, `ClearIcon`, `ClearNote`, `ClearNotes`, `ClearDefaultProxyID`
  and `ClearGeolocation` on `UpdateProfileRequest`.** A nil field leaves a
  setting as it is, so until now an update could not remove one. Each flag
  sends its field as `null` and removes what is stored; `ClearTags` sends an
  empty list and removes every tag, and `ClearDefaultProxyID` leaves the
  profile `"unset"`. Setting a field and its own Clear flag together is an
  error, and nothing is sent; `IsRetryable` returns false for it, since
  sending it again cannot succeed. An update that uses none of the new fields
  is sent exactly as before. `UpdateProfileRequest` now has a `MarshalJSON`
  method, which changes how a struct that embeds it is encoded: see
  **Changed** below.

### Changed

- **A struct of yours that embeds `UpdateProfileRequest` is now encoded as
  `UpdateProfileRequest` alone, and your own fields are left out.**
  `UpdateProfileRequest` now has a `MarshalJSON` method (it writes the Clear
  flags), and `encoding/json` uses a method promoted from an embedded field to
  encode the whole struct. Nothing stops compiling and no error is returned:
  ``struct { UpdateProfileRequest; Extra string `json:"extra"` }`` with `Name`
  `"x"` encodes as `{"name":"x"}`, where v0.6.0 also wrote `"extra"`. This
  reaches you only if you encode such a struct yourself (to store, queue or
  log it, say); `Profiles.Update` takes an `*UpdateProfileRequest`, so the
  body it sends is unchanged. To keep your fields, give the field a name
  (`Update UpdateProfileRequest`), which nests the request under that name, or
  write a `MarshalJSON` for your struct that encodes the two parts and joins
  them.

- **A struct of yours that embeds `Session` or `CreateSessionResponse` is now
  decoded as that type alone, and your own fields are left empty.** Both now
  have an `UnmarshalJSON` method (it sets `ProxyIDReported`), and
  `encoding/json` uses a method promoted from an embedded field to decode the
  whole struct. Nothing stops compiling and no error is returned: decoding
  `{"id":"ses_1","extra":"x"}` into
  ``struct { driftstack.Session; Extra string `json:"extra"` }`` sets `ID` and
  leaves `Extra` empty, where v0.6.0 set both. This reaches you only if you
  decode such a struct yourself; the SDK's own methods return `*Session` and
  `*CreateSessionResponse`, which decode as before. To keep your fields, give
  the field a name (`Session driftstack.Session`), which nests it under that
  name, or decode the JSON twice, once into each part.
- **A `"type"` step with an empty `Value` clears the field.** The session
  deletes what the field holds, one key at a time as a person would, types
  nothing, and the step's summary says `cleared #email`, never `typed`. To
  replace what a field holds, send an empty `"type"` and then one with the new
  text; the agent now plans a replacement that way. A `"type"` step with text
  still adds to what the field holds. A field that cannot be emptied key by key
  (over 200 characters, or one whose page puts characters back, such as a fixed
  prefix or an input mask) is not cleared and the step fails with nothing
  typed; a session whose browser cannot empty a field refuses the step without
  sending it, and the turn stops there.
- **`OK` is false in more cases.** A planned step that would have acted on
  the page but could not be sent is now a failed step
  (`Diagnosis.Category` `"invalid_request"`) that halts its plan like any
  failed step; the steps planned after it are listed in `Intents` with no
  result instead of disappearing, and `OK` stays false unless a later step
  acts on the page. `OK` is also false when the turn delivered nothing — no
  step that changed the page or scrolled it, no screenshot and no `Answer` —
  unless the message only asked to wait, and when an English message asks for
  more things to be done than distinct steps that changed the page ran. Every
  entry of `Results` can then be a success: read `Notice`, or
  `AnswerUnavailable` when the answer asked for could not be read.
- **`Recipes.Create` leaves out steps that never ran.** A recipe's
  `IntentLog` no longer includes a step the agent planned but could not send,
  nor the steps planned after it in that plan.
- **The `"refuse"` result is documented in full.** No step was planned or run
  and the session stays active, but the turn is still recorded: the refusal is
  added to the transcript, and the tokens used to read the message are charged
  to the session's token budget like any other turn (not when the AI was
  briefly unavailable or the session stopped answering). Resending cannot
  repeat anything on the page, but each resend is a new turn; use a new
  idempotency key. Nothing about the response changed.

## [0.6.0] - 2026-10-03

v0.6.0 adds to v0.5.0 and removes nothing. One addition can stop a v0.5.0
program compiling: `AgentIntent`, `AgentIntentResult` and `AgentStepEvent` can
no longer be compared with `==` or used as map keys. If your program does
either, read **Migration** below first. Upgrade with
`go get github.com/driftstackdev/driftstack-go@v0.6.0`.

Hosted Driftstack now runs every session through a proxy of yours, and
`CreateSessionRequest.ProxyID` and `LaunchProfileRequest.ProxyID`, new here,
are how `Sessions.Create` and `Profiles.Launch` name one.

### Added

- **`CreateSessionRequest.ProxyID` and `LaunchProfileRequest.ProxyID`.** The
  id of one of your saved proxies; the session's traffic goes out through it.
  Hosted Driftstack runs every session through a proxy of yours, so a create
  without one is refused with a 422 `*ProxyRequiredError` (from a profile
  bound to a proxy, that proxy is used when `ProxyID` is empty). A session
  started with a `ProxyID` cannot run the step-by-step operations (Navigate,
  Interact, Capture, ...) yet: they answer 503 and leave the session ready.
  It ends, and reads `destroyed`, when its agent session is closed or it stops
  on its own (30 minutes without activity, or its time limit).
- **`AgentSession.Ready` (`*bool`), `ReadyAt` and `AgentSession.IsReady()`.**
  `Status` reads `"active"` from the moment a session is created; `Ready` turns
  true once the session reports that its browser has finished
  starting, and `ReadyAt` says when. Wait for `IsReady()` before sending the
  first message. A session on a VPN can take longer to become ready. A session
  that closes while `Ready` is false failed to start; `ClosedReason` says why.
  `Ready` is nil from an older server, which does not hold messages either;
  `IsReady()` reads nil as ready.
- **`SessionNotReadyError`** and **`ErrSessionNotReady`** (HTTP 409, type
  `https://errors.driftstack.dev/session-not-ready`; `errors.Is` also matches
  `ErrConflict`). A message sent before the session is ready waits for it, for
  up to 45 seconds on the streamed response (20 seconds on a JSON one); if it is
  still starting then, nothing ran and the message is
  refused with this error. `IsRetryable` returns true; `RetryAfterSeconds` says
  how long to wait, and the same idempotency key is safe to reuse.
- **Two more agent-session models: `"claude-fable-5-1"` (Claude Fable 5.1) and
  `"claude-opus-5-5"` (Claude Opus 5.5).** Both run only on your own Anthropic
  key, like every Opus model: when a session would run on Driftstack's included
  AI, `Create` (and every message) returns a 403 `*ForbiddenError` whose
  `RequiresOwnKey()` is true. The default model is unchanged
  (`"claude-sonnet-5"`).
- **`AgentIntent.Frame` (`[]int`) on a read step.** A step with `Kind`
  `"capture"` and `Capture` `"dom_snapshot"`, and one with `Kind` `"extract"`
  and `Body` true, can now carry `Frame`: the embedded document (an iframe) the
  step read instead of the page, as a path of positions — the frame's position
  among the page's frames, then its position inside that frame for a nested
  one, outermost first (`[0]`, `[0, 1]`). Each position is 0 to 512, and a path
  is 1 to 8 levels deep. Frames are numbered by the session's own frame list, in
  the order the browser created them, which is not always the order of the
  iframe tags in the markup. `Frame` is also set on an `"interact"` with
  `Action` `"type"`: the step typed into an element inside that frame. It is
  never set on a screenshot, a PDF, an `"extract"` by selector or a step that
  taps, scrolls, presses or waits, so no step can name a frame to tap into. A
  `"tap_at"` step taps a point on the screen, and that point can be inside a
  frame. Empty means the step read the page itself. You see it in the steps a turn
  reports (`ParsedIntents()`, and each result's `Intent`), in a transcript
  entry's `Intents` and in a recipe's `IntentLog`. `Frame` is a slice, so
  `AgentIntent` and the two types that hold one can no longer be compared with
  `==`: see **Migration** below.
- **`AgentIntent.Body` (`bool`), `X` and `Y` (`*int`).** An `"extract"` step
  reads the text of one element (`Selector`) or of the whole page (`Body`
  true); a `"tap_at"` step taps the point `X`, `Y`, in viewport pixels from the
  top-left corner. The API already returned these steps; their fields are now
  decoded instead of dropped. Additive.
- **`AccountResource.ListCredentials`** — `GET /v1/account/me/credentials`:
  the `Handle`, `Label`, `Sites`, `IncludeSubdomains` and `CreatedAt` of each
  saved credential on the account, never the value. Write a handle into an
  agent task as `{{credential:<handle>}}`, as the text of a type step. Each
  credential is locked to its `Sites`: a step types it only on an `https://`
  page on one of them, and is refused elsewhere with
  `Diagnosis.Category` `"credential_site_not_allowed"`. Saving and deleting a
  credential are done in the dashboard. With `WithEffectiveAccount`, a team
  member of either role lists the account owner's saved credentials — the
  ones agent tasks in that workspace use — as the same fields, never a value;
  a workspace you are not a member of answers 403.
- **`"session_unresponsive"`** joins the `Diagnosis.Category` values and the
  `NoticeReason` values. The session stopped answering automated steps (the live view may still show the page): it had already failed to answer one, and a quick check sent just before the next step got no answer either, so that step was not sent. The step fails
  with `Diagnosis.Category` `"session_unresponsive"` and `Retryable` false, and
  the turn stops there with `NoticeReason` `"session_unresponsive"`; a turn that
  hit it before planning anything answers `Kind` `"refuse"` with the same
  `NoticeReason` `"session_unresponsive"`. **What to do:** end
  the session and launch a new one — sending "continue" will not help. If the
  session answers the check again, steps run as normal. Both fields are plain
  strings, so nothing changes in the types.

### Changed

- **A tap that changed nothing is a failed step, and a turn that stopped
  because nothing was changing is not `OK`.** A tap the browser made and then
  saw change nothing on the page now comes back as a `"failure"` with
  `Diagnosis.Category == "no_effect"`, not as a `"success"`; the agent looks at
  the page again and tries something else. A tap where whether it changed
  anything could not be checked is still a `"success"`, now with
  `Warning.Kind == "effect_unknown"` and a summary that says so. An
  `AgentMessageResponse` with `NoticeReason == "no_progress"` now always has
  `OK` false. A `"type"` step the browser could type only part of is a
  `"failure"`.

### Deprecated

- **`Egress.AttachToSession` and `Egress.GetSessionProxy`.** The server retired
  `/v1/sessions/:id/proxy`: both answer 410 (`*FeatureUnavailableError`, code
  `endpoint_retired`) on every deployment. Set `ProxyID` when you create the
  session.

### Migration

`AgentIntent` gained `Frame`, a slice, and a Go struct that holds a slice
cannot be compared with `==` or `!=` or used as a map key. Three types lost
that:

- **`AgentIntent`**, which holds `Frame` (`[]int`).
- **`AgentIntentResult`**, which holds an `AgentIntent` in `Intent`.
- **`AgentStepEvent`**, which holds an `AgentIntentResult` in `Result`.

A program that compares two of these with `==` or `!=`, uses one as a map key,
or passes one as a `comparable` type argument no longer compiles, and the
compiler names each such line ("cannot be compared", "invalid map key type",
"does not satisfy comparable"). Nothing changes at run time, and a program that
does none of these needs no change. To fix one, compare the fields you need
(`a.Kind == b.Kind && a.Selector == b.Selector`), compare two frames with
`slices.Equal(a.Frame, b.Frame)`, or compare whole values with
`reflect.DeepEqual(a, b)`; key a map by a field, or by a string you build from
the fields, instead of by the struct.

## [0.5.0] - 2026-09-30

**Breaking: the module now covers what a program needs to run Driftstack, and
nothing a person manages in the dashboard.** Sign-up and sign-in, two-factor,
API keys, team members and invites, billing, checkout and crypto orders,
account and notification settings, the audit log and legal acceptance are
done in the [Driftstack dashboard](https://app.driftstack.io). Their methods
are removed, and their endpoints are no longer in the API reference. Sessions,
agent sessions, profiles and snapshots, saved proxies, archetypes, recipes,
webhooks, usage and rate limits are unchanged.

v0.5.0 is also the first version published at the module's own path,
`github.com/driftstackdev/driftstack-go`, and agent sessions now require a
proxy of yours.

### Upgrading from v0.4.0

Three things a v0.4.0 program needs changed. Step 1 is how you get v0.5.0 at
all. Step 2 compiles as it is and is refused at run time, so make it before you
deploy. Step 3 matters only if your program calls something that was removed,
and the compiler points out each call.

1. **Change the module path to `github.com/driftstackdev/driftstack-go`.** The
   SDK is published from its own repository now, so install and import it from
   there. The old path, `github.com/driftstackdev/driftstack-api/packages/sdk-go`,
   keeps building for existing programs at the versions the module proxy
   already serves (v0.4.0 and earlier) and receives no new versions: there is
   no v0.5.0 at it. Rewrite the import path in your `*.go` files, then fetch
   the module and tidy:

   ```sh
   grep -rl --include='*.go' 'driftstack-api/packages/sdk-go' . |
     xargs sed -i.bak 's#github\.com/driftstackdev/driftstack-api/packages/sdk-go#github.com/driftstackdev/driftstack-go#g'
   find . -name '*.go.bak' -delete
   go get github.com/driftstackdev/driftstack-go@latest
   go mod tidy
   ```

   Your imports then read `driftstack "github.com/driftstackdev/driftstack-go"`.
   The path is all this step changes: the package name is still `driftstack`.

2. **Set `ProxyID` on every `AgentSessions.Create`.** Every agent session now
   runs through a proxy you chose, so a create with an empty `ProxyID` is
   refused with the new **`*ProxyRequiredError`** (HTTP 422, type
   `https://errors.driftstack.dev/proxy-required`, `Code` `"proxy_required"`,
   `errors.Is(err, driftstack.ErrProxyRequired)`) before anything is created —
   no session, no charge, nothing recorded under your idempotency key. The
   field keeps its type, so this is a behaviour change your compiler will not
   catch. Pass the id of one of your saved proxies:
   `&driftstack.CreateAgentSessionRequest{Mode: "ai", ProxyID: "b1d7…"}`.
   `client.Egress.ListProxies` lists the ids you have and
   `client.Egress.CreateProxy` saves a new one; both need a key with the
   `account_owner` scope. A proxy you add in the desktop app is saved to your
   account the first time the app tests it or launches through it.

   `Sessions.Create` and `Profiles.Launch` (`POST /v1/sessions`,
   `POST /v1/profiles/{id}/launch`) are unchanged: they do not take a proxy, and
   only agent sessions require one. A deployment configured to require a
   customer proxy for every session refuses them with the same
   `*ProxyRequiredError`. To run a session through one of your saved proxies,
   use `AgentSessions.Create` with `ProxyID` (and `ProfileID` to launch a
   profile).

3. **Remove calls to what moved to the dashboard.** Everything under
   **Removed** below is gone from the module, so a program that still calls it
   fails to compile. The paragraph above says where that work is done now.

### Removed

- **`PurposeCumulativeRigValidation` and `PurposeTestDomainProbe`.** They
  are for Driftstack's own validation runs and are not part of the customer API.
  `PurposeProductionCustomer`, the default, is the one session purpose.
- **Resources:** `Client.APIKeys`, `Auth`, `Mfa`, `Team`, `Billing`,
  `CryptoOrders`, `AuditLog`, `EmailPreferences` and `Legal`, with their
  request and response types.
- **`AccountResource`:** `UpdateMe`, `UploadAvatar`, `ClearAvatar`,
  `ListWebSessions`, `RevokeWebSession`, `RevokeAllOtherWebSessions`,
  `GetBundledLlmSettings`, `UpdateBundledLlmSettings` and the four
  `…ByokAnthropicKey` methods. The monthly AI cap and a stored Anthropic key
  are set in dashboard Settings; a key for one agent session is still passed
  to `AgentSessions.Create`.
- **`AgentSessionsResource`:** `SetMode`, `Takeover`, `Handback` and
  `SendInputEvent`. They control a session a person drives in the Driftstack
  desktop app, which is not part of this API. `LivekitToken` stays, with the
  same signature and return type as in v0.4.0: live video is part of the
  public API, and it mints a fresh `*LiveKitInfo` for a running session's
  video room when the `LiveKit` field on the created session is nil or its
  24-hour token has expired.
- **`ProfilesResource.Transfer`:** giving a profile to another account is not
  part of the public API. To hand one over, `Profiles.Export` it and have the
  other account `Profiles.Import` the file.
- **`examples/billing_flow` and `examples/crypto_checkout`.**
- **Types and constants the removed methods used:** `APIKeyScope` and its
  `Scope…` constants, `APIKey…`, `Team…`, `Subscription`,
  `SubscriptionStatus` and the checkout and portal types, the sign-in types
  (`Signup…`, `VerifyEmail…`, `Login…`, `MagicLink…`, `PasswordReset…`,
  `RefreshSession…`, `Logout…`, `WebSession`, `Mfa…`) and `CliAuthorize…`.
  `Whoami` returns a key's scopes as strings.
- **`CanonicalModifierNames`**: the modifier vocabulary of the desktop app's
  live-input channel, which is not part of this API.
- **`PublicArchetype.CanvasFamily`**, which the API reference leaves out.

### Added

- **`AccountResource.Whoami`** — `GET /v1/whoami`: the `AccountID`,
  `APIKeyID`, `Tier` and `Scopes` behind the key. It needs no scope, so a
  read-only key can call it.
- **`ErrDashboardOnly`** (403, `https://errors.driftstack.dev/dashboard-only`):
  returned when a request made with an API key asks for something that is
  done in the dashboard — checkout and the billing portal, creating, editing
  or cancelling a crypto order, creating an API key, accepting a team invite
  or the legal terms, and signing dashboard sessions out.
- **`DeviceUnavailableError`** (409, problem type `device-unavailable`) and
  the sentinel **`ErrDeviceUnavailable`**: a create on a profile whose device
  is not offered right now — on hold until its evidence exists, or still in
  development — is refused before any session exists, so nothing starts and no
  concurrent-session slot is used. `Archetype` is the profile's device id and
  `HeldReason` the reason for the hold in one plain sentence (`""` when there
  is none).
  `errors.Is` matches both `ErrDeviceUnavailable` and `ErrConflict`.
- **`AiCreditsExhaustedError` / `ErrAiCreditsExhausted`** (HTTP 402, type
  `https://errors.driftstack.dev/ai-credits-exhausted`): an AI turn could not
  run on your account's AI credits, and nothing ran. `Reason` is `"balance"`
  (the credits your plan or trial includes are used up; `AvailableCredits`,
  `RequiredCredits` and, when known, `ResetsAt`), `"debt"` (AI is paused on
  the account; `DebtReason`) or `"task_too_large"` (shorten the request or
  start a new chat). A key of your own still runs the turn. Not retryable
  as-is.
- **`TrialEndedError` / `ErrTrialEnded`** (HTTP 402, type
  `https://errors.driftstack.dev/trial-ended`): your free trial has ended, so a
  new session is refused until you choose a plan. Every other call keeps
  working. Not retryable as-is.
- **`ProxyRequiredError` / `ErrProxyRequired`** — see step 2 of
  **Upgrading from v0.4.0** above. `Code` is `"proxy_required"`; the error's
  message is a sentence you can show your user. Not retryable as-is.
- **`AgentSession.ProxyID`** — `*string`, the id of the account proxy
  (`GET /v1/account/me/proxies`) the session's traffic goes out through.
  That is the `proxy_id` the create named, or the one a successful
  `POST /v1/agent-sessions/{id}/egress` moved it to. It is set from the
  create's response onwards and does not follow a profile's proxy setting.
  Every agent session created since proxy_id became required has one; `nil` only on an older
  session created without a proxy of yours, and when an older server did not
  send the field.
- **The 2026-09 plans, available from 2026-09-29.** A new account starts on
  the 7-day free trial (`TierTrial`, `"trial"`), and `TierStarterV3`,
  `TierProV3` and `TierTeamV3` can be bought in the dashboard; Scale
  (`TierScaleV3`) is sold by talking to us. The earlier plans' constants
  stay: an account that holds one keeps it. No new id reuses an old one.
- **`AccountSelfProfile.TrialEndsAt` and `.TrialEnded`.** When the account's
  free trial ends (or ended), `nil` when it is not on a trial; and whether it
  has ended. An account whose trial has ended can still sign in and read
  everything, but starting a session is refused until it subscribes.
- **`AgentIntentResult.Warning`** — `*AgentStepWarning`, something worth
  knowing about a step that succeeded; `nil` means there is nothing to report.
  Its one kind today is `"http_error_status"`: a navigation reached the site
  and the site answered with an HTTP status of 400 or above, carried in
  `Status`. The step still succeeded — the page that loaded may be an error
  page, a page asking to sign in or to complete a verification step, or the
  whole page served under that status — and its `Summary` says what the site
  answered. `Kind` is an open set: treat a value you do not recognise as a
  note and read `Summary`.
- **`AgentSessionCapabilityReport.EgressState` can read
  `"default_connection_down"`** — only on a session created before proxy_id became required,
  without a proxy of its own: the connection Driftstack provided then stopped
  carrying traffic while the session ran. It was on our side. No session
  created since reports it, because every one runs through a proxy of yours. `"dead_proxy"` keeps its meaning — your own proxy stopped. On
  `GET /v1/sessions/{id}` the same fact arrives as the
  `default_connection_down` code in `EgressCapabilities.Warnings`, and for
  that session a connection without UDP reads `quic_unavailable` and a failed
  check that its traffic left the right way reads `safeguard_failed` — never
  `udp_unsupported_by_proxy` or `safeguard_failed:proxy_egress_verification`,
  which name a proxy it does not have.
- **Error code `"default_egress_unavailable"`** in `AgentSessionErrorEvent.Code`,
  and as `AgentSession.ClosedReason` — only on a session created before
  proxy_id became required, without a proxy of its own, whose connection (the one Driftstack
  provided then) failed. It arrives with `CustomerActionable` `false` — ours to
  fix. No session created since can report it. `Code` stays a `string`, so nothing to change
  unless you branch on it.

### Deprecated

- **`EmailAlreadyRegisteredError`, `InvalidCredentialsError`,
  `InvalidAuthTokenError`, `EmailNotVerifiedError`, `MfaStepUpRequiredError`
  and `LegalAcceptanceRequiredError`.** Only dashboard sign-in and dashboard
  actions raise them, so a program using an API key does not receive them.
  They stay so code that matches them keeps compiling.
- **`AccountResource.Me`** — the dashboard's profile read, not part of the
  public API. Use `Whoami`. It keeps working until a future minor release.
- **`AgentSession.PairModeState`** — the desktop app's takeover state; a
  program's own sessions are `"ai"`. It is now `omitempty` and may be
  removed in a later release.

### Changed

- `Sessions.Search`, `Sessions.Login`, `Egress.AttachToSession`,
  `Egress.GetSessionProxy` and `AgentSessions.SetEgress` stay, marked
  **not available yet** in their doc comments: the server does not serve
  them on any deployment today, and they are not in the API reference until
  it does.

### Security

- **`EgressResource.UpdateProxy` needs `"password"` when the address
  changes.** A body that changes `"host"`, `"port"` or `"scheme"` (`socks5` ↔
  `http`) of a saved proxy that stores a password must now carry
  `"password"` too — the password, or `nil` to clear it. Without it the
  server answers `400` and nothing changes: _To change this proxy’s address,
  send its password again (or null to remove it). A saved password is never
  sent to a new server on its own._ Before, a `"password"` left out of the
  map was always kept, so anyone able to edit a proxy could send its password
  to a server of their choosing. Leaving `"password"` out of an update that
  keeps the address — a `"label"` or `"username"` change, or a resend of the
  same address — keeps the stored password as before. On an `openvpn` or
  `wireguard` proxy, change `"host"` or `"port"` by sending `"scheme"` with
  the full VPN configuration. The refused attempt is recorded in the account's
  audit log (read it in the dashboard) as `"proxy.move_refused"`. Shipped without a deprecation window under
  the API's [security-fix policy](https://docs.driftstack.io/api/versioning/#security-fixes).

## [0.4.0] - 2026-09-22

**Nothing was removed.** Every method, field and error type v0.3.0 published
still means the same thing, so upgrading takes no code change on its own —
except where **Migration** below says a string comparison needs updating.

### Added

- **`EgressCapabilities.Safeguards`** — `*string`, one of `"passed"`,
  `"failed"` or `"unverified"`, summarising whether every egress safeguard
  held for a session. `"failed"` wins whenever any check did not pass;
  `"passed"` only when the device declared the full set of checks a healthy
  session reports and every one of them reported back; `"unverified"`
  otherwise. `nil` on a session reported before this field existed — never
  read a `nil` `Safeguards` as `"unverified"` or `"passed"`. Rides everywhere
  `EgressCapabilities` already does: `client.Sessions.Get` / `.List` /
  `.Create`, `client.Profiles.Launch`, and the
  `session.egress_capability_changed` webhook payload.
- **`AccountProxyTestResult.MeasuredBy`** on a `?check=full` proxy test
  result (`client.Egress.TestProxy`) — `"phone"` when a real phone session
  took the measurement, `"driftstack"` when Driftstack itself did because no
  phone could be reached in time. `MeasuredFrom`, the field this replaces, is
  still sent beside it with its original values for existing integrations
  (now doc-commented `Deprecated`), but is no longer documented; read
  `MeasuredBy` from here on.
- **`AccountProxyOsFingerprint.DirectReading` and `.WebsiteLikeReading`** —
  the same two facts `SingleHostVantage` and `WebPortVantage` already carry,
  under plainer names, added beside the originals rather than replacing
  them. Present on the proxy test result **and** on each saved
  proxy returned by `client.Egress.ListProxies` / `.UpdateProxy`.
- **`"page_unreadable"`** joins the `NoticeReason` values a `plan-executed`
  turn can carry: the page could not be read to plan the next step, so the
  task stopped rather than guess. Send `continue` to try again.

### Changed

- **Two dead `EgressCapabilities.Warnings` codes are retired from the
  documentation**: `quic_disabled_fallback_http2` and
  `dns_remote_resolve_unsupported_by_proxy`. Neither has ever been sent, so
  this is a documentation correction, not a behavioural change. `Warnings`
  stays `[]string`.

### Migration

Two closed-string fields were narrowed — values removed, not added — on
`AccountProxyTestResult`, the result of `client.Egress.TestProxy`. Both
fields are plain `string`, not a Go enum type, so neither change fails to
compile: code comparing a value against one of the old strings simply stops
matching, silently. The server has sent the new values only since
2026-09-21.

- **`NotRun`** — `"node_busy"`, `"node_error"` and `"no_node"` merged into
  `"check_unavailable"` (you can do exactly one thing about any of the
  three: try again shortly, or contact support if it persists);
  `"unresolvable"` is now `"config_unresolvable"`, matching the word the
  "why a launch is refused" vocabulary already used for the identical fact.
  `"live_session"` is unchanged.
- **`OsFingerprintUnavailable`** — `"vpn_tunnel"` is now
  `"not_available_for_vpn"`, `"not_observed"` is now `"not_captured"`, and
  `"observer_off"` is now `"not_offered_here"`.

Update any code that compares `NotRun` or `OsFingerprintUnavailable` against
one of the old strings to compare against its replacement instead.

## [0.3.0] - 2026-09-20

The release the guide [Run AI tasks from your
code](https://docs.driftstack.io/guides/run-ai-tasks-from-code/) is written
against — the last tag, `packages/sdk-go/v0.1.6`, cannot run any of its
examples, because the AI agent was not reachable from it at all.

**Read this if you are upgrading from v0.1.6**, which almost everyone is:
`v0.2.0` below was written but the tag was never pushed, so nothing in it
ever reached a customer. Going from v0.1.6 to v0.3.0 therefore brings BOTH
entries, and everything a v0.1.6 program may need changed is collected under
**Migrating from v0.1.6** here rather than left in the older entry. Of the
three removals `v0.2.0` made, two are back as deprecated constants for the
removal window the versioning policy asks for, so exactly one thing still
fails to compile. Everything else is additive: the client went from 4
resources to 19, and no method or error type present in v0.1.6 was removed
or renamed.

### Migrating from v0.1.6

Four things a v0.1.6 program may need changed. Two fail at compile time; the
other two compile as they are, so read them rather than waiting for the
compiler to raise them.

1. **The `AccountTier` constants are the current plan names.** The single
   pricing ladder became two. `TierFree` and `TierEnterprise` are unchanged,
   and the ladder is now:

   ```go
   TierFree         // "free"
   TierSoloManual   // "solo_manual"
   TierTeamManual   // "team_manual"
   TierAgencyManual // "agency_manual"
   TierAPIStarter   // "api_starter"
   TierAPIBuilder   // "api_builder"
   TierAPIScale     // "api_scale"
   TierEnterprise   // "enterprise"
   ```

   `TierStarter`, `TierSolo`, `TierBuilder` and `TierScale` still compile.
   They are **deprecated** and will be removed in a later MINOR release, and
   they keep the wire values they had in v0.1.6 — values the server no longer
   returns, so a comparison against one is now always false. That, not the
   compile, is what to fix. `TierStarter` → `TierAPIStarter`, `TierBuilder` →
   `TierAPIBuilder` and `TierScale` → `TierAPIScale` are the closest matches;
   `TierSolo` has no single successor — decide between `TierSoloManual` and
   `TierTeamManual` by what the account actually pays for. A `switch` over
   `AccountTier` should gain a `default`: the ladder has changed once and may
   again.

2. **The two quota webhook events are no longer sent.**
   `EventQuotaWarning80Pct` (`quota.warning_80pct`) and `EventQuotaExceeded`
   (`quota.exceeded`) still compile — also **deprecated**, also to be removed
   in a later MINOR release — but nothing dispatches them and the create and
   update schemas reject them, so drop them from any `Events` slice you
   build. No event replaced them: read `Quotas` from
   `client.Usage.CurrentPeriod(ctx)` to watch headroom instead. The
   constants that remain, plus the ones added since, are
   `EventSessionCompleted`, `EventSessionFailed`,
   `EventSessionChallengeDetected`, `EventSessionProfileSaveFailed`,
   `EventSessionEgressCapabilityChanged`, `EventAPIKeyRevoked`,
   `EventCryptoOrderPaid`, `EventCryptoOrderFailed` and `EventTestPing`.

3. **`CreateWebhookRequest.Description` is a `*string`.** It was a `string`
   with `omitempty`, which cannot tell "no description" from "the empty
   string". Pass a pointer:

   ```go
   // v0.1.6
   &driftstack.CreateWebhookRequest{URL: u, Events: ev, Description: "billing"}
   // v0.3.0
   desc := "billing"
   &driftstack.CreateWebhookRequest{URL: u, Events: ev, Description: &desc}
   ```

   Leave it `nil` to send no description at all. This is the removal that
   could not become a deprecated alias: a field cannot carry both types at
   once.

4. **Seven structs that existed in v0.1.6 gained fields**, so an unkeyed
   (positional) composite literal over any of them no longer compiles — name
   the fields instead, and it stays compiling the next time one gains a
   field. They are `Session`, `SessionState`, `CreateSessionRequest`,
   `InteractAction`, `WebhookEndpoint`, `VerifyWebhookOptions` and `Client`.

   ```go
   // v0.1.6 — no longer compiles, the struct has four more fields now:
   driftstack.CreateSessionRequest{"run-42", nil}
   // Keyed, and it stays compiling the next time a field is added:
   driftstack.CreateSessionRequest{Label: "run-42"}
   ```

### Added

#### Run an AI task end to end

`client.AgentSessions` is new, and is the whole AI surface.

- **Start it, send the task, close it** — `Create(ctx, body, opts...)` opens a
  session, on a saved profile if you pass one; `Message(ctx, id, text, opts)`
  sends the task in plain words and returns what happened;
  `Get` / `List` / `Iterate` read sessions back; `Close(ctx, id)` ends one and
  saves the profile's sign-in. A new session is `provisioning` until its
  browser is ready, then `active`.
- **Every way a turn can end is a named result kind** — `plan-executed` (the
  steps ran, with `Answer` when you asked a question), `clarify` (the agent is
  asking you something), `refuse` (it will not do this), `stopped`, and a step
  held for your approval. `AnswerUnavailable` says why there is no `Answer`
  when you asked for one.
- **Live progress while it runs** — `MessageOptions.OnStep` receives each
  `AgentStepEvent` as the step finishes and `MessageOptions.OnEvent` every
  other progress event (`phase`, `plan`, `step_start`, `answer`, `notice`, and
  any added later), under the same byte ceiling and deadline as before.
- **Approve a step, or don't** — a step with real-world consequences (a
  payment, a message sent, something deleted) pauses the turn and comes back
  as a `confirmation_required` result. `ApprovalFor(result)` turns that result
  into the approval that releases it; send it on the next `Message` with the
  same task. An unattended job simply never does.
- **Stop a task that runs too long** — `Stop(ctx, id)` asks the running turn
  to stop; the waiting `Message` then returns kind `stopped` rather than an
  error.
- **Screenshots** — `GetCapture(ctx, id, captureID)` returns the image behind
  a `capture` step's `captureId` as `*AgentCapture` (`ContentType`
  `image/png` or `image/jpeg`, plus `Bytes`). Screenshots are kept only
  briefly, so fetch one as soon as its turn ends; one that is no longer kept
  is a `*NotFoundError`.
- **Transcripts** — `Transcript(ctx, id, opts, fn)` calls `fn` with every
  entry of the session's conversation, oldest first, and then with each new
  one as it is written. Return `false` from `fn` to stop, or cancel the
  context. `TranscriptOptions.LastEventID` resumes after the last `Index` you
  saw. Adds `AgentTranscriptEntry`, `AgentTranscriptEvent` and
  `TranscriptOptions`.
- **Why a turn handed back, in one word** — `AgentMessageResponse.NoticeReason`
  sits beside `Notice`: `"step_limit"`, `"time_limit"`, `"budget_low"`,
  `"no_progress"`, `"repeated_step"`, `"ai_unavailable"`, `"question"` or
  `"declined"`. The set is OPEN — a `switch` over it needs a `default` that
  shows `Notice` — and the field is empty against an older server. The
  streamed `notice` event carries the same pair.
- **When it is safe to retry a message** — a refusal that did no work leaves
  its `Idempotency-Key` free: after a 409 whose `TurnInProgress()` is true, a
  429, a 402, a 403 about the plan's AI or the model, or a 502 whose
  `KeyRejected()` is false, send the same request again with the **same**
  `MessageOptions.IdempotencyKey`. Any other failure gets a new one. One
  message is one key, always.
- **Typed refusals you can act on** — `(*ForbiddenError).RequiresOwnKey()` /
  `.Model()` (this model needs your own Anthropic key);
  `(*ConflictError).TurnInProgress()`, `.SessionStatus()`,
  `.IdempotencyStatus()`, `.AIControlUnavailable()`, `.Phase()`,
  `.TokensConsumed()`, `.Usage()`, `.PartialResults()` and `.ClosedReason()`
  (why a closed session ended, without a second call);
  `(*FeatureUnavailableError).StopUnconfirmed()` (the one `Stop` 503 worth
  calling again); and `(*ByokAnthropicRequiredError).KeyRejected()` /
  `.KeySource()` / `.KeyRejectedReason()` (your own key was refused, which
  key, and why).
- **Send your own Anthropic key** — `CreateOptions.ByokAPIKey` at create, so a
  session can run on a model that requires one without storing anything.
  `CreateAgentSessionRequest` also reaches `SkipProxyProbe` and
  `ContinueFromAgentSessionID`.
- **Typed steps** — `AgentIntent`, `AgentIntentResult`,
  `AgentFailureDiagnosis`, and `ParsedResults()` / `ParsedIntents()` to read
  them. `Results` and `Intents` stay `[]json.RawMessage`, so a shape this SDK
  has not seen still arrives intact.
- **`examples/agent_chat`** is the complete flow end to end: create, wait
  until ready, send a task with a fresh idempotency key and live progress,
  handle every result kind, close with `defer`.

#### Watch one live, or take the wheel

- **`LivekitToken(ctx, id)`** — a `*LiveKitInfo` for the live video view of a
  running session, so a person can watch it work.
- **`SetMode(ctx, id, body)`**, **`SendInputEvent(ctx, id, body)`** and
  **`Resume(ctx, id)`** drive a session a person is holding, and pick one back
  up. **`SetEgress(ctx, id, body)`** changes which of your proxies a running
  session goes out through.
- **`Takeover(ctx, id, clientID)`** and **`Handback(ctx, id)`** hand control
  of a running session between the agent and a person, and hand it back. Both
  return a `*PairModeStateEnvelope` whose `PairModeState` is a
  `map[string]any`, so you can branch on `["kind"]` without a second call. An
  invalid transition, or a session that is not in pair mode, is a typed 409.

#### The rest of the API

`client.Sessions`, `client.APIKeys`, `client.Usage` and `client.Webhooks`
were the whole client in v0.1.6, and each of the four gained methods:
`Webhooks` gained `Update` (partial update — pointer fields tell "leave as
is" from "set", and it does NOT rotate the signing secret), `RotateSecret`
(fresh secret shown once, previous one valid for 24h, both signatures sent
during the window), `SendTest` (a synthetic `test.ping` delivery so you can
check your handler before depending on it), `ReplayDelivery` and
`IterateDeliveries`; `APIKeys` gained `Rotate`.

And fourteen resources are new:

- **`client.Profiles`** — `Create`, `List`, `Iterate`, `Get`, `Update`,
  `Delete`, plus `Clone(ctx, profileID, nil)` to let the server name the copy
  `(copy)` / `(copy 2)` / … and `Trim`.
- **`client.ProfileSnapshots`** — immutable point-in-time copies of a
  profile: `Capture`, `ListForProfile`, `List`, `Iterate`, `Get`, `Restore`,
  `Delete`. `Restore` creates a NEW profile; the original is never modified.
- **`client.Account`** — `Me(ctx)` returns `*AccountSelfProfile` with the
  full account: slug, region, avatar, whether MFA is enrolled, team
  memberships. Plus `UpdateMe`, `UploadAvatar` / `ClearAvatar`,
  `ListWebSessions` / `RevokeWebSession` / `RevokeAllOtherWebSessions`, and
  `RateLimits` for the limits actually in force on your account.
- **`client.Auth`** — sign-up, e-mail verification, log in, magic links,
  password reset, refresh, log out, and the three-call activation flow a CLI
  or desktop app uses instead of asking for a pasted key:
  `CliAuthorizeInitiate` returns a `Code` and a `BrowserURL`, the person signs
  in and authorises, and `CliAuthorizeExchange` reports `pending`, then
  `bound` once (with `APIKey` + `AccountID`), then `expired`.
- **`client.Mfa`** — `Status`, `Enroll`, `Verify`, `Disable`,
  `RegenerateRecoveryCodes`; plus `Auth.MfaChallenge` to exchange a login
  challenge for a session (the response's `Via` is `"totp"` or `"recovery"`)
  and `Auth.MfaStepUp` to refresh the freshness window an operation asked
  for. Pair it with `*MfaStepUpRequiredError`: catch, step up, retry.
- **`client.Team`** — members, invites, roles, and `ListOwners(ctx)` for the
  workspaces your account has joined.
- **`client.AuditLog`** — `List` / `Iterate`, and `Export(ctx)`: a
  single-call JSON export of your account's audit log, up to 10,000 rows,
  with `Truncated` set when there were more.
- **`client.Billing`** — `GetState`, `CreateCheckoutSession`,
  `CreatePortalSession`.
- **`client.CryptoOrders`** — `Quote`, `CreateCheckout` (takes
  `*CreateCheckoutOptions{IdempotencyKey}` so a retry cannot mint a second
  order), `List`, `Iterate` (the visit callback walks every page — return
  `false` to stop early), `Get`, `UpdateNote`, `Cancel`, `Receipt`. Returned
  envelopes are forward-compatible `map[string]any` envelopes, so a field
  added server-side arrives without an SDK release. Crypto payments are not
  refundable, and cancelling only works while an order is pending.
- **`client.Egress`** and account proxies — manage saved proxies, and route a
  session's traffic through one with `ProxyID` on agent-session create. An
  unknown or not-owned proxy id is a 404.
- **`client.Archetypes`** — the device archetypes your plan can use.
- **`client.Recipes`** — `Create(ctx, CreateRecipeRequest{...})` snapshots a
  finished agent session's steps and transcript into a recipe you can replay.
  `Label` is 1–120 characters after trimming and `Description` is optional
  and omitted from the wire when empty. The returned `Recipe.AgentSessionID`
  is a `*string`, so a recipe that outlived its source session decodes
  cleanly as `nil`.
- **`client.EmailPreferences`** — `List`, `Set`, `OptIn`, `OptOut`.
- **`client.Legal`** — record acceptance of a document version.

#### Errors

- **New typed errors, each with an `errors.Is` sentinel** —
  `BadRequestError`, `InternalError`, `FeatureUnavailableError`,
  `MfaStepUpRequiredError`, `EmailAlreadyRegisteredError`,
  `InvalidCredentialsError`, `InvalidAuthTokenError`,
  `EmailNotVerifiedError`, `ByokAnthropicRequiredError`,
  `ProxyValidationFailedError`, `StorageQuotaExceededError`,
  `PairModeConflictError` and `PairModeStateInvalidTransitionError`. You can
  `errors.As(err, &InvalidCredentialsError{})` on login instead of falling
  through to the unknown case.
- **`VerifyWebhookSignature` accepts a previous-secret signature.** You
  rarely need it: during a rotation grace window both signatures arrive
  inside the one `x-driftstack-signature` header, which the verifier already
  checks.

### Changed

- **Too many AI turns is a `*RateLimitError` now.** This refusal answers as
  `rate-limited` with `RetryAfterSeconds` 5, so `Message` returns
  `*RateLimitError` (and `IsRetryable` is true) where it returned
  `*ConcurrencyLimitError`. `*ConcurrencyLimitError` still means exactly what
  it always meant on `Create`: your plan's limit on sessions running at once.
- **A generic 400 is a `*BadRequestError` now**, not a `*ValidationError`. A
  400 that carries field-level issues is still a `*ValidationError`. Callers
  matching `errors.As(err, &ValidationError{})` or
  `errors.Is(err, ErrValidation)` on a generic 400 should switch to
  `*BadRequestError` / `ErrBadRequest`. `IsRetryable` is unaffected — both
  400 types stay non-retryable.
- **`Intents` on a `plan-executed` result** covers every plan the turn made,
  not only the first.
- **The agent-session documentation describes what the API does** — result
  kinds, how an approval resumes paused steps, when a key may be reused, the
  progress event names — and no longer describes how the service is built.

### Fixed

- **`AgentMessageResponse.Answer` is readable.** It was dropped when the
  response was decoded, so a Go caller could not read the answer to the
  question their own task asked, at all.
- **The docs on `AgentSession.Model` and `CreateAgentSessionRequest.Model`
  named the wrong default.** The default is `"claude-sonnet-5"`.
- **Auth responses match what the API sends.** `LoginResponse`,
  `VerifyEmailResponse`, `MagicLinkConsumeResponse`,
  `PasswordResetConfirmResponse` and `RefreshSessionResponse` were flat
  `{AccountID, SessionToken, ExpiresAt}` structs; the API returns a nested
  `{session: …}`, so every one of them failed to decode. They are nested now,
  with a new `WebSession` struct, and `LoginResponse` carries the
  MFA-required branch (`MfaRequired`, `ChallengeToken`,
  `ChallengeExpiresAt`) to branch on.
- **Auth request fields match what the API accepts.**
  `RefreshSessionRequest` and `LogoutRequest` sent `session_token`; the API
  expects `token`. `SignupResponse` described fields the API never returned.
- **`Profile`, `CreateProfileRequest` and `UpdateProfileRequest` match the
  API.** They carried fields the API does not return and silently dropped,
  and were missing `Archetype` — so you could not pin a non-default archetype
  on create.
- **`WebhookEndpoint`** was missing the rotation fields and the delivery
  counts.
- **`Subscription`** described 5 fields where the API returns 8, and typed
  `StripeSubscriptionID` as nullable when it is always present.
- **`SessionPurpose` values the API actually accepts.** Three of the four
  constants matched no server value and would have been rejected with a 400.

## [0.2.0] - 2026-05-05

> ⚠️ **Never tagged.** `packages/sdk-go/v0.2.0` was written but the tag was
> never pushed, so this release never reached a customer; everything in it
> shipped for the first time in v0.3.0. Kept here as history — if you are
> upgrading from v0.1.6, the **Migrating from v0.1.6** section of v0.3.0 is
> the one to read, because it accounts for later changes to the same symbols.

### Added

- **`AuthResource`** — new `client.Auth` for `/v1/auth/*` flows:
  `Signup`, `VerifyEmail`, `Login`, `RequestMagicLink`,
  `ConsumeMagicLink`, `RequestPasswordReset`, `ConfirmPasswordReset`,
  `Refresh`, `Logout`. Mirrors the TypeScript + Python SDK shape.
- **`BillingResource`** — new `client.Billing` for `/v1/billing`:
  `GetState`, `CreateCheckoutSession`, `StartTrialPack`,
  `CreatePortalSession`. Subscription + trial-pack state shapes
  added (`Subscription`, `TrialPackState`, `GetBillingStateResponse`).
- **`ProfilesResource`** — new `client.Profiles` for `/v1/profiles`:
  `Create`, `List`, `Iterate`, `Get`, `Update`, `Delete`. Iterator
  walks cursor pages; callback returns `(continue, error)`.
- **`SessionPurpose`** type + constants
  (`PurposeProductionCustomer`, `PurposeRecaptureRun`,
  `PurposeFingerprintProbe`, `PurposeBehaviouralCapture`) +
  `DefaultSessionPurpose`. `CreateSessionRequest.Purpose` and
  `Session.Purpose` fields exposed.
- **`examples/billing_flow/main.go`** — server-side billing self-
  serve example.

### Changed

- **BREAKING — `AccountTier` enum** — replaced legacy values
  (`free`, `starter`, `solo`, `builder`, `scale`, `enterprise`) with
  the two-ladder restructure (`trial_pack`, `solo_manual`,
  `team_manual`, `agency_manual`, `api_starter`, `api_builder`,
  `api_scale`, `enterprise`). Old constants removed; consumers
  must update. Pre-1.0 SemVer permits the breakage.
- **`APIKeyScope` enum** — added `ScopeAccountOwner`,
  `ScopeDriftstackInternalAdmin`, `ScopeGUIControl`. The legacy
  `ScopeAdmin` token remains a compat alias.
- **`CreateSessionRequest.Archetype`** field exposed (server defaults
  to the locked archetype if empty, matching schema).

## [0.1.6] - 2026-05-03

Written on 2026-09-20 from the tagged tree: `packages/sdk-go/v0.1.6` was
tagged and published without a CHANGELOG heading of its own.

### Added

- **`LegalAcceptanceRequiredError`** — a 409 that asks you to accept a
  document version is its own error type now, carrying the pending
  acceptances (`PendingAcceptance.DocumentKey` +
  `.CurrentVersion`) as `PendingAcceptances`. Sentinel
  `ErrLegalAcceptanceRequired` for `errors.Is`.

## [0.1.5] - 2026-05-03

### Added

- **`SessionTimeoutError`** — new typed error struct mapping the
  `https://errors.driftstack.dev/session-timeout` problem type
  (status 504). Distinguished from `DriverError` so callers can
  react specifically to "the operation didn't finish within the
  per-call timeout I supplied" without conflating with downstream
  driver failures. Carries `TimeoutMs int` from the problem
  extension. Sentinel: `ErrSessionTimeout` for `errors.Is`
  matching.

  ```go
  err := client.Sessions.Interact(ctx, sid, body)
  if errors.Is(err, ErrSessionTimeout) {
      var ste *SessionTimeoutError
      if errors.As(err, &ste) {
          log.Printf("Op timed out after %d ms", ste.TimeoutMs)
      }
  }
  ```

- Test coverage at `errors_test.go::TestSessionTimeoutExtractsTimeoutMs`.

## [0.1.4] - 2026-05-03

### Removed

- `Offset` struct removed; `InteractAction.Offset` field dropped
  from the public surface. Same reason as `tap_at`: a coordinate
  primitive on the customer-facing schema lets the customer bypass
  the behavioral simulation layer for the offset portion of the
  interaction. Bounded coordinates are still coordinates.

### Migration

If your code constructs `InteractAction{Kind: "tap", Selector: ...,
Offset: &Offset{...}}` directly, drop the `Offset` field. The
`NewTapAction` constructor signature is unchanged (was already
selector-only). Re-express the intent through selector specificity:

```go
// Before (0.1.x):
action := InteractAction{
    Kind:     "tap",
    Selector: "button.cta",
    Offset:   &Offset{X: 0, Y: 50},
}

// After (0.1.4+):
action := NewTapAction("button.cta .icon-arrow")
```

Coordinate-level addressing for screenshot-driven workflows is not
part of the public API and is not exposed in this SDK.

## [0.1.3] - 2026-05-03

### Fixed

- `NewTimeCondition(ms)` now emits `kind: "time"` on the wire (was
  `"time_ms"`, which the server's discriminated-union parser
  rejected with 400). Every Go customer call to
  `client.Wait(ctx, sid, NewTimeCondition(...))` was silently
  failing in 0.1.0–0.1.2.
- `NavigateRequest` gained the `TimeoutMS` field
  (`json:"timeout_ms,omitempty"`). The Zod schema accepts an
  optional `timeout_ms` in 1000–120000 ms range; TS/Python SDKs
  both expose it. Go customers can now set per-call navigate
  timeout overrides. Range validation happens server-side.

### Added

- `TestWaitConditionConstructors` and `TestNavigateRequestMarshalling`
  in `types_test.go`. Wire-shape regression coverage now matches
  the InteractAction tests added in 0.1.1.

## [0.1.2] - 2026-05-03

### Changed

- Re-cut: `Offset` struct kept for backwards-source-compat but
  `tap_at` / `type_focused` constructors removed (`NewTapAtAction`,
  `NewTypeFocusedAction`). Customer-facing schemas stay
  intent-only.
- The desktop app's control input moved to a server-side surface
  that is not part of the public API and doesn't appear in this SDK.

## [0.1.1] - 2026-05-02

### Fixed

- `NewScrollAction(x, y)` was emitting `{"x", "y"}` on the wire
  instead of `{"delta_x", "delta_y"}` — silently no-op'd by the
  server's `delta_x: 0, delta_y: 0` defaults. Renamed struct fields
  to `DeltaX`/`DeltaY` with proper JSON tags. Constructor signature
  is parameter-name-only — calls still type-check.

### Added

- `tap_at` and `type_focused` constructors briefly added (subsequently
  removed in 0.1.2, to keep customer-facing schemas intent-only).
- `types_test.go` with marshalling round-trip tests for all
  `InteractAction` constructors. Catches the silent-noop class of
  bug locally before customer prod.

## [0.1.0] - 2026-05-02

### Added

- `Client` with sync-only API (Go's idiomatic concurrency is
  goroutines, not async/await; one client serves both shapes).
- Resource accessors mounted on the client: `Sessions` (9 methods),
  `APIKeys` (3), `Usage` (1), `Webhooks` (5). All take
  `context.Context` first.
- Error type hierarchy with sentinel errors (`ErrAuth`,
  `ErrRateLimit`, etc.) for `errors.Is` matching plus typed structs
  (`*RateLimitError`, `*ConcurrencyLimitError`, etc.) for `errors.As`
  payload extraction.
- `RetryConfig` + automatic retry on `*TransportError` and
  `*RateLimitError`. Honours `Retry-After`. `context.Cancel` aborts
  the retry loop between attempts.
- `VerifyWebhookSignature` helper (Stripe-style HMAC-SHA256,
  constant-time via `hmac.Equal`).
- Discriminated-union builders for `Interact` (`NewTapAction`,
  `NewTypeAction`, `NewScrollAction`, `NewPressAction`) and `Wait`
  (`NewSelectorCondition`, `NewSelectorHiddenCondition`,
  `NewURLMatchesCondition`, `NewTimeCondition`).
- 33 tests covering errors, retry, webhook signatures, and every
  resource method via `httptest.Server` mocks.
- 5 examples: `quickstart`, `error_handling`, `webhook_receiver`,
  `goroutine_pool`, `scraping_pipeline`.

### Build

- Module path:
  `github.com/driftstackdev/driftstack-api/packages/sdk-go`.
- Zero non-stdlib runtime dependencies.
- CI: `go vet` + `go test` on Ubuntu / Go 1.22.

### Notes

- `0.1.0` is the inaugural alpha release, tagged as
  `packages/sdk-go/v0.1.0` (Go modules sub-directory tagging
  convention). This note sat under `[Unreleased]` until 2026-09-20;
  it describes 0.1.0 and belongs here.

### Notes

- Types in `types.go` are hand-maintained, not codegen output —
  `oapi-codegen` doesn't yet support OpenAPI 3.1 nullable shorthand
  (`type: [string, null]`). Hand-writing is tractable at the current
  schema size and produces cleaner output.
- Same hand-written-over-codegen call as the TypeScript SDK.
