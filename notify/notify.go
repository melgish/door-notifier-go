package notify

import (
	"bytes"
	"fmt"
	"log"
	"net/http"
)

type Notifier struct {
	URI   string
	Token string
}

func (n *Notifier) Send(status string, client *http.Client) error {
	message := "Garage door status: " + status
	req, err := http.NewRequest("POST", n.URI, bytes.NewBuffer([]byte(message)))
	if err != nil {
		log.Println("Error creating request:", err)
		return err
	}

	req.Header.Set("Content-Type", "text/plain")
	req.Header.Set("Authorization", "Bearer "+n.Token)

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
