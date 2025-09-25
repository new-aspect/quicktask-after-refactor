package gin_adapter

import (
	"context"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/new-aspect/quicktask-after-refactor/internal/domain"
	"github.com/spf13/cast"
	"net/http"
)

type todoHandler struct {
	todoService domain.TodoService
}

func NewTodoHandler(todoService domain.TodoService) todoHandler {
	return todoHandler{todoService: todoService}
}

type AddTodoRequest struct {
	Content string `json:"content"`
}

func (h *todoHandler) Create(c *gin.Context) {
	var req AddTodoRequest
	if err := c.BindJSON(&req); err != nil {
		responseError(c, err)
		return
	}

	_, err := h.todoService.CreateTodo(context.Background(), req.Content)
	if err != nil {
		responseError(c, err)
		return
	}

	responseSuccess(c, nil)
}

func (h *todoHandler) Complete(c *gin.Context) {
	id := c.Params.ByName("id")
	if id == "" {
		responseError(c, fmt.Errorf("id不能为空"))
		return
	}

	err := h.todoService.CompleteTodo(context.Background(), cast.ToUint(id))
	if err != nil {
		responseError(c, err)
		return
	}
	responseSuccess(c, nil)
}
func (h *todoHandler) GetPending(c *gin.Context) {
	todos, err := h.todoService.GetPendingTodos(context.Background())
	if err != nil {
		responseError(c, err)
		return
	}
	responseSuccess(c, todos)
}

func responseError(c *gin.Context, err error) {
	c.JSON(http.StatusInternalServerError, gin.H{
		"code": http.StatusInternalServerError,
		"err":  err,
	})
}

func responseSuccess(c *gin.Context, data any) {
	c.JSON(http.StatusOK, gin.H{
		"code": http.StatusOK,
		"msg":  "success",
		"data": data,
	})
}
