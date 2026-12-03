package agent

import (
	"encoding/json"
	"testing"
)

// Regresi: skema parameters tiap tool harus memuat "required" sebagai array,
// bukan null. Sebelum perbaikan, objSchema tanpa argumen required menghasilkan
// "required": null, yang ditolak validator skema upstream agnes
// (HTTP 400 "None is not of type 'array'") sehingga SEMUA chat agent gagal
// dan noir-web menjawab "Maaf, otaknya lagi error".
func TestToolSchemasRequiredIsArray(t *testing.T) {
	for _, tool := range DefaultTools([]string{"noir-brain"}) {
		raw, err := json.Marshal(tool.Parameters)
		if err != nil {
			t.Fatalf("tool %s: marshal: %v", tool.Name, err)
		}
		var schema map[string]any
		if err := json.Unmarshal(raw, &schema); err != nil {
			t.Fatalf("tool %s: unmarshal: %v", tool.Name, err)
		}
		req, ok := schema["required"]
		if !ok {
			t.Errorf("tool %s: tidak ada kunci required", tool.Name)
			continue
		}
		if _, isArr := req.([]any); !isArr {
			t.Errorf("tool %s: required = %v (%T), harus array", tool.Name, req, req)
		}
	}
}
