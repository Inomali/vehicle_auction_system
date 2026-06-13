# Design Document: Production Readiness

## Overview

This design document details the technical implementation strategy for making the Vehicle Auction System production-ready. It covers 19 requirements spanning atomic bid processing, payment provider integrations, verification flows, test infrastructure, security hardening, and frontend completeness.

## Architecture

The system follows a layered architecture:
- **Frontend**: Next.js 16 with React 19, Zustand state management, TanStack Query for data fetching
- **Backend**: Go/Gin HTTP server with service/repository pattern, pgx/pgxpool for PostgreSQL, Redis for caching/rate-limiting
- **Real-time**: WebSocket hub with room-based broadcasting
- **Background**: Custom scheduler running periodic jobs

Changes will maintain these existing patterns. New components integrate at the service layer with dependency injection through constructors.

---

## Design Details

### 1. Atomic Bid Placement (Requirement 1)

**Approach**: Use PostgreSQL `SELECT FOR UPDATE` within a transaction to serialize concurrent bids on the same auction.

**Changes to `internal/bid/service.go`**:
- Introduce a new repository method `PlaceBidAtomic(ctx, bid *Bid) (*Bid, error)` that:
  1. Begins a transaction
  2. `SELECT ... FROM auctions WHERE id = $1 FOR UPDATE` to lock the auction row
  3. Re-validates bid amount against the locked current_price
  4. Inserts the bid row
  5. Updates `auctions.current_price` and `auctions.winner_id`
  6. Commits the transaction
- The service layer calls this single atomic method instead of separate Create + UpdateCurrentPrice + SetWinner calls
- Return a new `ErrPriceChanged` error (HTTP 409) when re-validation fails

**Changes to `internal/bid/repository.go`**:
- Add `PlaceBidAtomic(ctx context.Context, auctionID string, userID string, amount float64) (*Bid, float64, error)`
- This method returns the newly created bid and the new current_price

**Migration**: No schema changes needed. The existing schema supports this pattern.

### 2. Payme Payment Integration (Requirement 2)

**Approach**: Implement the full Payme Merchant API JSON-RPC protocol with signature verification.

**New files**:
- `internal/payment/payme.go` — Payme protocol handler with signature verification
- Add `PaymeMerchantKey` field to `configs.Config`

**Signature Verification**: Payme sends an `Authorization: Basic <base64(merchant_id:key)>` header. The service extracts and compares the key against the configured merchant key.

**Protocol Methods**:
- `CheckPerformTransaction`: Validate payment exists, amount matches (in tiyin), status is pending
- `CreateTransaction`: Store payme_transaction_id, set state=1, record create_time
- `PerformTransaction`: Call `ConfirmPayment`, set state=2, record perform_time
- `CancelTransaction`: Revert payment, set state=-1 or -2 depending on timing
- `CheckTransaction`: Return current state, create_time, perform_time
- `GetStatement`: Return transactions within a time range

**State Storage**: Add a `payme_state` column to payments or use the existing payment_transactions table with structured JSON for Payme-specific state.

### 3. Click Payment Integration (Requirement 3)

**Approach**: Implement Click's Merchant API with HMAC-MD5 sign verification.

**New files**:
- `internal/payment/click.go` — Click protocol handler with signature verification
- Add `ClickServiceID` and `ClickSecretKey` to `configs.Config`

**Signature Verification**: Click sends `sign_string` = MD5(click_trans_id + service_id + secret_key + merchant_trans_id + amount + action + sign_time). The service recomputes and compares.

**Protocol Actions**:
- Action 0 (Prepare): Validate payment, return merchant_prepare_id
- Action 1 (Complete): If error=0, confirm payment; otherwise mark failed

### 4. Frontend Deposit Payment Flow (Requirement 4)

**Approach**: Add a deposit status check and payment button to the auction detail page.

**New API call**: `GET /bids/deposit/status?auction_id={id}` — returns deposit status for current user

**New backend endpoint**: Add `GetDepositStatus` handler in bid module.

**Frontend changes to `src/app/(main)/auctions/[id]/page.tsx`**:
- Query deposit status on page load when authenticated
- Show "Pay Deposit" button (amount from config) when no deposit exists
- On success, refetch deposit status and show bid form
- Disable bid form while deposit is not paid

**New component**: `src/components/auction/DepositPayment.tsx`

