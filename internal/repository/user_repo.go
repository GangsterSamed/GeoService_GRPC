package repository

import (
	"context"
	"database/sql"
	"fmt"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/GeoService_GRPC/internal/models"
)

// UserRepository определяет методы для работы с пользователями
type UserRepository interface {
	Create(ctx context.Context, user models.User) error
	GetByID(ctx context.Context, id string) (models.User, error)
	Update(ctx context.Context, user models.User) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, c models.Conditions) (models.UsersWithCount, error)
}

// PostgresUserRepository - реализация UserRepository для PostgreSQL
type PostgresUserRepository struct {
	db *sql.DB
}

// NewPostgresUserRepository создает новый экземпляр PostgresUserRepository
func NewPostgresUserRepository(db *sql.DB) *PostgresUserRepository {
	return &PostgresUserRepository{db: db}
}

func (r *PostgresUserRepository) Create(ctx context.Context, user models.User) error {
	query := `INSERT INTO users (id, name, email) VALUES ($1, $2, $3)`
	_, err := r.db.ExecContext(ctx, query, user.ID, user.Name, user.Email)
	if err != nil {
		return fmt.Errorf("ошибка при добавлении пользователя: %w", err)
	}
	return nil
}

func (r *PostgresUserRepository) GetByID(ctx context.Context, id string) (models.User, error) {
	var user models.User
	query := `SELECT id, name, email, deleted_at FROM users WHERE id = $1`
	row := r.db.QueryRowContext(ctx, query, id)

	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.DeletedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return user, fmt.Errorf("пользователь с id %s не найден", id)
		}
		return user, fmt.Errorf("ошибка при получении пользователя: %w", err)
	}
	return user, nil
}

func (r *PostgresUserRepository) Update(ctx context.Context, user models.User) error {
	query := `UPDATE users SET name = $1, email = $2, deleted_at = $3 WHERE id = $4`
	_, err := r.db.ExecContext(ctx, query, user.Name, user.Email, user.DeletedAt, user.ID)
	if err != nil {
		return fmt.Errorf("ошибка при обновлении пользователя: %w", err)
	}
	return nil
}

func (r *PostgresUserRepository) Delete(ctx context.Context, id string) error {
	query := `UPDATE users SET deleted_at = NOW() WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("ошибка при удалении пользователя: %w", err)
	}
	return nil
}

func (r *PostgresUserRepository) List(ctx context.Context, c models.Conditions) (models.UsersWithCount, error) {
	query := `SELECT id, name, email, deleted_at FROM users LIMIT $1 OFFSET $2`
	rows, err := r.db.QueryContext(ctx, query, c.Limit, c.Offset)
	if err != nil {
		return models.UsersWithCount{}, fmt.Errorf("ошибка при получении списка пользователей: %w", err)
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		err = rows.Scan(&user.ID, &user.Name, &user.Email, &user.DeletedAt)
		if err != nil {
			return models.UsersWithCount{}, fmt.Errorf("ошибка при сканировании данных пользователя: %w", err)
		}
		users = append(users, user)
	}
	if err = rows.Err(); err != nil {
		return models.UsersWithCount{}, fmt.Errorf("ошибка при чтении строк: %w", err)
	}

	// Получаем общее количество пользователей
	var total int
	countQuery := `SELECT COUNT(*) FROM users WHERE deleted_at IS NULL`
	err = r.db.QueryRowContext(ctx, countQuery).Scan(&total)
	if err != nil {
		return models.UsersWithCount{}, fmt.Errorf("ошибка при подсчете пользователей: %w", err)
	}

	return models.UsersWithCount{
		Users:      users,
		TotalCount: total,
	}, nil
}
