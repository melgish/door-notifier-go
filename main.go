package main

import (
	"net/http"
	"time"
	_ "time/tzdata"

	"door-notifier/internal/config"
	"door-notifier/notify"
	"door-notifier/sensor"
)

func main() {
	settings := config.MustGet()

	client := &http.Client{}
	s := &sensor.Sensor{URI: settings.SensorURI}
	n := &notify.Notifier{URI: settings.NotifyURI, Token: settings.NotifyToken}

	ticker := time.NewTicker(settings.SensorInterval)
	defer ticker.Stop()

	lastNotification := time.Now()
	lastStatus, _ := s.Read(client)
	if settings.NotifyOnStart {
		n.Send(lastStatus, client)
	}
	for range ticker.C {
		status, _ := s.Read(client)
		if status != lastStatus {
			lastStatus = status
			lastNotification = time.Now()
			n.Send(status, client)
		} else if status != sensor.StatusClosed && time.Since(lastNotification) >= settings.NotifyAfter {
			lastNotification = time.Now()
			n.Send(status, client)
		}
	}
}
