# Door Monitor

This Go program monitors the status of a door sensor and sends change
notifications to an NTFY server.

## Environment Variables

- `NOTIFY_AFTER`: Time to wait before before repeating a reminder that the door is open. Defaults to `1h` if not set.
- `NOTIFY_ON_START`: When "true", send status notification when program starts.
- `NOTIFY_URI`: The URL of the NTFY server to send notifications.
- `NOTIFY_TOKEN`: The bearer token for authentication with the NTFY server.
- `SENSOR_INTERVAL`: The polling interval in duration format. Defaults to `5m` if not set.
- `SENSOR_URI`: The URL to query the garage door status.
