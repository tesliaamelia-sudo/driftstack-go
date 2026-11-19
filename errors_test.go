package driftstack

import (
	"errors"
	"testing"
)

func TestErrorFromResponseMapsProblemTypes(t *testing.T) {
	t.Parallel()
	cases := []struct {
		problemType string
		want        any
		isSentinel  error
	}{
		{"https://errors.driftstack.dev/invalid-key", &InvalidKeyError{}, ErrInvalidKey},
		{"https://errors.driftstack.dev/expired-key", &ExpiredKeyError{}, ErrExpiredKey},
		{"https://errors.driftstack.dev/revoked-key", &RevokedKeyError{}, ErrRevokedKey},
		{"https://errors.driftstack.dev/forbidden", &ForbiddenError{}, ErrForbidden},
		{"https://errors.driftstack.dev/unauthorized", &AuthError{}, ErrAuth},
		{"https://errors.driftstack.dev/not-found", &NotFoundError{}, ErrNotFound},
		{"https://errors.driftstack.dev/conflict", &ConflictError{}, ErrConflict},
		{"https://errors.driftstack.dev/bad-request", &BadRequestError{}, ErrBadRequest},
		{"https://errors.driftstack.dev/rate-limited", &RateLimitError{}, ErrRateLimit},
		{"https://errors.driftstack.dev/concurrency-limit", &ConcurrencyLimitError{}, ErrConcurrencyLimit},
		{"https://errors.driftstack.dev/tier-limit", &QuotaExceededError{}, ErrQuotaExceeded},
		{"https://errors.driftstack.dev/validation-failed", &ValidationError{}, ErrValidation},
		{"https://errors.driftstack.dev/session-destroyed", &SessionDestroyedError{}, ErrSessionDestroyed},
		{"https://errors.driftstack.dev/driver-error", &DriverError{}, ErrDriverError},
		// V-437 — auth-flow problem types.
		{"https://errors.driftstack.dev/email-already-registered", &EmailAlreadyRegisteredError{}, ErrEmailAlreadyRegistered},
		{"https://errors.driftstack.dev/invalid-credentials", &InvalidCredentialsError{}, ErrInvalidCredentials},
		{"https://errors.driftstack.dev/invalid-auth-token", &InvalidAuthTokenError{}, ErrInvalidAuthToken},
		{"https://errors.driftstack.dev/email-not-verified", &EmailNotVerifiedError{}, ErrEmailNotVerified},
		// V-438 — remaining problem types.
		{"https://errors.driftstack.dev/feature-unavailable", &FeatureUnavailableError{}, ErrFeatureUnavailable},
		{"https://errors.driftstack.dev/mfa-step-up-required", &MfaStepUpRequiredError{}, ErrMfaStepUpRequired},
		{"https://errors.driftstack.dev/internal", &InternalError{}, ErrInternal},
	}
	for _, tc := range cases {
		t.Run(tc.problemType, func(t *testing.T) {
			body := []byte(`{"type":"` + tc.problemType + `","title":"x","status":400,"detail":"bad"}`)
			err := errorFromResponse(400, body, "")
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			// errors.As should populate the right concrete pointer.
			switch tc.want.(type) {
			case *AuthError:
				var c *AuthError
				if !errors.As(err, &c) {
					t.Fatalf("errors.As %T failed; got %T", tc.want, err)
				}
			case *InvalidKeyError:
				var c *InvalidKeyError
				if !errors.As(err, &c) {
					t.Fatalf("errors.As %T failed", tc.want)
				}
			case *ExpiredKeyError:
				var c *ExpiredKeyError
				if !errors.As(err, &c) {
					t.Fatalf("errors.As %T failed", tc.want)
				}
			case *RevokedKeyError:
				var c *RevokedKeyError
				if !errors.As(err, &c) {
					t.Fatalf("errors.As %T failed", tc.want)
				}
			case *ForbiddenError:
				var c *ForbiddenError
				if !errors.As(err, &c) {
					t.Fatalf("errors.As %T failed", tc.want)
				}
			case *NotFoundError:
				var c *NotFoundError
				if !errors.As(err, &c) {
					t.Fatalf("errors.As %T failed", tc.want)
				}
			case *ConflictError:
				var c *ConflictError
				if !errors.As(err, &c) {
					t.Fatalf("errors.As %T failed", tc.want)
				}
			case *RateLimitError:
				var c *RateLimitError
				if !errors.As(err, &c) {
					t.Fatalf("errors.As %T failed", tc.want)
				}
			case *ConcurrencyLimitError:
				var c *ConcurrencyLimitError
				if !errors.As(err, &c) {
					t.Fatalf("errors.As %T failed", tc.want)
				}
			case *QuotaExceededError:
				var c *QuotaExceededError
				if !errors.As(err, &c) {
					t.Fatalf("errors.As %T failed", tc.want)
				}
			case *BadRequestError:
				var c *BadRequestError
				if !errors.As(err, &c) {
					t.Fatalf("errors.As %T failed", tc.want)
				}
			case *ValidationError:
				var c *ValidationError
				if !errors.As(err, &c) {
					t.Fatalf("errors.As %T failed", tc.want)
				}
			case *SessionDestroyedError:
				var c *SessionDestroyedError
				if !errors.As(err, &c) {
					t.Fatalf("errors.As %T failed", tc.want)
				}
			case *DriverError:
				var c *DriverError
				if !errors.As(err, &c) {
					t.Fatalf("errors.As %T failed", tc.want)
				}
			case *EmailAlreadyRegisteredError:
				var c *EmailAlreadyRegisteredError
				if !errors.As(err, &c) {
					t.Fatalf("errors.As %T failed", tc.want)
				}
			case *InvalidCredentialsError:
				var c *InvalidCredentialsError
				if !errors.As(err, &c) {
					t.Fatalf("errors.As %T failed", tc.want)
				}
			case *InvalidAuthTokenError:
				var c *InvalidAuthTokenError
				if !errors.As(err, &c) {
					t.Fatalf("errors.As %T failed", tc.want)
				}
			case *EmailNotVerifiedError:
				var c *EmailNotVerifiedError
				if !errors.As(err, &c) {
					t.Fatalf("errors.As %T failed", tc.want)
				}
			case *FeatureUnavailableError:
				var c *FeatureUnavailableError
				if !errors.As(err, &c) {
					t.Fatalf("errors.As %T failed", tc.want)
				}
			case *MfaStepUpRequiredError:
				var c *MfaStepUpRequiredError
				if !errors.As(err, &c) {
					t.Fatalf("errors.As %T failed", tc.want)
				}
			case *InternalError:
				var c *InternalError
				if !errors.As(err, &c) {
					t.Fatalf("errors.As %T failed", tc.want)
				}
			}
			// Sentinel match via errors.Is.
			if !errors.Is(err, tc.isSentinel) {
				t.Errorf("expected errors.Is %v, got %v", tc.isSentinel, err)
			}
		})
	}
}

