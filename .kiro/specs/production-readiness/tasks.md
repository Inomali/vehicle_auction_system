# Implementation Tasks

## Task 1: Atomic Bid Placement with Database-Level Locking

- [x] 1.1 Add `PlaceBidAtomic` method to `internal/bid/repository.go` that uses `BEGIN`, `SELECT FOR UPDATE` on auction row, validates bid, inserts bid, updates current_price and winner_id, then `COMMIT`
- [x] 1.2 Add `ErrPriceChanged` error to `internal/shared/errors/errors.go` with HTTP 409 status
- [x] 1.3 Refactor `PlaceBid` in `internal/bid/service.go` to call `PlaceBidAtomic` instead of separate repo calls for Create, UpdateCurrentPrice, SetWinner
- [ ] 1.4 Update `internal/bid/handler.go` to return 409 when `ErrPriceChanged` is received
- [ ] 1.5 Write unit test in `internal/bid/service_test.go` testing concurrent bid scenario with mock repository

## Task 2: Payme Payment Provider Full Integration

- [ ] 2.1 Add `PaymeMerchantKey` field to `configs.Config` and update `config.yaml` with `payment.payme_merchant_key` section
- [ ] 2.2 Create `internal/payment/payme.go` with signature verification function that validates Basic Auth header against configured merchant key
- [ ] 2.3 Implement `CheckPerformTransaction` method — validate payment exists, amount matches (convert to tiyin), status is pending
- [ ] 2.4 Implement `CreateTransaction` method — store Payme transaction ID in payment_transactions, update payment state
- [ ] 2.5 Implement `PerformTransaction` method — confirm payment, update winner status, transition auction to PAID
- [ ] 2.6 Implement `CancelTransaction` method — revert payment status, notify user, record cancellation
- [ ] 2.7 Implement `CheckTransaction` method — return current transaction state and timestamps
- [ ] 2.8 Update `HandlePaymeCallback` in `internal/payment/service.go` to use the new protocol handler with signature verification
- [ ] 2.9 Ensure all Payme requests/responses are logged to `payment_transactions` table
- [ ] 2.10 Write unit tests for Payme signature verification and each protocol method in `internal/payment/payme_test.go`

## Task 3: Click Payment Provider Full Integration

- [ ] 3.1 Add `ClickServiceID` and `ClickSecretKey` fields to `configs.Config` and update `config.yaml`
- [ ] 3.2 Create `internal/payment/click.go` with HMAC-MD5 sign_string verification function
- [ ] 3.3 Implement Prepare action (action=0) — validate payment, return merchant_prepare_id
- [ ] 3.4 Implement Complete action (action=1) — if error=0 confirm payment, otherwise mark failed
- [ ] 3.5 Update `HandleClickCallback` in `internal/payment/service.go` to use new protocol handler with signature verification
- [ ] 3.6 Ensure all Click requests/responses are logged to `payment_transactions` table
- [ ] 3.7 Write unit tests for Click signature verification and protocol methods in `internal/payment/click_test.go`

## Task 4: Frontend Deposit Payment Flow

- [ ] 4.1 Add `GetDepositStatus` handler to `internal/bid/handler.go` — endpoint `GET /bids/deposit/status?auction_id=xxx` returning deposit status for authenticated user
- [ ] 4.2 Register the new route in `cmd/server/main.go` under protected bids group
- [ ] 4.3 Create `src/components/auction/DepositPayment.tsx` — displays deposit amount, pay button, loading state, success/error states
- [ ] 4.4 Update `src/app/(main)/auctions/[id]/page.tsx` — add deposit status query, show DepositPayment component when no deposit, disable bid form until deposit paid
- [ ] 4.5 Add deposit status type to `src/types/index.ts`

## Task 5: Email and Phone OTP Verification

- [ ] 5.1 Create `pkg/sms/sms.go` — define `SMSSender` interface with `Send(phone, message string) error` and a stub implementation that logs
- [ ] 5.2 Create `pkg/email/email.go` — define `EmailSender` interface with `Send(to, subject, body string) error` and a stub implementation that logs
- [ ] 5.3 Create `internal/auth/verification.go` — OTP generation (6-digit), Redis storage with TTL, validation with single-use delete, rate limiting counters
- [ ] 5.4 Add verification endpoints to `internal/auth/handler.go`: `POST /auth/verify/email/send`, `POST /auth/verify/email/confirm`, `POST /auth/verify/phone/send`, `POST /auth/verify/phone/confirm`
- [ ] 5.5 Register verification routes in auth route group in `cmd/server/main.go`
- [ ] 5.6 Create `src/components/profile/VerificationForms.tsx` — email and phone verification UI with OTP input
- [ ] 5.7 Update `src/app/(main)/profile/page.tsx` — show verification status badges and verification forms

## Task 6: Plate Image Display in Frontend

