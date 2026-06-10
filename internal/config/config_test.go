package config

import (
	"os"
	"testing"
	"time"
)

func setEnv(key, val string) {
	os.Setenv(key, val)
}

func unsetEnv(key string) {
	os.Unsetenv(key)
}

func cleanup() {
	unsetEnv(EnvNotifyAfter)
	unsetEnv(EnvNotifyOnStart)
	unsetEnv(EnvNotifyToken)
	unsetEnv(EnvNotifyURI)
	unsetEnv(EnvSensorInterval)
	unsetEnv(EnvSensorURI)
	Reset()
}

func TestGet_Defaults(t *testing.T) {
	cleanup()
	setEnv(EnvNotifyToken, "test_token")
	setEnv(EnvNotifyURI, "http://example.com/notify")
	setEnv(EnvSensorURI, "http://example.com/sensor")
	defer cleanup()

	got, err := Get()
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	notifyAfter, _ := time.ParseDuration(DefaultNotifyAfter)
	if got.NotifyAfter != notifyAfter {
		t.Errorf("NotifyAfter = %v, want %v", got.NotifyAfter, notifyAfter)
	}
	if got.NotifyOnStart != false {
		t.Errorf("NotifyOnStart = %v, want false", got.NotifyOnStart)
	}
	sensorInterval, _ := time.ParseDuration(DefaultSensorInterval)
	if got.SensorInterval != sensorInterval {
		t.Errorf("SensorInterval = %v, want %v", got.SensorInterval, sensorInterval)
	}
}

func TestGet_CustomNotifyAfter(t *testing.T) {
	cleanup()
	setEnv(EnvNotifyAfter, "30m")
	setEnv(EnvNotifyToken, "test_token")
	setEnv(EnvNotifyURI, "http://example.com/notify")
	setEnv(EnvSensorURI, "http://example.com/sensor")
	defer cleanup()

	got, err := Get()
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.NotifyAfter != 30*time.Minute {
		t.Errorf("NotifyAfter = %v, want 30m", got.NotifyAfter)
	}
}

func TestGet_CustomSensorInterval(t *testing.T) {
	cleanup()
	setEnv(EnvSensorInterval, "10m")
	setEnv(EnvNotifyToken, "test_token")
	setEnv(EnvNotifyURI, "http://example.com/notify")
	setEnv(EnvSensorURI, "http://example.com/sensor")
	defer cleanup()

	got, err := Get()
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.SensorInterval != 10*time.Minute {
		t.Errorf("SensorInterval = %v, want 10m", got.SensorInterval)
	}
}

func TestGet_CustomNotifyOnStart(t *testing.T) {
	cleanup()
	setEnv(EnvNotifyOnStart, "true")
	setEnv(EnvNotifyToken, "test_token")
	setEnv(EnvNotifyURI, "http://example.com/notify")
	setEnv(EnvSensorURI, "http://example.com/sensor")
	defer cleanup()

	got, err := Get()
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if !got.NotifyOnStart {
		t.Errorf("NotifyOnStart = %v, want true", got.NotifyOnStart)
	}
}

func TestGet_ValidRequired(t *testing.T) {
	cleanup()
	setEnv(EnvNotifyToken, "test_token")
	setEnv(EnvNotifyURI, "http://example.com/notify")
	setEnv(EnvSensorURI, "http://example.com/sensor")
	defer cleanup()

	got, err := Get()
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.NotifyToken != "test_token" {
		t.Errorf("NotifyToken = %q, want %q", got.NotifyToken, "test_token")
	}
	if got.NotifyURI != "http://example.com/notify" {
		t.Errorf("NotifyURI = %q, want %q", got.NotifyURI, "http://example.com/notify")
	}
	if got.SensorURI != "http://example.com/sensor" {
		t.Errorf("SensorURI = %q, want %q", got.SensorURI, "http://example.com/sensor")
	}
}

func TestGet_MissingNotifyToken(t *testing.T) {
	cleanup()
	setEnv(EnvNotifyURI, "http://example.com/notify")
	setEnv(EnvSensorURI, "http://example.com/sensor")
	defer cleanup()

	_, err := Get()
	if err == nil {
		t.Fatal("Get() expected error for missing NOTIFY_TOKEN")
	}
}

func TestGet_MissingNotifyURI(t *testing.T) {
	cleanup()
	setEnv(EnvNotifyToken, "test_token")
	setEnv(EnvSensorURI, "http://example.com/sensor")
	defer cleanup()

	_, err := Get()
	if err == nil {
		t.Fatal("Get() expected error for missing NOTIFY_URI")
	}
}

func TestGet_MissingSensorURI(t *testing.T) {
	cleanup()
	setEnv(EnvNotifyToken, "test_token")
	setEnv(EnvNotifyURI, "http://example.com/notify")
	defer cleanup()

	_, err := Get()
	if err == nil {
		t.Fatal("Get() expected error for missing SENSOR_URI")
	}
}

func TestGet_InvalidNotifyAfter(t *testing.T) {
	cleanup()
	setEnv(EnvNotifyAfter, "not-a-duration")
	setEnv(EnvNotifyToken, "test_token")
	setEnv(EnvNotifyURI, "http://example.com/notify")
	setEnv(EnvSensorURI, "http://example.com/sensor")
	defer cleanup()

	_, err := Get()
	if err == nil {
		t.Fatal("Get() expected error for invalid NOTIFY_AFTER")
	}
}

func TestGet_InvalidSensorInterval(t *testing.T) {
	cleanup()
	setEnv(EnvSensorInterval, "not-a-duration")
	setEnv(EnvNotifyToken, "test_token")
	setEnv(EnvNotifyURI, "http://example.com/notify")
	setEnv(EnvSensorURI, "http://example.com/sensor")
	defer cleanup()

	_, err := Get()
	if err == nil {
		t.Fatal("Get() expected error for invalid SENSOR_INTERVAL")
	}
}

func TestMustGet(t *testing.T) {
	cleanup()
	setEnv(EnvNotifyToken, "test_token")
	setEnv(EnvNotifyURI, "http://example.com/notify")
	setEnv(EnvSensorURI, "http://example.com/sensor")
	defer cleanup()

	got := MustGet()
	if got == nil {
		t.Fatal("MustGet() returned nil")
	}
}

func TestSingleton(t *testing.T) {
	cleanup()
	setEnv(EnvNotifyToken, "test_token")
	setEnv(EnvNotifyURI, "http://example.com/notify")
	setEnv(EnvSensorURI, "http://example.com/sensor")
	defer cleanup()

	got1, _ := Get()
	got2, _ := Get()
	if got1 != got2 {
		t.Error("Get() returned different instances on subsequent calls")
	}
}

func TestReset(t *testing.T) {
	cleanup()
	setEnv(EnvNotifyToken, "test_token")
	setEnv(EnvNotifyURI, "http://example.com/notify")
	setEnv(EnvSensorURI, "http://example.com/sensor")
	defer cleanup()

	got1, _ := Get()
	Reset()
	got2, _ := Get()
	if got1 == got2 {
		t.Error("Reset() did not clear singleton state")
	}
}
