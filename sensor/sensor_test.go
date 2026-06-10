package sensor

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRead_Open(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(StatusOpen))
	}))
	defer server.Close()

	s := &Sensor{URI: server.URL}
	client := &http.Client{}

	status, err := s.Read(client)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if status != StatusOpen {
		t.Fatalf("Expected %s, got %s", StatusOpen, status)
	}
}

func TestRead_Closed(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(StatusClosed))
	}))
	defer server.Close()

	s := &Sensor{URI: server.URL}
	client := &http.Client{}

	status, err := s.Read(client)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if status != StatusClosed {
		t.Fatalf("Expected %s, got %s", StatusClosed, status)
	}
}

func TestRead_InvalidResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("INVALID"))
	}))
	defer server.Close()

	s := &Sensor{URI: server.URL}
	client := &http.Client{}

	status, err := s.Read(client)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if status != StatusUnknown {
		t.Fatalf("Expected %s, got %s", StatusUnknown, status)
	}
}

func TestRead_HTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
	}))
	server.Close()

	s := &Sensor{URI: server.URL}
	client := &http.Client{}

	status, err := s.Read(client)
	if err == nil {
		t.Fatal("Expected error, got nil")
	}
	if status != StatusUnknown {
		t.Fatalf("Expected %s, got %s", StatusUnknown, status)
	}
}
