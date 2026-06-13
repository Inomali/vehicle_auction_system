package admin

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	CreateAuditLog(ctx context.Context, log *AuditLog) error
	GetAuditLogs(ctx context.Context, page, perPage int) ([]AuditLog, int64, error)
	GetDashboardStats(ctx context.Context) (*DashboardStats, error)
	GetUsers(ctx context.Context, page, perPage int, search, status string) ([]AdminUser, int64, error)
	GetAuctions(ctx context.Context, page, perPage int, status string) ([]AdminAuction, int64, error)
	GetPayments(ctx context.Context, page, perPage int, status string) ([]AdminPayment, int64, error)
	BlockUser(ctx context.Context, userID string) error
	UnblockUser(ctx context.Context, userID string) error
	UpdateUserRole(ctx context.Context, userID, role string) error
	GetUserRole(ctx context.Context, userID string) (string, error)
	ApproveDocument(ctx context.Context, docID string) error
	RejectDocument(ctx context.Context, docID string) error
	DeleteUserRefreshTokens(ctx context.Context, userID string) error
	GetSellerApplications(ctx context.Context, page, perPage int) ([]SellerApplication, int64, error)
}

type repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{db: db}
}

func (r *repository) CreateAuditLog(ctx context.Context, log *AuditLog) error {
	log.ID = uuid.New().String()
	log.CreatedAt = time.Now()

	query := `
		INSERT INTO audit_logs (id, user_id, action, entity_type, entity_id, old_data, new_data, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := r.db.Exec(ctx, query,
		log.ID, log.UserID, log.Action, log.EntityType,
		log.EntityID, log.OldData, log.NewData, log.CreatedAt,
	)
	return err
}

func (r *repository) GetAuditLogs(ctx context.Context, page, perPage int) ([]AuditLog, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}

	var total int64
	err := r.db.QueryRow(ctx, "SELECT COUNT(*) FROM audit_logs").Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	query := `
		SELECT id, user_id, action, entity_type, entity_id, old_data, new_data, created_at
		FROM audit_logs ORDER BY created_at DESC LIMIT $1 OFFSET $2
	`

	rows, err := r.db.Query(ctx, query, perPage, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var logs []AuditLog
	for rows.Next() {
		var l AuditLog
		if err := rows.Scan(&l.ID, &l.UserID, &l.Action, &l.EntityType, &l.EntityID, &l.OldData, &l.NewData, &l.CreatedAt); err != nil {
			return nil, 0, err
		}
		logs = append(logs, l)
	}

	return logs, total, nil
}

func (r *repository) GetDashboardStats(ctx context.Context) (*DashboardStats, error) {
	stats := &DashboardStats{}

	// Total users
	_ = r.db.QueryRow(ctx, "SELECT COUNT(*) FROM users WHERE deleted_at IS NULL").Scan(&stats.TotalUsers)

	// Total auctions
	_ = r.db.QueryRow(ctx, "SELECT COUNT(*) FROM auctions").Scan(&stats.TotalAuctions)

	// Active auctions
	_ = r.db.QueryRow(ctx, "SELECT COUNT(*) FROM auctions WHERE status = 'ACTIVE'").Scan(&stats.ActiveAuctions)

	// Total bids
	_ = r.db.QueryRow(ctx, "SELECT COUNT(*) FROM bids").Scan(&stats.TotalBids)

	// Total revenue
	_ = r.db.QueryRow(ctx, "SELECT COALESCE(SUM(amount), 0) FROM payments WHERE status = 'SUCCESS'").Scan(&stats.TotalRevenue)

	// Today's new users
	today := time.Now().Truncate(24 * time.Hour)
	_ = r.db.QueryRow(ctx, "SELECT COUNT(*) FROM users WHERE created_at >= $1", today).Scan(&stats.TodayNewUsers)

	// Today's new bids
	_ = r.db.QueryRow(ctx, "SELECT COUNT(*) FROM bids WHERE created_at >= $1", today).Scan(&stats.TodayNewBids)

	// Sold plates
	_ = r.db.QueryRow(ctx, "SELECT COUNT(*) FROM plates WHERE status = 'SOLD'").Scan(&stats.SoldPlates)

	return stats, nil
}

func (r *repository) GetUsers(ctx context.Context, page, perPage int, search, status string) ([]AdminUser, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}

	baseQuery := `FROM users WHERE deleted_at IS NULL`
	args := []interface{}{}
	argIdx := 1

	if search != "" {
		baseQuery += fmt.Sprintf(" AND (full_name ILIKE $%d OR email ILIKE $%d OR phone ILIKE $%d)", argIdx, argIdx, argIdx)
		args = append(args, "%"+search+"%")
		argIdx++
	}
	if status != "" {
		baseQuery += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, status)
		argIdx++
	}

	var total int64
	err := r.db.QueryRow(ctx, "SELECT COUNT(*) "+baseQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	query := fmt.Sprintf(
		"SELECT id, full_name, email, phone, role, status, email_verified, created_at %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d",
		baseQuery, argIdx, argIdx+1,
	)
	args = append(args, perPage, offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var users []AdminUser
	for rows.Next() {
		var u AdminUser
		if err := rows.Scan(&u.ID, &u.FullName, &u.Email, &u.Phone, &u.Role, &u.Status, &u.EmailVerified, &u.CreatedAt); err != nil {
			return nil, 0, err
		}
		users = append(users, u)
	}

	return users, total, nil
}

func (r *repository) GetAuctions(ctx context.Context, page, perPage int, status string) ([]AdminAuction, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}

	baseQuery := `FROM auctions a JOIN plates p ON a.plate_id = p.id WHERE 1=1`
	args := []interface{}{}
	argIdx := 1

	if status != "" {
		baseQuery += fmt.Sprintf(" AND a.status = $%d", argIdx)
		args = append(args, status)
		argIdx++
	}

	var total int64
	err := r.db.QueryRow(ctx, "SELECT COUNT(*) "+baseQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	query := fmt.Sprintf(
		`SELECT a.id, p.plate_number, a.starting_price, a.current_price, a.status,
		(SELECT COUNT(*) FROM bids WHERE auction_id = a.id) as bid_count,
		a.start_time, a.end_time, a.created_at %s ORDER BY a.created_at DESC LIMIT $%d OFFSET $%d`,
		baseQuery, argIdx, argIdx+1,
	)
	args = append(args, perPage, offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var auctions []AdminAuction
	for rows.Next() {
		var a AdminAuction
		if err := rows.Scan(&a.ID, &a.PlateNumber, &a.StartingPrice, &a.CurrentPrice, &a.Status, &a.BidCount, &a.StartTime, &a.EndTime, &a.CreatedAt); err != nil {
			return nil, 0, err
		}
		auctions = append(auctions, a)
	}

	return auctions, total, nil
}

func (r *repository) GetPayments(ctx context.Context, page, perPage int, status string) ([]AdminPayment, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}

	baseQuery := `FROM payments p JOIN users u ON p.user_id = u.id WHERE 1=1`
	args := []interface{}{}
	argIdx := 1

	if status != "" {
		baseQuery += fmt.Sprintf(" AND p.status = $%d", argIdx)
		args = append(args, status)
		argIdx++
	}

	var total int64
	err := r.db.QueryRow(ctx, "SELECT COUNT(*) "+baseQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	query := fmt.Sprintf(
		"SELECT p.id, u.email, p.amount, p.provider, p.status, p.created_at %s ORDER BY p.created_at DESC LIMIT $%d OFFSET $%d",
		baseQuery, argIdx, argIdx+1,
	)
	args = append(args, perPage, offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var payments []AdminPayment
	for rows.Next() {
		var p AdminPayment
		if err := rows.Scan(&p.ID, &p.UserEmail, &p.Amount, &p.Provider, &p.Status, &p.CreatedAt); err != nil {
			return nil, 0, err
		}
		payments = append(payments, p)
	}

	return payments, total, nil
}

func (r *repository) BlockUser(ctx context.Context, userID string) error {
	query := `UPDATE users SET status = 'blocked', updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL`
	_, err := r.db.Exec(ctx, query, userID)
	return err
}

func (r *repository) UnblockUser(ctx context.Context, userID string) error {
	query := `UPDATE users SET status = 'active', updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL`
	_, err := r.db.Exec(ctx, query, userID)
	return err
}

func (r *repository) UpdateUserRole(ctx context.Context, userID, role string) error {
	query := `UPDATE users SET role = $1, updated_at = NOW() WHERE id = $2 AND deleted_at IS NULL`
	_, err := r.db.Exec(ctx, query, role, userID)
	return err
}

func (r *repository) GetUserRole(ctx context.Context, userID string) (string, error) {
	query := `SELECT role FROM users WHERE id = $1 AND deleted_at IS NULL`
	var role string
	err := r.db.QueryRow(ctx, query, userID).Scan(&role)
	return role, err
}

func (r *repository) ApproveDocument(ctx context.Context, docID string) error {
	query := `UPDATE user_documents SET status = 'APPROVED' WHERE id = $1`
	_, err := r.db.Exec(ctx, query, docID)
	return err
}

func (r *repository) RejectDocument(ctx context.Context, docID string) error {
	query := `UPDATE user_documents SET status = 'REJECTED' WHERE id = $1`
	_, err := r.db.Exec(ctx, query, docID)
	return err
}

func (r *repository) DeleteUserRefreshTokens(ctx context.Context, userID string) error {
	query := `DELETE FROM refresh_tokens WHERE user_id = $1`
	_, err := r.db.Exec(ctx, query, userID)
	return err
}

func (r *repository) GetSellerApplications(ctx context.Context, page, perPage int) ([]SellerApplication, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}

	var total int64
	err := r.db.QueryRow(ctx, "SELECT COUNT(*) FROM seller_applications WHERE status = 'PENDING'").Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	query := `
		SELECT sa.id, sa.user_id, u.full_name, u.email, u.phone, sa.status, sa.created_at
		FROM seller_applications sa
		JOIN users u ON sa.user_id = u.id
		WHERE sa.status = 'PENDING'
		ORDER BY sa.created_at DESC LIMIT $1 OFFSET $2
	`

	rows, err := r.db.Query(ctx, query, perPage, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var apps []SellerApplication
	for rows.Next() {
		var a SellerApplication
		if err := rows.Scan(&a.ID, &a.UserID, &a.FullName, &a.Email, &a.Phone, &a.Status, &a.CreatedAt); err != nil {
			return nil, 0, err
		}
		apps = append(apps, a)
	}

	return apps, total, nil
}
