# Implementation Tasks

## Task 1: Database Migration — Add SCHEDULED/PAID statuses, seller role, seller_id

- [x] Create `migrations/003_business_logic.up.sql` with:
  - Update existing `role = 'user'` to `role = 'buyer'` in users table
  - Add `seller_id UUID REFERENCES users(id)` column to auctions table
  - Add `fallback_count INT DEFAULT 0` column to auction_winners table
  - Add `SCHEDULED` and `PAID` to auction status constants in model
- [x] Create `migrations/003_business_logic.down.sql` rollback
- [x] Update `internal/auction/model.go` — add `AuctionStatusScheduled = "SCHEDULED"` and `AuctionStatusPaid = "PAID"`, add `SellerID` field
- [x] Update `internal/auth/model.go` — change `RoleUser = "user"` to `RoleBuyer = "buyer"`, add `RoleSeller = "seller"`

### Requirements Addressed
- Requirement 1 (RBAC): AC 8 — default BUYER role
- Requirement 2 (Lifecycle): AC 1-5 — SCHEDULED and PAID states

## Task 2: Role Middleware — SELLER role support

- [x] Create `internal/shared/middleware/role.go` with:
  - `SellerMiddleware()` — allows seller and admin
  - `BuyerMiddleware()` — allows buyer, seller, and admin
  - `SellerOrAdminMiddleware()` — allows seller and admin
- [x] Update `internal/shared/middleware/auth.go` — update `AdminMiddleware` to check for "admin" role, ensure compatibility with new role names
- [x] Update `internal/auth/service.go` — Register assigns `RoleBuyer` instead of `RoleUser`
- [x] Update route files to use appropriate role middleware:
  - `plate/routes.go` — plate creation uses SellerOrAdminMiddleware
  - `auction/routes.go` — auction creation uses SellerOrAdminMiddleware

### Requirements Addressed
- Requirement 1 (RBAC): AC 1-7 — role enforcement
- Requirement 15 (Seller): AC 1-5 — seller-specific routes

## Task 3: Auction Lifecycle — SCHEDULED status and schedule endpoint

- [x] Add `POST /api/v1/auctions/:id/schedule` endpoint in `auction/routes.go`
- [x] Add `ScheduleAuction(ctx, id, sellerID string) error` to auction service
- [x] Implement validation: auction must be DRAFT, seller must own it, start_time must be in future
- [x] Update `Create` to accept `seller_id` and set initial status to DRAFT
- [x] Add seller ownership check: `created_by` or new `seller_id` field must match requesting user
- [x] Update auction repository: add `GetScheduledAuctionsToStart(ctx) ([]Auction, error)` method

### Requirements Addressed
- Requirement 2 (Lifecycle): AC 1-2 — DRAFT creation, SCHEDULED transition
- Requirement 15 (Seller): AC 2-3 — seller ownership verification

## Task 4: Scheduler Package — Background job framework

- [x] Create `pkg/scheduler/scheduler.go` with:
  - `Job` struct (Name, Interval, Fn)
  - `Scheduler` struct with jobs slice
  - `AddJob(job Job)` method
  - `Start(ctx context.Context)` — launches goroutines with tickers
  - `Stop()` — graceful shutdown
- [x] Update `cmd/server/main.go` to initialize Scheduler and register all jobs
- [x] Replace existing `startAuctionScheduler` with new Scheduler

### Requirements Addressed
- Requirement 12 (Background Jobs): AC 1-6 — all job scheduling

## Task 5: Background Job — Auction Starter (SCHEDULED → ACTIVE)

- [x] Create `internal/auction/scheduler_service.go` with `StartScheduledAuctions(ctx) error`
- [x] Query: `WHERE status = 'SCHEDULED' AND start_time <= NOW()`
- [x] Transition each to ACTIVE, log errors, continue on failure
- [x] Register job in Scheduler with 60s interval
- [ ] Update plate status from AVAILABLE to AUCTION when auction starts

### Requirements Addressed
- Requirement 3 (Auction Start): AC 1-4
- Requirement 12 (Background Jobs): AC 1

## Task 6: Background Job — Auction Finisher (ACTIVE → ENDED + Winner Selection)

