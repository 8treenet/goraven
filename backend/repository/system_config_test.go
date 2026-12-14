package repository

import (
	"testing"

	"goraven/backend/po"
	"goraven/backend/repository/seed"
)

// TestNewDefaultSystemConfigDocParseEnabled 文档解析工具开关默认开启，
// 与现有行为一致（启用时注入 goraven_doc_parse）。
func TestNewDefaultSystemConfigDocParseEnabled(t *testing.T) {
	cfg := NewDefaultSystemConfig()
	if !cfg.DocParseEnabled {
		t.Fatal("DocParseEnabled default = false, want true")
	}
}

// TestSeedSystemSettingsDocParseEnabledDefault 种子数据应包含
// tools.doc_parse_enabled 且默认 true，已有数据库在启动时会被补齐。
func TestSeedSystemSettingsDocParseEnabledDefault(t *testing.T) {
	for _, s := range seed.SystemSettings {
		if s.Key == "tools.doc_parse_enabled" {
			if s.Value != "true" {
				t.Fatalf("seed tools.doc_parse_enabled value = %q, want \"true\"", s.Value)
			}
			if s.ValueType != po.ValueTypeBool {
				t.Fatalf("seed tools.doc_parse_enabled valueType = %q, want %q", s.ValueType, po.ValueTypeBool)
			}
			if s.GroupName != "tools" {
				t.Fatalf("seed tools.doc_parse_enabled group = %q, want \"tools\"", s.GroupName)
			}
			return
		}
	}
	t.Fatal("seed SystemSettings missing tools.doc_parse_enabled")
}

// TestSeedSystemSettingsNoOCRKey OCR 解析不再使用，种子数据不应再包含
// knowledge.enable_ocr。
func TestSeedSystemSettingsNoOCRKey(t *testing.T) {
	for _, s := range seed.SystemSettings {
		if s.Key == "knowledge.enable_ocr" {
			t.Fatal("seed SystemSettings still contains knowledge.enable_ocr")
		}
	}
}
