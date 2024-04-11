package flagargs

import (
	"flag"
)

func GetFlagArgs() (string, string) {
	var durationString, message string

	flag.StringVar(&durationString, "d", "", "Timer duration")
	flag.StringVar(&message, "m", "", "Timer message")
	flag.Parse()

	return durationString, message
}