- [x] Add `FinishExpiredAuctions(ctx) error` to auction scheduler service
- [x] Query: `WHERE status = 'ACTIVE' AND end_time <= NOW()`
- [x] For each auction: transition to ENDED
- [x] Find highest bid (MAX amount) for the auction
- [x] If winner exists: create `auction_winners` record (WAITING_PAYMENT, deadline = now + 24h)
- [x] Send winner notification: "Congratulations! You won auction"
- [ ] Send "Auction completed" notification to all auction participants
- [x] Broadcast `AUCTION_ENDED` event via WebSocket hub
- [x] Register job in Scheduler with 30s interval

### Requirements Addressed
- Requirement 6 (Winner Selection): AC 1-5
- Requirement 11 (Notifications): AC 2, 4
- Requirement 9 (WebSocket): AC 3

## Task 7: Bid Service — Passport Verification Check

- [x] Add `GetApprovedDocument(ctx, userID string) (*UserDocument, error)` to user repository
- [x] Update bid service `PlaceBid` to check passport verification before allowing bid
- [x] Add new error: `ErrPassportNotVerified` in shared errors
- [x] Update bid service `PayDeposit` to also check passport verification
- [x] Wire user repository into bid service (add dependency)

### Requirements Addressed
- Requirement 4 (Bid Validation): AC 2
- Requirement 17 (Passport): AC 2-3

## Task 8: Bid Service — Outbid Notification

- [x] After successful bid placement, check if previous highest bidder exists
- [x] If previous bidder exists and is different from current bidder: create notification "Someone outbid you"
- [x] Wire notification service into bid service (add dependency)

### Requirements Addressed
- Requirement 11 (Notifications): AC 1
- Requirement 18 (Outbid): AC 1-2

## Task 9: Background Job — Payment Deadline Checker + Second Winner

- [x] Create `internal/payment/scheduler_service.go` with `CheckPaymentDeadlines(ctx) error`
- [x] Query: `auction_winners WHERE status = 'WAITING_PAYMENT' AND payment_deadline < NOW()`
- [x] Mark expired winners as EXPIRED
- [x] For each expired winner: find next highest bid (different user, lower amount)
- [x] Check `fallback_count` — max 1 fallback per auction
- [x] If second winner found: create new winner record, send notification, increment fallback_count
- [x] If no second winner: auction stays ENDED
- [x] Send notification to expired winner: "Payment deadline passed"
- [x] Register job in Scheduler with 300s interval

### Requirements Addressed
- Requirement 7 (Payment): AC 6-8
- Requirement 8 (Second Winner): AC 1-5

## Task 10: Payment Service — Full Flow (ENDED → PAID)

- [ ] Update `CreatePayment` to verify winner status is WAITING_PAYMENT and deadline not passed
- [ ] Update `ConfirmPayment` to:
  - Set winner status to PAID
  - Transition auction from ENDED to PAID
  - Update plate status to SOLD
  - Send "Payment received" notification
- [ ] Add plate repository dependency to payment service
- [ ] Add notification service dependency to payment service

### Requirements Addressed
- Requirement 7 (Payment): AC 1-5

## Task 11: Redis Cache Package

- [x] Create `pkg/cache/cache.go` with CacheService struct
- [x] Implement `Get(ctx, key, dest)`, `Set(ctx, key, value, ttl)`, `Delete(ctx, keys...)`, `Exists(ctx, key)`
- [x] Handle Redis unavailability gracefully (return cache miss, log warning)
- [x] Update `configs/config.go` — add CacheConfig struct with TTL values
- [x] Update `configs/config.yaml` — add cache section

### Requirements Addressed
- Requirement 10 (Redis Cache): AC 5

## Task 12: Redis Cache — Auction Endpoints

- [ ] Add cache layer to auction `List` handler — cache key based on query params hash, TTL 30s
- [ ] Add cache layer to auction `GetByID` handler — cache key `cache:auctions:detail:{id}`, TTL 10s
- [ ] Invalidate auction detail cache when bid is placed (in bid service)
- [ ] Invalidate auction list cache when auction status changes
- [ ] Add cache to regions endpoint — TTL 24h

### Requirements Addressed
- Requirement 10 (Redis Cache): AC 1-4

## Task 13: Rate Limiter Package

