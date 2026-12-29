package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"net/url"
	"strings"
	"time"
)

// Where a recipe came from. An empty source is written.
const (
	SourceWritten = "written"
	SourceLink    = "link"
)

// ErrRecipeNotFound is returned when no recipe has that id.
var ErrRecipeNotFound = errors.New("no such recipe")

// InvalidError names the field a recipe was refused for and the reason.
type InvalidError struct {
	Field   string
	Problem string
}

func (e *InvalidError) Error() string { return e.Field + ": " + e.Problem }

// Recipe is a recipe in the box.
type Recipe struct {
	ID          int64        `json:"id"`
	Name        string       `json:"name"`
	Serves      int          `json:"serves"`
	Minutes     int          `json:"minutes"`
	Source      string       `json:"source"`
	SourceURL   string       `json:"source_url,omitempty"`
	Photo       string       `json:"photo,omitempty"`
	Collections []string     `json:"collections"`
	Ingredients []Ingredient `json:"ingredients"`
	Steps       []Step       `json:"steps"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

// RecipeSummary is what a card in the box needs, without the ingredients and method.
type RecipeSummary struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Serves      int       `json:"serves"`
	Minutes     int       `json:"minutes"`
	Source      string    `json:"source"`
	Photo       string    `json:"photo,omitempty"`
	Collections []string  `json:"collections"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Ingredient is one line of a recipe: the words as written, and what the rules made of them.
type Ingredient struct {
	Amount *float64 `json:"amount"` // null when the line gives no number
	Unit   string   `json:"unit"`
	Food   string   `json:"food"`
	Text   string   `json:"text"`
}

// Step is one instruction.
type Step struct {
	Text string `json:"text"`
}

// Collection is a named shelf of recipes.
type Collection struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// Limits on what one recipe may carry. Generous for cooking, small enough to refuse nonsense.
const (
	maxName        = 120
	maxServes      = 99
	maxMinutes     = 24 * 60
	maxSourceURL   = 2048
	maxIngredients = 200
	maxSteps       = 100
	maxStepText    = 2000
	maxUnit        = 40
	maxFood        = 120
	maxLine        = 240
	maxAmount      = 100000
	maxCollections = 20
	maxCollection  = 60
)

// clean trims the text and drops blank collection names and repeats of one.
func (r Recipe) clean() Recipe {
	r.Name = strings.TrimSpace(r.Name)
	r.Source = strings.ToLower(strings.TrimSpace(r.Source))
	if r.Source == "" {
		r.Source = SourceWritten
	}
	r.SourceURL = strings.TrimSpace(r.SourceURL)

	var collections []string
	seen := map[string]bool{}
	for _, name := range r.Collections {
		name = strings.TrimSpace(name)
		key := nameKey(name)
		if name == "" || seen[key] {
			continue
		}
		seen[key] = true
		collections = append(collections, name)
	}
	if collections == nil {
		collections = []string{}
	}
	r.Collections = collections

	ingredients := make([]Ingredient, 0, len(r.Ingredients))
	for _, in := range r.Ingredients {
		in.Unit = strings.TrimSpace(in.Unit)
		in.Food = strings.TrimSpace(in.Food)
		in.Text = strings.TrimSpace(in.Text)
		ingredients = append(ingredients, in)
	}
	r.Ingredients = ingredients

	steps := make([]Step, 0, len(r.Steps))
	for _, step := range r.Steps {
		steps = append(steps, Step{Text: strings.TrimSpace(step.Text)})
	}
	r.Steps = steps
	return r
}

func (r Recipe) validate() error {
	switch {
	case r.Name == "":
		return invalid("name", "a recipe needs a name")
	case runes(r.Name) > maxName:
		return invalid("name", fmt.Sprintf("keep the name under %d characters", maxName))
	case r.Serves < 1:
		return invalid("serves", "serves must be at least 1")
	case r.Serves > maxServes:
		return invalid("serves", fmt.Sprintf("serves must be at most %d", maxServes))
	case r.Minutes < 0 || r.Minutes > maxMinutes:
		return invalid("minutes", fmt.Sprintf("minutes must be between 0 and %d", maxMinutes))
	case r.Source != SourceWritten && r.Source != SourceLink:
		return invalid("source", "source must be written or link")
	case r.Source == SourceLink && r.SourceURL == "":
		return invalid("source_url", "a linked recipe needs its link")
	case r.SourceURL != "" && !webURL(r.SourceURL):
		return invalid("source_url", "the link must be an http or https address")
	case runes(r.SourceURL) > maxSourceURL:
		return invalid("source_url", "the link is too long")
	case len(r.Collections) > maxCollections:
		return invalid("collections", fmt.Sprintf("a recipe may be in at most %d collections", maxCollections))
	}
	for _, name := range r.Collections {
		if runes(name) > maxCollection {
			return invalid("collections", fmt.Sprintf("keep a collection name under %d characters", maxCollection))
		}
	}
	if len(r.Ingredients) > maxIngredients {
		return invalid("ingredients", fmt.Sprintf("a recipe may have at most %d ingredients", maxIngredients))
	}
	for _, in := range r.Ingredients {
		switch {
		case in.Food == "" && in.Text == "":
			return invalid("ingredients", "an ingredient needs a line or a food")
		case runes(in.Food) > maxFood:
			return invalid("ingredients", fmt.Sprintf("keep a food under %d characters", maxFood))
		case runes(in.Text) > maxLine:
			return invalid("ingredients", fmt.Sprintf("keep an ingredient line under %d characters", maxLine))
		case runes(in.Unit) > maxUnit:
			return invalid("ingredients", fmt.Sprintf("keep a unit under %d characters", maxUnit))
		case in.Amount != nil && (math.IsNaN(*in.Amount) || math.IsInf(*in.Amount, 0) || *in.Amount < 0 || *in.Amount > maxAmount):
			return invalid("ingredients", fmt.Sprintf("an amount must be between 0 and %d", maxAmount))
		}
	}
	if len(r.Steps) > maxSteps {
		return invalid("steps", fmt.Sprintf("a recipe may have at most %d steps", maxSteps))
	}
	for _, step := range r.Steps {
		switch {
		case step.Text == "":
			return invalid("steps", "a step cannot be empty")
		case runes(step.Text) > maxStepText:
			return invalid("steps", fmt.Sprintf("keep a step under %d characters", maxStepText))
		}
	}
	return nil
}

func invalid(field, problem string) error { return &InvalidError{Field: field, Problem: problem} }

func runes(s string) int { return len([]rune(s)) }

// webURL reports whether raw is an absolute http or https address with a host.
func webURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" && u.User == nil
}

