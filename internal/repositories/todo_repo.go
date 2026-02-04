package repositories

import (
    "context"
    "errors"
    "time"

    "github.com/Ankit-Chitrakar/todo-app/internal/core/domain"
    "github.com/Ankit-Chitrakar/todo-app/internal/core/ports"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
)

type todoRepo struct {
    db *pgxpool.Pool
}

func NewTodoRepo(db *pgxpool.Pool) ports.TodoRepository {
    return &todoRepo{db: db}
}

func (r *todoRepo) Create(ctx context.Context, userID int, title string, isCompleted bool) (*domain.Todo, error) {
    // ADDED: user_id
    query := `
        INSERT INTO todos (user_id, title, is_completed) VALUES($1, $2, $3) 
        RETURNING id, user_id, title, is_completed, created_at, updated_at
    `
    var newTodo domain.Todo
    err := r.db.QueryRow(ctx, query, userID, title, isCompleted).Scan(
        &newTodo.ID,
        &newTodo.UserID, // Scan UserID
        &newTodo.Title,
        &newTodo.IsCompleted,
        &newTodo.CreatedAt,
        &newTodo.UpdatedAt,
    )

    return &newTodo, err
}

func (r *todoRepo) GetById(ctx context.Context, id int) (*domain.Todo, error) {
    query := `
        SELECT id, user_id, title, is_completed, created_at, updated_at
        FROM todos WHERE id = $1
        LIMIT 1
    `

    var todo domain.Todo
    err := r.db.QueryRow(ctx, query, id).Scan(
        &todo.ID,
        &todo.UserID,
        &todo.Title,
        &todo.IsCompleted,
        &todo.CreatedAt,
        &todo.UpdatedAt,
    )

    if errors.Is(err, pgx.ErrNoRows) {
        return nil, errors.New("todo not found")
    }

    return &todo, err
}

func (r *todoRepo) GetAll(ctx context.Context, userID int, isAdmin bool) ([]domain.Todo, error) {
    var query string
    var args []interface{}

    if isAdmin {
        // Admin sees all todos
        query = `SELECT id, user_id, title, is_completed, created_at, updated_at FROM todos ORDER BY id DESC`
    } else {
        // User sees only their own todos
        query = `SELECT id, user_id, title, is_completed, created_at, updated_at FROM todos WHERE user_id = $1 ORDER BY id DESC`
        args = append(args, userID)
    }

    rows, err := r.db.Query(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var todos []domain.Todo
    for rows.Next() {
        var todo domain.Todo
        err := rows.Scan(&todo.ID, &todo.UserID, &todo.Title, &todo.IsCompleted, &todo.CreatedAt, &todo.UpdatedAt)
        if err != nil {
            return nil, err
        }
        todos = append(todos, todo)
    }
    return todos, nil
}

func (r *todoRepo) Update(ctx context.Context, todo *domain.Todo) (*domain.Todo, error) {
    query := `
        UPDATE todos SET
        title=$1, is_completed=$2, updated_at=$3
        WHERE id=$4 
        RETURNING id, user_id, title, is_completed, created_at, updated_at
    `

    var modifiedTodo domain.Todo
    err := r.db.QueryRow(ctx, query, todo.Title, todo.IsCompleted, time.Now(), todo.ID).Scan(
        &modifiedTodo.ID,
        &modifiedTodo.UserID,
        &modifiedTodo.Title,
        &modifiedTodo.IsCompleted,
        &modifiedTodo.CreatedAt,
        &modifiedTodo.UpdatedAt,
    )

    return &modifiedTodo, err
}

func (r *todoRepo) Delete(ctx context.Context, id int) error {
    query := `DELETE FROM todos WHERE id=$1`
    tag, err := r.db.Exec(ctx, query, id)
    if err != nil {
        return err
    }
    if tag.RowsAffected() == 0 {
        return errors.New("todo not found")
    }
    return nil
}