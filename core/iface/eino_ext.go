package iface

import "github.com/cloudwego/eino/components/model"

type BaseChatModel interface {
	model.BaseChatModel
	ModelName() string
	Provider() string
	ContextLength() int                  //模型上下文长度 单位字节
	SetConversationHeaderKey(key string) //设置会话归并 header 名（如 X-Opencode-Session），空则不注入
	GetConversationHeaderKey() string    //读取会话归并 header 名
}

// ConversationHeaderKeyHolder 会话归并 header 名的持有者，BaseChatModel 实现内嵌该结构即可获得 Set/Get 能力
type ConversationHeaderKeyHolder struct {
	conversationHeaderKey string
}

func (h *ConversationHeaderKeyHolder) SetConversationHeaderKey(key string) {
	h.conversationHeaderKey = key
}

func (h *ConversationHeaderKeyHolder) GetConversationHeaderKey() string {
	return h.conversationHeaderKey
}