- [ ] 6.1 Update backend auction detail response to include plate information with images array (modify auction handler/service if needed)
- [ ] 6.2 Create `src/components/auction/PlateNumberBadge.tsx` — styled license plate format placeholder
- [ ] 6.3 Create `src/components/auction/PlateImageGallery.tsx` — image gallery with primary image display, thumbnails, lazy loading, and skeleton
- [ ] 6.4 Update `src/app/(main)/auctions/[id]/page.tsx` — integrate PlateImageGallery above auction info section
- [ ] 6.5 Update `src/components/auction/AuctionCard.tsx` — show plate image thumbnail or PlateNumberBadge instead of sliced plate_id text
- [ ] 6.6 Update `src/types/index.ts` — extend Auction type to include `plate` with images

## Task 7: Backend Test Suite Setup

- [ ] 7.1 Add `testify` and `testify/mock` dependencies to `go.mod`
- [ ] 7.2 Create mock implementations for `bid.Repository`, `auction.Repository`, `user.Repository` in `internal/bid/mocks_test.go`
- [ ] 7.3 Write `internal/bid/service_test.go` — tests for PlaceBid (valid bid, bid too low, no deposit, auction not active, self-bid, concurrent scenario)
- [ ] 7.4 Create mock implementations for `payment.Repository`, `auction.Repository`, `plate.Repository` in `internal/payment/mocks_test.go`
- [ ] 7.5 Write `internal/payment/service_test.go` — tests for CreatePayment, ConfirmPayment, payment state transitions
- [ ] 7.6 Create mock implementations for `auth.Repository` in `internal/auth/mocks_test.go`
- [ ] 7.7 Write `internal/auth/service_test.go` — tests for Register, Login, RefreshToken, ChangePassword, duplicate email/phone
- [ ] 7.8 Write `internal/auction/scheduler_service_test.go` — tests for StartScheduledAuctions, FinishExpiredAuctions

## Task 8: Frontend Test Suite Setup

- [ ] 8.1 Install Vitest, @testing-library/react, @testing-library/jest-dom, jsdom as dev dependencies
- [ ] 8.2 Create `vitest.config.ts` with jsdom environment and path aliases matching `tsconfig.json`
- [ ] 8.3 Write `src/store/auth.test.ts` — tests for login, register, logout, loadUser flows
- [ ] 8.4 Write `src/components/auction/AuctionCard.test.tsx` — render tests with different auction states
- [ ] 8.5 Write `src/hooks/useWebSocket.test.ts` — tests for connection, message handling, reconnection
- [ ] 8.6 Install @playwright/test and create `playwright.config.ts`
- [ ] 8.7 Write `e2e/auction-flow.spec.ts` — e2e test: login → view auction → (deposit) → place bid
- [ ] 8.8 Add `test` and `test:e2e` scripts to `package.json`

## Task 9: CORS Restriction for Production

- [ ] 9.1 Add `CORSConfig` struct to `configs/config.go` with `AllowedOrigins` field
- [ ] 9.2 Update `config.yaml` with `cors.allowed_origins: "http://localhost:3000"` section
- [ ] 9.3 Modify `CORSMiddleware` in `internal/shared/middleware/cors.go` to accept config, check environment, and restrict origins in production
- [ ] 9.4 Update `cmd/server/main.go` to pass config to CORSMiddleware
- [ ] 9.5 Add environment variable support: `CORS_ALLOWED_ORIGINS` overrides config value

## Task 10: WebSocket Authentication via Query Parameter

- [ ] 10.1 Modify WebSocket route in `cmd/server/main.go` — remove AuthMiddleware, extract token from `c.Query("token")`, validate manually, reject with 401 if invalid
- [ ] 10.2 Update `handleWebSocket` function to receive userID from validated token instead of middleware context
- [ ] 10.3 Update `src/hooks/useWebSocket.ts` — pass token as query parameter in URL instead of sending auth message after connect
- [ ] 10.4 Remove the post-connect auth message send from the frontend WebSocket hook

## Task 11: Audit Logging Service

- [ ] 11.1 Create `pkg/audit/audit.go` — AuditLogger struct with buffered channel (1000), background goroutine for batch writes, and typed log methods
- [ ] 11.2 Create `pkg/audit/repository.go` — database writer that inserts audit_log entries using the existing table schema
- [ ] 11.3 Initialize AuditLogger in `cmd/server/main.go` and inject into services
- [ ] 11.4 Add audit logging calls in `internal/bid/service.go` — log on successful bid placement
- [ ] 11.5 Add audit logging calls in `internal/payment/service.go` — log on payment status changes
- [ ] 11.6 Add audit logging calls in `internal/auction/scheduler_service.go` — log on auction status transitions
- [ ] 11.7 Add `Shutdown()` method to AuditLogger that drains the channel on server stop, call it in main.go shutdown sequence

## Task 12: Image Processing on Upload

