# Technical Design Document

## Overview

This document describes the technical design for implementing the complete business logic and system rules for the Vehicle Plate Auction System. The implementation adds SELLER role, SCHEDULED/PAID auction states, passport-verified bidding, anti-sniping, second winner fallback, Redis caching, rate limiting, background job scheduling, and automatic notification triggers.

## Architecture

### System Components

```
┌─────────────────────────────────────────────────────────────┐
│                        API Layer (Gin)                        │
├──────────┬──────────┬──────────┬──────────┬─────────────────┤
│   Auth   │  Auction │   Bid    │ Payment  │  Notification   │
│ Middleware│ Handler  │ Handler  │ Handler  │   Handler       │
├──────────┴──────────┴──────────┴──────────┴─────────────────┤
│                    Rate Limiter (Redis)                       │
├─────────────────────────────────────────────────────────────┤
│                     Service Layer                             │
├──────────┬──────────┬──────────┬──────────┬─────────────────┤
│  Auth    │ Auction  │   Bid    │ Payment  │  Notification   │
│ Service  │ Service  │ Service  │ Service  │   Service       │
├──────────┴──────────┴──────────┴──────────┴─────────────────┤
│                     Cache Layer (Redis)                       │
├─────────────────────────────────────────────────────────────┤
│                   Repository Layer (pgx)                      │
├─────────────────────────────────────────────────────────────┤
│                   PostgreSQL Database                         │
└─────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────┐
│                   Background Scheduler                        │
├──────────┬──────────┬──────────┬────────────────────────────┤
│ Auction  │ Auction  │ Payment  │  Notification              │
│ Starter  │ Finisher │ Checker  │  Sender                    │
│ (60s)    │ (30s)    │ (300s)   │  (60s)                     │
└──────────┴──────────┴──────────┴────────────────────────────┘

┌─────────────────────────────────────────────────────────────┐
│                   WebSocket Hub                               │
├──────────────────────────────────────────────────────────────┤
│  Rooms: auction:{id} → Clients[]                             │
│  Events: NEW_BID, AUCTION_ENDED, AUCTION_EXTENDED            │
└──────────────────────────────────────────────────────────────┘
```

### Auction State Machine

```
    ┌───────┐     schedule()     ┌───────────┐    cron (start_time)    ┌────────┐
    │ DRAFT │ ─────────────────► │ SCHEDULED │ ──────────────────────► │ ACTIVE │
    └───────┘                    └───────────┘                         └────────┘
        │                             │                                     │
        │ cancel()                    │ cancel()                            │ cron (end_time)
        ▼                             ▼                                     ▼
    ┌───────────┐              ┌───────────┐                          ┌────────┐
    │ CANCELLED │              │ CANCELLED │                          │ ENDED  │
    └───────────┘              └───────────┘                          └────────┘
                                                                           │
                                    ┌───────────┐    admin cancel()        │ payment success
                                    │ CANCELLED │ ◄────────────────        ▼
                                    └───────────┘                     ┌────────┐
                                                                      │  PAID  │
                                                                      └────────┘
```

## Data Model Changes

### Users Table — Role Update

```sql
-- Add 'seller' to role enum (currently: 'user', 'admin')
-- New roles: 'buyer', 'seller', 'admin'
ALTER TABLE users ALTER COLUMN role SET DEFAULT 'buyer';
-- Migrate existing 'user' role to 'buyer'
UPDATE users SET role = 'buyer' WHERE role = 'user';
```

### Auctions Table — Status Update

```sql
-- Add SCHEDULED and PAID statuses
-- Full set: DRAFT, SCHEDULED, ACTIVE, ENDED, PAID, CANCELLED
-- Add seller_id column for ownership
ALTER TABLE auctions ADD COLUMN seller_id UUID REFERENCES users(id);
```

### New: Rate Limit (Redis keys)

```
rate:login:{ip} → counter (TTL 60s)
rate:bid:{user_id} → counter (TTL 60s)
rate:register:{ip} → counter (TTL 60s)
```

### New: Cache Keys (Redis)

