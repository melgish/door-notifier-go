package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"door-notifier/internal/config"
)

func setEnv(key, val string) {
	os.Setenv(key, val)
}

func unsetEnv(key string) {
	os.Unsetenv(key)
}

func cleanup() {
	unsetEnv(config.EnvNotifyAfter)
	unsetEnv(config.EnvNotifyOnStart)
	unsetEnv(config.EnvNotifyToken)
	unsetEnv(config.EnvNotifyURI)
	unsetEnv(config.EnvSensorInterval)
	unsetEnv(config.EnvSensorURI)
	config.Reset()
}

func Test_loadSettings(t *testing.T) {
	setEnv(config.EnvNotifyAfter, "30m")
	setEnv(config.EnvNotifyOnStart, "true")
	setEnv(config.EnvNotifyToken, "test_token")
	setEnv(config.EnvNotifyURI, "http://example.com/notify")
	setEnv(config.EnvSensorInterval, "10m")
	setEnv(config.EnvSensorURI, "http://example.com/sensor")
	defer cleanup()

	settings := config.MustGet()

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
