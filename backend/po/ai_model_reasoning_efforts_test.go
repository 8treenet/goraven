package po

import (
	"reflect"
	"strings"
	"testing"
)

// TestAIModelRecordsReasoningEfforts 回归：模型可选推理档位必须落到 ai_model 的
// reasoning_efforts 列，管理端配置与前端 picker 范围均由该列驱动；
// 空值表示历史模型未配置，读取时按全五档兼容。
func TestAIModelRecordsReasoningEfforts(t *testing.T) {
	field, ok := reflect.TypeOf(AIModel{}).FieldByName("ReasoningEfforts")
	if !ok {
		t.Fatal("AIModel has no ReasoningEfforts field; per-model reasoning tiers are not persisted")
	}
	if field.Type.Kind() != reflect.String {
		t.Fatalf("ReasoningEfforts type = %s, want string", field.Type)
	}
	if tag := field.Tag.Get("gorm"); !strings.Contains(tag, "column:reasoning_efforts") {
		t.Fatalf("ReasoningEfforts gorm tag = %q, want column:reasoning_efforts", tag)
	}
}
