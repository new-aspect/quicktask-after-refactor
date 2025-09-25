// --- 在 internal/domain/ports.go 文件中 ---
package domain

import "context"

// 业务大脑需要依赖的角色
type TodoRepository interface {
	Save(ctx context.Context, todo *Todo) error
	FindByID(ctx context.Context, id uint) (*Todo, error)
	Update(ctx context.Context, todo *Todo) error
	GetPending(ctx context.Context) ([]Todo, error)
}

type Notifier interface {
	Send(ctx context.Context, content string) error
}

// “业务大脑”自身要扮演的角色
type TodoService interface {
	CreateTodo(ctx context.Context, content string) (*Todo, error)
	CompleteTodo(ctx context.Context, id uint) error
	GetPendingTodos(ctx context.Context) ([]Todo, error)
}