### 5. Email/Phone OTP Verification (Requirement 5)

**Approach**: Store OTPs in Redis with TTL. Add verification endpoints. Use interface for SMS/email sending to allow provider swapping.

**New files**:
- `internal/auth/verification.go` — OTP generation, storage, validation
- `pkg/sms/sms.go` — SMS sender interface + placeholder implementation
- `pkg/email/email.go` — Email sender interface + placeholder implementation

**New endpoints**:
- `POST /auth/verify/email/send` — generates and sends email OTP
- `POST /auth/verify/email/confirm` — validates email OTP
- `POST /auth/verify/phone/send` — generates and sends phone OTP
- `POST /auth/verify/phone/confirm` — validates phone OTP

**Redis key pattern**: `otp:email:{email}` and `otp:phone:{phone}` with TTL 10min/5min respectively.

**Rate limiting**: `otp_rate:email:{email}` counter with 1-hour window (max 5), `otp_rate:phone:{phone}` counter with 1-hour window (max 3).

**Frontend**: New verification forms on profile page.

### 6. Plate Image Display (Requirement 6)

**Approach**: Fetch plate details (including images) alongside auction data. Display images in a gallery or styled plate placeholder.

**Backend**: The auction detail endpoint already joins plate data. Ensure images array is included in the response. Add a new endpoint or include plate images in the auction detail response: `GET /auctions/{id}` returns `plate` with `images[]`.

**Frontend changes**:
- `AuctionCard.tsx`: Show first plate image or a styled plate-number badge
- `auctions/[id]/page.tsx`: Add image gallery component above auction info
- New component: `src/components/auction/PlateImageGallery.tsx` — renders images with lazy loading and skeleton
- New component: `src/components/auction/PlateNumberBadge.tsx` — styled fallback showing plate number in license-plate format

### 7 & 8. Test Suites (Requirements 7–8)

**Backend testing approach**:
- Use Go's built-in `testing` package with `testify/assert` and `testify/mock`
- Create mock implementations of repository interfaces
- Test files: `internal/bid/service_test.go`, `internal/payment/service_test.go`, `internal/auth/service_test.go`
- Integration tests using `testcontainers-go` for PostgreSQL

**Frontend testing approach**:
- Add Vitest + React Testing Library for unit/component tests
- Add Playwright for e2e tests
- Test files alongside components: `*.test.tsx`
- Config files: `vitest.config.ts`, `playwright.config.ts`

**New dev dependencies (frontend)**: `vitest`, `@testing-library/react`, `@testing-library/jest-dom`, `jsdom`, `@playwright/test`

### 9. CORS Restriction (Requirement 9)

**Approach**: Modify `CORSMiddleware` to accept a config parameter with allowed origins.

**Changes to `internal/shared/middleware/cors.go`**:
- Accept `*configs.Config` parameter
- In production: set `Access-Control-Allow-Origin` from config whitelist, check request Origin header
- In development: allow `*`

**Config addition**:
```yaml
cors:
  allowed_origins: "http://localhost:3000"
```

Environment variable: `CORS_ALLOWED_ORIGINS` (comma-separated).

### 10. WebSocket Authentication via Query Param (Requirement 10)

**Approach**: Move JWT authentication from post-connect message to the query parameter `?token=xxx` validated before HTTP upgrade.

**Backend changes**:
- Modify the WebSocket route handler: extract `token` from `c.Query("token")`, validate with JWTManager, reject with 401 if invalid
- Remove the auth middleware from the WS route (it currently requires Bearer header)
- Set user_id from token claims before upgrade

**Frontend changes** to `useWebSocket.ts`:
- Pass token as query param: `ws://host/ws/auction/{id}?token={accessToken}`
- Remove the `ws.send(JSON.stringify({ type: "auth", token }))` message after connect

### 11. Audit Logging (Requirement 11)

**New files**:
- `pkg/audit/audit.go` — Audit logger service with async channel-based writer
- `pkg/audit/repository.go` — Database writer for audit_logs table

**Design**:
- `AuditLogger` struct with a buffered channel (capacity 1000)
- Background goroutine reads from channel and batch-inserts to audit_logs
- Methods: `LogBidPlaced(...)`, `LogPaymentStatusChanged(...)`, `LogAuctionStatusChanged(...)`, `LogDocumentReviewed(...)`
- Injected into services that need audit logging

