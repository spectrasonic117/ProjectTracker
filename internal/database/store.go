// Package database reads and writes the existing ProjectTracker PostgreSQL schema.
package database

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

//go:embed schema.sql
var schemaSQL string

//go:embed save.sql
var saveSQL string

//go:embed load.sql
var loadSQL string

// Store keeps no credentials or connections between operations.
type Store struct{}

func (*Store) Ping(ctx context.Context, dsn string) error {
	return withConnection(ctx, dsn, func(ctx context.Context, conn *pgx.Conn) error {
		return conn.Ping(ctx)
	})
}

func (*Store) Load(ctx context.Context, dsn string) (snapshot *string, err error) {
	err = transaction(ctx, dsn, func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx, loadSQL).Scan(&snapshot)
	})
	if err != nil {
		return nil, err
	}
	return snapshot, nil
}

func (*Store) Save(ctx context.Context, dsn, snapshot string) error {
	if err := validateSnapshot(snapshot); err != nil {
		return err
	}
	return transaction(ctx, dsn, func(ctx context.Context, tx pgx.Tx) error {
		return replaceState(ctx, tx, snapshot)
	})
}

func withConnection(ctx context.Context, dsn string, fn func(context.Context, *pgx.Conn) error) error {
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil || dsn == "" {
		return errors.New("la cadena de conexión de PostgreSQL no es válida")
	}
	// Never expose driver connection errors, which can contain connection details.
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		return errors.New("no se pudo conectar a PostgreSQL; revisá la URL, TLS y la red")
	}
	defer conn.Close(context.Background())
	return fn(ctx, conn)
}

func transaction(ctx context.Context, dsn string, fn func(context.Context, pgx.Tx) error) error {
	return withConnection(ctx, dsn, func(ctx context.Context, conn *pgx.Conn) error {
		err := pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
			// Serialize initialization, migration and writes, scoped to the selected schema.
			if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('projecttracker'), hashtext(current_schema()))`); err != nil {
				return err
			}
			if err := ensureSchema(ctx, tx); err != nil {
				return err
			}
			return fn(ctx, tx)
		})
		if err != nil {
			return fmt.Errorf("PostgreSQL: %w", err)
		}
		return nil
	})
}

func ensureSchema(ctx context.Context, tx pgx.Tx) error {
	if _, err := tx.Exec(ctx, schemaSQL); err != nil {
		return err
	}
	var version string
	err := tx.QueryRow(ctx, `SELECT value FROM metadata WHERE key='schema'`).Scan(&version)
	switch {
	case err == nil && version == "2":
		return nil
	case err == nil:
		return fmt.Errorf("versión del esquema no compatible: %s", version)
	case !errors.Is(err, pgx.ErrNoRows):
		return err
	}

	var legacy bool
	if err := tx.QueryRow(ctx, `SELECT to_regclass(format('%I.app_state', current_schema())) IS NOT NULL`).Scan(&legacy); err != nil {
		return err
	}
	if legacy {
		var snapshot string
		err := tx.QueryRow(ctx, `SELECT data::text FROM app_state WHERE id=1`).Scan(&snapshot)
		switch {
		case err == nil:
			if err := validateSnapshot(snapshot); err != nil {
				return fmt.Errorf("estado anterior no migrado: %w", err)
			}
			if err := replaceState(ctx, tx, snapshot); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `ALTER TABLE app_state RENAME TO app_state_v1_backup`); err != nil {
				return err
			}
		case !errors.Is(err, pgx.ErrNoRows):
			return err
		}
	}
	_, err = tx.Exec(ctx, `INSERT INTO metadata (key, value) VALUES ('schema', '2')`)
	return err
}

func validateSnapshot(snapshot string) error {
	var state struct {
		WorkspaceIDs []string                   `json:"workspaceIds"`
		Workspaces   map[string]json.RawMessage `json:"workspaces"`
		Columns      map[string]json.RawMessage `json:"columns"`
		Cards        map[string]json.RawMessage `json:"cards"`
	}
	if json.Unmarshal([]byte(snapshot), &state) != nil || state.WorkspaceIDs == nil || state.Workspaces == nil || state.Columns == nil || state.Cards == nil {
		return errors.New("el estado del tablero no tiene un formato válido")
	}
	return nil
}

func replaceState(ctx context.Context, tx pgx.Tx, snapshot string) error {
	if _, err := tx.Exec(ctx, `DELETE FROM cards; DELETE FROM workspaces`); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, saveSQL, snapshot)
	return err
}
