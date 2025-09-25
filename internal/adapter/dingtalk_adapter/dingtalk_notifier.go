package dingtalk_adapter

import (
	"context"
	"github.com/new-aspect/quicktask-after-refactor/internal/domain"
	dingTalkPkg "github.com/new-aspect/quicktask-after-refactor/pkg/dingtalk_pkg"
)

type notifier struct {
	client *dingTalkPkg.DingTalkMsg // 依赖您之前写的具体客户端
}

// 构造函数
func NewDingTalkNotifier(client *dingTalkPkg.DingTalkMsg) domain.Notifier {
	return &notifier{client: client}
}

// 实现接口方法，非常简单，就是调用一下而已
func (n *notifier) Send(ctx context.Context, message string) error {
	return n.client.SendTextMessage(message)
}

type emptyNotifier struct{}

func NewEmptyNotifier() domain.Notifier {
	return &emptyNotifier{}
}

func (n *emptyNotifier) Send(ctx context.Context, message string) error {
	return nil
}
