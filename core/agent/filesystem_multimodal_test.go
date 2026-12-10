package agent

import (
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"goraven/backend/repository"
	localsandbox "goraven/core/sandbox/local"

	"github.com/cloudwego/eino/adk"
	einotool "github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

// TestRegisterLocalFileSystem_MultiModalReadFile verifies that the filesystem
// middleware registered by RegisterLocalFileSystem exposes a multimodal
// read_file tool: reading an image file must return an image part
// (ToolResult) instead of plain text.
func TestRegisterLocalFileSystem_MultiModalReadFile(t *testing.T) {
	ctx := context.Background()
	tmpDir := t.TempDir()

	if err := os.MkdirAll(filepath.Join(tmpDir, "skills"), 0o755); err != nil {
		t.Fatalf("mkdir skills: %v", err)
	}

	// 生成一张真实的 PNG 图片到沙盒工作区
	pngPath := filepath.Join(tmpDir, "test.png")
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			img.Set(x, y, color.RGBA{R: 255, G: 0, B: 0, A: 255})
		}
	}
	f, err := os.Create(pngPath)
	if err != nil {
		t.Fatalf("create png: %v", err)
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	f.Close()

	sb := &localsandbox.LocalSandbox{Workspace: tmpDir}
	sysCfg := &repository.SystemConfig{ShellTimeoutMinutes: 1}
	base := NewBaseAgent("test_agent", "test", "test", &mockChatModel{response: "ok"}, sysCfg, sb)

	if err := base.RegisterLocalFileSystem(); err != nil {
		t.Fatalf("RegisterLocalFileSystem: %v", err)
	}

	// 与 ADK 的 applyBeforeAgent 相同，依次调用各 handler 的 BeforeAgent 收集中间件工具
	runCtx := &adk.ChatModelAgentContext{}
	for _, h := range base.conf.Handlers {
		if _, runCtx, err = h.BeforeAgent(ctx, runCtx); err != nil {
			t.Fatalf("BeforeAgent: %v", err)
		}
	}

	var readFileTool einotool.BaseTool
	for _, tool := range runCtx.Tools {
		info, err := tool.Info(ctx)
		if err != nil {
			continue
		}
		if info.Name == "read_file" {
			readFileTool = tool
			break
		}
	}
	if readFileTool == nil {
		t.Fatalf("read_file tool not found in middleware tools")
	}

	enhancedTool, ok := readFileTool.(einotool.EnhancedInvokableTool)
	if !ok {
		t.Fatalf("read_file tool is %T, want EnhancedInvokableTool (UseMultiModalRead must be enabled)", readFileTool)
	}

	argsJSON, err := json.Marshal(map[string]string{"file_path": pngPath})
	if err != nil {
		t.Fatalf("marshal args: %v", err)
	}
	result, err := enhancedTool.InvokableRun(ctx, &schema.ToolArgument{Text: string(argsJSON)})
	if err != nil {
		t.Fatalf("read_file invoke: %v", err)
	}

	foundImage := false
	for _, part := range result.Parts {
		if part.Type == schema.ToolPartTypeImage && part.Image != nil &&
			part.Image.Base64Data != nil && *part.Image.Base64Data != "" {
			if part.Image.MIMEType != "image/png" {
				t.Fatalf("image part MIMEType = %q, want image/png", part.Image.MIMEType)
			}
			foundImage = true
		}
	}
	if !foundImage {
		t.Fatalf("read_file result has no image part: %+v", result.Parts)
	}

	// 文本文件仍应以文本部件返回（行为不变）
	txtPath := filepath.Join(tmpDir, "note.txt")
	if err := os.WriteFile(txtPath, []byte("hello multimodal"), 0o644); err != nil {
		t.Fatalf("write txt: %v", err)
	}
	txtArgsJSON, err := json.Marshal(map[string]string{"file_path": txtPath})
	if err != nil {
		t.Fatalf("marshal txt args: %v", err)
	}
	txtResult, err := enhancedTool.InvokableRun(ctx, &schema.ToolArgument{Text: string(txtArgsJSON)})
	if err != nil {
		t.Fatalf("read_file txt invoke: %v", err)
	}
	foundText := false
	for _, part := range txtResult.Parts {
		if part.Type == schema.ToolPartTypeText && part.Text != "" {
			foundText = true
		}
		if part.Type == schema.ToolPartTypeImage {
			t.Fatalf("txt read_file returned unexpected image part: %+v", part)
		}
	}
	if !foundText {
		t.Fatalf("txt read_file result has no text part: %+v", txtResult.Parts)
	}
}
