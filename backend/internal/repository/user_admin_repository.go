package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"task-management/internal/model"
)

var ErrLastAdmin = errors.New("sistem harus punya minimal satu admin aktif")

type UserFilter struct {
	Search    string
	Role      string
	IsActive  *bool
	SortBy    string
	SortOrder string
	Limit     int
	Offset    int
}

func (r *UserRepository) List(ctx context.Context, f UserFilter) ([]model.User, int, error) {
	where := []string{"1 = 1"}
	args := []interface{}{}

	if f.Search != "" {
		where = append(where, "(name LIKE ? OR email LIKE ?)")
		like := "%" + f.Search + "%"
		args = append(args, like, like)
	}
	if f.Role != "" {
		where = append(where, "role = ?")
		args = append(args, f.Role)
	}
	if f.IsActive != nil {
		v := 0
		if *f.IsActive {
			v = 1
		}
		where = append(where, "is_active = ?")
		args = append(args, v)
	}
	whereSQL := strings.Join(where, " AND ")

	var total int
	if err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM users WHERE `+whereSQL, args...,
	).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := `SELECT id, name, email, role, is_active, created_at
		FROM users WHERE ` + whereSQL +
		` ORDER BY ` + f.SortBy + ` ` + f.SortOrder + `, id ASC LIMIT ? OFFSET ?`
	listArgs := append(append([]interface{}{}, args...), f.Limit, f.Offset)

	rows, err := r.db.QueryContext(ctx, query, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	users := []model.User{}
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.IsActive, &u.CreatedAt); err != nil {
			return nil, 0, err
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

func (r *UserRepository) GetForAdmin(ctx context.Context, id int64) (*model.User, error) {
	var u model.User
	err := r.db.QueryRowContext(ctx,
		`SELECT id, name, email, role, is_active, created_at
		 FROM users WHERE id = ?`, id,
	).Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.IsActive, &u.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) ChangeRole(ctx context.Context, targetID int64, newRole string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var currentRole string
	var isActive bool
	err = tx.QueryRowContext(ctx,
		`SELECT role, is_active FROM users WHERE id = ? FOR UPDATE`, targetID,
	).Scan(&currentRole, &isActive)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	if currentRole == newRole {
		return tx.Commit()
	}

	if currentRole == "ADMIN" && newRole == "USER" && isActive {
		var adminCount int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM users WHERE role = 'ADMIN' AND is_active = 1 FOR UPDATE`,
		).Scan(&adminCount); err != nil {
			return err
		}
		if adminCount <= 1 {
			return ErrLastAdmin
		}
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE users SET role = ?, updated_at = NOW() WHERE id = ?`,
		newRole, targetID,
	); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *UserRepository) ChangeStatus(ctx context.Context, targetID int64, active bool) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var currentRole string
	var isActive bool
	err = tx.QueryRowContext(ctx,
		`SELECT role, is_active FROM users WHERE id = ? FOR UPDATE`, targetID,
	).Scan(&currentRole, &isActive)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	if isActive == active {
		return tx.Commit()
	}

	if !active && currentRole == "ADMIN" && isActive {
		var adminCount int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM users WHERE role = 'ADMIN' AND is_active = 1 FOR UPDATE`,
		).Scan(&adminCount); err != nil {
			return err
		}
		if adminCount <= 1 {
			return ErrLastAdmin
		}
	}

	flag := 0
	if active {
		flag = 1
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE users SET is_active = ?, updated_at = NOW() WHERE id = ?`,
		flag, targetID,
	); err != nil {
		return err
	}
	return tx.Commit()
}

type UserStats struct {
	Total        int
	Active       int
	Inactive     int
	Admins       int
	NewLast7Days int
}

func (r *UserRepository) Stats(ctx context.Context) (*UserStats, error) {
	var s UserStats
	err := r.db.QueryRowContext(ctx,
		`SELECT
			COUNT(*),
			COALESCE(SUM(is_active = 1), 0),
			COALESCE(SUM(is_active = 0), 0),
			COALESCE(SUM(role = 'ADMIN'), 0),
			COALESCE(SUM(created_at >= NOW() - INTERVAL 7 DAY), 0)
		 FROM users`,
	).Scan(&s.Total, &s.Active, &s.Inactive, &s.Admins, &s.NewLast7Days)
	if err != nil {
		return nil, err
	}
	return &s, nil
}
