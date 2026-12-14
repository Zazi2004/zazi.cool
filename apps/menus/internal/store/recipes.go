package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"zazi.cool/menus/internal/recipe"
)

// tagsColumn lists the tags of recipe r sorted by key, as a text array ('{}' when none).
const tagsColumn = `ARRAY(SELECT t.name FROM recipe_tags rt JOIN tags t ON t.id = rt.tag_id
	WHERE rt.recipe_id = r.id ORDER BY t.name_key)`

// ListRecipes returns every recipe sorted by title (case and accents ignored), with its
// tags, in a single query.
func (s *Store) ListRecipes(ctx context.Context) ([]recipe.Summary, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT r.id, r.title, r.servings, `+tagsColumn+`, r.photo_id FROM recipes r ORDER BY r.title_key, r.id`)
	if err != nil {
		return nil, fmt.Errorf("list recipes: %w", err)
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (recipe.Summary, error) {
		var sum recipe.Summary
		err := row.Scan(&sum.ID, &sum.Title, &sum.Servings, &sum.Tags, &sum.PhotoID)
		return sum, err
	})
	if err != nil {
		return nil, fmt.Errorf("list recipes: %w", err)
	}
	return list, nil
}

// GetRecipe returns a whole recipe, or recipe.ErrNotFound.
func (s *Store) GetRecipe(ctx context.Context, id int64) (recipe.Recipe, error) {
	return getRecipe(ctx, s.pool, id)
}

// querier is what reads need: the pool, or a transaction to read what it just wrote.
type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func getRecipe(ctx context.Context, q querier, id int64) (recipe.Recipe, error) {
	var rec recipe.Recipe
	m := &rec.Macros
	err := q.QueryRow(ctx,
		`SELECT r.id, r.title, r.servings, `+tagsColumn+`, r.photo_id, r.steps, r.kcal, r.protein, r.carbs, r.fat
		 FROM recipes r WHERE r.id = $1`, id).
		Scan(&rec.ID, &rec.Title, &rec.Servings, &rec.Tags, &rec.PhotoID, &rec.Steps, &m.Kcal, &m.Protein, &m.Carbs, &m.Fat)
	if errors.Is(err, pgx.ErrNoRows) {
		return recipe.Recipe{}, recipe.ErrNotFound
	}
	if err != nil {
		return recipe.Recipe{}, fmt.Errorf("get recipe: %w", err)
	}

	rows, err := q.Query(ctx,
		`SELECT ri.ingredient_id, i.name, i.pantry, ri.quantity, ri.unit, ri.note
		 FROM recipe_ingredients ri JOIN ingredients i ON i.id = ri.ingredient_id
		 WHERE ri.recipe_id = $1 ORDER BY ri.position`, id)
	if err != nil {
		return recipe.Recipe{}, fmt.Errorf("get recipe lines: %w", err)
	}
	rec.Ingredients, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (recipe.Line, error) {
		var l recipe.Line
		err := row.Scan(&l.IngredientID, &l.Name, &l.Pantry, &l.Quantity, &l.Unit, &l.Note)
		return l, err
	})
	if err != nil {
		return recipe.Recipe{}, fmt.Errorf("get recipe lines: %w", err)
	}
	return rec, nil
}

// CreateRecipe stores a validated recipe (recipe.Input.Validate) with its lines and tags
// in one transaction, and returns it as read back. A title whose key is taken gives
// recipe.ErrTitleTaken; an unknown ingredient or photo, or a photo another recipe
// already has, a *recipe.ValidationError.
func (s *Store) CreateRecipe(ctx context.Context, in recipe.Input) (recipe.Recipe, error) {
	var rec recipe.Recipe
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var id int64
		m := in.Macros
		err := tx.QueryRow(ctx,
			`INSERT INTO recipes (title, title_key, servings, steps, kcal, protein, carbs, fat, photo_id)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id`,
			in.Title, recipe.Key(in.Title), in.Servings, in.Steps, m.Kcal, m.Protein, m.Carbs, m.Fat, in.PhotoID).Scan(&id)
		if err != nil {
			return writeError(err)
		}
		if err := writeChildren(ctx, tx, id, in); err != nil {
			return err
		}
		rec, err = getRecipe(ctx, tx, id)
		return err
	})
	if err != nil {
		return recipe.Recipe{}, fmt.Errorf("create recipe: %w", err)
	}
	return rec, nil
}

// UpdateRecipe replaces a recipe as a whole (fields, photo, lines, steps, tags) in one
// transaction and returns it as read back. A photo replaced or removed is deleted in
// the same transaction. Errors are those of CreateRecipe, plus recipe.ErrNotFound.
func (s *Store) UpdateRecipe(ctx context.Context, id int64, in recipe.Input) (recipe.Recipe, error) {
	var rec recipe.Recipe
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// FOR UPDATE locks the row: a concurrent write of the same recipe waits, so the
		// old photo read here is the one this update replaces.
		var oldPhoto *int64
		err := tx.QueryRow(ctx, `SELECT photo_id FROM recipes WHERE id = $1 FOR UPDATE`, id).Scan(&oldPhoto)
		if errors.Is(err, pgx.ErrNoRows) {
			return recipe.ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("lock recipe: %w", err)
		}

		m := in.Macros
		_, err = tx.Exec(ctx,
			`UPDATE recipes SET title = $2, title_key = $3, servings = $4, steps = $5,
			   kcal = $6, protein = $7, carbs = $8, fat = $9, photo_id = $10, updated_at = now()
			 WHERE id = $1`,
			id, in.Title, recipe.Key(in.Title), in.Servings, in.Steps, m.Kcal, m.Protein, m.Carbs, m.Fat, in.PhotoID)
		if err != nil {
			return writeError(err)
		}
		if oldPhoto != nil && (in.PhotoID == nil || *in.PhotoID != *oldPhoto) {
			if err := deletePhoto(ctx, tx, oldPhoto); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `DELETE FROM recipe_ingredients WHERE recipe_id = $1`, id); err != nil {
			return fmt.Errorf("delete lines: %w", err)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM recipe_tags WHERE recipe_id = $1`, id); err != nil {
			return fmt.Errorf("delete tag links: %w", err)
		}
		if err := writeChildren(ctx, tx, id, in); err != nil {
			return err
		}
		rec, err = getRecipe(ctx, tx, id)
		return err
	})
	if err != nil {
		return recipe.Recipe{}, fmt.Errorf("update recipe %d: %w", id, err)
	}
	return rec, nil
}

