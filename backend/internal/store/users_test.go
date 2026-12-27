package store_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/shxwat/nexus/backend/internal/database"
	"github.com/shxwat/nexus/backend/internal/store"
)

// runs against a real db, skipped if TEST_DATABASE_URL is not set.
// everything runs inside a transaction that gets rolled back, so no data is left behind.
func newTestTx(t *testing.T) (*store.Queries, pgx.Tx) {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = tx.Rollback(ctx)
		_ = conn.Close(ctx)
	})
	return store.New(tx), tx
}

func TestCreateAndGetUser(t *testing.T) {
	q, _ := newTestTx(t)
	ctx := context.Background()

	u, err := q.CreateUser(ctx, store.CreateUserParams{
		Email: "Shashwat@Example.com", PasswordHash: "hash", FullName: "Shashwat",
	})
	if err != nil {
		t.Fatal(err)
	}

	// citext: lookup should ignore case
	got, err := q.GetUserByEmail(ctx, "shashwat@example.com")
	if err != nil {
		t.Fatalf("lookup by lowercase email: %v", err)
	}
	if got.ID != u.ID {
		t.Fatalf("got id %v, want %v", got.ID, u.ID)
	}

	_, err = q.GetUserByEmail(ctx, "nobody@example.com")
	if !database.IsNotFound(err) {
		t.Fatalf("want not found, got %v", err)
	}
}

func TestDuplicateEmail(t *testing.T) {
	q, tx := newTestTx(t)
	ctx := context.Background()

	params := store.CreateUserParams{Email: "dup@example.com", PasswordHash: "h", FullName: "A"}
	if _, err := q.CreateUser(ctx, params); err != nil {
		t.Fatal(err)
	}

	// savepoint so the failed insert doesn't abort the whole tx
	sp, err := tx.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	params.Email = "DUP@example.com"
	_, err = store.New(sp).CreateUser(ctx, params)
	if !database.IsUniqueViolation(err, "users_email_key") {
		t.Fatalf("want unique violation on users_email_key, got %v", err)
	}
	_ = sp.Rollback(ctx)
}

func TestBlankNameRejected(t *testing.T) {
	q, _ := newTestTx(t)
	_, err := q.CreateUser(context.Background(), store.CreateUserParams{
		Email: "blank@example.com", PasswordHash: "h", FullName: "   ",
	})
	if !database.IsCheckViolation(err, "users_full_name_not_blank") {
		t.Fatalf("want check violation, got %v", err)
	}
}

func TestUpdatedAtTrigger(t *testing.T) {
	q, tx := newTestTx(t)
	ctx := context.Background()

	u, err := q.CreateUser(ctx, store.CreateUserParams{Email: "t@example.com", PasswordHash: "h", FullName: "Old"})
	if err != nil {
		t.Fatal(err)
	}

	// trigger should overwrite whatever we set with now()
	var updatedAt time.Time
	err = tx.QueryRow(ctx,
		`UPDATE users SET updated_at = '2000-01-01' WHERE id = $1 RETURNING updated_at`, u.ID,
	).Scan(&updatedAt)
	if err != nil {
		t.Fatal(err)
	}
	if updatedAt.Year() == 2000 {
		t.Fatal("trigger did not set updated_at")
	}

	updated, err := q.UpdateUserProfile(ctx, store.UpdateUserProfileParams{ID: u.ID, FullName: "New"})
	if err != nil {
		t.Fatal(err)
	}
	if updated.FullName != "New" {
		t.Fatalf("name = %q, want New", updated.FullName)
	}
}
