package flagargs

import (
	"flag"
	"log"
	"time"
)

func GetFlagArgs() (time.Duration, string) {
	var durationString, message string

	flag.StringVar(&durationString, "d", "20s", "Timer duration")
	flag.StringVar(&message, "m", "Dummie message", "Timer message")
	flag.Parse()

	duration, err := time.ParseDuration(durationString)
	if err != nil {
		log.Fatalf("Failed to parse duration: %v", err)
	}

	return duration, message
}
