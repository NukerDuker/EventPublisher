package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"petproject.ru/actionPublisher/models"
)

type mockEventService struct {
	saveErr  error
	received models.EventMessageRequest
}

func (m *mockEventService) SaveToInboxDb(msg models.EventMessageRequest) error {
	m.received = msg
	return m.saveErr
}

func makeRequest(t *testing.T, method, url string, body any) (*httptest.ResponseRecorder, *http.Request) {
	t.Helper()
	var r io.Reader
	switch v := body.(type) {
	case nil:
	case string:
		r = bytes.NewBufferString(v)
	default:
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatalf("failed to marshal request body: %v", err)
		}
		r = bytes.NewBuffer(b)
	}
	req := httptest.NewRequest(method, url, r)
	if r != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	return rec, req
}

func TestEventHandler_Handle_OK(t *testing.T) {
	m := &mockEventService{}
	h := NewEventHandler(m)

	payload := models.EventMessageRequest{MessageText: "Some message"}
	rec, req := makeRequest(t, http.MethodPost, "/registerEvent", payload)

	h.Handle(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var resp SuccessResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp.Status != "ok" || resp.Message != "Message registered successfully" {
		t.Errorf("unexpected response: %+v", resp)
	}
	if m.received.MessageText != payload.MessageText {
		t.Errorf("service received wrong payload: %+v", m.received)
	}
}

func TestEventHandler_Handle_MethodNotAllowed(t *testing.T) {
	m := &mockEventService{}
	h := NewEventHandler(m)

	rec, req := makeRequest(t, http.MethodGet, "/registerEvent", nil)
	h.Handle(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status 405, got %d", rec.Code)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("Only POST method allowed")) {
		t.Errorf("expected method error message, got: %s", rec.Body.String())
	}
}

func TestEventHandler_Handle_InvalidJSON(t *testing.T) {
	m := &mockEventService{}
	h := NewEventHandler(m)

	// Невалидный JSON
	rec, req := makeRequest(t, http.MethodPost, "/registerEvent", "{broken-json}")
	h.Handle(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("Invalid JSON")) {
		t.Errorf("expected invalid json message, got: %s", rec.Body.String())
	}
}

func TestEventHandler_Handle_ServiceError(t *testing.T) {
	m := &mockEventService{saveErr: errors.New("db down")}
	h := NewEventHandler(m)

	payload := models.EventMessageRequest{MessageText: "Some message"}
	rec, req := makeRequest(t, http.MethodPost, "/registerEvent", payload)

	h.Handle(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("BD operation failed")) {
		t.Errorf("expected db failure message, got: %s", rec.Body.String())
	}
}
