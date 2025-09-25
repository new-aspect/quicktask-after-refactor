// 在 internal/domain/todo.go 文件中
package domain

import "time"

// 纯粹的业务对象
type Todo struct {
	ID        uint
	Content   string
	Status    string
	CreatedAt time.Time
}
