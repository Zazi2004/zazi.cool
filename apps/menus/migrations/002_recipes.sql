-- Recipes and their catalogues (spec §8). Photos come later (T9 adds the photos table
-- and recipes.photo_id).
--
-- Every *_key column holds the comparison key computed in Go by recipe.Key (lower
-- case, French accents removed, spaces normalised): uniqueness ignores case and
-- accents without any PostgreSQL extension.

CREATE TABLE ingredients (
    id       bigserial PRIMARY KEY,
    name     text      NOT NULL,
    name_key text      NOT NULL UNIQUE,
    pantry   boolean   NOT NULL DEFAULT false
);

CREATE TABLE tags (
    id       bigserial PRIMARY KEY,
    name     text      NOT NULL,
    name_key text      NOT NULL UNIQUE
);

-- Macros are per serving and optional.
CREATE TABLE recipes (
    id         bigserial   PRIMARY KEY,
    title      text        NOT NULL,
    title_key  text        NOT NULL UNIQUE,
    servings   integer     NOT NULL CHECK (servings BETWEEN 1 AND 50),
    steps      text[]      NOT NULL DEFAULT '{}',
    kcal       numeric     CHECK (kcal >= 0),
    protein    numeric     CHECK (protein >= 0),
    carbs      numeric     CHECK (carbs >= 0),
    fat        numeric     CHECK (fat >= 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- One line per ingredient of a recipe, in order. An ingredient used by a recipe cannot
-- be deleted (RESTRICT): the API refuses first, this is the safety net. The unit is
-- stored only with a quantity.
CREATE TABLE recipe_ingredients (
    recipe_id     bigint  NOT NULL REFERENCES recipes (id) ON DELETE CASCADE,
    position      integer NOT NULL CHECK (position >= 0),
    ingredient_id bigint  NOT NULL REFERENCES ingredients (id) ON DELETE RESTRICT,
    quantity      numeric CHECK (quantity > 0),
    unit          text    CHECK (unit IN ('g', 'kg', 'ml', 'cl', 'l', 'piece', 'tbsp', 'tsp', 'pinch')),
    note          text    NOT NULL DEFAULT '',
    PRIMARY KEY (recipe_id, position),
    CHECK ((quantity IS NULL) = (unit IS NULL))
);

-- Counting the recipes of an ingredient (usedBy) and the RESTRICT check read by ingredient.
CREATE INDEX recipe_ingredients_ingredient_id_idx ON recipe_ingredients (ingredient_id);

CREATE TABLE recipe_tags (
    recipe_id bigint NOT NULL REFERENCES recipes (id) ON DELETE CASCADE,
    tag_id    bigint NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    PRIMARY KEY (recipe_id, tag_id)
);

CREATE INDEX recipe_tags_tag_id_idx ON recipe_tags (tag_id);
