package main

import (
	appargs "d_timer/appArgs"
	flagargs "d_timer/flagArgs"
	"d_timer/timer"
	"log"
	"time"
)

func validateFlagArgs(durationString, message string) bool {
	return durationString != "" && message != ""
}

func excecuteArgsApp(duration *time.Duration, msg *string) {
	argsModel := appargs.InitialModel(duration, msg)
	p := appargs.CreateArgsApp(argsModel)

	_, err := p.Run()

	if err != nil {
		log.Fatal("Error starting app for args: ", err)
	}
}

func main() {
	durationString, message := flagargs.GetFlagArgs()
	var duration time.Duration
	var msg string

	if validateFlagArgs(durationString, message) {
		msg = message

		var err error
		duration, err = time.ParseDuration(durationString)

		if err != nil {
			excecuteArgsApp(&duration, &msg)
		}
	} else {
		excecuteArgsApp(&duration, &msg)
	}

	timerApp := timer.InitialTimer(duration, msg)
	p := timer.CreateTimer(timerApp)
	if _, err := p.Run(); err != nil {
		log.Fatalf("Error starting timer: %v", err)
	}
}
