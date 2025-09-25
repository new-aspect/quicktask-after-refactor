package gorm_adapter

import (
	"context"
	"github.com/new-aspect/quicktask-after-refactor/internal/domain"
	"gorm.io/gorm"
)

// GORM专用的数据模型，它知道数据库的细节
type Todo struct {
	gorm.Model // 包含了ID, CreatedAt, UpdatedAt等
	Content    string
	Status     string
}

// 仓库的具体实现
type gormRepository struct {
	db *gorm.DB
}

// 构造函数
func NewGormRepository(db *gorm.DB) domain.TodoRepository {
	return &gormRepository{db: db}
}

// --- 实现接口方法 ---
func (r *gormRepository) FindByID(ctx context.Context, id uint) (*domain.Todo, error) {
	var todoModel Todo
	if err := r.db.WithContext(ctx).First(&todoModel, id).Error; err != nil {
		return nil, err
	}

	// 将gorm模型 转换映射为 领域模型
	return &domain.Todo{
		ID:        todoModel.ID,
		Content:   todoModel.Content,
		Status:    todoModel.Status,
		CreatedAt: todoModel.CreatedAt,
	}, nil
}

func (r *gormRepository) Save(ctx context.Context, todo *domain.Todo) error {
	todoModel := Todo{
		Content: todo.Content,
		Status:  todo.Status,
	}
	if todo.ID != 0 {
		todoModel.ID = todo.ID
	}
	return gorm.G[Todo](r.db).Create(ctx, &todoModel)
}

func (r *gormRepository) Update(ctx context.Context, todo *domain.Todo) error {
	todoModel := Todo{
		Content: todo.Content,
		Status:  todo.Status,
	}
	if todo.ID != 0 {
		todoModel.ID = todo.ID
	}
	return r.db.Save(todoModel).Error
}

func (r *gormRepository) GetPending(ctx context.Context) ([]domain.Todo, error) {
	var todos []Todo
	err := r.db.Find(&todos).Error

	domainTodos := make([]domain.Todo, len(todos))
	for i, todoModel := range todos {
		domainTodo := domain.Todo{
			ID:        todoModel.ID,
			Content:   todoModel.Content,
			Status:    todoModel.Status,
			CreatedAt: todoModel.CreatedAt,
		}
		domainTodos[i] = domainTodo
	}

	return domainTodos, err
}
