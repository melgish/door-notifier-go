package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
	_ "time/tzdata"
)

const (
	DefaultNotifyAfter    = 1 * time.Hour
	DefaultSensorInterval = 5 * time.Minute

	EnvNotifyAfter    = "NOTIFY_AFTER"
	EnvNotifyOnStart  = "NOTIFY_ON_START"
	EnvNotifyToken    = "NOTIFY_TOKEN"
	EnvNotifyURI      = "NOTIFY_URI"
	EnvSensorInterval = "SENSOR_INTERVAL"
	EnvSensorURI      = "SENSOR_URI"

	StatusClosed  = "CLOSED"
	StatusOpen    = "OPEN"
	StatusUnknown = "UNKNOWN"
)

type Settings struct {
	// Duration after which to notify if the door is open.
	// This is set to 1h (1 hour) by default.
	NotifyAfter time.Duration
	// Whether to notify on startup.
	// This is set to false by default.
	NotifyOnStart bool
	// Token for authentication with the notification service.
	NotifyToken string
	// URL to send notifications to.
	NotifyURI string
	// Interval to check the sensor status.
	// This is set to 5m (5 minutes) by default.
	SensorInterval time.Duration
	// URL for the garage door sensor.
	SensorURI string
}

// Read and parse duration from environment variable. If the variable is not
// set, return the default value.
// key is the name of the environment variable.
// defaultDuration is the default value to return if the variable is not set.
// Returns the parsed duration and any error encountered during parsing.
func getDuration(
	key string,
	defaultDuration time.Duration) (time.Duration, error) {
	str := os.Getenv(key)
	if str == "" {
		return defaultDuration, nil
	}
	duration, err := time.ParseDuration(str)
	if err != nil {
		return 0, err
	}
	return duration, nil
}

// Load settings from environment variables.
// If the parsing fails, errors are logged and the program exits.
func loadSettings() (Settings, error) {
	var oops []string

	settings := Settings{
		NotifyAfter:    DefaultNotifyAfter,
		NotifyOnStart:  os.Getenv(EnvNotifyOnStart) == "true",
		NotifyToken:    os.Getenv(EnvNotifyToken),
		NotifyURI:      os.Getenv(EnvNotifyURI),
		SensorInterval: DefaultSensorInterval,
		SensorURI:      os.Getenv(EnvSensorURI),
	}

	duration, err := getDuration(EnvNotifyAfter, settings.NotifyAfter)
	settings.NotifyAfter = duration
	if err != nil {
		oops = append(oops, EnvNotifyAfter+" is not valid")
	}

	if settings.NotifyToken == "" {
		oops = append(oops, EnvNotifyToken+" is not set")
	}

	if settings.NotifyURI == "" {
		oops = append(oops, EnvNotifyURI+" is not set")
	}

	duration, err = getDuration(EnvSensorInterval, settings.SensorInterval)
	settings.SensorInterval = duration
	if err != nil {
		oops = append(oops, EnvSensorInterval+" is not valid")
	}

	if settings.SensorURI == "" {
		oops = append(oops, EnvSensorURI+" is not set")
	}

	if len(oops) == 0 {
		return settings, nil
	}

	for _, err := range oops {
		log.Println(err)
	}
	return Settings{}, errors.New("invalid settings, please check the environment variables")
}

func main() {
	settings, err := loadSettings()
	if err != nil {
		log.Fatal(err)
		os.Exit(1)
		return
	}

	client := &http.Client{}

	ticker := time.NewTicker(settings.SensorInterval)
	defer ticker.Stop()

	lastNotification := time.Now()
	lastStatus, _ := readSensor(settings.SensorURI, client)
	if settings.NotifyOnStart {
		sendMessage(lastStatus, settings.NotifyURI, settings.NotifyToken, client)
	}
	for range ticker.C {
		status, _ := readSensor(settings.SensorURI, client)
		if status != lastStatus {
			lastStatus = status
			lastNotification = time.Now()
			sendMessage(status, settings.NotifyURI, settings.NotifyToken, client)
		} else if status != StatusClosed && time.Since(lastNotification) >= settings.NotifyAfter {
			lastNotification = time.Now()
			sendMessage(status, settings.NotifyURI, settings.NotifyToken, client)
		}
	}
}

// Reads the sensor status from the specified URI.
// Returns the status as a string ("OPEN", "CLOSED", or "UNKNOWN")
// and any error encountered.
func readSensor(sensorUri string, client *http.Client) (string, error) {
	resp, err := client.Get(sensorUri)
	if err != nil {
		log.Printf("Error requesting sensor data: %v", err)
		return StatusUnknown, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Error reading sensor response: %v", err)
		return StatusUnknown, err
	}

	status := string(body)
	if status != StatusOpen && status != StatusClosed {
		status = StatusUnknown
	}
	log.Printf("Sensor status: %s", status)
	return status, nil
}

// Sends a notification with the current garage door status to the specified URI.
func sendMessage(status, notifyUri, token string, client *http.Client) error {
	message := "Garage door status: " + status

	req, err := http.NewRequest("POST", notifyUri, bytes.NewBuffer([]byte(message)))
	if err != nil {
		log.Println("Error creating request:", err)
		return err
	}
	req.Header.Set("Content-Type", "text/plain")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := client.Do(req)
	if err != nil {
		log.Println("Error sending notification:", err)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Println("Notification failed with status:", resp.Status)
		return fmt.Errorf("notification failed with status: %s", resp.Status)
	}

	return nil
}
