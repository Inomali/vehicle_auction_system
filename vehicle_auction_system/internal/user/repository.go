package user

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)
type Repository interface {
	GetUserByID(ctx context.Context, userID string) (*UserProfile, error)
	UpdateUser(ctx context.Context, user *UserProfile) error
	SubmitDocument(ctx context.Context, doc *UserDocument) error
	GetDocumentByUserID(ctx context.Context, userID string) (*UserDocument, error)
	UpdateDocumentStatus(ctx context.Context, docID, status string) error
	AddFavorite(ctx context.Context, userID, auctionID string) error
	RemoveFavorite(ctx context.Context, userID, auctionID string) error
	GetFavorites(ctx context.Context, userID string) ([]FavoriteAuction, error)
	IsFavorite(ctx context.Context, userID, auctionID string) (bool, error)
	CreateSellerApplication(ctx context.Context, userID string) error
	HasPendingSellerApplication(ctx context.Context, userID string) (bool, error)
}

type repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{db: db}
}

func (r *repository) GetUserByID(ctx context.Context, userID string) (*UserProfile, error) {
	query := `
		SELECT id, full_name, email, phone, role, status, email_verified, phone_verified, created_at, updated_at
		FROM users WHERE id = $1 AND deleted_at IS NULL
	`

	var user UserProfile
	err := r.db.QueryRow(ctx, query, userID).Scan(
		&user.ID, &user.FullName, &user.Email, &user.Phone,
		&user.Role, &user.Status, &user.EmailVerified, &user.PhoneVerified,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *repository) UpdateUser(ctx context.Context, user *UserProfile) error {
	user.UpdatedAt = time.Now()
	query := `
		UPDATE users SET full_name = $1, phone = $2, updated_at = $3
		WHERE id = $4 AND deleted_at IS NULL
	`
	_, err := r.db.Exec(ctx, query, user.FullName, user.Phone, user.UpdatedAt, user.ID)
	return err
}

func (r *repository) SubmitDocument(ctx context.Context, doc *UserDocument) error {
	doc.ID = uuid.New().String()
	doc.CreatedAt = time.Now()
	doc.Status = DocStatusPending

	query := `
		INSERT INTO user_documents (id, user_id, passport_series, passport_number, pinfl, front_image, back_image, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	_, err := r.db.Exec(ctx, query,
		doc.ID, doc.UserID, doc.PassportSeries, doc.PassportNumber,
		doc.PINFL, doc.FrontImage, doc.BackImage, doc.Status, doc.CreatedAt,
	)
	return err
}

func (r *repository) GetDocumentByUserID(ctx context.Context, userID string) (*UserDocument, error) {
	query := `
		SELECT id, user_id, passport_series, passport_number, pinfl, front_image, back_image, status, created_at
		FROM user_documents WHERE user_id = $1 ORDER BY created_at DESC LIMIT 1
	`

	var doc UserDocument
	err := r.db.QueryRow(ctx, query, userID).Scan(
		&doc.ID, &doc.UserID, &doc.PassportSeries, &doc.PassportNumber,
		&doc.PINFL, &doc.FrontImage, &doc.BackImage, &doc.Status, &doc.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &doc, nil
}

func (r *repository) UpdateDocumentStatus(ctx context.Context, docID, status string) error {
	query := `UPDATE user_documents SET status = $1 WHERE id = $2`
	_, err := r.db.Exec(ctx, query, status, docID)
	return err
}

func (r *repository) AddFavorite(ctx context.Context, userID, auctionID string) error {
	query := `
		INSERT INTO favorite_auctions (id, user_id, auction_id, created_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id, auction_id) DO NOTHING
	`
	_, err := r.db.Exec(ctx, query, uuid.New().String(), userID, auctionID, time.Now())
	return err
}

func (r *repository) RemoveFavorite(ctx context.Context, userID, auctionID string) error {
	query := `DELETE FROM favorite_auctions WHERE user_id = $1 AND auction_id = $2`
	_, err := r.db.Exec(ctx, query, userID, auctionID)
	return err
}

func (r *repository) GetFavorites(ctx context.Context, userID string) ([]FavoriteAuction, error) {
	query := `SELECT id, user_id, auction_id, created_at FROM favorite_auctions WHERE user_id = $1 ORDER BY created_at DESC`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var favorites []FavoriteAuction
	for rows.Next() {
		var f FavoriteAuction
		if err := rows.Scan(&f.ID, &f.UserID, &f.AuctionID, &f.CreatedAt); err != nil {
			return nil, err
		}
		favorites = append(favorites, f)
	}
	return favorites, nil
}

func (r *repository) IsFavorite(ctx context.Context, userID, auctionID string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM favorite_auctions WHERE user_id = $1 AND auction_id = $2)`
	var exists bool
	err := r.db.QueryRow(ctx, query, userID, auctionID).Scan(&exists)
	return exists, err
}

func (r *repository) CreateSellerApplication(ctx context.Context, userID string) error {
	query := `
		INSERT INTO seller_applications (id, user_id, status, created_at)
		VALUES ($1, $2, 'PENDING', $3)
	`
	_, err := r.db.Exec(ctx, query, uuid.New().String(), userID, time.Now())
	return err
}

func (r *repository) HasPendingSellerApplication(ctx context.Context, userID string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM seller_applications WHERE user_id = $1 AND status = 'PENDING')`
	var exists bool
	err := r.db.QueryRow(ctx, query, userID).Scan(&exists)
	return exists, err
}
