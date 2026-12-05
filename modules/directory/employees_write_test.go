package directory

import (
	"encoding/json"
	"testing"
)

func TestEmployeePatchPreservesExplicitClear(t *testing.T) {
	var in EmployeeInput
	if err := json.Unmarshal([]byte(`{"department_id":null}`), &in); err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(in)
	if err != nil || string(encoded) != `{"department_id":null}` {
		t.Fatal("clearing a department must leave all omitted fields untouched")
	}
}
