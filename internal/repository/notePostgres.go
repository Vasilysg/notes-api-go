package repository

import (
	"api_proj/internal/models"
	"context"
	"database/sql"
	"fmt"
	"log/slog"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(dsn string) (*PostgresStore, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}

	if err = db.Ping(); err != nil {
		return nil, err
	}

	slog.Info("connected to PostgreSQL")
	return &PostgresStore{db: db}, nil
}

func (ps *PostgresStore) GetAll(ctx context.Context) ([]models.BodyNote, error) {
	
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	rows, err := ps.db.QueryContext(ctx, "SELECT id, content FROM notes")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notes []models.BodyNote

	for rows.Next() {
		var n models.BodyNote

		if err := rows.Scan(&n.ID, &n.Content); err != nil {
			return nil, err
		}
		notes = append(notes, n)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return notes, nil
}

func (ps *PostgresStore) GetById(ctx context.Context, id int) (models.BodyNote, error) {

	select {
	case <-ctx.Done():
		return models.BodyNote{}, ctx.Err()
	default:
	}

	var note models.BodyNote

	err := ps.db.QueryRowContext(ctx, "SELECT id, content FROM notes WHERE id = $1", id).Scan(&note.ID, &note.Content)
	if err != nil {
		if err == sql.ErrNoRows {
			return models.BodyNote{}, fmt.Errorf("note with id %d not found", id)
		}
		return models.BodyNote{}, err
	}

	return note, nil
}

func (ps *PostgresStore) Create(ctx context.Context, content string) error {
	
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	_, err := ps.db.ExecContext(ctx, 
		"INSERT INTO notes (content) VALUES ($1)",
		content,
	)

	if err != nil {
		return fmt.Errorf("failed to create note: %w", err)
	}

	return nil
}

func (ps *PostgresStore) DeleteAll(ctx context.Context) error {

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	_, err := ps.db.ExecContext(ctx, "DELETE FROM notes")
	if err != nil {
		return err
	}

	return nil
}

func (ps *PostgresStore) DeleteById(ctx context.Context, id int) error {

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	_, err := ps.db.ExecContext(ctx, "DELETE FROM notes WHERE id = $1", id)
	if err != nil {
		return err
	}

	return nil
}

func (ps *PostgresStore) Update(ctx context.Context, text string, id int) error {

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	res, err := ps.db.ExecContext(ctx, "UPDATE notes SET content = $1 WHERE id = $2", text, id)
	
	if err != nil {
		return err
	}

	rowsAff, err := res.RowsAffected()

	if err != nil {
		return err
	} else if rowsAff == 0 {
		return fmt.Errorf("note with id %d not found", id)
	}

	return nil
}