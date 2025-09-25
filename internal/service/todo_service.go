package service

import (
	"context"
	"fmt"
	"github.com/new-aspect/quicktask-after-refactor/internal/domain"
)

type todoService struct {
	repo     domain.TodoRepository // 依赖“仓库”角色
	notifier domain.Notifier       // 依赖“通知器”角色
}

// 构造函数，用于注入依赖
func NewTodoService(repo domain.TodoRepository, notifier domain.Notifier) domain.TodoService {
	return &todoService{
		repo:     repo,
		notifier: notifier,
	}
}

// --- 实现接口方法 ---
func (s *todoService) CreateTodo(ctx context.Context, content string) (*domain.Todo, error) {
	todo := domain.Todo{
		Content: content,
		Status:  "pending",
	}
	err := s.repo.Save(ctx, &todo)
	return &todo, err
}

// 这里是重构的重点
func (s *todoService) CompleteTodo(ctx context.Context, id uint) error {
	// 1.指挥 repo 角色，通过ID查找Todo
	todo, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	// 2.执行核心业务逻辑
	todo.Status = "complete"

	// 3. 指挥repo角色，更新Todo
	if err = s.repo.Update(ctx, todo); err != nil {
		return err
	}

	// 4.核心业务规则：完成后发通知，指挥notifier角色发
	message := fmt.Sprintf("任务 '%s' 已经完成！", todo.Content)
	return s.notifier.Send(ctx, message)
}

func (s *todoService) GetPendingTodos(ctx context.Context) ([]domain.Todo, error) {
	return s.repo.GetPending(ctx)
}
