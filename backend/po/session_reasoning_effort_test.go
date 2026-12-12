package po

import (
	"reflect"
	"strings"
	"testing"
)

// TestSessionRecordsReasoningEffort 回归：思考强度必须落到 session 的
// reasoning_effort 列，否则刷新/重开历史会话时前端只能回退默认值（high）。
func TestSessionRecordsReasoningEffort(t *testing.T) {
	field, ok := reflect.TypeOf(Session{}).FieldByName("ReasoningEffort")
	if !ok {
		t.Fatal("Session has no ReasoningEffort field; per-session reasoning effort is not persisted")
	}
	if field.Type.Kind() != reflect.String {
		t.Fatalf("ReasoningEffort type = %s, want string", field.Type)
	}
	if tag := field.Tag.Get("gorm"); !strings.Contains(tag, "column:reasoning_effort") {
		t.Fatalf("ReasoningEffort gorm tag = %q, want column:reasoning_effort", tag)
	}
}
