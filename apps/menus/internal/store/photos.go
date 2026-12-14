package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"zazi.cool/menus/internal/images"
	"zazi.cool/menus/internal/recipe"
)

// CreatePhoto stores a processed photo, attached to no recipe yet, and returns its id.
func (s *Store) CreatePhoto(ctx context.Context, p images.Photo) (int64, error) {
	var id int64
	err := s.pool.QueryRow(ctx,
		`INSERT INTO photos ("full", card) VALUES ($1, $2) RETURNING id`, p.Full, p.Card).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("create photo: %w", err)
	}
	return id, nil
}

// GetPhoto returns one size of a photo as a JPEG file, or recipe.ErrNotFound.
func (s *Store) GetPhoto(ctx context.Context, id int64, size images.Size) ([]byte, error) {
	// The column name comes from this closed list, never from the request.
	column := `card`
	if size == images.SizeFull {
		column = `"full"`
	}
	var data []byte
	err := s.pool.QueryRow(ctx, `SELECT `+column+` FROM photos WHERE id = $1`, id).Scan(&data)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, recipe.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get photo %d: %w", id, err)
	}
	return data, nil
}

// DeleteOrphanPhotos removes the photos created before cutoff that no recipe uses
// (uploaded for a form never saved) and returns how many. The caller passes now minus
// 24 h (spec §7): the delay leaves time to save the form. Running it twice in a row
// deletes nothing the second time.
func (s *Store) DeleteOrphanPhotos(ctx context.Context, cutoff time.Time) (int64, error) {
	tag, err := s.pool.Exec(ctx, `
		DELETE FROM photos p
		WHERE p.created_at < $1
		  AND NOT EXISTS (SELECT 1 FROM recipes r WHERE r.photo_id = p.id)`, cutoff)
	if err != nil {
		return 0, fmt.Errorf("delete orphan photos: %w", err)
	}
	return tag.RowsAffected(), nil
}

// deletePhoto removes the photo a recipe no longer uses, in the transaction of that
// recipe's write (spec §7). id nil: the recipe had no photo.
func deletePhoto(ctx context.Context, tx pgx.Tx, id *int64) error {
	if id == nil {
		return nil
	}
	if _, err := tx.Exec(ctx, `DELETE FROM photos WHERE id = $1`, *id); err != nil {
		return fmt.Errorf("delete photo %d: %w", *id, err)
	}
	return nil
}