// querier is what a read needs, so the same helpers work on the pool or inside a transaction.
type querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// nameKey is how two spellings of one collection are known to be the same shelf. It is Go's
// lowercasing, not SQLite's NOCASE, which only folds ASCII.
func nameKey(name string) string { return strings.ToLower(strings.TrimSpace(name)) }

func stamp(t time.Time) string { return t.Format(time.RFC3339) }

func parseStamp(s string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("read time %q: %w", s, err)
	}
	return t, nil
}

// CreateRecipe saves a new recipe and returns it with its id and times.
func (s *Store) CreateRecipe(ctx context.Context, r Recipe) (Recipe, error) {
	r = r.clean()
	if err := r.validate(); err != nil {
		return Recipe{}, err
	}
	r.ID = 0
	now := time.Now().UTC().Truncate(time.Second)
	r.CreatedAt, r.UpdatedAt = now, now
	err := s.withTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx,
			`INSERT INTO recipes (name, serves, minutes, source, source_url, photo, created_at, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			r.Name, r.Serves, r.Minutes, r.Source, r.SourceURL, r.Photo, stamp(now), stamp(now))
		if err != nil {
			return fmt.Errorf("insert recipe: %w", err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return fmt.Errorf("read new recipe id: %w", err)
		}
		r.ID = id
		return s.saveParts(ctx, tx, &r)
	})
	if err != nil {
		return Recipe{}, err
	}
	return r, nil
}

// UpdateRecipe replaces a recipe's words, collections, ingredients and steps.
func (s *Store) UpdateRecipe(ctx context.Context, r Recipe) (Recipe, error) {
	r = r.clean()
	if err := r.validate(); err != nil {
		return Recipe{}, err
	}
	now := time.Now().UTC().Truncate(time.Second)
	err := s.withTx(ctx, func(tx *sql.Tx) error {
		var created, photo string
		err := tx.QueryRowContext(ctx, `SELECT created_at, photo FROM recipes WHERE id = ?`, r.ID).Scan(&created, &photo)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrRecipeNotFound
		}
		if err != nil {
			return fmt.Errorf("read recipe: %w", err)
		}
		r.Photo = photo
		if r.CreatedAt, err = parseStamp(created); err != nil {
			return err
		}
		r.UpdatedAt = now
		if _, err := tx.ExecContext(ctx,
			`UPDATE recipes SET name = ?, serves = ?, minutes = ?, source = ?, source_url = ?, updated_at = ?
			 WHERE id = ?`,
			r.Name, r.Serves, r.Minutes, r.Source, r.SourceURL, stamp(now), r.ID); err != nil {
			return fmt.Errorf("update recipe: %w", err)
		}
		return s.saveParts(ctx, tx, &r)
	})
	if err != nil {
		return Recipe{}, err
	}
	return r, nil
}

// DeleteRecipe removes a recipe and everything that hung from it.
func (s *Store) DeleteRecipe(ctx context.Context, id int64) error {
	return s.withTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM recipes WHERE id = ?`, id)
		if err != nil {
			return fmt.Errorf("delete recipe: %w", err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("count deleted recipes: %w", err)
		}
		if n == 0 {
			return ErrRecipeNotFound
		}
		return pruneCollections(ctx, tx)
	})
}

