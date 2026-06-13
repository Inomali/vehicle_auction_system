-- Migration 003: Business Logic Updates
-- Adds SELLER role, SCHEDULED/PAID auction statuses, seller_id, fallback_count

-- 1. Update role values: 'user' → 'buyer'
UPDATE users SET role = 'buyer' WHERE role = 'user';

-- 2. Add seller_id to auctions (nullable for existing auctions)
ALTER TABLE auctions ADD COLUMN IF NOT EXISTS seller_id UUID REFERENCES users(id);

-- 3. Add fallback_count to auction_winners
ALTER TABLE auction_winners ADD COLUMN IF NOT EXISTS fallback_count INT DEFAULT 0;

-- 4. Create index for scheduler queries
CREATE INDEX IF NOT EXISTS idx_auctions_scheduled_start ON auctions(status, start_time) WHERE status = 'SCHEDULED';
CREATE INDEX IF NOT EXISTS idx_auctions_active_end ON auctions(status, end_time) WHERE status = 'ACTIVE';
CREATE INDEX IF NOT EXISTS idx_auction_winners_deadline ON auction_winners(status, payment_deadline) WHERE status = 'WAITING_PAYMENT';
