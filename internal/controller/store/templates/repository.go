// Package templates persists the original five-field opaque Template entity.
package templates

import (
	"context"
	"database/sql"
	"errors"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	domain "github.com/wcyws/xui/internal/controller/templates"
	"slices"
	"time"
)

type TxRunner interface {
	WithTx(context.Context, func(*sql.Tx) error) error
}
type Repository struct {
	db *sql.DB
	tx TxRunner
}

func NewRepository(db *sql.DB, tx TxRunner) *Repository { return &Repository{db, tx} }

const selectSQL = `SELECT id, name, payload, created_at, updated_at FROM templates WHERE id = ?`

type scanner interface{ Scan(...any) error }

func scan(row scanner) (domain.Template, error) {
	var v domain.Template
	var created, updated string
	if err := row.Scan(&v.ID, &v.Name, &v.Payload, &created, &updated); err != nil {
		return domain.Template{}, err
	}
	var err error
	if v.CreatedAt, err = time.Parse(time.RFC3339Nano, created); err != nil {
		return domain.Template{}, err
	}
	if v.UpdatedAt, err = time.Parse(time.RFC3339Nano, updated); err != nil {
		return domain.Template{}, err
	}
	v.CreatedAt = v.CreatedAt.UTC()
	v.UpdatedAt = v.UpdatedAt.UTC()
	v.Payload = slices.Clone(v.Payload)
	return v, nil
}
func repoError(op string, err error) error {
	if err == nil {
		return nil
	}
	if _, ok := derrors.CodeOf(err); ok {
		return err
	}
	if errors.Is(err, sql.ErrNoRows) {
		return derrors.New(derrors.CodeNotFound, "template was not found").WithWrap(err)
	}
	return derrors.New(derrors.Code("templates.repo_"+op+"_failed"), "template repository operation failed").WithOp(op).WithWrap(err)
}
func valid(ctx context.Context, id string) error {
	if ctx == nil || id == "" {
		return derrors.New(derrors.CodeInvalid, "template input is invalid")
	}
	return ctx.Err()
}
func (r *Repository) Get(ctx context.Context, id string) (domain.Template, error) {
	if err := valid(ctx, id); err != nil {
		return domain.Template{}, repoError("get", err)
	}
	if r == nil || r.db == nil {
		return domain.Template{}, derrors.New(derrors.CodeUnavailable, "template repository is unavailable")
	}
	v, err := scan(r.db.QueryRowContext(ctx, selectSQL, id))
	return v, repoError("get", err)
}
func (r *Repository) GetTx(ctx context.Context, tx *sql.Tx, id string) (domain.Template, error) {
	if err := valid(ctx, id); err != nil {
		return domain.Template{}, repoError("get", err)
	}
	if tx == nil {
		return domain.Template{}, derrors.New(derrors.CodeUnavailable, "template transaction is unavailable")
	}
	v, err := scan(tx.QueryRowContext(ctx, selectSQL, id))
	return v, repoError("get", err)
}
func (r *Repository) writeTx(ctx context.Context, tx *sql.Tx, v domain.Template, create bool) (domain.Template, error) {
	op := "update"
	if create {
		op = "create"
	}
	if err := valid(ctx, v.ID); err != nil {
		return domain.Template{}, repoError(op, err)
	}
	if v.Name == "" || len(v.Payload) == 0 {
		return domain.Template{}, derrors.New(derrors.CodeInvalid, "template input is invalid")
	}
	if tx == nil {
		return domain.Template{}, derrors.New(derrors.CodeUnavailable, "template transaction is unavailable")
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	var res sql.Result
	var err error
	if create {
		res, err = tx.ExecContext(ctx, `INSERT INTO templates (id,name,payload,created_at,updated_at) VALUES (?,?,?,?,?) ON CONFLICT(id) DO NOTHING`, v.ID, v.Name, v.Payload, now, now)
	} else {
		res, err = tx.ExecContext(ctx, `UPDATE templates SET name=?,payload=?,updated_at=? WHERE id=?`, v.Name, v.Payload, now, v.ID)
	}
	if err != nil {
		return domain.Template{}, repoError(op, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return domain.Template{}, repoError(op, err)
	}
	if n == 0 {
		if create {
			return domain.Template{}, derrors.New(derrors.CodeConflict, "template ID already exists")
		}
		return domain.Template{}, repoError(op, sql.ErrNoRows)
	}
	got, err := scan(tx.QueryRowContext(ctx, selectSQL, v.ID))
	if err != nil {
		return domain.Template{}, repoError(op, err)
	}
	return got, nil
}
func (r *Repository) CreateTx(ctx context.Context, tx *sql.Tx, v domain.Template) (domain.Template, error) {
	return r.writeTx(ctx, tx, v, true)
}
func (r *Repository) UpdateTx(ctx context.Context, tx *sql.Tx, v domain.Template) (domain.Template, error) {
	return r.writeTx(ctx, tx, v, false)
}
func (r *Repository) write(ctx context.Context, v domain.Template, create bool) (domain.Template, error) {
	if r == nil || r.tx == nil {
		return domain.Template{}, derrors.New(derrors.CodeUnavailable, "template repository is unavailable")
	}
	var got domain.Template
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error { var err error; got, err = r.writeTx(ctx, tx, v, create); return err })
	op := "update"
	if create {
		op = "create"
	}
	if err != nil {
		return domain.Template{}, repoError(op, err)
	}
	return got, nil
}
func (r *Repository) Create(ctx context.Context, v domain.Template) (domain.Template, error) {
	return r.write(ctx, v, true)
}
func (r *Repository) Update(ctx context.Context, v domain.Template) (domain.Template, error) {
	return r.write(ctx, v, false)
}
func (r *Repository) List(ctx context.Context, _ domain.TemplateFilter) ([]domain.Template, error) {
	if ctx == nil {
		return nil, derrors.New(derrors.CodeInvalid, "template list input is invalid")
	}
	if r == nil || r.db == nil {
		return nil, derrors.New(derrors.CodeUnavailable, "template repository is unavailable")
	}
	rows, err := r.db.QueryContext(ctx, `SELECT id,name,payload,created_at,updated_at FROM templates ORDER BY id ASC`)
	if err != nil {
		return nil, repoError("list", err)
	}
	defer rows.Close()
	items := make([]domain.Template, 0)
	for rows.Next() {
		v, err := scan(rows)
		if err != nil {
			return nil, repoError("list", err)
		}
		items = append(items, v)
	}
	if err := rows.Err(); err != nil {
		return nil, repoError("list", err)
	}
	return items, nil
}
func (r *Repository) Delete(ctx context.Context, id string) error {
	if err := valid(ctx, id); err != nil {
		return repoError("delete", err)
	}
	if r == nil || r.tx == nil {
		return derrors.New(derrors.CodeUnavailable, "template repository is unavailable")
	}
	return repoError("delete", r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM templates WHERE id=?`, id)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			return sql.ErrNoRows
		}
		return nil
	}))
}
