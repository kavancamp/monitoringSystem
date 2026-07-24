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

func TestCreateReadingRequiresDeviceID(t *testing.T) {
	server := NewServer(nil)
	handler := server.Routes()

	requestBody := `{
		"temperature_c": 72.5,
		"pressure_kpa": 101.3,
		"rpm": 1450,
		"vibration": 1.2
	}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/readings",
		strings.NewReader(requestBody),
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

	expectedBody := "device_id is required\n"
	actualBody := response.Body.String()

	if actualBody != expectedBody {
		t.Errorf(
			"expected body %q, got %q",
			expectedBody,
			actualBody,
		)
	}
}