func TestBadRequestMapsToBadRequestErrorNotValidation(t *testing.T) {
	t.Parallel()
	// The generic bad-request problem-type maps to BadRequestError (a
	// sibling of ValidationError), NOT ValidationError. Mirrors the TS +
	// Python SDKs; validation-failed (with an issues breakdown) stays
	// ValidationError.
	body := []byte(`{"type":"https://errors.driftstack.dev/bad-request","title":"Bad Request","status":400,"detail":"malformed"}`)
	err := errorFromResponse(400, body, "")
	var br *BadRequestError
	if !errors.As(err, &br) {
		t.Fatalf("expected *BadRequestError, got %T", err)
	}
	var ve *ValidationError
	if errors.As(err, &ve) {
		t.Fatal("bad-request must NOT surface as *ValidationError")
	}
	if !errors.Is(err, ErrBadRequest) {
		t.Errorf("expected errors.Is(err, ErrBadRequest)")
	}
	if errors.Is(err, ErrValidation) {
		t.Errorf("bad-request must NOT match ErrValidation sentinel")
	}
}

func TestRateLimitExtractsRetryAfter(t *testing.T) {
	t.Parallel()
	body := []byte(`{"type":"https://errors.driftstack.dev/rate-limited","title":"Rate limited","status":429,"detail":"slow down"}`)
	err := errorFromResponse(429, body, "42")
	var rl *RateLimitError
	if !errors.As(err, &rl) {
		t.Fatalf("expected RateLimitError, got %T", err)
	}
	if rl.RetryAfterSeconds != 42 {
		t.Errorf("retry_after=%d, want 42", rl.RetryAfterSeconds)
	}
}

