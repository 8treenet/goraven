package agent

import (
	"testing"

	"github.com/cloudwego/eino/schema"
)

// toolResultTextContent 是工具消息落库内容的提取规则：
// 标准工具结果取 Content；增强（多模态）工具结果取文本部件拼接，
// 图片等非文本部件用占位符表示，避免二进制灌进聊天记录。
func TestToolResultTextContent(t *testing.T) {
	b64 := "aGVsbG8="
	mime := "image/png"

	tests := []struct {
		name string
		msg  *schema.Message
		want string
	}{
		{
			name: "plain content",
			msg:  schema.ToolMessage("file content...", "call1"),
			want: "file content...",
		},
		{
			name: "text parts only",
			msg: &schema.Message{
				Role: schema.Tool, ToolCallID: "call1",
				UserInputMultiContent: []schema.MessageInputPart{
					{Type: schema.ChatMessagePartTypeText, Text: "line1"},
					{Type: schema.ChatMessagePartTypeText, Text: "line2"},
				},
			},
			want: "line1\nline2",
		},
		{
			name: "image part uses placeholder",
			msg: &schema.Message{
				Role: schema.Tool, ToolCallID: "call1",
				UserInputMultiContent: []schema.MessageInputPart{
					{Type: schema.ChatMessagePartTypeText, Text: "image: /data/test.png"},
					{Type: schema.ChatMessagePartTypeImageURL, Image: &schema.MessageInputImage{
						MessagePartCommon: schema.MessagePartCommon{MIMEType: mime, Base64Data: &b64},
					}},
				},
			},
			want: "image: /data/test.png\n[image:image/png]",
		},
		{
			name: "image part without mime",
			msg: &schema.Message{
				Role: schema.Tool, ToolCallID: "call1",
				UserInputMultiContent: []schema.MessageInputPart{
					{Type: schema.ChatMessagePartTypeImageURL, Image: &schema.MessageInputImage{
						MessagePartCommon: schema.MessagePartCommon{Base64Data: &b64},
					}},
				},
			},
			want: "[image]",
		},
		{
			name: "nil message",
			msg:  nil,
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := toolResultTextContent(tt.msg); got != tt.want {
				t.Fatalf("toolResultTextContent() = %q, want %q", got, tt.want)
			}
		})
	}
}
