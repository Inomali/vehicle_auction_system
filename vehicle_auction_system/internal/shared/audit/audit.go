package audit

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"vehicle_auction_system/pkg/logger"
)

// Logger provides audit logging functionality.
type Logger struct {
	db *pgxpool.Pool
}

// New creates a new audit logger.
func New(db *pgxpool.Pool) *Logger {
	return &Logger{db: db}
}

// Log records an audit event.
func (l *Logger) Log(ctx context.Context, userID, action, entityType, entityID string, oldData, newData interface{}) {
	if l == nil || l.db == nil {
		return
	}

	var oldJSON, newJSON []byte
	if oldData != nil {
		oldJSON, _ = json.Marshal(oldData)
	}
	if newData != nil {
		newJSON, _ = json.Marshal(newData)
	}

	query := `
		INSERT INTO audit_logs (id, user_id, action, entity_type, entity_id, old_data, new_data, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := l.db.Exec(ctx, query,
		uuid.New().String(), userID, action, entityType, entityID,
		oldJSON, newJSON, time.Now(),
	)
	if err != nil {
		logger.Log.Errorf("Failed to write audit log: %v", err)
	}
}

// Actions
const (
	ActionCreate  = "CREATE"
	ActionUpdate  = "UPDATE"
	ActionDelete  = "DELETE"
	ActionBlock   = "BLOCK"
	ActionUnblock = "UNBLOCK"
	ActionApprove = "APPROVE"
	ActionReject  = "REJECT"
	ActionStart   = "START"
	ActionEnd     = "END"
	ActionCancel  = "CANCEL"
	ActionPay     = "PAY"
)

// Entity types
const (
	EntityUser     = "USER"
	EntityAuction  = "AUCTION"
	EntityPlate    = "PLATE"
	EntityPayment  = "PAYMENT"
	EntityDocument = "DOCUMENT"
	EntityBid      = "BID"
)
