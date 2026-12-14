package store

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"zazi.cool/menus/internal/images"
	"zazi.cool/menus/internal/recipe"
)

// mustPhoto stores a photo whose two sizes are small fake files, and returns its id.
func mustPhoto(t *testing.T, s *Store) int64 {
	t.Helper()
	id, err := s.CreatePhoto(context.Background(), images.Photo{Full: []byte("full"), Card: []byte("card")})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func photoExists(t *testing.T, s *Store, id int64) bool {
	t.Helper()
	_, err := s.GetPhoto(context.Background(), id, images.SizeCard)
	if err != nil && !errors.Is(err, recipe.ErrNotFound) {
		t.Fatal(err)
	}
	return err == nil
}

func withPhoto(t *testing.T, title string, photo *int64) recipe.Input {
	t.Helper()
	return mustValid(t, recipe.Input{Title: title, Servings: 2, PhotoID: photo})
}

func TestCreateAndGetPhoto(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	full, card := []byte{0xFF, 0xD8, 0, 1, 2}, []byte{0xFF, 0xD8, 3}
	id, err := s.CreatePhoto(ctx, images.Photo{Full: full, Card: card})
	if err != nil {
		t.Fatal(err)
	}
	for size, want := range map[images.Size][]byte{images.SizeFull: full, images.SizeCard: card} {
		got, err := s.GetPhoto(ctx, id, size)
		if err != nil || !bytes.Equal(got, want) {
			t.Errorf("GetPhoto(%s) = %v, %v; want %v", size, got, err, want)
		}
	}
	if _, err := s.GetPhoto(ctx, id+1, images.SizeFull); !errors.Is(err, recipe.ErrNotFound) {
		t.Errorf("unknown photo: err = %v, want ErrNotFound", err)
	}
}

// CA5: replacing the photo of a recipe deletes the old one from photos; removing it and
// deleting the recipe too. Keeping it keeps it.
func TestCA5RecipeWritesDeleteTheOldPhoto(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	first := mustPhoto(t, s)

	rec, err := s.CreateRecipe(ctx, withPhoto(t, "Tarte", &first))
	if err != nil {
		t.Fatal(err)
	}
	if rec.PhotoID == nil || *rec.PhotoID != first {
		t.Fatalf("created photoId = %v, want %d", rec.PhotoID, first)
	}
	list, err := s.ListRecipes(ctx)
	if err != nil || len(list) != 1 || list[0].PhotoID == nil || *list[0].PhotoID != first {
		t.Fatalf("list = %+v, %v; want photoId %d", list, err, first)
	}

	// Same photo: kept.
	if _, err := s.UpdateRecipe(ctx, rec.ID, withPhoto(t, "Tarte fine", &first)); err != nil {
		t.Fatal(err)
	}
	if !photoExists(t, s, first) {
		t.Fatal("photo kept by the update was deleted")
	}

	// Replaced: the old one goes.
	second := mustPhoto(t, s)
	got, err := s.UpdateRecipe(ctx, rec.ID, withPhoto(t, "Tarte fine", &second))
	if err != nil {
		t.Fatal(err)
	}
	if *got.PhotoID != second || photoExists(t, s, first) || !photoExists(t, s, second) {
		t.Errorf("after replace: photoId %d, first exists %v, second exists %v",
			*got.PhotoID, photoExists(t, s, first), photoExists(t, s, second))
	}

	// Removed: it goes too.
	if got, err = s.UpdateRecipe(ctx, rec.ID, withPhoto(t, "Tarte fine", nil)); err != nil {
		t.Fatal(err)
	}
	if got.PhotoID != nil || photoExists(t, s, second) {
		t.Errorf("after remove: photoId %v, photo exists %v", got.PhotoID, photoExists(t, s, second))
	}

	// Recipe deleted: its photo with it.
	third := mustPhoto(t, s)
	if _, err := s.UpdateRecipe(ctx, rec.ID, withPhoto(t, "Tarte fine", &third)); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteRecipe(ctx, rec.ID); err != nil {
		t.Fatal(err)
	}
	if photoExists(t, s, third) {
		t.Error("photo of the deleted recipe still exists")
	}
}

func TestRecipePhotoErrors(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	photo := mustPhoto(t, s)
	owner, err := s.CreateRecipe(ctx, withPhoto(t, "Tarte", &photo))
	if err != nil {
		t.Fatal(err)
	}

	var ve *recipe.ValidationError
	unknown := photo + 100
	if _, err := s.CreateRecipe(ctx, withPhoto(t, "Quiche", &unknown)); !errors.As(err, &ve) || ve.Message != recipe.MsgPhotoNotFound {
		t.Errorf("unknown photo: err = %v, want a ValidationError", err)
	}
	// Not ErrTitleTaken, although it is a unique violation too.
	if _, err := s.CreateRecipe(ctx, withPhoto(t, "Quiche", &photo)); !errors.As(err, &ve) {
		t.Errorf("photo of another recipe on create: err = %v, want a ValidationError", err)
	}
	other, err := s.CreateRecipe(ctx, withPhoto(t, "Quiche", nil))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateRecipe(ctx, other.ID, withPhoto(t, "Quiche", &photo)); !errors.As(err, &ve) {
		t.Errorf("photo of another recipe on update: err = %v, want a ValidationError", err)
	}

	// A failed update rolls back: the recipe keeps its photo, which still exists.
	if _, err := s.UpdateRecipe(ctx, owner.ID, withPhoto(t, "quiche", nil)); !errors.Is(err, recipe.ErrTitleTaken) {
		t.Fatalf("taken title: err = %v, want ErrTitleTaken", err)
	}
	got, err := s.GetRecipe(ctx, owner.ID)
	if err != nil || got.PhotoID == nil || *got.PhotoID != photo || !photoExists(t, s, photo) {
		t.Errorf("after the failed update: %+v, %v; photo exists %v", got.Summary, err, photoExists(t, s, photo))
	}
	if _, err := s.UpdateRecipe(ctx, owner.ID+100, withPhoto(t, "Autre", nil)); !errors.Is(err, recipe.ErrNotFound) {
		t.Errorf("unknown recipe: err = %v, want ErrNotFound", err)
	}
}

// CA5: an orphan photo of 25 h is purged; an orphan of 23 h and an attached photo of
// 25 h are kept. The clock is the cutoff given by the caller.
func TestCA5PurgeOrphanPhotos(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	age := func(id int64, d time.Duration) {
		t.Helper()
		if _, err := s.pool.Exec(ctx, `UPDATE photos SET created_at = $2 WHERE id = $1`, id, now.Add(-d)); err != nil {
			t.Fatal(err)
		}
	}
	oldOrphan, youngOrphan, attached := mustPhoto(t, s), mustPhoto(t, s), mustPhoto(t, s)
	age(oldOrphan, 25*time.Hour)
	age(youngOrphan, 23*time.Hour)
	age(attached, 25*time.Hour)
	if _, err := s.CreateRecipe(ctx, withPhoto(t, "Tarte", &attached)); err != nil {
		t.Fatal(err)
	}

	n, err := s.DeleteOrphanPhotos(ctx, now.Add(-24*time.Hour))
	if err != nil || n != 1 {
		t.Fatalf("purge = %d, %v; want 1", n, err)
	}
	if photoExists(t, s, oldOrphan) || !photoExists(t, s, youngOrphan) || !photoExists(t, s, attached) {
		t.Errorf("after purge: old orphan %v, young orphan %v, attached %v; want false true true",
			photoExists(t, s, oldOrphan), photoExists(t, s, youngOrphan), photoExists(t, s, attached))
	}
	if n, err := s.DeleteOrphanPhotos(ctx, now.Add(-24*time.Hour)); err != nil || n != 0 {
		t.Errorf("second purge = %d, %v; want 0", n, err)
	}
}
