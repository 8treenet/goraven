package service

import (
	"testing"

	"goraven/backend/po"
)

// TestSettingRegistryDocParseEnabled 管理后台设置注册表应包含
// tools.doc_parse_enabled（bool 开关、默认 true、switch 控件），
// 用户可在系统设置里开启/关闭文档解析工具。
func TestSettingRegistryDocParseEnabled(t *testing.T) {
	meta, ok := metaMap["tools.doc_parse_enabled"]
	if !ok {
		t.Fatal("settingRegistry missing tools.doc_parse_enabled")
	}
	if meta.valueType != po.ValueTypeBool {
		t.Fatalf("valueType = %q, want %q", meta.valueType, po.ValueTypeBool)
	}
	if meta.defaultValue != "true" {
		t.Fatalf("defaultValue = %q, want \"true\"", meta.defaultValue)
	}
	if meta.inputType != "switch" {
		t.Fatalf("inputType = %q, want \"switch\"", meta.inputType)
	}
	if meta.groupName != "tools" {
		t.Fatalf("groupName = %q, want \"tools\"", meta.groupName)
	}
}