// Recipe reads one recipe with its ingredients, steps and collections, all from one snapshot.
func (s *Store) Recipe(ctx context.Context, id int64) (Recipe, error) {
	var r Recipe
	err := s.withReadTx(ctx, func(tx *sql.Tx) error {
		r = Recipe{ID: id, Collections: []string{}, Ingredients: []Ingredient{}, Steps: []Step{}}
		var created, updated string
		err := tx.QueryRowContext(ctx,
			`SELECT name, serves, minutes, source, source_url, photo, created_at, updated_at
			 FROM recipes WHERE id = ?`, id).
			Scan(&r.Name, &r.Serves, &r.Minutes, &r.Source, &r.SourceURL, &r.Photo, &created, &updated)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrRecipeNotFound
		}
		if err != nil {
			return fmt.Errorf("read recipe: %w", err)
		}
		if r.CreatedAt, err = parseStamp(created); err != nil {
			return err
		}
		if r.UpdatedAt, err = parseStamp(updated); err != nil {
			return err
		}
		if r.Ingredients, err = ingredients(ctx, tx, id); err != nil {
			return err
		}
		if r.Steps, err = steps(ctx, tx, id); err != nil {
			return err
		}
		if r.Collections, err = collectionsOf(ctx, tx, id); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return Recipe{}, err
	}
	return r, nil
}