func TestConcurrencyLimitExtractsFields(t *testing.T) {
	t.Parallel()
	body := []byte(`{"type":"https://errors.driftstack.dev/concurrency-limit","title":"limit","status":429,"detail":"too many","current_sessions":15,"limit":15}`)
	err := errorFromResponse(429, body, "")
	var cle *ConcurrencyLimitError
	if !errors.As(err, &cle) {
		t.Fatalf("expected ConcurrencyLimitError, got %T", err)
	}
	if cle.CurrentSessions != 15 || cle.Limit != 15 {
		t.Errorf("current=%d limit=%d, want 15/15", cle.CurrentSessions, cle.Limit)
	}
}

func TestQuotaExceededExtractsFields(t *testing.T) {
	t.Parallel()
	body := []byte(`{"type":"https://errors.driftstack.dev/tier-limit","title":"limit","status":429,"detail":"quota","current":1000,"limit":1000,"record_type":"navigate"}`)
	err := errorFromResponse(429, body, "")
	var qe *QuotaExceededError
	if !errors.As(err, &qe) {
		t.Fatalf("expected QuotaExceededError, got %T", err)
	}
	if qe.Current != 1000 || qe.Limit != 1000 || qe.RecordType != "navigate" {
		t.Errorf("got current=%d limit=%d record_type=%s", qe.Current, qe.Limit, qe.RecordType)
	}
}

// 2026-10-05 — the profile limit's refusal carries trash_count.
func TestQuotaExceededExtractsTrashCount(t *testing.T) {
	t.Parallel()
	body := []byte(`{"type":"https://errors.driftstack.dev/tier-limit","title":"Tier limit reached","status":429,"detail":"at the cap","current":25,"limit":25,"resource":"profile","tier":"starter_v3","trash_count":4}`)
	var qe *QuotaExceededError
	if !errors.As(errorFromResponse(429, body, ""), &qe) {
		t.Fatalf("expected QuotaExceededError")
	}
	if qe.TrashCount != 4 || qe.Current != 25 || qe.RecordType != "profile" {
		t.Errorf("got trash_count=%d current=%d record_type=%s", qe.TrashCount, qe.Current, qe.RecordType)
	}
	none := []byte(`{"type":"https://errors.driftstack.dev/tier-limit","title":"limit","status":429,"current":1,"limit":1}`)
	if !errors.As(errorFromResponse(429, none, ""), &qe) {
		t.Fatalf("expected QuotaExceededError")
	}
	if qe.TrashCount != 0 {
		t.Errorf("absent trash_count read as %d, want 0", qe.TrashCount)
	}
}

// 2026-10-08 — the Trash counts toward no limit; a restore needs a free slot
// and is capped per rolling 30 days. The two restore refusals are tier-limit
// 429s told apart by Code.
func TestQuotaExceededExtractsTheRestoreRefusals(t *testing.T) {
	t.Parallel()
	capBody := []byte(`{"type":"https://errors.driftstack.dev/tier-limit","title":"Tier limit reached","status":429,"detail":"used up","code":"restore_cap","resource":"profile_restore","limit":10,"current":10,"tier":"pro_v3","window_days":30,"next_restore_at":"2026-10-21T09:15:00.000Z"}`)
	var qe *QuotaExceededError
	if !errors.As(errorFromResponse(429, capBody, ""), &qe) {
		t.Fatalf("expected QuotaExceededError")
	}
	if qe.Code != QuotaCodeRestoreCap || qe.RecordType != "profile_restore" || qe.Limit != 10 || qe.Current != 10 {
		t.Errorf("got code=%q record_type=%q limit=%d current=%d", qe.Code, qe.RecordType, qe.Limit, qe.Current)
	}
	if qe.WindowDays != 30 || qe.NextRestoreAt != "2026-10-21T09:15:00.000Z" {
		t.Errorf("got window_days=%d next_restore_at=%q", qe.WindowDays, qe.NextRestoreAt)
	}

	slotBody := []byte(`{"type":"https://errors.driftstack.dev/tier-limit","title":"Tier limit reached","status":429,"detail":"full","code":"restore_needs_slot","resource":"profile","limit":100,"current":100,"tier":"pro_v3"}`)
	if !errors.As(errorFromResponse(429, slotBody, ""), &qe) {
		t.Fatalf("expected QuotaExceededError")
	}
	if qe.Code != QuotaCodeRestoreNeedsSlot || qe.RecordType != "profile" {
		t.Errorf("got code=%q record_type=%q", qe.Code, qe.RecordType)
	}
	if qe.WindowDays != 0 || qe.NextRestoreAt != "" {
		t.Errorf("a refusal without a window read window_days=%d next_restore_at=%q", qe.WindowDays, qe.NextRestoreAt)
	}

	// The profile limit on create: no code, trash_count always 0.
	createBody := []byte(`{"type":"https://errors.driftstack.dev/tier-limit","title":"Tier limit reached","status":429,"detail":"at the cap","resource":"profile","limit":100,"current":100,"tier":"pro_v3","trash_count":0}`)
	if !errors.As(errorFromResponse(429, createBody, ""), &qe) {
		t.Fatalf("expected QuotaExceededError")
	}
	if qe.Code != "" || qe.TrashCount != 0 {
		t.Errorf("got code=%q trash_count=%d", qe.Code, qe.TrashCount)
	}
}

