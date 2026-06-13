package plate

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	Create(ctx context.Context, plate *Plate) error
	GetByID(ctx context.Context, id string) (*Plate, error)
	Update(ctx context.Context, plate *Plate) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, req *PlateListRequest) ([]Plate, int64, error)
	UpdateStatus(ctx context.Context, id, status string) error
	AddImage(ctx context.Context, image *PlateImage) error
	GetImages(ctx context.Context, plateID string) ([]PlateImage, error)
	DeleteImage(ctx context.Context, imageID string) error
	GetAllRegions(ctx context.Context) ([]Region, error)
	GetRegionByID(ctx context.Context, id int) (*Region, error)
}

type repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{db: db}
}

func (r *repository) Create(ctx context.Context, plate *Plate) error {
	plate.ID = uuid.New().String()
	plate.CreatedAt = time.Now()
	plate.UpdatedAt = time.Now()
	plate.Status = PlateStatusAvailable

	query := `
		INSERT INTO plates (id, region_id, plate_number, description, status, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := r.db.Exec(ctx, query,
		plate.ID, plate.RegionID, plate.PlateNumber, plate.Description,
		plate.Status, plate.CreatedBy, plate.CreatedAt, plate.UpdatedAt,
	)
	return err
}

func (r *repository) GetByID(ctx context.Context, id string) (*Plate, error) {
	query := `
		SELECT id, region_id, plate_number, description, status, created_by, created_at, updated_at
		FROM plates WHERE id = $1
	`

	var plate Plate
	err := r.db.QueryRow(ctx, query, id).Scan(
		&plate.ID, &plate.RegionID, &plate.PlateNumber, &plate.Description,
		&plate.Status, &plate.CreatedBy, &plate.CreatedAt, &plate.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &plate, nil
}

func (r *repository) Update(ctx context.Context, plate *Plate) error {
	plate.UpdatedAt = time.Now()
	query := `
		UPDATE plates SET region_id = $1, plate_number = $2, description = $3, status = $4, updated_at = $5
		WHERE id = $6
	`
	_, err := r.db.Exec(ctx, query,
		plate.RegionID, plate.PlateNumber, plate.Description, plate.Status, plate.UpdatedAt, plate.ID,
	)
	return err
}

func (r *repository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM plates WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

func (r *repository) List(ctx context.Context, req *PlateListRequest) ([]Plate, int64, error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PerPage < 1 {
		req.PerPage = 20
	}

	baseQuery := `FROM plates WHERE 1=1`
	args := []interface{}{}
	argIdx := 1

	if req.RegionID > 0 {
		baseQuery += fmt.Sprintf(" AND region_id = $%d", argIdx)
		args = append(args, req.RegionID)
		argIdx++
	}
	if req.Status != "" {
		baseQuery += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, req.Status)
		argIdx++
	}
	if req.Search != "" {
		baseQuery += fmt.Sprintf(" AND plate_number ILIKE $%d", argIdx)
		args = append(args, "%"+req.Search+"%")
		argIdx++
	}

	// Count
	var total int64
	countQuery := "SELECT COUNT(*) " + baseQuery
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// List
	offset := (req.Page - 1) * req.PerPage
	listQuery := fmt.Sprintf(
		"SELECT id, region_id, plate_number, description, status, created_by, created_at, updated_at %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d",
		baseQuery, argIdx, argIdx+1,
	)
	args = append(args, req.PerPage, offset)

	rows, err := r.db.Query(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var plates []Plate
	for rows.Next() {
		var p Plate
		if err := rows.Scan(&p.ID, &p.RegionID, &p.PlateNumber, &p.Description, &p.Status, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, 0, err
		}
		plates = append(plates, p)
	}

	return plates, total, nil
}

func (r *repository) UpdateStatus(ctx context.Context, id, status string) error {
	query := `UPDATE plates SET status = $1, updated_at = $2 WHERE id = $3`
	_, err := r.db.Exec(ctx, query, status, time.Now(), id)
	return err
}

func (r *repository) AddImage(ctx context.Context, image *PlateImage) error {
	image.ID = uuid.New().String()
	image.CreatedAt = time.Now()

	query := `INSERT INTO plate_images (id, plate_id, image_url, created_at) VALUES ($1, $2, $3, $4)`
	_, err := r.db.Exec(ctx, query, image.ID, image.PlateID, image.ImageURL, image.CreatedAt)
	return err
}

func (r *repository) GetImages(ctx context.Context, plateID string) ([]PlateImage, error) {
	query := `SELECT id, plate_id, image_url, created_at FROM plate_images WHERE plate_id = $1`

	rows, err := r.db.Query(ctx, query, plateID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var images []PlateImage
	for rows.Next() {
		var img PlateImage
		if err := rows.Scan(&img.ID, &img.PlateID, &img.ImageURL, &img.CreatedAt); err != nil {
			return nil, err
		}
		images = append(images, img)
	}
	return images, nil
}

func (r *repository) DeleteImage(ctx context.Context, imageID string) error {
	query := `DELETE FROM plate_images WHERE id = $1`
	_, err := r.db.Exec(ctx, query, imageID)
	return err
}

func (r *repository) GetAllRegions(ctx context.Context) ([]Region, error) {
	query := `SELECT id, name, code FROM regions ORDER BY id`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var regions []Region
	for rows.Next() {
		var reg Region
		if err := rows.Scan(&reg.ID, &reg.Name, &reg.Code); err != nil {
			return nil, err
		}
		regions = append(regions, reg)
	}
	return regions, nil
}

func (r *repository) GetRegionByID(ctx context.Context, id int) (*Region, error) {
	query := `SELECT id, name, code FROM regions WHERE id = $1`

	var reg Region
	err := r.db.QueryRow(ctx, query, id).Scan(&reg.ID, &reg.Name, &reg.Code)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &reg, nil
}