func ingredients(ctx context.Context, q querier, id int64) ([]Ingredient, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT amount, unit, food, text FROM recipe_ingredients WHERE recipe_id = ? ORDER BY position`, id)
	if err != nil {
		return nil, fmt.Errorf("read ingredients: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []Ingredient{}
	for rows.Next() {
		var in Ingredient
		var amount sql.NullFloat64
		if err := rows.Scan(&amount, &in.Unit, &in.Food, &in.Text); err != nil {
			return nil, fmt.Errorf("read ingredient: %w", err)
		}
		if amount.Valid {
			v := amount.Float64
			in.Amount = &v
		}
		out = append(out, in)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read ingredients: %w", err)
	}
	return out, nil
}

func steps(ctx context.Context, q querier, id int64) ([]Step, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT text FROM recipe_steps WHERE recipe_id = ? ORDER BY position`, id)
	if err != nil {
		return nil, fmt.Errorf("read steps: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []Step{}
	for rows.Next() {
		var step Step
		if err := rows.Scan(&step.Text); err != nil {
			return nil, fmt.Errorf("read step: %w", err)
		}
		out = append(out, step)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read steps: %w", err)
	}
	return out, nil
}

func collectionsOf(ctx context.Context, q querier, id int64) ([]string, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT c.name FROM collection_recipes cr JOIN collections c ON c.id = cr.collection_id
		 WHERE cr.recipe_id = ? ORDER BY c.id`, id)
	if err != nil {
		return nil, fmt.Errorf("read recipe collections: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []string{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("read recipe collection: %w", err)
		}
		out = append(out, name)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read recipe collections: %w", err)
	}
	return out, nil
}

// Recipes lists the box newest first, or one collection's recipes.
func (s *Store) Recipes(ctx context.Context, collection string) ([]RecipeSummary, error) {
	key := nameKey(collection)
	var out []RecipeSummary
	err := s.withReadTx(ctx, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx,
			`SELECT r.id, r.name, r.serves, r.minutes, r.source, r.photo, r.created_at, r.updated_at
			 FROM recipes r
			 WHERE ? = '' OR EXISTS (
			   SELECT 1 FROM collection_recipes cr JOIN collections c ON c.id = cr.collection_id
			   WHERE cr.recipe_id = r.id AND c.name_key = ?
			 )
			 ORDER BY r.created_at DESC, r.id DESC`, key, key)
		if err != nil {
			return fmt.Errorf("list recipes: %w", err)
		}
		cards := []RecipeSummary{}
		for rows.Next() {
			var r RecipeSummary
			var created, updated string
			if scanErr := rows.Scan(&r.ID, &r.Name, &r.Serves, &r.Minutes, &r.Source, &r.Photo, &created, &updated); scanErr != nil {
				_ = rows.Close()
				return fmt.Errorf("read recipe card: %w", scanErr)
			}
			if r.CreatedAt, err = parseStamp(created); err != nil {
				_ = rows.Close()
				return err
			}
			if r.UpdatedAt, err = parseStamp(updated); err != nil {
				_ = rows.Close()
				return err
			}
			r.Collections = []string{}
			cards = append(cards, r)
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return fmt.Errorf("list recipes: %w", err)
		}
		// One connection: the cards' collections need the rows closed first.
		_ = rows.Close()
		if err := attachCollections(ctx, tx, cards); err != nil {
			return err
		}
		out = cards
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// attachCollections fills in each card's collections with one query for the whole list.
func attachCollections(ctx context.Context, q querier, list []RecipeSummary) error {
	rows, err := q.QueryContext(ctx,
		`SELECT cr.recipe_id, c.name FROM collection_recipes cr JOIN collections c ON c.id = cr.collection_id
		 ORDER BY c.id`)
	if err != nil {
		return fmt.Errorf("list recipe collections: %w", err)
	}
	defer func() { _ = rows.Close() }()
	byRecipe := map[int64][]string{}
	for rows.Next() {
		var id int64
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return fmt.Errorf("read recipe collection: %w", err)
		}
		byRecipe[id] = append(byRecipe[id], name)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list recipe collections: %w", err)
	}
	for i := range list {
		if names, ok := byRecipe[list[i].ID]; ok {
			list[i].Collections = names
		}
	}
	return nil
}

// Collections lists the shelves that hold at least one recipe, in the order they were first used.
func (s *Store) Collections(ctx context.Context) ([]Collection, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT c.name, count(cr.recipe_id) FROM collections c
		 JOIN collection_recipes cr ON cr.collection_id = c.id
		 GROUP BY c.id ORDER BY c.id`)
	if err != nil {
		return nil, fmt.Errorf("list collections: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []Collection{}
	for rows.Next() {
		var c Collection
		if err := rows.Scan(&c.Name, &c.Count); err != nil {
			return nil, fmt.Errorf("read collection: %w", err)
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list collections: %w", err)
	}
	return out, nil
}

// withReadTx runs a read in one transaction, so every part of the answer comes from the same
// snapshot even when a write lands halfway through.
func (s *Store) withReadTx(ctx context.Context, fn func(tx *sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return fmt.Errorf("begin read: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	return fn(tx)
}

func (s *Store) withTx(ctx context.Context, fn func(tx *sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

// saveParts writes a recipe's ingredients, steps and collections, replacing what was there, and
// drops any collection the recipe just left empty. It rewrites r.Collections with the shelf names
// as they are stored, so the answer to a write matches what a read will say.
func (s *Store) saveParts(ctx context.Context, tx *sql.Tx, r *Recipe) error {
	for _, clear := range []string{
		`DELETE FROM recipe_ingredients WHERE recipe_id = ?`,
		`DELETE FROM recipe_steps WHERE recipe_id = ?`,
		`DELETE FROM collection_recipes WHERE recipe_id = ?`,
	} {
		if _, err := tx.ExecContext(ctx, clear, r.ID); err != nil {
			return fmt.Errorf("clear the old parts: %w", err)
		}
	}
	for i, in := range r.Ingredients {
		var amount any
		if in.Amount != nil {
			amount = *in.Amount
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO recipe_ingredients (recipe_id, position, amount, unit, food, text) VALUES (?, ?, ?, ?, ?, ?)`,
			r.ID, i, amount, in.Unit, in.Food, in.Text); err != nil {
			return fmt.Errorf("insert ingredient: %w", err)
		}
	}
	for i, step := range r.Steps {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO recipe_steps (recipe_id, position, text) VALUES (?, ?, ?)`,
			r.ID, i, step.Text); err != nil {
			return fmt.Errorf("insert step: %w", err)
		}
	}
	for _, name := range r.Collections {
		key := nameKey(name)
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO collections (name, name_key) VALUES (?, ?) ON CONFLICT(name_key) DO NOTHING`,
			name, key); err != nil {
			return fmt.Errorf("remember collection: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT OR IGNORE INTO collection_recipes (collection_id, recipe_id)
			 SELECT id, ? FROM collections WHERE name_key = ?`, r.ID, key); err != nil {
			return fmt.Errorf("file recipe in collection: %w", err)
		}
	}
	if err := pruneCollections(ctx, tx); err != nil {
		return err
	}
	stored, err := collectionsOf(ctx, tx, r.ID)
	if err != nil {
		return err
	}
	r.Collections = stored
	return nil
}

// pruneCollections removes shelves that hold no recipe.
func pruneCollections(ctx context.Context, tx *sql.Tx) error {
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM collections WHERE NOT EXISTS (
		   SELECT 1 FROM collection_recipes cr WHERE cr.collection_id = collections.id
		 )`); err != nil {
		return fmt.Errorf("prune collections: %w", err)
	}
	return nil
}
