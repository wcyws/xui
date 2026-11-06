package systemops

import (
	"context"
	"database/sql"
	"errors"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	domain "github.com/wcyws/xui/internal/controller/systemops"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

type CommandPresetRepository struct {
	db *sql.DB
	tx *storecore.Transactor
}

func NewCommandPresetRepository(db *sql.DB, tx *storecore.Transactor) *CommandPresetRepository {
	return &CommandPresetRepository{db: db, tx: tx}
}

const selectPresets = `SELECT id,name,command,created_at,updated_at FROM system_command_presets`

func scanPreset(row interface{ Scan(...any) error }) (domain.CommandPreset, error) {
	var preset domain.CommandPreset
	var created, updated string
	if err := row.Scan(&preset.ID, &preset.Name, &preset.Command, &created, &updated); err != nil {
		return domain.CommandPreset{}, err
	}
	var err error
	if preset.CreatedAt, err = time.Parse(time.RFC3339Nano, created); err != nil {
		return domain.CommandPreset{}, err
	}
	if preset.UpdatedAt, err = time.Parse(time.RFC3339Nano, updated); err != nil {
		return domain.CommandPreset{}, err
	}
	return preset, nil
}

func (r *CommandPresetRepository) List(ctx context.Context) ([]domain.CommandPreset, error) {
	rows, err := r.db.QueryContext(ctx, selectPresets+` ORDER BY name,id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []domain.CommandPreset{}
	for rows.Next() {
		preset, err := scanPreset(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, preset)
	}
	return items, rows.Err()
}

func (r *CommandPresetRepository) Create(ctx context.Context, preset domain.CommandPreset) (domain.CommandPreset, error) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	return r.write(ctx, preset.ID, true, `INSERT INTO system_command_presets
		(id,name,command,created_at,updated_at) VALUES (?,?,?,?,?)`, preset.ID, preset.Name, preset.Command, now, now)
}

func (r *CommandPresetRepository) Update(ctx context.Context, preset domain.CommandPreset) (domain.CommandPreset, error) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	return r.write(ctx, preset.ID, false, `UPDATE system_command_presets SET name=?,command=?,updated_at=? WHERE id=?`,
		preset.Name, preset.Command, now, preset.ID)
}

func (r *CommandPresetRepository) write(ctx context.Context, id string, create bool, query string, args ...any) (domain.CommandPreset, error) {
	var saved domain.CommandPreset
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, query, args...)
		if err != nil {
			var sqliteErr *sqlite.Error
			if errors.As(err, &sqliteErr) && sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE {
				return derrors.New(derrors.CodeConflict, "command preset name already exists").WithWrap(err)
			}
			return err
		}
		if !create {
			if err := requirePresetRow(res); err != nil {
				return err
			}
		}
		saved, err = scanPreset(tx.QueryRowContext(ctx, selectPresets+` WHERE id=?`, id))
		return err
	})
	if err != nil {
		return domain.CommandPreset{}, err
	}
	return saved, nil
}

func (r *CommandPresetRepository) Delete(ctx context.Context, id string) error {
	return r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM system_command_presets WHERE id=?`, id)
		if err != nil {
			return err
		}
		return requirePresetRow(res)
	})
}

func requirePresetRow(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return derrors.New(derrors.CodeNotFound, "command preset was not found").WithWrap(sql.ErrNoRows)
	}
	return nil
}
