package po

import (
	"reflect"
	"strings"
	"testing"
)

// TestAutomationTaskRecordsReasoningEffort 回归：自动化任务的思考强度必须
// 落到 reasoning_effort 列，执行时据此建模；缺失时只能回退默认值。
func TestAutomationTaskRecordsReasoningEffort(t *testing.T) {
	field, ok := reflect.TypeOf(AutomationTask{}).FieldByName("ReasoningEffort")
	if !ok {
		t.Fatal("AutomationTask has no ReasoningEffort field; per-task reasoning effort is not persisted")
	}
	if field.Type.Kind() != reflect.String {
		t.Fatalf("ReasoningEffort type = %s, want string", field.Type)
	}
	if tag := field.Tag.Get("gorm"); !strings.Contains(tag, "column:reasoning_effort") {
		t.Fatalf("ReasoningEffort gorm tag = %q, want column:reasoning_effort", tag)
	}
}
