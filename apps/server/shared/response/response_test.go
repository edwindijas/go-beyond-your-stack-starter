package response

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"testing"
)

// orderRecorder is an http.ResponseWriter that records the order of calls and
// the Content-Type header value visible at the moment WriteHeader is called.
type orderRecorder struct {
	header            http.Header
	calls             []string
	status            int
	contentTypeAtSend string
	body              bytes.Buffer
}

func newOrderRecorder() *orderRecorder {
	return &orderRecorder{header: http.Header{}}
}

func (o *orderRecorder) Header() http.Header { return o.header }

func (o *orderRecorder) WriteHeader(code int) {
	o.calls = append(o.calls, "WriteHeader")
	o.status = code
	o.contentTypeAtSend = o.header.Get("Content-Type")
}

func (o *orderRecorder) Write(b []byte) (int, error) {
	if len(o.calls) == 0 || o.calls[len(o.calls)-1] != "Write" {
		o.calls = append(o.calls, "Write")
	}
	return o.body.Write(b)
}

// captureLogOutput redirects the standard logger into a buffer for the test.
func captureLogOutput(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prevWriter, prevFlags := log.Writer(), log.Flags()
	log.SetOutput(&buf)
	t.Cleanup(func() {
		log.SetOutput(prevWriter)
		log.SetFlags(prevFlags)
	})
	return &buf
}

func TestWrite_SetsContentTypeBeforeStatusCode(t *testing.T) {
	rec := newOrderRecorder()

	Write(rec, http.StatusCreated, true, "created", map[string]string{"id": "1"})

	if len(rec.calls) < 2 || rec.calls[0] != "WriteHeader" || rec.calls[1] != "Write" {
		t.Fatalf("unexpected call order: %v", rec.calls)
	}
	const want = "application/json; charset=utf-8"
	if rec.contentTypeAtSend != want {
		t.Errorf("Content-Type at WriteHeader time = %q, want %q", rec.contentTypeAtSend, want)
	}
	if rec.status != http.StatusCreated {
		t.Errorf("status = %d, want %d", rec.status, http.StatusCreated)
	}
}

func TestWrite_NilDataEncodesAsJSONNull(t *testing.T) {
	rec := newOrderRecorder()

	Write(rec, http.StatusOK, true, "ok", nil)

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(rec.body.Bytes(), &raw); err != nil {
		t.Fatalf("body is not valid JSON: %v (%q)", err, rec.body.String())
	}
	data, present := raw["data"]
	if !present {
		t.Fatalf("data field missing from body %q", rec.body.String())
	}
	if string(data) != "null" {
		t.Errorf("data = %s, want null", data)
	}
}

func TestWrite_UnserialisableDataLogsFailure(t *testing.T) {
	logs := captureLogOutput(t)
	rec := newOrderRecorder()

	// Channels cannot be encoded as JSON.
	Write(rec, http.StatusOK, true, "ok", make(chan int))

	if !strings.Contains(logs.String(), "failed to encode") {
		t.Errorf("expected encoding failure to be logged, got %q", logs.String())
	}
	if rec.status != http.StatusOK {
		t.Errorf("status = %d, want %d (already sent before encoding)", rec.status, http.StatusOK)
	}
}

func TestWrite_SerialisableDataDoesNotLog(t *testing.T) {
	logs := captureLogOutput(t)

	Write(newOrderRecorder(), http.StatusOK, true, "ok", map[string]string{"a": "b"})

	if logs.Len() != 0 {
		t.Errorf("expected no log output, got %q", logs.String())
	}
}