**Graceful shutdown**: Drain the channel before stopping.

### 12. Image Processing (Requirement 12)

**Approach**: Use the `github.com/disintegration/imaging` library for resize and Go's `image` stdlib for format handling. Convert to WebP using `github.com/chai2010/webp`.

**New files**:
- `pkg/imageprocessor/processor.go` — ImageProcessor with methods: `Process(inputPath) -> (thumbnail, display, original paths)`

**Processing pipeline**:
1. Validate file size (< 10MB)
2. Decode image
3. Strip EXIF (re-encode without metadata)
4. Generate thumbnail (200x200, fit)
5. Generate display (800x600, fit)
6. Encode all three to WebP
7. Store original as backup in original format

**Integration**: Called from the plate/upload handler after file save.

### 13. Seller Application Flow (Requirement 13)

**Backend**: Endpoint already exists (`POST /users/seller-application`). Verify it works correctly.

**Frontend changes**:
- Profile page: Add "Become a Seller" button when `user.role === "buyer"`
- New component: `src/components/profile/SellerApplication.tsx`
- Show status (pending/approved/rejected) if application exists
- On approval, user's role changes and seller nav links appear

### 14. Environment-Based Secrets (Requirement 14)

**Approach**: Use Viper's `AutomaticEnv()` (already enabled) with explicit bindings for secret fields.

**Changes to `configs/config.go`**:
- After loading config, overlay env vars: `os.Getenv("DB_PASSWORD")` etc.
- In production mode, validate all required secrets are set; panic with clear message if not
- Log warning (not values) when using config file defaults in dev

**Env var mapping**:
| Env Var | Config Path |
|---------|-------------|
| DB_PASSWORD | database.password |
| JWT_ACCESS_SECRET | jwt.access_secret |
| JWT_REFRESH_SECRET | jwt.refresh_secret |
| REDIS_PASSWORD | redis.password |
| PAYME_MERCHANT_KEY | payment.payme_merchant_key |
| CLICK_SECRET_KEY | payment.click_secret_key |
| CORS_ALLOWED_ORIGINS | cors.allowed_origins |

### 15. Refresh Token Cleanup (Requirement 15)

**Approach**: Add a new scheduler job.

**New method in `internal/auth/repository.go`**:
- `DeleteExpiredTokens(ctx context.Context, batchSize int) (int64, error)` — deletes tokens where `expires_at < NOW()` in batches

**Scheduler job**: Runs every 6 hours, calls `DeleteExpiredTokens` in a loop with batch size 1000 until no more rows are deleted.

### 16. Error Boundaries (Requirement 16)

**New component**: `src/components/ErrorBoundary.tsx` — React class component implementing `componentDidCatch`.

**Usage**:
- Wrap in root `layout.tsx`
- Wrap in `(main)/layout.tsx` for page-level isolation
- Display Uzbek-language error message with retry button

### 17. Mobile Navigation (Requirement 17)

**Changes to `src/components/layout/Navbar.tsx`**:
- Add hamburger button visible on `md:hidden`
- Add slide-in mobile panel with all nav links
- Use React state for open/close
- Add `overflow-hidden` to body when open

### 18. Search/Filter UI (Requirement 18)

**New component**: `src/components/auction/AuctionFilters.tsx`

**Features**:
- Region dropdown (fetch from `/regions`)
- Min/max price inputs
- Text search input
- Debounced (300ms) API calls on change
- Sync filters to URL query params via `useSearchParams`

**Backend**: Already supports `region`, `min_price`, `max_price` in the List endpoint. Add `search` parameter to filter by `plate_number ILIKE '%search%'`.

### 19. Graceful WebSocket Shutdown (Requirement 19)

**Changes to `pkg/websocket/hub.go`**:
- Add `Shutdown()` method that iterates all rooms, sends close frame (1001) to all clients, waits up to 5 seconds

**Changes to `cmd/server/main.go`**:
- Call `hub.Shutdown()` before `srv.Shutdown(ctx)`

**Frontend changes** to `useWebSocket.ts`:
- Detect close code 1001, use 2-second reconnect delay instead of 5 seconds

---

## File Structure (New/Modified)