func TestSessionTimeoutExtractsTimeoutMs(t *testing.T) {
	t.Parallel()
	body := []byte(`{"type":"https://errors.driftstack.dev/session-timeout","title":"Session timeout","status":504,"detail":"The operation exceeded the supplied timeout of 30000 ms.","timeout_ms":30000}`)
	err := errorFromResponse(504, body, "")
	var ste *SessionTimeoutError
	if !errors.As(err, &ste) {
		t.Fatalf("expected SessionTimeoutError, got %T", err)
	}
	if ste.TimeoutMs != 30000 {
		t.Errorf("timeout_ms=%d, want 30000", ste.TimeoutMs)
	}
	if !errors.Is(err, ErrSessionTimeout) {
		t.Errorf("expected errors.Is ErrSessionTimeout, got %v", err)
	}
}

func TestProfileInUseExtractsActiveSessionID(t *testing.T) {
	t.Parallel()
	// Harness finding #7 — single-active-session-per-profile guard 409. The server
	// spreads active_session_id to the problem top level; the SDK surfaces it as
	// ActiveSessionID (cross-SDK parity with TS err.activeSessionId / Python
	// err.active_session_id). errors.Is matches BOTH ErrProfileInUse and the
	// broader ErrConflict.
	body := []byte(`{"type":"https://errors.driftstack.dev/profile-in-use","title":"Profile already in use","status":409,"detail":"This profile already has a live session (ses_abc123).","active_session_id":"ses_abc123","resource":"profile"}`)
	err := errorFromResponse(409, body, "")
	var piu *ProfileInUseError
	if !errors.As(err, &piu) {
		t.Fatalf("expected *ProfileInUseError, got %T", err)
	}
	if piu.ActiveSessionID != "ses_abc123" {
		t.Errorf("ActiveSessionID=%q, want ses_abc123", piu.ActiveSessionID)
	}
	if piu.Status != 409 {
		t.Errorf("status=%d, want 409", piu.Status)
	}
	if !errors.Is(err, ErrProfileInUse) {
		t.Error("expected errors.Is ErrProfileInUse")
	}
	if !errors.Is(err, ErrConflict) {
		t.Error("expected errors.Is ErrConflict (a profile-in-use IS a 409 conflict)")
	}
	if IsRetryable(err) {
		t.Error("profile-in-use must not be retryable")
	}
}

func TestPayloadTooLargeCarriesTheDeviceLimit(t *testing.T) {
	t.Parallel()
	// Every 413 is payload-too-large. When the session's device is the limit
	// the problem carries limit_bytes and size_bytes; errors.Is matches BOTH
	// ErrPayloadTooLarge and ErrBadRequest (a 413 used to arrive as bad-request).
	body := []byte(`{"type":"https://errors.driftstack.dev/payload-too-large","title":"Payload Too Large","status":413,"detail":"This file is too large to send to this device (limit 2.95 MiB).","limit_bytes":3094176,"size_bytes":5242880}`)
	err := errorFromResponse(413, body, "")
	var ptl *PayloadTooLargeError
	if !errors.As(err, &ptl) {
		t.Fatalf("expected *PayloadTooLargeError, got %T", err)
	}
	if ptl.LimitBytes != 3094176 || ptl.SizeBytes != 5242880 {
		t.Errorf("LimitBytes=%d SizeBytes=%d, want 3094176 5242880", ptl.LimitBytes, ptl.SizeBytes)
	}
	if ptl.Status != 413 {
		t.Errorf("status=%d, want 413", ptl.Status)
	}
	if !errors.Is(err, ErrPayloadTooLarge) {
		t.Error("expected errors.Is ErrPayloadTooLarge")
	}
	if !errors.Is(err, ErrBadRequest) {
		t.Error("expected errors.Is ErrBadRequest")
	}
	if IsRetryable(err) {
		t.Error("payload-too-large must not be retryable")
	}
}

