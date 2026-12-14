package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"zazi.cool/menus/internal/recipe"
)

// PostgreSQL error codes.
const (
	uniqueViolation     = "23505"
	foreignKeyViolation = "23503"
)

// usedByColumn counts the distinct recipes using ingredient i.
const usedByColumn = `(SELECT count(DISTINCT ri.recipe_id) FROM recipe_ingredients ri WHERE ri.ingredient_id = i.id)`

// ingredientSelect reads an ingredient with its usage count; the caller appends the
// WHERE or ORDER BY clause.
const ingredientSelect = `SELECT i.id, i.name, i.pantry, ` + usedByColumn + ` FROM ingredients i `

func scanIngredient(row pgx.Row) (recipe.Ingredient, error) {
	var in recipe.Ingredient
	err := row.Scan(&in.ID, &in.Name, &in.Pantry, &in.UsedBy)
	return in, err
}

// isPgError reports whether err is a PostgreSQL error with the given code.
func isPgError(err error, code string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == code
}

// ListIngredients returns the whole catalogue sorted by key (case and accents
// ignored), each ingredient with the number of recipes using it, in a single query.
func (s *Store) ListIngredients(ctx context.Context) ([]recipe.Ingredient, error) {
	rows, err := s.pool.Query(ctx, ingredientSelect+`ORDER BY i.name_key, i.id`)
	if err != nil {
		return nil, fmt.Errorf("list ingredients: %w", err)
	}
	// CollectRows calls scanIngredient on each row and closes rows.
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (recipe.Ingredient, error) {
		return scanIngredient(row)
	})
	if err != nil {
		return nil, fmt.Errorf("list ingredients: %w", err)
	}
	return list, nil
}

// CreateIngredient adds an ingredient whose name is already validated
// (recipe.IngredientName). When another ingredient has the same key, it returns that
// ingredient with recipe.ErrNameTaken, so the caller can offer it instead.
func (s *Store) CreateIngredient(ctx context.Context, name string, pantry bool) (recipe.Ingredient, error) {
	created := recipe.Ingredient{Name: name, Pantry: pantry}
	key := recipe.Key(name)
	err := s.pool.QueryRow(ctx,
		`INSERT INTO ingredients (name, name_key, pantry) VALUES ($1, $2, $3) RETURNING id`,
		name, key, pantry).Scan(&created.ID)
	if isPgError(err, uniqueViolation) {
		existing, err := scanIngredient(s.pool.QueryRow(ctx, ingredientSelect+`WHERE i.name_key = $1`, key))
		if err != nil {
			return recipe.Ingredient{}, fmt.Errorf("read existing ingredient: %w", err)
		}
		return existing, recipe.ErrNameTaken
	}
	if err != nil {
		return recipe.Ingredient{}, fmt.Errorf("create ingredient: %w", err)
	}
	return created, nil
}

// UpdateIngredient changes the fields set in p (a name already validated by
// recipe.IngredientName) and returns the ingredient. Renaming to a name whose key
// belongs to another ingredient gives recipe.ErrNameTaken; changing only the case or
// the accents of its own name is allowed.
func (s *Store) UpdateIngredient(ctx context.Context, id int64, p recipe.IngredientPatch) (recipe.Ingredient, error) {
	// A NULL parameter keeps the current value (COALESCE). *string and *bool are sent
	// as NULL when nil.
	var key *string
	if p.Name != nil {
		k := recipe.Key(*p.Name)
		key = &k
	}
	in, err := scanIngredient(s.pool.QueryRow(ctx,
		`UPDATE ingredients i
		 SET name = COALESCE($2, i.name), name_key = COALESCE($3, i.name_key), pantry = COALESCE($4, i.pantry)
		 WHERE i.id = $1
		 RETURNING i.id, i.name, i.pantry, `+usedByColumn,
		id, p.Name, key, p.Pantry))
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return recipe.Ingredient{}, recipe.ErrNotFound
	case isPgError(err, uniqueViolation):
		return recipe.Ingredient{}, recipe.ErrNameTaken
	case err != nil:
		return recipe.Ingredient{}, fmt.Errorf("update ingredient: %w", err)
	}
	return in, nil
}

// DeleteIngredient removes an ingredient used by no recipe. It returns
// recipe.ErrInUse when a recipe uses it and recipe.ErrNotFound when it does not exist.
func (s *Store) DeleteIngredient(ctx context.Context, id int64) error {
	tag, err := s.pool.Exec(ctx,
		`DELETE FROM ingredients i WHERE i.id = $1
		 AND NOT EXISTS (SELECT 1 FROM recipe_ingredients ri WHERE ri.ingredient_id = i.id)`, id)
	// The ON DELETE RESTRICT constraint catches a recipe saved in between.
	if isPgError(err, foreignKeyViolation) {
		return recipe.ErrInUse
	}
	if err != nil {
		return fmt.Errorf("delete ingredient: %w", err)
	}
	if tag.RowsAffected() == 1 {
		return nil
	}
	var exists bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM ingredients WHERE id = $1)`, id).Scan(&exists); err != nil {
		return fmt.Errorf("delete ingredient: %w", err)
	}
	if exists {
		return recipe.ErrInUse
	}
	return recipe.ErrNotFound
}