```
cache:auctions:list:{hash} → JSON (TTL 30s)
cache:auctions:detail:{id} → JSON (TTL 10s)
cache:auctions:top → JSON (TTL 5min)
cache:regions → JSON (TTL 24h)
```

## Component Design

### 1. Role Middleware (`internal/shared/middleware/role.go`)

```go
func SellerMiddleware() gin.HandlerFunc     // role == "seller" || "admin"
func BuyerMiddleware() gin.HandlerFunc      // role == "buyer" || "seller" || "admin"
func SellerOrAdminMiddleware() gin.HandlerFunc
```

### 2. Scheduler Package (`pkg/scheduler/scheduler.go`)

```go
type Job struct {
    Name     string
    Interval time.Duration
    Fn       func(ctx context.Context) error
}

type Scheduler struct {
    jobs   []Job
    logger *zap.SugaredLogger
}

func (s *Scheduler) AddJob(job Job)
func (s *Scheduler) Start(ctx context.Context)
func (s *Scheduler) Stop()
```

### 3. Cache Package (`pkg/cache/cache.go`)

```go
type CacheService struct {
    client *redis.Client
    logger *zap.SugaredLogger
}

func (c *CacheService) Get(ctx context.Context, key string, dest interface{}) error
func (c *CacheService) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error
func (c *CacheService) Delete(ctx context.Context, keys ...string) error
func (c *CacheService) Exists(ctx context.Context, key string) bool
```

### 4. Rate Limiter (`pkg/ratelimit/ratelimit.go`)

```go
type RateLimiter struct {
    client *redis.Client
}

type Config struct {
    Key      string        // "login", "bid", "register"
    Limit    int           // max requests
    Window   time.Duration // time window
}

func (rl *RateLimiter) Allow(ctx context.Context, identifier string, cfg Config) (bool, int, error)
func RateLimitMiddleware(limiter *RateLimiter, cfg Config, keyFn func(*gin.Context) string) gin.HandlerFunc
```

### 5. Auction Scheduler Jobs

```go
// Job 1: Start scheduled auctions (every 60s)
func (s *AuctionSchedulerService) StartScheduledAuctions(ctx context.Context) error

// Job 2: Finish expired auctions + select winner (every 30s)
func (s *AuctionSchedulerService) FinishExpiredAuctions(ctx context.Context) error

// Job 3: Check payment deadlines + second winner (every 300s)
func (s *PaymentSchedulerService) CheckPaymentDeadlines(ctx context.Context) error

// Job 4: Process notification queue (every 60s)
func (s *NotificationSchedulerService) ProcessPendingNotifications(ctx context.Context) error
```

### 6. Bid Service — Enhanced Validation

```go
func (s *service) PlaceBid(ctx context.Context, userID string, req *PlaceBidRequest) (*BidResponse, error) {
    // 1. Get auction (check exists)
    // 2. Check auction status == ACTIVE
    // 3. Check time.Now() < auction.EndTime
    // 4. Check user passport is APPROVED (NEW)
    // 5. Check deposit exists
    // 6. Check amount >= current_price + minimum_step
    // 7. Check user != last bidder (anti self-bid)
    // 8. Create bid
    // 9. Update auction current_price + winner_id
    // 10. Anti-sniping check + extend
    // 11. Notify previous bidder (NEW)
    // 12. Broadcast via WebSocket
    // 13. Invalidate Redis cache (NEW)
}
```

### 7. Winner Selection with Fallback

```go
func (s *service) ProcessEndedAuctions(ctx context.Context) error {
    // 1. Find ACTIVE auctions where end_time <= NOW()
    // 2. For each: transition to ENDED
    // 3. Find MAX(amount) bid
    // 4. If winner exists: create auction_winners (WAITING_PAYMENT, deadline +24h)
    // 5. Send winner notification
    // 6. Broadcast AUCTION_ENDED via WebSocket
}

func (s *service) CheckPaymentDeadlines(ctx context.Context) error {
    // 1. Find auction_winners WHERE status=WAITING_PAYMENT AND deadline < NOW()
    // 2. Mark as EXPIRED
    // 3. Find next highest bid (different user, not already a winner)
    // 4. If found: create new winner record (second winner)
    // 5. If not found: auction stays ENDED, no winner
    // 6. Limit: max 1 fallback per auction
}
```

