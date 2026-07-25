package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthz(t *testing.T) {
	server := NewServer(nil)
	handler := server.Routes()

	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusOK,
			response.Code,
		)
	}

	expectedBody := "ok"
	actualBody := response.Body.String()

	if actualBody != expectedBody {
		t.Errorf(
			"expected response body %q, got %q",
			expectedBody,
			actualBody,
		)
	}
}

func TestReadingsRejectsGetRequest(t *testing.T) {
	server := NewServer(nil)
	handler := server.Routes()

	request := httptest.NewRequest(http.MethodGet, "/readings", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusMethodNotAllowed,
			response.Code,
		)
	}

	expectedAllowHeader := http.MethodPost
	actualAllowHeader := response.Header().Get("Allow")

	if actualAllowHeader != expectedAllowHeader {
		t.Errorf(
			"expected Allow header %q, got %q",
			expectedAllowHeader,
			actualAllowHeader,
		)
	}

	expectedBody := "method not allowed\n"
	actualBody := response.Body.String()

	if actualBody != expectedBody {
		t.Errorf(
			"expected body %q, got %q",
			expectedBody,
			actualBody,
		)
	}
}

func TestCreateReadingValidatesDeviceID(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    string
		expectedStatus int
		expectedBody   string
	}{
		{
			name: "missing device ID",
			requestBody: `{
				"temperature_c": 72.5,
				"pressure_kpa": 101.3,
				"rpm": 1450,
				"vibration": 1.2
			}`,
			expectedStatus: http.StatusBadRequest,
			expectedBody:   "device_id is required\n",
		},
		{
			name: "empty device ID",
			requestBody: `{
				"device_id": "",
				"temperature_c": 72.5
			}`,
			expectedStatus: http.StatusBadRequest,
			expectedBody:   "device_id is required\n",
		},
		{
			name: "whitespace-only device ID",
			requestBody: `{
				"device_id": "   ",
				"temperature_c": 72.5
			}`,
			expectedStatus: http.StatusBadRequest,
			expectedBody:   "device_id is required\n",
		},
		{
			name: "invalid device ID format",
			requestBody: `{
				"device_id": "not-a-uuid",
				"temperature_c": 72.5
			}`,
			expectedStatus: http.StatusBadRequest,
			expectedBody:   "Invalid device_id format\n",
		},
	}

	server := NewServer(nil)
	handler := server.Routes()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(
				http.MethodPost,
				"/readings",
				strings.NewReader(tt.requestBody),
			)
			request.Header.Set("Content-Type", "application/json")

			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			if response.Code != tt.expectedStatus {
				t.Fatalf(
					"expected status %d, got %d",
					tt.expectedStatus,
					response.Code,
				)
			}

			actualBody := response.Body.String()

			if actualBody != tt.expectedBody {
				t.Errorf(
					"expected body %q, got %q",
					tt.expectedBody,
					actualBody,
				)
			}
		})
	}
}

func TestCreateReadingRejectsInvalidJSON(t *testing.T) {
	tests := []struct {
		name        string
		requestBody string
	}{
		{
			name:        "empty request body",
			requestBody: "",
		},
		{
			name:        "incomplete JSON object",
			requestBody: `{"device_id":`,
		},
		{
			name:        "missing comma between fields",
			requestBody: `{"device_id":"123" "temperature_c":72.5}`,
		},
		{
			name:        "invalid JSON value",
			requestBody: `{"device_id": invalid}`,
		},
	}

	server := NewServer(nil)
	handler := server.Routes()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(
				http.MethodPost,
				"/readings",
				strings.NewReader(tt.requestBody),
			)
			request.Header.Set("Content-Type", "application/json")

			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			if response.Code != http.StatusBadRequest {
				t.Fatalf(
					"expected status %d, got %d",
					http.StatusBadRequest,
					response.Code,
				)
			}

			expectedBody := "Invalid request body\n"
			actualBody := response.Body.String()

			if actualBody != expectedBody {
				t.Errorf(
					"expected body %q, got %q",
					expectedBody,
					actualBody,
				)
			}
		})
	}
}
