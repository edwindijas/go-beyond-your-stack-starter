package apperrors

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWriteErrorData(t *testing.T) {
	t.Run("New writes null data", func(t *testing.T) {
		rec := httptest.NewRecorder()
		WriteError(rec, New(http.StatusNotFound, "missing", nil))
		var raw map[string]json.RawMessage
		if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
			t.Fatal(err)
		}
		if string(raw["data"]) != "null" {
			t.Fatalf("data = %s, want null", raw["data"])
		}
	})
	t.Run("NewWithData writes its data", func(t *testing.T) {
		rec := httptest.NewRecorder()
		WriteError(rec, NewWithData(http.StatusForbidden, "locked", map[string]int{"current_task_id": 7}, nil))
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d", rec.Code)
		}
		var env struct {
			Data struct {
				ID int `json:"current_task_id"`
			} `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
			t.Fatal(err)
		}
		if env.Data.ID != 7 {
			t.Fatalf("current_task_id = %d, want 7", env.Data.ID)
		}
	})
}
