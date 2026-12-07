package database

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"net/url"
	"os"
	"reflect"
	"testing"

	"github.com/jackc/pgx/v5"
)

const board = `{
  "workspaceIds": ["z", "a"], "activeWorkspaceId": "a",
  "workspaces": {
    "z": {"id":"z","name":"Primero","color":"#123456","columnIds":["b","a"],"inboxCardIds":["2","1"]},
    "a": {"id":"a","name":"Segundo","color":"#abcdef","columnIds":[],"inboxCardIds":[]}
  },
  "columns": {
    "b":{"id":"b","title":"Pendiente","cardIds":["4","3"]},
    "a":{"id":"a","title":"Listo","cardIds":[]}
  },
  "cards": {
    "1":{"id":"1","title":"Una","description":"","createdAt":123},
    "2":{"id":"2","title":"Dos","description":"ñ 🚀","createdAt":456},
    "3":{"id":"3","title":"Tres","description":"","createdAt":789},
    "4":{"id":"4","title":"Cuatro","description":"","createdAt":1700000000000}
  }
}`

func testDatabase(t *testing.T) (string, *pgx.Conn) {
	t.Helper()
	socket := os.Getenv("PROJECTTRACKER_TEST_PG_SOCKET")
	if socket == "" {
		t.Skip("set PROJECTTRACKER_TEST_PG_SOCKET to an isolated PostgreSQL socket directory")
	}
	ctx := context.Background()
	params := url.Values{"host": {socket}, "sslmode": {"disable"}}
	dsn := url.URL{Scheme: "postgresql", Path: "/projecttracker_test", RawQuery: params.Encode()}
	admin, err := pgx.Connect(ctx, dsn.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = admin.Close(ctx) })
	quoted := pgx.Identifier{"tracker_" + rand.Text()}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec(ctx, "DROP SCHEMA "+quoted+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	params.Set("search_path", quoted)
	dsn.RawQuery = params.Encode()
	conn, err := pgx.Connect(ctx, dsn.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close(ctx) })
	return dsn.String(), conn
}

func assertJSON(t *testing.T, got, want string) {
	t.Helper()
	var actual, expected any
	if err := json.Unmarshal([]byte(got), &actual); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(want), &expected); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("got %s\nwant %s", got, want)
	}
}

func assertLoad(t *testing.T, dsn, want string) {
	t.Helper()
	got, err := (&Store{}).Load(context.Background(), dsn)
	if err != nil || got == nil {
		t.Fatalf("expected a saved board, got %v (%v)", got, err)
	}
	assertJSON(t, *got, want)
}

func TestPostgresRoundTrip(t *testing.T) {
	dsn, conn := testDatabase(t)
	ctx := context.Background()
	store := &Store{}
	if err := store.Ping(ctx, dsn); err != nil {
		t.Fatal(err)
	}
	if got, err := store.Load(ctx, dsn); got != nil || err != nil {
		t.Fatalf("empty database: got %v (%v), want nil", got, err)
	}
	if err := store.Save(ctx, dsn, board); err != nil {
		t.Fatal(err)
	}
	assertLoad(t, dsn, board)

	for _, invalid := range []string{`{}`, `{"workspaceIds":[],"workspaces":{},"columns":{},"cards":{},"activeWorkspaceId":"missing"}`} {
		if err := store.Save(ctx, dsn, invalid); err == nil {
			t.Fatalf("accepted invalid snapshot: %s", invalid)
		}
		assertLoad(t, dsn, board)
	}

	// Update through the existing relational contract to prove interoperability, not just round-trip symmetry.
	if _, err := conn.Exec(ctx, `UPDATE cards SET title='Existing v2 SQL client' WHERE id='1'`); err != nil {
		t.Fatal(err)
	}
	var changed map[string]any
	if err := json.Unmarshal([]byte(board), &changed); err != nil {
		t.Fatal(err)
	}
	changed["cards"].(map[string]any)["1"].(map[string]any)["title"] = "Existing v2 SQL client"
	raw, err := json.Marshal(changed)
	if err != nil {
		t.Fatal(err)
	}
	assertLoad(t, dsn, string(raw))
}

func TestLegacyMigration(t *testing.T) {
	for _, blocked := range []bool{false, true} {
		name := "preserves_backup"
		if blocked {
			name = "archive_conflict_rolls_back"
		}
		t.Run(name, func(t *testing.T) {
			dsn, conn := testDatabase(t)
			ctx := context.Background()
			if _, err := conn.Exec(ctx, `CREATE TABLE app_state (id INT PRIMARY KEY, data JSONB NOT NULL)`); err != nil {
				t.Fatal(err)
			}
			if _, err := conn.Exec(ctx, `INSERT INTO app_state VALUES (1, $1::jsonb)`, board); err != nil {
				t.Fatal(err)
			}
			if blocked {
				if _, err := conn.Exec(ctx, `CREATE TABLE app_state_v1_backup (id int)`); err != nil {
					t.Fatal(err)
				}
				if got, err := (&Store{}).Load(ctx, dsn); got != nil || err == nil {
					t.Fatalf("migration should fail atomically: %v (%v)", got, err)
				}
				var clean bool
				if err := conn.QueryRow(ctx, `SELECT to_regclass('metadata') IS NULL AND to_regclass('workspaces') IS NULL`).Scan(&clean); err != nil || !clean {
					t.Fatalf("v2 schema must be rolled back: %t (%v)", clean, err)
				}
			} else {
				assertLoad(t, dsn, board)
				assertLoad(t, dsn, board)
			}
			query := `SELECT data::text FROM app_state_v1_backup WHERE id=1`
			if blocked {
				query = `SELECT data::text FROM app_state WHERE id=1`
			}
			var backup string
			if err := conn.QueryRow(ctx, query).Scan(&backup); err != nil {
				t.Fatal(err)
			}
			assertJSON(t, backup, board)
		})
	}
}
