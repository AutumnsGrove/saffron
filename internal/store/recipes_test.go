package store_test

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/AutumnsGrove/saffron/internal/store"
)

func openStore(t *testing.T) *store.Store {
	t.Helper()
	s, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "saffron.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func amount(v float64) *float64 { return &v }

func sample() store.Recipe {
	return store.Recipe{
		Name:        "Tomato butter beans",
		Serves:      4,
		Minutes:     35,
		Source:      store.SourceLink,
		SourceURL:   "https://example.com/tomato-butter-beans",
		Collections: []string{"Weeknights"},
		Ingredients: []store.Ingredient{
			{Amount: amount(2), Unit: "tins", Food: "butter beans", Text: "2 tins butter beans"},
			{Food: "salt", Text: "salt to taste"},
		},
		Steps: []store.Step{
			{Text: "Chop the onion and slice the garlic."},
			{Text: "Melt the butter and soften the onion."},
		},
	}
}

func TestRecipeRoundTrip(t *testing.T) {
	s := openStore(t)
	saved, err := s.CreateRecipe(t.Context(), sample())
	if err != nil {
		t.Fatal(err)
	}
	if saved.ID == 0 || saved.CreatedAt.IsZero() || !saved.CreatedAt.Equal(saved.UpdatedAt) {
		t.Fatalf("saved %+v", saved)
	}
	got, err := s.Recipe(t.Context(), saved.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != saved.Name || got.Serves != 4 || got.Minutes != 35 || got.Source != store.SourceLink ||
		got.SourceURL != saved.SourceURL {
		t.Fatalf("got %+v", got)
	}
	if len(got.Ingredients) != 2 || got.Ingredients[0].Amount == nil || *got.Ingredients[0].Amount != 2 ||
		got.Ingredients[0].Unit != "tins" || got.Ingredients[0].Food != "butter beans" ||
		got.Ingredients[1].Amount != nil || got.Ingredients[1].Text != "salt to taste" {
		t.Fatalf("ingredients %+v", got.Ingredients)
	}
	if len(got.Steps) != 2 || got.Steps[1].Text != "Melt the butter and soften the onion." {
		t.Fatalf("steps %+v", got.Steps)
	}
	if !slices.Equal(got.Collections, []string{"Weeknights"}) {
		t.Fatalf("collections %v", got.Collections)
	}

	list, err := s.Recipes(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != saved.ID || list[0].Name != "Tomato butter beans" || list[0].Minutes != 35 {
		t.Fatalf("list %+v", list)
	}
	if !slices.Equal(list[0].Collections, []string{"Weeknights"}) {
		t.Fatalf("list collections %v", list[0].Collections)
	}

	cols, err := s.Collections(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(cols) != 1 || cols[0].Name != "Weeknights" || cols[0].Count != 1 {
		t.Fatalf("collections %+v", cols)
	}
}

func TestRecipeDefaultsAndCleanup(t *testing.T) {
	s := openStore(t)
	saved, err := s.CreateRecipe(t.Context(), store.Recipe{
		Name:        "  Toast  ",
		Serves:      2,
		Collections: []string{" Breakfast ", "Breakfast", "", "Weeknights"},
		Steps:       []store.Step{{Text: "  Toast the bread.  "}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if saved.Name != "Toast" || saved.Source != store.SourceWritten || saved.SourceURL != "" {
		t.Fatalf("saved %+v", saved)
	}
	if !slices.Equal(saved.Collections, []string{"Breakfast", "Weeknights"}) {
		t.Fatalf("collections %v", saved.Collections)
	}
	if saved.Steps[0].Text != "Toast the bread." {
		t.Fatalf("step %q", saved.Steps[0].Text)
	}
	// A second recipe in the same collection in another case joins it rather than making a twin.
	again, err := s.CreateRecipe(t.Context(), store.Recipe{
		Name: "Beans on toast", Serves: 2, Collections: []string{"breakfast"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(again.Collections, []string{"Breakfast"}) {
		t.Fatalf("the write answered with the shelf as stored, got %v", again.Collections)
	}
	cols, err := s.Collections(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(cols) != 2 || cols[0].Name != "Breakfast" || cols[0].Count != 2 {
		t.Fatalf("collections %+v", cols)
	}
}

func TestRecipeCollectionFoldsBeyondASCII(t *testing.T) {
	s := openStore(t)
	first, err := s.CreateRecipe(t.Context(), store.Recipe{Name: "Crème brûlée", Serves: 4, Collections: []string{"CAFÉ"}})
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.CreateRecipe(t.Context(), store.Recipe{Name: "Café noir", Serves: 2, Collections: []string{"café"}})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(first.Collections, []string{"CAFÉ"}) || !slices.Equal(second.Collections, []string{"CAFÉ"}) {
		t.Fatalf("shelves %v and %v", first.Collections, second.Collections)
	}
	cols, err := s.Collections(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(cols) != 1 || cols[0].Name != "CAFÉ" || cols[0].Count != 2 {
		t.Fatalf("collections %+v", cols)
	}
	for _, name := range []string{"café", "CAFÉ", "Café"} {
		found, err := s.Recipes(t.Context(), name)
		if err != nil || len(found) != 2 {
			t.Fatalf("filter %q got %+v %v", name, found, err)
		}
	}
}

func TestRecipeRefusesBadInput(t *testing.T) {
	s := openStore(t)
	for _, tc := range []struct {
		name  string
		rec   store.Recipe
		field string
	}{
		{"empty name", store.Recipe{Serves: 4}, "name"},
		{"blank name", store.Recipe{Name: "   ", Serves: 4}, "name"},
		{"long name", store.Recipe{Name: strings.Repeat("a", 121), Serves: 4}, "name"},
		{"no serves", store.Recipe{Name: "Toast"}, "serves"},
		{"too many serves", store.Recipe{Name: "Toast", Serves: 100}, "serves"},
		{"negative minutes", store.Recipe{Name: "Toast", Serves: 2, Minutes: -1}, "minutes"},
		{"too long", store.Recipe{Name: "Toast", Serves: 2, Minutes: 2000}, "minutes"},
		{"unknown source", store.Recipe{Name: "Toast", Serves: 2, Source: "guessed"}, "source"},
		{"link with no url", store.Recipe{Name: "Toast", Serves: 2, Source: store.SourceLink}, "source_url"},
		{"not a link", store.Recipe{Name: "Toast", Serves: 2, SourceURL: "example.com/x"}, "source_url"},
		{"private scheme", store.Recipe{Name: "Toast", Serves: 2, SourceURL: "javascript:alert(1)"}, "source_url"},
		{"empty step", store.Recipe{Name: "Toast", Serves: 2, Steps: []store.Step{{Text: "  "}}}, "steps"},
		{"wordless ingredient", store.Recipe{Name: "Toast", Serves: 2, Ingredients: []store.Ingredient{{Amount: amount(1)}}}, "ingredients"},
		{"negative amount", store.Recipe{Name: "Toast", Serves: 2, Ingredients: []store.Ingredient{{Amount: amount(-1), Food: "bread", Text: "bread"}}}, "ingredients"},
		{"endless collection", store.Recipe{Name: "Toast", Serves: 2, Collections: []string{strings.Repeat("a", 61)}}, "collections"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := s.CreateRecipe(t.Context(), tc.rec)
			var invalid *store.InvalidError
			if !errors.As(err, &invalid) || invalid.Field != tc.field {
				t.Fatalf("got %v, want InvalidError on %s", err, tc.field)
			}
		})
	}
	if list, err := s.Recipes(t.Context(), ""); err != nil || len(list) != 0 {
		t.Fatalf("a refused recipe was kept: %+v %v", list, err)
	}
}

func TestRecipeUpdateReplacesParts(t *testing.T) {
	s := openStore(t)
	saved, err := s.CreateRecipe(t.Context(), sample())
	if err != nil {
		t.Fatal(err)
	}
	saved.Name = "Tomato beans"
	saved.Serves = 6
	saved.Collections = []string{"Soups"}
	saved.Ingredients = saved.Ingredients[:1]
	saved.Steps = saved.Steps[:1]
	updated, err := s.UpdateRecipe(t.Context(), saved)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Tomato beans" || updated.Serves != 6 {
		t.Fatalf("updated %+v", updated)
	}
	if !updated.CreatedAt.Equal(saved.CreatedAt) {
		t.Fatalf("created changed: %v to %v", saved.CreatedAt, updated.CreatedAt)
	}
	got, err := s.Recipe(t.Context(), saved.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Ingredients) != 1 || len(got.Steps) != 1 || !slices.Equal(got.Collections, []string{"Soups"}) {
		t.Fatalf("got %+v", got)
	}
	cols, err := s.Collections(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(cols) != 1 || cols[0].Name != "Soups" {
		t.Fatalf("weeknights should be gone: %+v", cols)
	}
}

func TestRecipeMissing(t *testing.T) {
	s := openStore(t)
	if _, err := s.Recipe(t.Context(), 42); !errors.Is(err, store.ErrRecipeNotFound) {
		t.Fatalf("got %v", err)
	}
	rec := sample()
	rec.ID = 42
	if _, err := s.UpdateRecipe(t.Context(), rec); !errors.Is(err, store.ErrRecipeNotFound) {
		t.Fatalf("update got %v", err)
	}
	if err := s.DeleteRecipe(t.Context(), 42); !errors.Is(err, store.ErrRecipeNotFound) {
		t.Fatalf("delete got %v", err)
	}
}

func TestRecipeListByCollectionAndOrder(t *testing.T) {
	s := openStore(t)
	first, err := s.CreateRecipe(t.Context(), store.Recipe{Name: "First", Serves: 2, Collections: []string{"Soups"}})
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.CreateRecipe(t.Context(), store.Recipe{Name: "Second", Serves: 2, Collections: []string{"Baking", "Soups"}})
	if err != nil {
		t.Fatal(err)
	}
	all, err := s.Recipes(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 || all[0].ID != second.ID || all[1].ID != first.ID {
		t.Fatalf("newest first: %+v", all)
	}
	soups, err := s.Recipes(t.Context(), "Soups")
	if err != nil {
		t.Fatal(err)
	}
	if len(soups) != 2 {
		t.Fatalf("soups %+v", soups)
	}
	// Another spelling of the same collection finds the same recipes.
	same, err := s.Recipes(t.Context(), "soups")
	if err != nil || len(same) != 2 {
		t.Fatalf("soups again %+v %v", same, err)
	}
	none, err := s.Recipes(t.Context(), "Nothing")
	if err != nil || len(none) != 0 {
		t.Fatalf("nothing %+v %v", none, err)
	}
}

func TestRecipeDeleteAndSurvivingSnapshot(t *testing.T) {
	s := openStore(t)
	saved, err := s.CreateRecipe(t.Context(), sample())
	if err != nil {
		t.Fatal(err)
	}
	copyTo := filepath.Join(t.TempDir(), "copy.db")
	if err = s.Snapshot(t.Context(), copyTo); err != nil {
		t.Fatal(err)
	}
	if err = s.DeleteRecipe(t.Context(), saved.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Recipe(t.Context(), saved.ID); !errors.Is(err, store.ErrRecipeNotFound) {
		t.Fatalf("after delete: %v", err)
	}
	if cols, colsErr := s.Collections(t.Context()); colsErr != nil || len(cols) != 0 {
		t.Fatalf("collections left behind: %+v %v", cols, colsErr)
	}
	restored, err := store.Open(t.Context(), copyTo)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = restored.Close() }()
	if got, err := restored.Recipe(t.Context(), saved.ID); err != nil || got.Name != saved.Name {
		t.Fatalf("restored %+v %v", got, err)
	}
}