func TestDeviceUnavailableCarriesTheDeviceAndItsReason(t *testing.T) {
	t.Parallel()
	// A launch on a profile whose device is not offered right now is refused
	// with 409 device-unavailable before any session exists. The problem carries
	// the profile's device id and the reason for the hold in one plain sentence;
	// errors.Is matches
	// BOTH ErrDeviceUnavailable and the broader ErrConflict.
	body := []byte(`{"type":"https://errors.driftstack.dev/device-unavailable","title":"Device unavailable","status":409,"detail":"This device profile is on hold while we check it against a real iPhone. Pick another device.","archetype":"iphone17promax_ios18_7_safari26_0_1","held_reason":"We’re still checking it against a real iPhone."}`)
	err := errorFromResponse(409, body, "")
	var du *DeviceUnavailableError
	if !errors.As(err, &du) {
		t.Fatalf("expected *DeviceUnavailableError, got %T", err)
	}
	if du.Archetype != "iphone17promax_ios18_7_safari26_0_1" {
		t.Errorf("Archetype=%q, want iphone17promax_ios18_7_safari26_0_1", du.Archetype)
	}
	if du.HeldReason != "We’re still checking it against a real iPhone." {
		t.Errorf("HeldReason=%q, want the reason in plain words", du.HeldReason)
	}
	if du.Status != 409 {
		t.Errorf("status=%d, want 409", du.Status)
	}
	if !errors.Is(err, ErrDeviceUnavailable) {
		t.Error("expected errors.Is ErrDeviceUnavailable")
	}
	if !errors.Is(err, ErrConflict) {
		t.Error("expected errors.Is ErrConflict (a device-unavailable refusal IS a 409 conflict)")
	}
	if errors.Is(err, ErrProfileInUse) {
		t.Error("device-unavailable must not read as profile-in-use")
	}
	if IsRetryable(err) {
		t.Error("device-unavailable must not be retryable")
	}
}

func TestSessionNotReadyIsARetryableConflictWithItsWait(t *testing.T) {
	t.Parallel()
	// A message to an agent session whose browser is still starting waits, and
	// then — still not ready — is refused 409 session-not-ready. Nothing ran,
	// so it is retryable, after the wait the problem carries. errors.Is matches
	// BOTH ErrSessionNotReady and the broader ErrConflict.
	body := []byte(`{"type":"https://errors.driftstack.dev/session-not-ready","title":"Session not ready","status":409,"detail":"The session is still starting. Try again in a few seconds.","code":"session_not_ready","retryable":true,"retry_after_seconds":5}`)
	err := errorFromResponse(409, body, "5")
	var nr *SessionNotReadyError
	if !errors.As(err, &nr) {
		t.Fatalf("expected *SessionNotReadyError, got %T", err)
	}
	if nr.Code != "session_not_ready" {
		t.Errorf("Code=%q, want session_not_ready", nr.Code)
	}
	if nr.RetryAfterSeconds != 5 {
		t.Errorf("RetryAfterSeconds=%d, want 5", nr.RetryAfterSeconds)
	}
	if !nr.Retryable {
		t.Error("Retryable=false, want true")
	}
	if nr.Status != 409 {
		t.Errorf("status=%d, want 409", nr.Status)
	}
	if !errors.Is(err, ErrSessionNotReady) {
		t.Error("expected errors.Is ErrSessionNotReady")
	}
	if !errors.Is(err, ErrConflict) {
		t.Error("expected errors.Is ErrConflict (a session-not-ready refusal IS a 409 conflict)")
	}
	if !IsRetryable(err) {
		t.Error("session-not-ready must be retryable: nothing ran")
	}
}

