package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func Test_getDuration_WhenDefault(t *testing.T) {
	defaultDuration := 1 * time.Hour

	duration, err := getDuration("DURATION", defaultDuration)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if duration != defaultDuration {
		t.Fatalf("Expected 0, got %v", duration)
	}
}

func Test_getDuration_WhenInvalid(t *testing.T) {
	os.Setenv("DURATION", "my little pony")
	defer os.Clearenv()
	defaultDuration := 1 * time.Hour

	duration, err := getDuration("DURATION", defaultDuration)

	if err == nil {
		t.Fatal("Expected error, got no error")
	}
	if duration != 0 {
		t.Fatalf("Expected 0, got %v", duration)
	}
}

func Test_getDuration_WhenValid(t *testing.T) {
	os.Setenv("DURATION", "2h")
	defer os.Clearenv()

	duration, err := getDuration("DURATION", 1*time.Hour)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if duration != 2*time.Hour {
		t.Fatalf("Expected 2h, got %v", duration)
	}
}

func Test_loadSettings_WhenInvalid(t *testing.T) {
	// Ignore container environment for this test
	os.Setenv(EnvNotifyAfter, "not_a_duration")
	os.Setenv(EnvNotifyToken, "")
	os.Setenv(EnvNotifyURI, "")
	os.Setenv(EnvSensorInterval, "not_a_duration")
	os.Setenv(EnvSensorURI, "")
	defer os.Clearenv()

	_, err := loadSettings()

	if err == nil {
		t.Fatal("Expected error, got no error")
	}
}

func Test_loadSettings_WhenValid(t *testing.T) {
	// Ignore container environment for this test
	os.Clearenv()
	os.Setenv(EnvNotifyToken, "test_token")
	os.Setenv(EnvNotifyURI, "http://example.com/notify")
	os.Setenv(EnvSensorURI, "http://example.com/sensor")
	defer os.Clearenv()

	settings, err := loadSettings()

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if settings.NotifyAfter != DefaultNotifyAfter {
		t.Fatalf("Expected %v, got %v", DefaultNotifyAfter, settings.NotifyAfter)
	}
	if settings.NotifyOnStart {
		t.Fatalf("Expected false, got %v", settings.NotifyOnStart)
	}
	if settings.NotifyToken != "test_token" {
		t.Fatalf("Expected test_token, got %v", settings.NotifyToken)
	}
	if settings.NotifyURI != "http://example.com/notify" {
		t.Fatalf("Expected http://example.com/notify, got %v", settings.NotifyURI)
	}
	if settings.SensorInterval != DefaultSensorInterval {
		t.Fatalf("Expected %v, got %v", DefaultSensorInterval, settings.SensorInterval)
	}
	if settings.SensorURI != "http://example.com/sensor" {
		t.Fatalf("Expected http://example.com/sensor, got %v", settings.SensorURI)
	}
}

func Test_readSensor_When200Ok(t *testing.T) {
	client := &http.Client{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(StatusOpen))
	}))
	defer server.Close()

	status, err := readSensor(server.URL, client)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if status != StatusOpen {
		t.Fatalf("Expected %s, got %s", StatusOpen, status)
	}
}

func Test_readSensor_When500Error(t *testing.T) {
	client := &http.Client{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}))
	defer server.Close()

	status, err := readSensor(server.URL, client)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if status != StatusUnknown {
		t.Fatalf("Expected empty status, got %s", status)
	}
}

func Test_sendMessage_When200Ok(t *testing.T) {
	body := ""
	client := &http.Client{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bytes, _ := io.ReadAll(r.Body)
		body = string(bytes)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		// Simulate JSON response from NTFY
		json.NewEncoder(w).Encode(map[string]any{
			"id":      "oicu812",
			"time":    1743119709,
			"expires": 1743119709,
			"event":   "message",
			"topic":   "test-topic",
			"message": body,
		})
	}))
	defer server.Close()

	err := sendMessage(StatusOpen, server.URL, "test_token", client)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	expectedMessage := "Garage door status: " + StatusOpen
	if body != expectedMessage {
		t.Fatalf("Expected %s, got %s", expectedMessage, body)
	}
}

func Test_sendMessage_When401Error(t *testing.T) {
	client := &http.Client{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
	}))
	defer server.Close()

	err := sendMessage(StatusOpen, server.URL, "test_token", client)

	if err == nil {
		t.Fatal("Expected error, got no error")
	}
}
