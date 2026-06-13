-- Rollback Migration 003
DROP INDEX IF EXISTS idx_auction_winners_deadline;
DROP INDEX IF EXISTS idx_auctions_active_end;
DROP INDEX IF EXISTS idx_auctions_scheduled_start;
ALTER TABLE auction_winners DROP COLUMN IF EXISTS fallback_count;
ALTER TABLE auctions DROP COLUMN IF EXISTS seller_id;
UPDATE users SET role = 'user' WHERE role = 'buyer';
