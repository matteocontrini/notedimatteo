package db

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// testTemplate is the database file that each test copies.
var testTemplate string

// testSeed is the data in the test database: published posts in two categories,
// two months, and with tags, plus a draft.
const testSeed = `
INSERT INTO posts (number, category, title, slug, hide_title, body, created_at, published_at, updated_at) VALUES
	(1, 'note', '', '', FALSE, 'Prima nota', '2026-09-10 10:00:00.000', '2026-09-10 10:00:00.000', NULL),
	(2, 'til', 'Un titolo', 'un-titolo', FALSE, 'Seconda nota, con un titolo', '2026-09-20 10:00:00.000', '2026-09-20 10:00:00.000', NULL),
	(3, 'note', '', '', FALSE, 'Terza nota', '2026-10-05 10:00:00.000', '2026-10-05 10:00:00.000', NULL),
	(4, 'note', '', '', FALSE, 'Quarta nota, più lunga', '2026-10-15 10:00:00.000', '2026-10-15 10:00:00.000', NULL),
	(5, 'note', '', '', FALSE, 'Una bozza', '2026-10-20 10:00:00.000', NULL, NULL);
INSERT INTO tags (name) VALUES ('go'), ('svelte');
INSERT INTO posts_tags (post_id, tag_name, position)
SELECT id, 'go', 0 FROM posts WHERE number IN (1, 3, 5)
UNION ALL
SELECT id, 'svelte', 0 FROM posts WHERE number = 2;
`

// TestMain prepares testTemplate: the migrations and testSeed, or a copy of the
// database at TEST_DATABASE_PATH, for example a copy of production data, with
// the migrations it lacks.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "notedimatteo-test-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	testTemplate = filepath.Join(dir, "template.db")

	err = prepareTemplate(context.Background(), os.Getenv("TEST_DATABASE_PATH"))
	code := 1
	if err != nil {
		fmt.Fprintln(os.Stderr, "prepare the test database:", err)
	} else {
		code = m.Run()
	}
	os.RemoveAll(dir)
	os.Exit(code)
}

func prepareTemplate(ctx context.Context, source string) error {
	if source != "" {
		// VACUUM INTO copies the database, including what's still in its WAL file,
		// without writing to it
		sourceDB, err := sql.Open("sqlite3", "file:"+source+"?mode=ro")
		if err != nil {
			return err
		}
		defer sourceDB.Close()
		if _, err := sourceDB.ExecContext(ctx, "VACUUM INTO ?", testTemplate); err != nil {
			return fmt.Errorf("copy %s: %w", source, err)
		}
	}

	if err := Migrate(ctx, testTemplate); err != nil {
		return err
	}
	if source != "" {
		return nil
	}
	db, err := Open(ctx, testTemplate)
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = db.sql.ExecContext(ctx, testSeed)
	return err
}

// openTestDB opens a copy of testTemplate, so each test can write.
func openTestDB(t *testing.T) *DB {
	t.Helper()

	data, err := os.ReadFile(testTemplate)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "test.db")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	db, err := Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	return db
}

// TestPostsAndCountAgree checks that Posts and CountPosts, whose WHERE clauses
// are written twice in queries/posts.sql, select the same posts.
func TestPostsAndCountAgree(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tags, err := db.Tags(ctx)
	if err != nil || len(tags) == 0 {
		t.Fatalf("no tags: %v", err)
	}
	categories, err := db.Categories(ctx)
	if err != nil || len(categories) == 0 {
		t.Fatalf("no categories: %v", err)
	}
	rome, err := time.LoadLocation("Europe/Rome")
	if err != nil {
		t.Fatal(err)
	}
	months, err := db.Archive(ctx, rome)
	if err != nil || len(months) == 0 {
		t.Fatalf("no months: %v", err)
	}
	from := time.Date(months[0].Year, time.Month(months[0].Month), 1, 0, 0, 0, 0, rome)

	filters := []PostFilter{
		{},
		{Category: categories[0].Slug},
		{Tag: tags[0].Name},
		{Search: "a"},
		{Search: "%"},
		{From: from, Until: from.AddDate(0, 1, 0)},
		{Category: categories[0].Slug, Search: "e"},
		{Tag: "no such tag"},
	}

	for _, filter := range filters {
		posts, err := db.Posts(ctx, filter, 0, 0)
		if err != nil {
			t.Fatal(err)
		}
		count, err := db.CountPosts(ctx, filter)
		if err != nil {
			t.Fatal(err)
		}
		if len(posts) != count {
			t.Errorf("%+v: Posts returned %d, CountPosts %d", filter, len(posts), count)
		}
	}

	if tagged, _ := db.CountPosts(ctx, PostFilter{Tag: tags[0].Name}); tagged != tags[0].Count {
		t.Errorf("tag %s: %d posts, Tags says %d", tags[0].Name, tagged, tags[0].Count)
	}
}

func TestPostsPagination(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	all, err := db.Posts(ctx, PostFilter{}, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) < 3 {
		t.Skip("not enough posts")
	}

	page, err := db.Posts(ctx, PostFilter{}, 2, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(page) != 2 || page[0].ID != all[1].ID || page[1].ID != all[2].ID {
		t.Errorf("limit 2 offset 1 returned the wrong posts")
	}

	post, err := db.PostByNumber(ctx, all[0].Number)
	if err != nil || post == nil || post.ID != all[0].ID {
		t.Errorf("PostByNumber(%d) = %v, %v", all[0].Number, post, err)
	}
	for _, number := range []int{-1, 0} {
		if post, err := db.PostByNumber(ctx, number); (post != nil && post.Number != number) || err != nil {
			t.Errorf("PostByNumber(%d) = %v, %v", number, post, err)
		}
	}
}

// TestSearchIgnoresCaseAndAccents checks that search ignores case, for accented
// letters too, and accents.
func TestSearchIgnoresCaseAndAccents(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	for _, search := range []string{"più", "PIÙ", "Più", "piu", "PIU", "pìú", "piu\u0300"} {
		posts, err := db.Posts(ctx, PostFilter{Search: search}, 0, 0)
		if err != nil {
			t.Fatal(err)
		}
		if len(posts) == 0 {
			t.Errorf("searching %q found nothing", search)
		}
	}
}

func TestSearchEscapesPatterns(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	all, _ := db.CountPosts(ctx, PostFilter{})
	for _, wildcard := range []string{"%", "_", ".*", "^", "[a-z]", "|", "\\", "("} {
		matches, err := db.CountPosts(ctx, PostFilter{Search: wildcard})
		if err != nil {
			t.Fatal(err)
		}
		if matches == all && all > 0 {
			t.Errorf("searching %q matched every post", wildcard)
		}
	}
}
