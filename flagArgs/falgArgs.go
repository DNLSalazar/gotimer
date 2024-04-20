package flagargs

import (
	"flag"
)

type Args struct {
	DurationString string
	Message        string
	InitialColor   string
	EndColor       string
}

func GetFlagArgs() Args {
	var durationString, message, initialColor, endColor string

	flag.StringVar(&durationString, "d", "", "Timer duration")
	flag.StringVar(&message, "m", "", "Timer message")
	flag.StringVar(&initialColor, "i", "", "Initial Color")
	flag.StringVar(&endColor, "e", "", "End Color")
	flag.Parse()

	return Args{
		DurationString: durationString,
		Message:        message,
		InitialColor:   initialColor,
		EndColor:       endColor,
	}
}
