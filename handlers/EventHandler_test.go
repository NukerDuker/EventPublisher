package handlers

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"petproject.ru/actionPublisher/models"
)

type fakeEventService struct{}

func TestRegisterMessageEventHandler_positive(t *testing.T) {
	tests := []struct {
		testName     string
		requestBody  models.EventMessageRequest
		responseBody SuccessResponse
		statusCode   int
	}{
		{
			requestBody:  models.EventMessageRequest{MessageText: "Some message"},
			responseBody: SuccessResponse{Status: "ok", Message: "Message registered successfully"},
			statusCode:   200,
		},
	}
	for _, tc := range tests {
		t.Run(tc.testName, func(t *testing.T) {
			var reqBody bytes.Reader
			switch v := tc.requestBody.(type) {
			case string:
				reqBody = bytes.NewReader([]byte[v])
			default:
				reqbody, err := json.Marshal(v)
				if err != nil {
					t.Fatal("Failed to marshall request body with error: %v", err)
				}
			}
		})
	}
	req := httptest.NewRequest(http.MethodPost, "/registerEvent")
}
