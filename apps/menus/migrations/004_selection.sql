-- The single shopping selection (spec §4 « Sélection », §8). There is one selection for
-- the whole app: these tables hold its rows directly, without a selection id.
--
-- 003 is T9's (photos); the migration runner applies each file it has not seen, so the
-- two are independent and may be applied in either order.

-- The chosen recipes and their servings. Deleting a recipe removes it from the
-- selection (CA3). added_at keeps the order in which recipes were chosen.
CREATE TABLE selection_recipes (
    recipe_id bigint      PRIMARY KEY REFERENCES recipes (id) ON DELETE CASCADE,
    servings  integer     NOT NULL CHECK (servings BETWEEN 1 AND 50),
    added_at  timestamptz NOT NULL DEFAULT now()
);

-- The user's choices on computed items, only those that differ from the default
-- (checked for a normal ingredient, unchecked for a pantry one).
CREATE TABLE selection_choices (
    ingredient_id bigint  PRIMARY KEY REFERENCES ingredients (id) ON DELETE CASCADE,
    checked       boolean NOT NULL
);

-- Free items, in the order they were typed (id). The limit of 50 is checked by Go.
CREATE TABLE selection_extras (
    id         bigserial   PRIMARY KEY,
    label      text        NOT NULL CHECK (char_length(label) BETWEEN 1 AND 80),
    created_at timestamptz NOT NULL DEFAULT now()
);
