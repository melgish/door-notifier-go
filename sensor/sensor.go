package sensor

import (
	"io"
	"log"
	"net/http"
)

const (
	StatusOpen    = "OPEN"
	StatusClosed  = "CLOSED"
	StatusUnknown = "UNKNOWN"
)

type Sensor struct {
	URI string
}

func (s *Sensor) Read(client *http.Client) (string, error) {
	resp, err := client.Get(s.URI)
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
