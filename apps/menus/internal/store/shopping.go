package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"zazi.cool/menus/internal/recipe"
)

// Selection reads the whole selection in four queries, whatever the number of selected
// recipes (NF5): recipes, lines of all of them, choices and free items.
func (s *Store) Selection(ctx context.Context) (recipe.Selection, error) {
	var sel recipe.Selection

	rows, err := s.pool.Query(ctx,
		`SELECT sr.recipe_id, r.title, sr.servings
		 FROM selection_recipes sr JOIN recipes r ON r.id = sr.recipe_id
		 ORDER BY sr.added_at, sr.recipe_id`)
	if err != nil {
		return sel, fmt.Errorf("selected recipes: %w", err)
	}
	sel.Recipes, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (recipe.SelectedRecipe, error) {
		var r recipe.SelectedRecipe
		err := row.Scan(&r.RecipeID, &r.Title, &r.Servings)
		return r, err
	})
	if err != nil {
		return sel, fmt.Errorf("selected recipes: %w", err)
	}

	rows, err = s.pool.Query(ctx,
		`SELECT ri.ingredient_id, i.name, i.pantry, ri.quantity, ri.unit, r.servings, sr.servings
		 FROM selection_recipes sr
		 JOIN recipes r ON r.id = sr.recipe_id
		 JOIN recipe_ingredients ri ON ri.recipe_id = sr.recipe_id
		 JOIN ingredients i ON i.id = ri.ingredient_id`)
	if err != nil {
		return sel, fmt.Errorf("selected lines: %w", err)
	}
	sel.Lines, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (recipe.SelectionLine, error) {
		var l recipe.SelectionLine
		err := row.Scan(&l.IngredientID, &l.Name, &l.Pantry, &l.Quantity, &l.Unit, &l.BaseServings, &l.Servings)
		return l, err
	})
	if err != nil {
		return sel, fmt.Errorf("selected lines: %w", err)
	}

	rows, err = s.pool.Query(ctx, `SELECT ingredient_id, checked FROM selection_choices`)
	if err != nil {
		return sel, fmt.Errorf("choices: %w", err)
	}
	sel.Choices = map[int64]bool{}
	var id int64
	var checked bool
	// ForEachRow scans each row into id and checked, then calls the function; it closes
	// rows and returns the first error.
	_, err = pgx.ForEachRow(rows, []any{&id, &checked}, func() error {
		sel.Choices[id] = checked
		return nil
	})
	if err != nil {
		return sel, fmt.Errorf("choices: %w", err)
	}

	rows, err = s.pool.Query(ctx, `SELECT id, label FROM selection_extras ORDER BY id`)
	if err != nil {
		return sel, fmt.Errorf("extras: %w", err)
	}
	sel.Extras, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (recipe.Extra, error) {
		var e recipe.Extra
		err := row.Scan(&e.ID, &e.Label)
		return e, err
	})
	if err != nil {
		return sel, fmt.Errorf("extras: %w", err)
	}
	return sel, nil
}

// SelectRecipe adds a recipe to the selection or changes its servings, keeping its place
// in the list. A nil servings means the recipe's own servings. An unknown recipe gives
// recipe.ErrNotFound.
func (s *Store) SelectRecipe(ctx context.Context, recipeID int64, servings *int) error {
	tag, err := s.pool.Exec(ctx,
		`INSERT INTO selection_recipes (recipe_id, servings)
		 SELECT id, COALESCE($2, servings) FROM recipes WHERE id = $1
		 ON CONFLICT (recipe_id) DO UPDATE SET servings = EXCLUDED.servings`,
		recipeID, servings)
	if err != nil {
		return fmt.Errorf("select recipe %d: %w", recipeID, err)
	}
	if tag.RowsAffected() == 0 {
		return recipe.ErrNotFound
	}
	return nil
}

// UnselectRecipe removes a recipe from the selection, or returns recipe.ErrNotFound when
// it is not selected.
func (s *Store) UnselectRecipe(ctx context.Context, recipeID int64) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM selection_recipes WHERE recipe_id = $1`, recipeID)
	if err != nil {
		return fmt.Errorf("unselect recipe %d: %w", recipeID, err)
	}
	if tag.RowsAffected() == 0 {
		return recipe.ErrNotFound
	}
	return nil
}

// SetChoice records that the item of an ingredient is checked or not. Only a choice that
// differs from the default (recipe.DefaultChecked) is stored; one equal to it removes the
// stored row. An ingredient that no selected recipe uses gives recipe.ErrNotFound.
func (s *Store) SetChoice(ctx context.Context, ingredientID int64, checked bool) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var pantry bool
		err := tx.QueryRow(ctx,
			`SELECT i.pantry FROM ingredients i WHERE i.id = $1 AND EXISTS (
			   SELECT 1 FROM selection_recipes sr
			   JOIN recipe_ingredients ri ON ri.recipe_id = sr.recipe_id
			   WHERE ri.ingredient_id = i.id)`, ingredientID).Scan(&pantry)
		if errors.Is(err, pgx.ErrNoRows) {
			return recipe.ErrNotFound
		}
		if err != nil {
			return err
		}
		if checked == recipe.DefaultChecked(pantry) {
			_, err = tx.Exec(ctx, `DELETE FROM selection_choices WHERE ingredient_id = $1`, ingredientID)
		} else {
			_, err = tx.Exec(ctx,
				`INSERT INTO selection_choices (ingredient_id, checked) VALUES ($1, $2)
				 ON CONFLICT (ingredient_id) DO UPDATE SET checked = EXCLUDED.checked`,
				ingredientID, checked)
		}
		return err
	})
	if err != nil {
		return fmt.Errorf("set choice %d: %w", ingredientID, err)
	}
	return nil
}

// AddExtra appends a free item whose label is already validated (recipe.ExtraLabel).
// Past recipe.MaxExtras items it returns recipe.ErrTooManyExtras. The count and the
// insert are one statement, so two quick additions cannot both take the last place.
func (s *Store) AddExtra(ctx context.Context, label string) error {
	tag, err := s.pool.Exec(ctx,
		`INSERT INTO selection_extras (label)
		 SELECT $1 WHERE (SELECT count(*) FROM selection_extras) < $2`,
		label, recipe.MaxExtras)
	if err != nil {
		return fmt.Errorf("add extra: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return recipe.ErrTooManyExtras
	}
	return nil
}

// DeleteExtra removes a free item, or returns recipe.ErrNotFound.
func (s *Store) DeleteExtra(ctx context.Context, id int64) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM selection_extras WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete extra %d: %w", id, err)
	}
	if tag.RowsAffected() == 0 {
		return recipe.ErrNotFound
	}
	return nil
}

// ClearSelection empties the selection (« Nouvelle liste »): recipes, choices and free
// items, in one transaction.
func (s *Store) ClearSelection(ctx context.Context) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		for _, table := range []string{"selection_recipes", "selection_choices", "selection_extras"} {
			if _, err := tx.Exec(ctx, "DELETE FROM "+table); err != nil {
				return fmt.Errorf("empty %s: %w", table, err)
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("clear selection: %w", err)
	}
	return nil
}
