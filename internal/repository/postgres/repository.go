package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"example.com/order-service/internal/order"
	_ "github.com/lib/pq"
)

type Repository struct{ db *sql.DB }

func Open(ctx context.Context, dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)
	if err = db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func New(db *sql.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(ctx context.Context, value order.Order) (order.Order, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return order.Order{}, err
	}
	defer tx.Rollback()
	err = tx.QueryRowContext(ctx, `INSERT INTO orders(total_price,status,created_at) VALUES($1,$2,$3) RETURNING id,created_at`, value.TotalPrice, value.Status, value.CreatedAt).Scan(&value.ID, &value.CreatedAt)
	if err != nil {
		return order.Order{}, err
	}
	for _, item := range value.Items {
		if _, err = tx.ExecContext(ctx, `INSERT INTO order_items(order_id,name,quantity,price) VALUES($1,$2,$3,$4)`, value.ID, item.Name, item.Quantity, item.Price); err != nil {
			return order.Order{}, err
		}
	}
	for _, change := range value.History {
		if _, err = tx.ExecContext(ctx, `INSERT INTO order_status_history(order_id,status,changed_at) VALUES($1,$2,$3)`, value.ID, change.Status, change.ChangedAt); err != nil {
			return order.Order{}, err
		}
	}
	return finish(ctx, tx, value.ID)
}

func (r *Repository) GetByID(ctx context.Context, id int64) (order.Order, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return order.Order{}, err
	}
	defer tx.Rollback()
	return finish(ctx, tx, id)
}

func finish(ctx context.Context, tx *sql.Tx, id int64) (order.Order, error) {
	value, err := load(ctx, tx, id)
	if err != nil {
		return order.Order{}, err
	}
	if err = tx.Commit(); err != nil {
		return order.Order{}, err
	}
	return value, nil
}

func load(ctx context.Context, tx *sql.Tx, id int64) (order.Order, error) {
	var value order.Order
	err := tx.QueryRowContext(ctx, `SELECT id,total_price,status,created_at FROM orders WHERE id=$1`, id).Scan(&value.ID, &value.TotalPrice, &value.Status, &value.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return order.Order{}, order.ErrOrderNotFound
	}
	if err != nil {
		return order.Order{}, err
	}
	value.CreatedAt = value.CreatedAt.UTC()
	value.Items, err = query(ctx, tx, `SELECT name,quantity,price FROM order_items WHERE order_id=$1 ORDER BY id`, func(rows *sql.Rows, item *order.Item) error {
		return rows.Scan(&item.Name, &item.Quantity, &item.Price)
	}, id)
	if err != nil {
		return order.Order{}, err
	}
	value.History, err = query(ctx, tx, `SELECT status,changed_at FROM order_status_history WHERE order_id=$1 ORDER BY id`, func(rows *sql.Rows, change *order.StatusChange) error {
		err := rows.Scan(&change.Status, &change.ChangedAt)
		change.ChangedAt = change.ChangedAt.UTC()
		return err
	}, id)
	return value, err
}

func query[T any](ctx context.Context, tx *sql.Tx, statement string, scan func(*sql.Rows, *T) error, args ...any) ([]T, error) {
	rows, err := tx.QueryContext(ctx, statement, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	values := make([]T, 0)
	for rows.Next() {
		var value T
		if err = scan(rows, &value); err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return values, rows.Err()
}

func (r *Repository) List(ctx context.Context) ([]order.Order, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	ids, err := query(ctx, tx, `SELECT id FROM orders ORDER BY id`, func(rows *sql.Rows, id *int64) error { return rows.Scan(id) })
	if err != nil {
		return nil, err
	}
	values := make([]order.Order, 0, len(ids))
	for _, id := range ids {
		value, err := load(ctx, tx, id)
		if err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return values, nil
}

func (r *Repository) Update(ctx context.Context, value order.Order) (order.Order, error) {
	if len(value.History) < 2 {
		return order.Order{}, order.ErrInvalidStatusTransition
	}
	last := value.History[len(value.History)-1]
	previous := value.History[len(value.History)-2].Status
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return order.Order{}, err
	}
	defer tx.Rollback()
	var id int64
	err = tx.QueryRowContext(ctx, `UPDATE orders SET status=$1 WHERE id=$2 AND status=$3 RETURNING id`, value.Status, value.ID, previous).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		var exists bool
		if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM orders WHERE id=$1)`, value.ID).Scan(&exists); err != nil {
			return order.Order{}, err
		}
		if !exists {
			return order.Order{}, order.ErrOrderNotFound
		}
		return order.Order{}, order.ErrInvalidStatusTransition
	}
	if err != nil {
		return order.Order{}, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO order_status_history(order_id,status,changed_at) VALUES($1,$2,GREATEST($3::timestamptz,(SELECT MAX(changed_at) FROM order_status_history WHERE order_id=$1)))`, id, last.Status, last.ChangedAt); err != nil {
		return order.Order{}, err
	}
	return finish(ctx, tx, id)
}

var _ order.Repository = (*Repository)(nil)