- [ ] 12.1 Add `github.com/disintegration/imaging` dependency to `go.mod`
- [ ] 12.2 Create `pkg/imageprocessor/processor.go` — Process method that generates thumbnail (200x200), display (800x600), strips EXIF, converts to WebP
- [ ] 12.3 Integrate ImageProcessor into the plate image upload handler — call after file save, store all three versions
- [ ] 12.4 Update plate image response to include `thumbnail_url`, `display_url`, and `original_url` fields
- [ ] 12.5 Update `plate_images` table schema or add columns for additional URLs (create migration `002_image_variants.up.sql`)

## Task 13: Seller Application Flow in Frontend

- [ ] 13.1 Create `src/components/profile/SellerApplication.tsx` — application form with submit button and status display
- [ ] 13.2 Update `src/app/(main)/profile/page.tsx` — show SellerApplication component when user role is "buyer"
- [ ] 13.3 Add API call to `src/lib/api.ts` or inline — `POST /users/seller-application`
- [ ] 13.4 Handle application status display (pending, approved, rejected) with appropriate UI feedback
- [ ] 13.5 Update Navbar to show seller links when role changes (already handled by existing conditional)

## Task 14: Environment-Based Secrets Management

- [ ] 14.1 Modify `configs/config.go` `LoadConfig` function — after Viper unmarshal, overlay env vars (DB_PASSWORD, JWT_ACCESS_SECRET, JWT_REFRESH_SECRET, REDIS_PASSWORD, PAYME_MERCHANT_KEY, CLICK_SECRET_KEY, CORS_ALLOWED_ORIGINS)
- [ ] 14.2 Add production validation — if env is "production" and any required secret env var is empty, return startup error with clear message
- [ ] 14.3 Add dev-mode warning log when falling back to config file secrets
- [ ] 14.4 Remove hardcoded secret values from `config.yaml` and replace with placeholder comments, add `config.yaml.example` for reference
- [ ] 14.5 Update `.gitignore` to exclude `config.yaml` (or keep it for dev with placeholders)

## Task 15: Expired Refresh Token Cleanup Job

- [ ] 15.1 Add `DeleteExpiredTokens(ctx context.Context, batchSize int) (int64, error)` to `internal/auth/repository.go`
- [ ] 15.2 Create a token cleanup service function that loops `DeleteExpiredTokens` with batch size 1000 until 0 rows deleted
- [ ] 15.3 Register the cleanup job in `cmd/server/main.go` scheduler with 6-hour interval
- [ ] 15.4 Add logging for number of tokens cleaned per run

## Task 16: React Error Boundaries

- [ ] 16.1 Create `src/components/ErrorBoundary.tsx` — class component with `componentDidCatch`, displays Uzbek-language error message and retry button
- [ ] 16.2 Wrap root `src/app/layout.tsx` with a global ErrorBoundary
- [ ] 16.3 Wrap `src/app/(main)/layout.tsx` with a page-level ErrorBoundary for main content area
- [ ] 16.4 Style the error fallback UI with TailwindCSS — centered card with error icon, message, and retry button

## Task 17: Mobile-Responsive Navigation

- [ ] 17.1 Add hamburger menu button (visible on `md:hidden`) to `src/components/layout/Navbar.tsx`
- [ ] 17.2 Create mobile slide-in panel with all navigation links, user info, and auth actions
- [ ] 17.3 Add state management for mobile menu open/close with body scroll lock
- [ ] 17.4 Add close-on-navigate behavior — close menu when a link is clicked
- [ ] 17.5 Add backdrop overlay when mobile menu is open

## Task 18: Auction Search and Filter UI

- [ ] 18.1 Create `src/components/auction/AuctionFilters.tsx` — region dropdown, min/max price inputs, text search input
- [ ] 18.2 Add regions API call to fetch available regions for the dropdown
- [ ] 18.3 Implement debounced filter state (300ms) that triggers API refetch with filter parameters
- [ ] 18.4 Update `src/app/(main)/auctions/page.tsx` — integrate AuctionFilters, pass filter params to auction list query
- [ ] 18.5 Sync filter state to URL query parameters using `useSearchParams` for shareable links
- [ ] 18.6 Add `search` query parameter support to backend `internal/auction/repository.go` List method — filter by `plate_number ILIKE`

## Task 19: Graceful WebSocket Shutdown

- [ ] 19.1 Add `Shutdown()` method to `pkg/websocket/hub.go` — iterate all rooms, send close frame with code 1001 to all clients
- [ ] 19.2 Add 5-second timeout in `Shutdown()` — wait for clients to complete close handshake, then force-close remaining
- [ ] 19.3 Call `hub.Shutdown()` in `cmd/server/main.go` during graceful shutdown sequence (before `srv.Shutdown`)
- [ ] 19.4 Update `src/hooks/useWebSocket.ts` — detect close code 1001 and use 2-second reconnect delay
