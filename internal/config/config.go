package config

import (
	"fmt"
	"log"
	"os"
	"sync"
	"time"
)

const (
	DefaultNotifyAfter    = "1h"
	DefaultSensorInterval = "5m"
	DefaultNotifyOnStart  = "false"

	EnvNotifyAfter    = "NOTIFY_AFTER"
	EnvNotifyOnStart  = "NOTIFY_ON_START"
	EnvNotifyToken    = "NOTIFY_TOKEN"
	EnvNotifyURI      = "NOTIFY_URI"
	EnvSensorInterval = "SENSOR_INTERVAL"
	EnvSensorURI      = "SENSOR_URI"
)

type Settings struct {
	NotifyAfter    time.Duration
	NotifyOnStart  bool
	NotifyToken    string
	NotifyURI      string
	SensorInterval time.Duration
	SensorURI      string
}

var (
	instance *Settings
	once     sync.Once
	loadErr  error
)

func loadFromEnv() (*Settings, error) {
	var missing []string

	get := func(key string, defaultValue string) string {
		val := os.Getenv(key)
		if val != "" {
			return val
		}
		if defaultValue != "" {
			return defaultValue
		}
		missing = append(missing, fmt.Sprintf("%s was missing or empty.", key))
		return ""
	}

	s := &Settings{}

	s.NotifyToken = get(EnvNotifyToken, "")
	s.NotifyURI = get(EnvNotifyURI, "")
	s.NotifyOnStart = get(EnvNotifyOnStart, DefaultNotifyOnStart) == "true"
	s.SensorURI = get(EnvSensorURI, "")

	str := get(EnvNotifyAfter, DefaultNotifyAfter)
	if str != "" {
		duration, err := time.ParseDuration(str)
		if err != nil {
			missing = append(missing, EnvNotifyAfter+" could not be parsed.")
		} else {
			s.NotifyAfter = duration
		}
	}

	str = get(EnvSensorInterval, DefaultSensorInterval)
	if str != "" {
		duration, err := time.ParseDuration(str)
		if err != nil {
			missing = append(missing, EnvSensorInterval+" could not be parsed.")
		} else {
			s.SensorInterval = duration
		}
	}

	if len(missing) > 0 {
		for _, v := range missing {
			log.Printf("ENV: %s\n", v)
		}
		return nil, fmt.Errorf("invalid settings, please check the environment variables")
	}

	return s, nil
}

func Get() (*Settings, error) {
	once.Do(func() {
		instance, loadErr = loadFromEnv()
	})
	return instance, loadErr
}

func MustGet() *Settings {
	s, err := Get()
	if err != nil {
		log.Fatalln(err)
	}
	return s
}

func Reset() {
	once = sync.Once{}
	instance = nil
	loadErr = nil
}
