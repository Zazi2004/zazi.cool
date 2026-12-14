-- Recipe photos (spec §8, NF3): both sizes are re-encoded JPEG, stored in the database
-- so the pod keeps no data on disk.
--
-- A photo is uploaded before the recipe that uses it is saved: until then no recipe
-- references it. The hourly purge deletes the photos no recipe references after 24 h,
-- and the recipe writes delete a replaced photo in their own transaction.

CREATE TABLE photos (
    id         bigserial   PRIMARY KEY,
    "full"     bytea       NOT NULL,
    card       bytea       NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- UNIQUE: one photo belongs to one recipe at most, so deleting it with its recipe never
-- takes it from another. The unique index also serves the purge's NOT EXISTS lookup.
ALTER TABLE recipes
    ADD COLUMN photo_id bigint REFERENCES photos (id) CONSTRAINT recipes_photo_id_key UNIQUE;