```
backend (vehicle_auction_system/):
  configs/config.go                          [MODIFIED] - add CORS, payment provider configs, env overlay
  configs/config.yaml                        [MODIFIED] - add cors, payment sections
  cmd/server/main.go                         [MODIFIED] - audit logger init, WS auth change, graceful shutdown
  internal/bid/service.go                    [MODIFIED] - atomic bid via transaction
  internal/bid/repository.go                 [MODIFIED] - add PlaceBidAtomic method
  internal/bid/handler.go                    [MODIFIED] - add GetDepositStatus endpoint
  internal/payment/payme.go                  [NEW] - Full Payme protocol
  internal/payment/click.go                  [NEW] - Full Click protocol  
  internal/payment/service.go                [MODIFIED] - updated callback handlers
  internal/auth/verification.go              [NEW] - OTP generation/validation
  internal/auth/handler.go                   [MODIFIED] - verification endpoints
  internal/shared/middleware/cors.go         [MODIFIED] - configurable origins
  pkg/websocket/hub.go                       [MODIFIED] - add Shutdown method
  pkg/audit/audit.go                         [NEW] - async audit logger
  pkg/audit/repository.go                    [NEW] - audit DB writer
  pkg/imageprocessor/processor.go            [NEW] - image resize/convert
  pkg/sms/sms.go                             [NEW] - SMS sender interface
  pkg/email/email.go                         [NEW] - Email sender interface
  internal/bid/service_test.go               [NEW] - bid service tests
  internal/payment/service_test.go           [NEW] - payment service tests
  internal/auth/service_test.go              [NEW] - auth service tests

frontend (frontend/):
  src/components/auction/DepositPayment.tsx  [NEW] - deposit flow component
  src/components/auction/PlateImageGallery.tsx [NEW] - image gallery
  src/components/auction/PlateNumberBadge.tsx [NEW] - plate number fallback
  src/components/auction/AuctionFilters.tsx  [NEW] - search/filter bar
  src/components/auction/AuctionCard.tsx     [MODIFIED] - add plate image
  src/components/profile/SellerApplication.tsx [NEW] - seller application
  src/components/profile/VerificationForms.tsx [NEW] - OTP verification UI
  src/components/layout/Navbar.tsx           [MODIFIED] - mobile responsive
  src/components/ErrorBoundary.tsx           [NEW] - error boundary
  src/hooks/useWebSocket.ts                  [MODIFIED] - query param auth, 1001 handling
  src/app/(main)/auctions/[id]/page.tsx      [MODIFIED] - deposit, images
  src/app/(main)/profile/page.tsx            [MODIFIED] - verification, seller app
  vitest.config.ts                           [NEW] - test config
  playwright.config.ts                       [NEW] - e2e test config
```

---

## Correctness Properties

### Property 1: Atomic Bid Serialization
For any two concurrent bids B1 and B2 on the same auction where both pass initial validation, exactly one will succeed and the other will either succeed at a higher price or fail with a conflict error. The auction's `current_price` will always equal the highest successful bid amount.

### Property 2: Payment Signature Round-Trip
For any valid Payme callback request constructed with the correct merchant key, the signature verification function returns true. For any request with a modified key or tampered payload, verification returns false.

### Property 3: Click Signature Verification
For any Click callback where `sign_string = MD5(click_trans_id + service_id + secret_key + merchant_trans_id + amount + action + sign_time)`, the verification function accepts the request. Modifying any single field causes rejection.

### Property 4: OTP Validation Idempotence
Validating the same correct OTP twice: the first call succeeds and the second call fails (OTP is consumed on first use). This prevents replay attacks.

### Property 5: Deposit Prerequisite Invariant
For any successful bid, there exists exactly one active deposit record for that user-auction pair. No bid can exist without a corresponding deposit.

### Property 6: Auction Price Monotonicity
The `current_price` of an auction is monotonically increasing. Every successful bid has an amount strictly greater than the previous `current_price`.

### Property 7: Payment State Machine
Payment status transitions follow: PENDING → PROCESSING → SUCCESS or PENDING → PROCESSING → FAILED or PENDING → FAILED. No other transitions are valid.

### Property 8: Refresh Token Cleanup Completeness
After the cleanup job runs, no refresh token in the database has `expires_at` before the job's execution time.

### Property 9: Audit Log Completeness
For every bid placement, payment status change, and auction status transition that completes successfully, a corresponding audit_log entry exists with matching entity_id and action.