func TestMaintenanceIsARetryable503WithItsWindowEnd(t *testing.T) {
	t.Parallel()
	// Every machine that could run a new session is in a booked
	// maintenance window. Nothing was created, so it is retryable after Until.
	body := []byte(`{"type":"https://errors.driftstack.dev/maintenance","title":"Maintenance","status":503,"detail":"This machine is in maintenance until 14:30 UTC; please try again then.","code":"maintenance","retryable":true,"until":"2026-10-14T14:30:00.000Z","retry_after_seconds":1200}`)
	err := errorFromResponse(503, body, "1200")
	var m *MaintenanceError
	if !errors.As(err, &m) {
		t.Fatalf("expected *MaintenanceError, got %T", err)
	}
	if m.Code != "maintenance" {
		t.Errorf("Code=%q, want maintenance", m.Code)
	}
	if m.Until != "2026-10-14T14:30:00.000Z" {
		t.Errorf("Until=%q", m.Until)
	}
	if m.RetryAfterSeconds != 1200 {
		t.Errorf("RetryAfterSeconds=%d, want 1200", m.RetryAfterSeconds)
	}
	if !m.Retryable {
		t.Error("Retryable=false, want true")
	}
	if m.Status != 503 {
		t.Errorf("status=%d, want 503", m.Status)
	}
	if !errors.Is(err, ErrMaintenance) {
		t.Error("expected errors.Is ErrMaintenance")
	}
	if errors.Is(err, ErrInternal) {
		t.Error("a maintenance refusal is not an internal error")
	}
	if !IsRetryable(err) {
		t.Error("maintenance must be retryable: nothing was created")
	}
}

func TestMaintenanceWithoutTheBodyWaitReadsTheHeader(t *testing.T) {
	t.Parallel()
	body := []byte(`{"type":"https://errors.driftstack.dev/maintenance","title":"Maintenance","status":503,"until":42}`)
	var m *MaintenanceError
	if err := errorFromResponse(503, body, "90"); !errors.As(err, &m) {
		t.Fatalf("expected *MaintenanceError, got %T", err)
	}
	if m.RetryAfterSeconds != 90 {
		t.Errorf("RetryAfterSeconds=%d, want 90 (from the header)", m.RetryAfterSeconds)
	}
	if m.Until != "" {
		t.Errorf("Until=%q, want empty for a non-string until", m.Until)
	}
	if err := errorFromResponse(503, body, ""); !errors.As(err, &m) || m.RetryAfterSeconds != 0 {
		t.Errorf("RetryAfterSeconds=%d, want 0 when neither is sent", m.RetryAfterSeconds)
	}
}

func TestDeviceUnavailableWithoutAReasonLeavesItEmpty(t *testing.T) {
	t.Parallel()
	body := []byte(`{"type":"https://errors.driftstack.dev/device-unavailable","title":"Device unavailable","status":409,"detail":"This device profile is on hold. Pick another device.","archetype":"iphone17promax_ios18_7_safari26_0_1"}`)
	err := errorFromResponse(409, body, "")
	var du *DeviceUnavailableError
	if !errors.As(err, &du) {
		t.Fatalf("expected *DeviceUnavailableError, got %T", err)
	}
	if du.HeldReason != "" {
		t.Errorf("HeldReason=%q, want empty", du.HeldReason)
	}
}

func TestProxyRequiredCarriesItsCode(t *testing.T) {
	t.Parallel()
	// 2026-09-27 — a session asked for without a saved proxy of the customer's
	// is refused 422 proxy-required before anything is created.
	body := []byte(`{"type":"https://errors.driftstack.dev/proxy-required","title":"Proxy required","status":422,"detail":"Pass proxy_id: the id of one of your saved proxies (GET /v1/account/me/proxies, with an account_owner key). Every agent session runs through a proxy you chose.","code":"proxy_required"}`)
	err := errorFromResponse(422, body, "")
	var pr *ProxyRequiredError
	if !errors.As(err, &pr) {
		t.Fatalf("expected *ProxyRequiredError, got %T", err)
	}
	if pr.Code != "proxy_required" {
		t.Errorf("Code=%q, want proxy_required", pr.Code)
	}
	if pr.Status != 422 {
		t.Errorf("status=%d, want 422", pr.Status)
	}
	if !errors.Is(err, ErrProxyRequired) {
		t.Error("expected errors.Is ErrProxyRequired")
	}
	if IsRetryable(err) {
		t.Error("proxy-required must not be retryable")
	}
}

