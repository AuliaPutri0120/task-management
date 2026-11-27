package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"task-management/internal/model"
)

type AdminTaskFilter struct {
	UserID    int64
	Search    string
	Status    string
	Priority  string
	SortBy    string
	SortOrder string
	Limit     int
	Offset    int
}

type AdminTaskRow struct {
	Task      model.Task
	OwnerName string
}

const adminTaskColumns = `t.id, t.user_id, t.category_id, t.title, t.description, t.priority, t.status, t.due_date, t.created_at, t.updated_at, u.name`

func scanAdminTask(s rowScanner) (*AdminTaskRow, error) {
	var (
		row   AdminTaskRow
		catID sql.NullInt64
		desc  sql.NullString
		due   sql.NullTime
	)
	t := &row.Task
	err := s.Scan(&t.ID, &t.UserID, &catID, &t.Title, &desc, &t.Priority, &t.Status, &due, &t.CreatedAt, &t.UpdatedAt, &row.OwnerName)
	if err != nil {
		return nil, err
	}
	if catID.Valid {
		t.CategoryID = &catID.Int64
	}
	if desc.Valid {
		t.Description = &desc.String
	}
	if due.Valid {
		t.DueDate = &due.Time
	}
	return &row, nil
}

func (r *TaskRepository) ListAll(ctx context.Context, f AdminTaskFilter) ([]AdminTaskRow, int, error) {
	// WHERE disusun dari kondisi yang sudah divalidasi, nilainya tetap lewat parameter (?).
	where := []string{"1 = 1"}
	args := []interface{}{}

	if f.UserID > 0 {
		where = append(where, "t.user_id = ?")
		args = append(args, f.UserID)
	}
	if f.Search != "" {
		where = append(where, "t.title LIKE ?")
		args = append(args, "%"+f.Search+"%")
	}
	if f.Status != "" {
		where = append(where, "t.status = ?")
		args = append(args, f.Status)
	}
	if f.Priority != "" {
		where = append(where, "t.priority = ?")
		args = append(args, f.Priority)
	}
	whereSQL := strings.Join(where, " AND ")

	var total int
	if err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM tasks t JOIN users u ON u.id = t.user_id WHERE `+whereSQL, args...,
	).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := `SELECT ` + adminTaskColumns + `
		FROM tasks t
		JOIN users u ON u.id = t.user_id
		WHERE ` + whereSQL + `
		ORDER BY t.` + f.SortBy + ` ` + f.SortOrder + `, t.id DESC
		LIMIT ? OFFSET ?`
	listArgs := append(append([]interface{}{}, args...), f.Limit, f.Offset)

	rows, err := r.db.QueryContext(ctx, query, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result := []AdminTaskRow{}
	for rows.Next() {
		row, err := scanAdminTask(rows)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, *row)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return result, total, nil
}

func (r *TaskRepository) FindByIDForAdmin(ctx context.Context, id int64) (*AdminTaskRow, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT `+adminTaskColumns+`
		 FROM tasks t
		 JOIN users u ON u.id = t.user_id
		 WHERE t.id = ?`, id,
	)
	res, err := scanAdminTask(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return res, nil
}
func (r *TaskRepository) DeleteAny(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM tasks WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
