package services

import (
    "context"
    "errors"

    "github.com/Ankit-Chitrakar/todo-app/internal/core/domain"
    "github.com/Ankit-Chitrakar/todo-app/internal/core/ports"
)

type todoService struct {
    repo ports.TodoRepository
}

func NewTodoService(repo ports.TodoRepository) ports.TodoService {
    return &todoService{repo: repo}
}

func (s *todoService) Create(ctx context.Context, userID int, title string) (*domain.Todo, error) {
    if title == "" {
        return nil, errors.New("title cannot be empty")
    }
    // Pass userID to repo
    return s.repo.Create(ctx, userID, title, false)
}

func (s *todoService) Get(ctx context.Context, id int, requestingUserID int, isAdmin bool) (*domain.Todo, error) {
    todo, err := s.repo.GetById(ctx, id)
    if err != nil {
        return nil, err
    }

    // Authorization Check: Must be Owner OR Admin
    if !isAdmin && todo.UserID != requestingUserID {
        return nil, errors.New("unauthorized: you do not own this todo")
    }

    return todo, nil
}

func (s *todoService) GetAll(ctx context.Context, requestingUserID int, isAdmin bool) ([]domain.Todo, error) {
    // Repo handles filtering logic
    return s.repo.GetAll(ctx, requestingUserID, isAdmin)
}

func (s *todoService) MarkCompleted(ctx context.Context, id int, requestingUserID int, isAdmin bool) (*domain.Todo, error) {
    // 1. Fetch
    todo, err := s.repo.GetById(ctx, id)
    if err != nil {
        return nil, err
    }

    // 2. Auth Check
    if !isAdmin && todo.UserID != requestingUserID {
        return nil, errors.New("unauthorized: you do not own this todo")
    }

    // 3. Modify
    todo.IsCompleted = true

    // 4. Persist
    return s.repo.Update(ctx, todo)
}

func (s *todoService) ModifyTitle(ctx context.Context, id int, title string, requestingUserID int, isAdmin bool) (*domain.Todo, error) {
    // 1. Fetch
    todo, err := s.repo.GetById(ctx, id)
    if err != nil {
        return nil, err
    }

    // 2. Auth Check
    if !isAdmin && todo.UserID != requestingUserID {
        return nil, errors.New("unauthorized: you do not own this todo")
    }

    // 3. Modify
    todo.Title = title

    // 4. Persist
    return s.repo.Update(ctx, todo)
}

func (s *todoService) Delete(ctx context.Context, id int, requestingUserID int, isAdmin bool) error {
    // 1. Fetch (to check ownership)
    todo, err := s.repo.GetById(ctx, id)
    if err != nil {
        return err
    }

    // 2. Auth Check
    if !isAdmin && todo.UserID != requestingUserID {
        return errors.New("unauthorized: you do not own this todo")
    }

    // 3. Delete
    return s.repo.Delete(ctx, id)
}