### 8. Notification Auto-Triggers

Notifications are created inline (not queued) for immediate delivery:

| Event | Recipient | Message |
|-------|-----------|---------|
| New bid placed | Previous highest bidder | "Someone outbid you" |
| Auction ended | Winner | "Congratulations! You won auction" |
| Payment confirmed | Winner | "Payment received" |
| Auction ended | All participants | "Auction completed" |
| Payment expired | Winner | "Payment deadline passed" |

## Database Migration

New migration `003_business_logic.up.sql`:

```sql
-- 1. Update role values
UPDATE users SET role = 'buyer' WHERE role = 'user';

-- 2. Add seller_id to auctions
ALTER TABLE auctions ADD COLUMN IF NOT EXISTS seller_id UUID REFERENCES users(id);

-- 3. Add fallback_count to auction_winners
ALTER TABLE auction_winners ADD COLUMN IF NOT EXISTS fallback_count INT DEFAULT 0;

-- 4. Add notification_queue table for async processing
CREATE TABLE IF NOT EXISTS notification_queue (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id),
    title VARCHAR(255) NOT NULL,
    message TEXT NOT NULL,
    type VARCHAR(50) NOT NULL,
    processed BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT NOW()
);
CREATE INDEX idx_notification_queue_processed ON notification_queue(processed, created_at);
```

## Configuration Changes

```yaml
# config.yaml additions
auction:
  extension_minutes: 2
  extension_threshold_minutes: 2
  bid_deposit_amount: 100000
  payment_deadline_hours: 24
  max_winner_fallbacks: 1

scheduler:
  auction_start_interval: "60s"
  auction_finish_interval: "30s"
  payment_check_interval: "300s"
  notification_interval: "60s"

rate_limit:
  login_limit: 5
  login_window: "60s"
  bid_limit: 20
  bid_window: "60s"
  register_limit: 3
  register_window: "60s"

cache:
  auction_list_ttl: "30s"
  auction_detail_ttl: "10s"
  top_auctions_ttl: "5m"
  regions_ttl: "24h"
```

## File Structure (New/Modified)

```
pkg/
├── scheduler/
│   └── scheduler.go          # NEW: Background job scheduler
├── cache/
│   └── cache.go              # NEW: Redis cache service
├── ratelimit/
│   └── ratelimit.go          # NEW: Redis rate limiter

internal/
├── shared/middleware/
│   ├── auth.go               # MODIFIED: Add seller role support
│   ├── role.go               # NEW: SellerMiddleware, BuyerMiddleware
│   └── ratelimit.go          # NEW: Rate limit middleware
├── auction/
│   ├── model.go              # MODIFIED: Add SCHEDULED, PAID statuses
│   ├── service.go            # MODIFIED: Add ScheduleAuction, seller checks
│   ├── scheduler_service.go  # NEW: Background job logic
│   └── routes.go             # MODIFIED: Seller routes
├── bid/
│   └── service.go            # MODIFIED: Add passport check, notifications
├── payment/
│   └── scheduler_service.go  # NEW: Payment deadline checker
├── notification/
│   └── triggers.go           # NEW: Auto-trigger functions

migrations/
└── 003_business_logic.up.sql  # NEW: Schema changes
```

## Security Considerations

1. **Rate limiting** prevents brute-force login and bid flooding
2. **Passport verification** ensures all bidders are verified individuals
3. **Redis fallback** — if Redis is down, rate limiting is bypassed (fail-open) but logged
4. **Seller ownership** — sellers can only manage their own plates/auctions
5. **State machine enforcement** — prevents invalid auction transitions
6. **Anti-sniping** — prevents last-second bid manipulation

## Performance Considerations

1. **Redis caching** reduces DB load for hot auction data
2. **Background jobs** run independently, don't block API requests
3. **WebSocket rooms** — only broadcast to relevant subscribers
4. **Pagination** on all list endpoints
5. **Database indexes** already in place for common queries
6. **Connection pooling** via pgxpool (max 25 connections)
