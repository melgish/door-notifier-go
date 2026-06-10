package notify

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSend_Open(t *testing.T) {
	var receivedMessage string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test_token" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		body, _ := io.ReadAll(r.Body)
		receivedMessage = string(body)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	notifier := &Notifier{URI: server.URL, Token: "test_token"}
	client := &http.Client{}

	err := notifier.Send("OPEN", client)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	expectedMessage := "Garage door status: OPEN"
	if receivedMessage != expectedMessage {
		t.Errorf("Expected message %q, got %q", expectedMessage, receivedMessage)
	}
}

func TestSend_Closed(t *testing.T) {
	var receivedMessage string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		receivedMessage = string(body)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	notifier := &Notifier{URI: server.URL, Token: "test_token"}
	client := &http.Client{}

	err := notifier.Send("CLOSED", client)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	expectedMessage := "Garage door status: CLOSED"
	if receivedMessage != expectedMessage {
		t.Errorf("Expected message %q, got %q", expectedMessage, receivedMessage)
	}
}

func TestSend_WrongToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test_token" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	notifier := &Notifier{URI: server.URL, Token: "wrong_token"}
	client := &http.Client{}

	err := notifier.Send("OPEN", client)
	if err == nil {
		t.Fatal("Expected error for wrong token, got nil")
	}
}

func TestSend_HTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}))
	defer server.Close()

	notifier := &Notifier{URI: server.URL, Token: "test_token"}
	client := &http.Client{}

	err := notifier.Send("OPEN", client)
	if err == nil {
		t.Fatal("Expected error for HTTP error, got nil")
	}
}
