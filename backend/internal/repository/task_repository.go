package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"task-management/internal/model"
)

type TaskFilter struct {
	UserID     int64
	Search     string
	Status     string
	Priority   string
	CategoryID int64
	SortBy     string
	SortOrder  string
	Limit      int
	Offset     int
}

type TaskRepository struct {
	db *sql.DB
}

func NewTaskRepository(db *sql.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

const taskColumns = `id, user_id, category_id, title, description, priority, status, due_date, created_at, updated_at`

type rowScanner interface {
	Scan(dest ...interface{}) error
}

func scanTask(s rowScanner) (*model.Task, error) {
	var (
		t     model.Task
		catID sql.NullInt64
		desc  sql.NullString
		due   sql.NullTime
	)
	err := s.Scan(&t.ID, &t.UserID, &catID, &t.Title, &desc, &t.Priority, &t.Status, &due, &t.CreatedAt, &t.UpdatedAt)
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
	return &t, nil
}

func dueArg(d *time.Time) interface{} {
	if d == nil {
		return nil
	}
	return d.Format("2006-01-02")
}

func (r *TaskRepository) Create(ctx context.Context, t *model.Task) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO tasks (user_id, category_id, title, description, priority, status, due_date)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		t.UserID, t.CategoryID, t.Title, t.Description, t.Priority, t.Status, dueArg(t.DueDate),
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *TaskRepository) FindByID(ctx context.Context, id, userID int64) (*model.Task, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT `+taskColumns+` FROM tasks WHERE id = ? AND user_id = ?`,
		id, userID,
	)
	t, err := scanTask(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return t, nil
}

func (r *TaskRepository) List(ctx context.Context, f TaskFilter) ([]model.Task, int, error) {
	where := []string{"user_id = ?"}
	args := []interface{}{f.UserID}

	if f.Search != "" {
		where = append(where, "title LIKE ?")
		args = append(args, "%"+f.Search+"%")
	}
	if f.Status != "" {
		where = append(where, "status = ?")
		args = append(args, f.Status)
	}
	if f.Priority != "" {
		where = append(where, "priority = ?")
		args = append(args, f.Priority)
	}
	if f.CategoryID > 0 {
		where = append(where, "category_id = ?")
		args = append(args, f.CategoryID)
	}
	whereSQL := strings.Join(where, " AND ")

	var total int
	if err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM tasks WHERE `+whereSQL, args...,
	).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := `SELECT ` + taskColumns + ` FROM tasks WHERE ` + whereSQL +
		` ORDER BY ` + f.SortBy + ` ` + f.SortOrder + `, id DESC LIMIT ? OFFSET ?`
	listArgs := append(append([]interface{}{}, args...), f.Limit, f.Offset)

	rows, err := r.db.QueryContext(ctx, query, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	tasks := []model.Task{}
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, 0, err
		}
		tasks = append(tasks, *t)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return tasks, total, nil
}

func (r *TaskRepository) Update(ctx context.Context, t *model.Task) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE tasks
		 SET category_id = ?, title = ?, description = ?, priority = ?, status = ?, due_date = ?
		 WHERE id = ? AND user_id = ?`,
		t.CategoryID, t.Title, t.Description, t.Priority, t.Status, dueArg(t.DueDate),
		t.ID, t.UserID,
	)
	return err
}

func (r *TaskRepository) Delete(ctx context.Context, id, userID int64) error {
	res, err := r.db.ExecContext(ctx,
		`DELETE FROM tasks WHERE id = ? AND user_id = ?`,
		id, userID,
	)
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
func (r *TaskRepository) CountByStatus(ctx context.Context, userID int64) (map[string]int, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT status, COUNT(*) FROM tasks WHERE user_id = ? GROUP BY status`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := map[string]int{}
	for rows.Next() {
		var status string
		var n int
		if err := rows.Scan(&status, &n); err != nil {
			return nil, err
		}
		counts[status] = n
	}
	return counts, rows.Err()
}

func (r *TaskRepository) queryTasks(ctx context.Context, query string, args ...interface{}) ([]model.Task, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := []model.Task{}
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, *t)
	}
	return tasks, rows.Err()
}
func (r *TaskRepository) Upcoming(ctx context.Context, userID int64, limit int) ([]model.Task, error) {
	return r.queryTasks(ctx,
		`SELECT `+taskColumns+` FROM tasks
		 WHERE user_id = ? AND status <> 'DONE' AND due_date IS NOT NULL AND due_date >= CURDATE()
		 ORDER BY due_date ASC, id ASC LIMIT ?`,
		userID, limit,
	)
}

func (r *TaskRepository) Recent(ctx context.Context, userID int64, limit int) ([]model.Task, error) {
	return r.queryTasks(ctx,
		`SELECT `+taskColumns+` FROM tasks
		 WHERE user_id = ?
		 ORDER BY created_at DESC, id DESC LIMIT ?`,
		userID, limit,
	)
}
func (r *TaskRepository) CountAllByStatus(ctx context.Context) (map[string]int, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT status, COUNT(*) FROM tasks GROUP BY status`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := map[string]int{}
	for rows.Next() {
		var status string
		var n int
		if err := rows.Scan(&status, &n); err != nil {
			return nil, err
		}
		counts[status] = n
	}
	return counts, rows.Err()
}
