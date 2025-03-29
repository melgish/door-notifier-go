package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func Test_getDuration(t *testing.T) {
	const thirtyMinutes = 30 * time.Minute
	os.Setenv("GOOD_DURATION", "2h")
	defer os.Unsetenv("GOOD_DURATION")
	os.Setenv("BAD_DURATION", "hello nurse")
	defer os.Unsetenv("BAD_DURATION")

	duration, err := getDuration("GOOD_DURATION", thirtyMinutes)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if duration != 2*time.Hour {
		t.Fatalf("Expected 2h, got %v", duration)
	}

	duration, err = getDuration("NON_EXISTENT", thirtyMinutes)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if duration != thirtyMinutes {
		t.Fatalf("Expected 1h, got %v", duration)
	}

	duration, err = getDuration("BAD_DURATION", thirtyMinutes)
	if err == nil {
		t.Fatal("Expected error, got no error")
	}
	if duration != 0 {
		t.Fatalf("Expected 0, got %v", duration)
	}
}

func Test_loadSettings(t *testing.T) {
	os.Setenv(EnvNotifyAfter, "30m")
	os.Setenv(EnvNotifyOnStart, "true")
	os.Setenv(EnvNotifyToken, "test_token")
	os.Setenv(EnvNotifyURI, "http://example.com/notify")
	os.Setenv(EnvSensorInterval, "10m")
	os.Setenv(EnvSensorURI, "http://example.com/sensor")
	defer os.Clearenv()

	settings, err := loadSettings()

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if settings.NotifyAfter != 30*time.Minute {
		t.Fatalf("Expected 30m, got %v", settings.NotifyAfter)
	}
	if !settings.NotifyOnStart {
		t.Fatalf("Expected true, got %v", settings.NotifyOnStart)
	}
	if settings.NotifyToken != "test_token" {
		t.Fatalf("Expected test_token, got %v", settings.NotifyToken)
	}
	if settings.NotifyURI != "http://example.com/notify" {
		t.Fatalf("Expected http://example.com/notify, got %v", settings.NotifyURI)
	}
	if settings.SensorInterval != 10*time.Minute {
		t.Fatalf("Expected 10m, got %v", settings.SensorInterval)
	}
	if settings.SensorURI != "http://example.com/sensor" {
		t.Fatalf("Expected http://example.com/sensor, got %v", settings.SensorURI)
	}
}

func Test_readSensor(t *testing.T) {
	fail := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if fail {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		w.Write([]byte(StatusOpen))
	}))
	defer server.Close()

	client := &http.Client{}
	status, err := readSensor(server.URL, client)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if status != StatusOpen {
		t.Fatalf("Expected %s, got %s", StatusOpen, status)
	}

	fail = true
	status, err = readSensor(server.URL, client)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	// Check if the status is set to UNKNOWN on error
	if status != StatusUnknown {
		t.Fatalf("Expected %s, got %s", StatusUnknown, status)
	}
}

func Test_sendMessage(t *testing.T) {
	var receivedMessage string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Simulate token check
		if r.Header.Get("Authorization") != "Bearer test_token" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		body, _ := io.ReadAll(r.Body)
		receivedMessage = string(body)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := &http.Client{}
	err := sendMessage(StatusOpen, server.URL, "test_token", client)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	expectedMessage := "Garage door status: " + StatusOpen
	if receivedMessage != expectedMessage {
		t.Fatalf("Expected %s, got %s", expectedMessage, receivedMessage)
	}

	err = sendMessage(StatusClosed, server.URL, "wrong_token", client)
	if err == nil {
		t.Fatalf("Expected error, got no error")
	}
}