func TestAiCreditsExhaustedCarriesItsReasonAndAmounts(t *testing.T) {
	t.Parallel()
	// 2026-09-29 — the AI credits 402 launched with the 2026-09 plans.
	body := []byte(`{"type":"https://errors.driftstack.dev/ai-credits-exhausted","title":"AI credits exhausted","status":402,"detail":"You have used your AI credits for now.","reason":"debt","debt_reason":"plan_change","debt_credits":12}`)
	err := errorFromResponse(402, body, "")
	var ac *AiCreditsExhaustedError
	if !errors.As(err, &ac) {
		t.Fatalf("expected *AiCreditsExhaustedError, got %T", err)
	}
	if ac.Reason != "debt" || ac.DebtReason != "plan_change" || ac.DebtCredits != 12 {
		t.Errorf("Reason=%q DebtReason=%q DebtCredits=%d", ac.Reason, ac.DebtReason, ac.DebtCredits)
	}
	if ac.Status != 402 {
		t.Errorf("status=%d, want 402", ac.Status)
	}
	if !errors.Is(err, ErrAiCreditsExhausted) {
		t.Error("expected errors.Is ErrAiCreditsExhausted")
	}
	if IsRetryable(err) {
		t.Error("ai-credits-exhausted must not be retryable")
	}
}

func TestTrialEndedIsItsOwnError(t *testing.T) {
	t.Parallel()
	// 2026-09-29 — the trial's session refusal launched with the 2026-09 plans.
	body := []byte(`{"type":"https://errors.driftstack.dev/trial-ended","title":"Trial ended","status":402,"detail":"Your free trial has ended."}`)
	err := errorFromResponse(402, body, "")
	var te *TrialEndedError
	if !errors.As(err, &te) {
		t.Fatalf("expected *TrialEndedError, got %T", err)
	}
	if !errors.Is(err, ErrTrialEnded) {
		t.Error("expected errors.Is ErrTrialEnded")
	}
	if IsRetryable(err) {
		t.Error("trial-ended must not be retryable")
	}
}

func TestProfileInUseActiveSessionIDAbsentIsEmpty(t *testing.T) {
	t.Parallel()
	body := []byte(`{"type":"https://errors.driftstack.dev/profile-in-use","title":"Profile already in use","status":409}`)
	err := errorFromResponse(409, body, "")
	var piu *ProfileInUseError
	if !errors.As(err, &piu) {
		t.Fatalf("expected *ProfileInUseError, got %T", err)
	}
	if piu.ActiveSessionID != "" {
		t.Errorf("ActiveSessionID=%q, want empty", piu.ActiveSessionID)
	}
}

func TestUnknownProblemTypeFallsBackToUnknownError(t *testing.T) {
	t.Parallel()
	body := []byte(`{"type":"https://errors.driftstack.dev/unknown-future-thing","title":"new","status":418,"detail":"teapot"}`)
	err := errorFromResponse(418, body, "")
	var ue *UnknownError
	if !errors.As(err, &ue) {
		t.Fatalf("expected UnknownError, got %T", err)
	}
	if ue.Message != "teapot" {
		t.Errorf("message=%q", ue.Message)
	}
}

func TestNonProblemBodyYieldsTransportError(t *testing.T) {
	t.Parallel()
	for _, body := range [][]byte{
		[]byte("<html>bad gateway</html>"),
		[]byte(""),
		[]byte("{}"),
		[]byte(`{"type":"x"}`), // missing title + status
	} {
		err := errorFromResponse(502, body, "")
		var te *TransportError
		if !errors.As(err, &te) {
			t.Errorf("body %q expected TransportError, got %T", body, err)
		}
	}
}

func TestSentinelErrorsAreDistinct(t *testing.T) {
	t.Parallel()
	// errors.Is for one sentinel doesn't accidentally match another.
	body := []byte(`{"type":"https://errors.driftstack.dev/not-found","title":"x","status":404}`)
	err := errorFromResponse(404, body, "")
	if !errors.Is(err, ErrNotFound) {
		t.Fatal("expected errors.Is ErrNotFound")
	}
	if errors.Is(err, ErrAuth) {
		t.Fatal("did not expect errors.Is ErrAuth")
	}
}

// V-491 — public IsRetryable predicate. Mirrors the V-489 TS /
// V-490 Python implementations.
func TestIsRetryableTransport(t *testing.T) {
	t.Parallel()
	err := &TransportError{apiError: apiError{Message: "network down"}}
	if !IsRetryable(err) {
		t.Fatal("expected IsRetryable to return true for TransportError")
	}
}

func TestIsRetryableInternal(t *testing.T) {
	t.Parallel()
	body := []byte(`{"type":"https://errors.driftstack.dev/internal","title":"Internal","status":500}`)
	err := errorFromResponse(500, body, "")
	if !IsRetryable(err) {
		t.Fatal("expected IsRetryable to return true for InternalError")
	}
}

