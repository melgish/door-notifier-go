package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
	_ "time/tzdata"

	"door-notifier/internal/config"
)

const (
	StatusOpen    = "OPEN"
	StatusClosed  = "CLOSED"
	StatusUnknown = "UNKNOWN"
)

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

func main() {
	settings := config.MustGet()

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