- [x] Create `pkg/ratelimit/ratelimit.go` with RateLimiter struct
- [x] Implement `Allow(ctx, identifier, config) (bool, remaining int, error)` using Redis INCR + EXPIRE
- [x] Create `internal/shared/middleware/ratelimit.go` with `RateLimitMiddleware` gin handler
- [x] Return 429 with Retry-After header when limit exceeded
- [x] If Redis unavailable: allow request, log error
- [x] Update `configs/config.go` — add RateLimitConfig struct
- [x] Update `configs/config.yaml` — add rate_limit section

### Requirements Addressed
- Requirement 14 (Rate Limiting): AC 1-4

## Task 14: Rate Limiter — Apply to Endpoints

- [ ] Apply login rate limit (5/min per IP) to `POST /api/v1/auth/login`
- [ ] Apply register rate limit (3/min per IP) to `POST /api/v1/auth/register`
- [ ] Apply bid rate limit (20/min per user) to `POST /api/v1/bids`
- [ ] Wire rate limiter into main.go and pass to route registration

### Requirements Addressed
- Requirement 14 (Rate Limiting): AC 1-2, 6

## Task 15: Admin Controls — Block/Unblock User, Approve Seller

- [x] Add `POST /api/v1/admin/users/:id/block` endpoint
- [x] Add `POST /api/v1/admin/users/:id/unblock` endpoint
- [x] Add `POST /api/v1/admin/users/:id/approve-seller` endpoint
- [x] Add `POST /api/v1/admin/documents/:id/approve` endpoint
- [x] Add `POST /api/v1/admin/documents/:id/reject` endpoint
- [x] Block user: set status=blocked, delete all refresh tokens
- [x] Update auth middleware: reject blocked users with 403
- [x] Approve seller: change role from buyer to seller (validate current role)

### Requirements Addressed
- Requirement 16 (Admin Controls): AC 1-5
- Requirement 1 (RBAC): AC 9

## Task 16: Seller Auction Management — Ownership & Plate Status

- [x] Update auction `Create` to accept seller_id from authenticated user
- [x] Verify plate belongs to seller (created_by == seller user_id)
- [x] Verify plate status is AVAILABLE before creating auction
- [ ] Update plate status to AUCTION when auction is created
- [x] On seller cancel (DRAFT/SCHEDULED): set plate back to AVAILABLE
- [x] On admin cancel (ACTIVE): set plate back to AVAILABLE, release deposits
- [x] Reject seller cancel if auction is ACTIVE (only admin can)

### Requirements Addressed
- Requirement 15 (Seller): AC 1-6
- Requirement 16 (Admin Controls): AC 2

## Task 17: Audit Logging — Auto-log State Transitions

- [ ] Create helper function `LogAuditEvent(ctx, userID, action, entityType, entityID, oldData, newData)`
- [ ] Add audit logging to: auction status transitions, user role changes, user block/unblock, document approval, payment confirmation
- [ ] Wire admin repository into services that need audit logging

### Requirements Addressed
- Requirement 2 (Lifecycle): AC 11 — audit trail

## Task 18: WebSocket — AUCTION_ENDED Broadcast

- [ ] In auction finisher job: broadcast `AUCTION_ENDED` with winner info to auction room
- [ ] Ensure `AUCTION_EXTENDED` is broadcast when anti-sniping extends (already partially done)
- [ ] Add `NEW_BID` broadcast with full bid info (already done, verify format matches spec)

### Requirements Addressed
- Requirement 9 (WebSocket): AC 2-4

## Task 19: Configuration Updates

- [x] Update `configs/config.go` — add SchedulerConfig, RateLimitConfig, CacheConfig structs
- [x] Update `configs/config.yaml` — add scheduler, rate_limit, cache sections
- [x] Update main.go to read new config sections and pass to components

### Requirements Addressed
- All requirements that reference configurable values

## Task 20: Integration Wiring — Update main.go

- [x] Initialize CacheService with Redis client
- [x] Initialize RateLimiter with Redis client
- [x] Initialize Scheduler with all 4 jobs
- [x] Wire notification service into bid service and payment service
- [x] Wire user repository into bid service (for passport check)
- [ ] Wire plate repository into payment service (for SOLD status)
- [x] Start scheduler goroutines
- [x] Graceful shutdown for scheduler

### Requirements Addressed
- Requirement 12 (Background Jobs): AC 6 — initialize on startup