func TestIsRetryableRateLimit(t *testing.T) {
	t.Parallel()
	body := []byte(`{"type":"https://errors.driftstack.dev/rate-limited","title":"Rate limited","status":429}`)
	err := errorFromResponse(429, body, "5")
	if !IsRetryable(err) {
		t.Fatal("expected IsRetryable to return true for RateLimitError")
	}
}

func TestIsRetryableValidation(t *testing.T) {
	t.Parallel()
	body := []byte(`{"type":"https://errors.driftstack.dev/validation-failed","title":"Validation","status":400}`)
	err := errorFromResponse(400, body, "")
	if IsRetryable(err) {
		t.Fatal("expected IsRetryable to return false for ValidationError")
	}
}

func TestIsRetryableAuth(t *testing.T) {
	t.Parallel()
	body := []byte(`{"type":"https://errors.driftstack.dev/unauthorized","title":"Unauthorized","status":401}`)
	err := errorFromResponse(401, body, "")
	if IsRetryable(err) {
		t.Fatal("expected IsRetryable to return false for AuthError")
	}
}

func TestIsRetryableNotFound(t *testing.T) {
	t.Parallel()
	body := []byte(`{"type":"https://errors.driftstack.dev/not-found","title":"Not found","status":404}`)
	err := errorFromResponse(404, body, "")
	if IsRetryable(err) {
		t.Fatal("expected IsRetryable to return false for NotFoundError")
	}
}

func TestIsRetryableNonDriftstackError(t *testing.T) {
	t.Parallel()
	if IsRetryable(errors.New("plain error")) {
		t.Fatal("expected IsRetryable to return false for plain errors")
	}
	if IsRetryable(nil) {
		t.Fatal("expected IsRetryable to return false for nil")
	}
}

// Lane 151 — the agent-session create's concurrency 429 names the open
// sessions; absent or malformed ids read as nil (not sent), an empty array as
// an empty, non-nil slice.
func TestConcurrencyLimitError_OpenSessionIDs(t *testing.T) {
	cases := []struct {
		name          string
		extra         string
		wantIDs       []string
		wantNil       bool
		wantTruncated bool
	}{
		{"absent", ``, nil, true, false},
		{"listed", `,"open_session_ids":["agt_1","agt_2"],"open_session_ids_truncated":true`, []string{"agt_1", "agt_2"}, false, true},
		{"empty", `,"open_session_ids":[],"open_session_ids_truncated":false`, []string{}, false, false},
		{"non-string", `,"open_session_ids":["agt_1",7],"open_session_ids_truncated":"yes"`, nil, true, false},
		// A7 RA2-1: a value that is not a list at all is nil (not sent).
		{"string", `,"open_session_ids":"agt_x","open_session_ids_truncated":false`, nil, true, false},
		{"object", `,"open_session_ids":{"0":"agt_x"},"open_session_ids_truncated":false`, nil, true, false},
		{"null", `,"open_session_ids":null,"open_session_ids_truncated":false`, nil, true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := []byte(`{"type":"https://errors.driftstack.dev/concurrency-limit","title":"x","status":429,"current_sessions":1,"limit":1` + tc.extra + `}`)
			err := errorFromResponse(429, body, "")
			var c *ConcurrencyLimitError
			if !errors.As(err, &c) {
				t.Fatalf("got %T, want *ConcurrencyLimitError", err)
			}
			if tc.wantNil {
				if c.OpenSessionIDs != nil {
					t.Fatalf("OpenSessionIDs=%v want nil", c.OpenSessionIDs)
				}
			} else {
				if c.OpenSessionIDs == nil || len(c.OpenSessionIDs) != len(tc.wantIDs) {
					t.Fatalf("OpenSessionIDs=%v want %v", c.OpenSessionIDs, tc.wantIDs)
				}
				for i := range tc.wantIDs {
					if c.OpenSessionIDs[i] != tc.wantIDs[i] {
						t.Errorf("OpenSessionIDs[%d]=%q want %q", i, c.OpenSessionIDs[i], tc.wantIDs[i])
					}
				}
			}
			if c.OpenSessionIDsTruncated != tc.wantTruncated {
				t.Errorf("OpenSessionIDsTruncated=%v want %v", c.OpenSessionIDsTruncated, tc.wantTruncated)
			}
		})
	}
}