// DeleteRecipe removes a recipe (its lines and tag links go by cascade), its photo and
// the tags no other recipe uses, or returns recipe.ErrNotFound.
func (s *Store) DeleteRecipe(ctx context.Context, id int64) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var photo *int64
		err := tx.QueryRow(ctx, `DELETE FROM recipes WHERE id = $1 RETURNING photo_id`, id).Scan(&photo)
		if errors.Is(err, pgx.ErrNoRows) {
			return recipe.ErrNotFound
		}
		if err != nil {
			return err
		}
		if err := deletePhoto(ctx, tx, photo); err != nil {
			return err
		}
		return deleteOrphanTags(ctx, tx)
	})
	if err != nil {
		return fmt.Errorf("delete recipe %d: %w", id, err)
	}
	return nil
}

// writeError turns the constraint violations of a write to recipes into the errors of
// the domain: a taken title, an unknown photo, a photo another recipe has.
func writeError(err error) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return fmt.Errorf("write recipe: %w", err)
	}
	switch {
	case pgErr.Code == foreignKeyViolation && pgErr.ConstraintName == "recipes_photo_id_fkey":
		// The photo was purged, or never existed: the form must send it again.
		return &recipe.ValidationError{Message: recipe.MsgPhotoNotFound}
	case pgErr.Code == uniqueViolation && pgErr.ConstraintName == "recipes_photo_id_key":
		return &recipe.ValidationError{Message: "Cette photo est déjà celle d'une autre recette."}
	case pgErr.Code == uniqueViolation:
		return recipe.ErrTitleTaken
	}
	return fmt.Errorf("write recipe: %w", err)
}

// writeChildren inserts the lines and the tag links of a recipe that has none, creates
// the new tags and deletes those left unused.
func writeChildren(ctx context.Context, tx pgx.Tx, id int64, in recipe.Input) error {
	for pos, l := range in.Ingredients {
		_, err := tx.Exec(ctx,
			`INSERT INTO recipe_ingredients (recipe_id, position, ingredient_id, quantity, unit, note)
			 VALUES ($1, $2, $3, $4, $5, $6)`,
			id, pos, l.IngredientID, l.Quantity, l.Unit, l.Note)
		if isPgError(err, foreignKeyViolation) {
			// The ingredient was deleted, or never existed: the form must pick another.
			return &recipe.ValidationError{Message: fmt.Sprintf("Ligne %d : cet ingrédient n'existe pas.", pos+1)}
		}
		if err != nil {
			return fmt.Errorf("insert line %d: %w", pos, err)
		}
	}
	for _, name := range in.Tags {
		// Get or create the tag by key. DO UPDATE (rather than DO NOTHING) makes RETURNING
		// give the id of an existing tag too; the stored spelling is kept.
		var tagID int64
		err := tx.QueryRow(ctx,
			`INSERT INTO tags (name, name_key) VALUES ($1, $2)
			 ON CONFLICT (name_key) DO UPDATE SET name_key = EXCLUDED.name_key RETURNING id`,
			name, recipe.Key(name)).Scan(&tagID)
		if err != nil {
			return fmt.Errorf("upsert tag %q: %w", name, err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO recipe_tags (recipe_id, tag_id) VALUES ($1, $2)`, id, tagID); err != nil {
			return fmt.Errorf("link tag %q: %w", name, err)
		}
	}
	return deleteOrphanTags(ctx, tx)
}

// deleteOrphanTags removes the tags no recipe uses any more (spec §4).
func deleteOrphanTags(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx,
		`DELETE FROM tags t WHERE NOT EXISTS (SELECT 1 FROM recipe_tags rt WHERE rt.tag_id = t.id)`)
	if err != nil {
		return fmt.Errorf("delete orphan tags: %w", err)
	}
	return nil
}
