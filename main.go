package main

import (
	"fmt"
	appargs "gotimer/appArgs"
	flagargs "gotimer/flagArgs"
	"gotimer/timer"
	"log"
	"time"
)

func validateFlagArgs(durationString, message string) bool {
	return durationString != "" && message != ""
}

func validateArgsApp(duration time.Duration, msg string) bool {
	return duration > time.Second && msg != ""
}

func excecuteArgsApp(duration *time.Duration, msg *string, initColor, endColor *int) {
	argsModel := appargs.InitialModel(duration, msg, initColor, endColor)
	p := appargs.CreateArgsApp(argsModel)

	_, err := p.Run()

	if err != nil {
		log.Fatal("Error starting app for args: ", err)
	}
}

// TODO: Make colors optional, it is anoying to have to write them down every single time

func main() {
	flagArgs := flagargs.GetFlagArgs()
	var duration time.Duration
	var msg string
	var initColor, endColor int

	if validateFlagArgs(flagArgs.DurationString, flagArgs.Message) {
		msg = flagArgs.Message

		var err error
		duration, err = time.ParseDuration(flagArgs.DurationString)

		if err != nil {
			excecuteArgsApp(&duration, &msg, &initColor, &endColor)
			if !validateArgsApp(duration, msg) {
				log.Fatal("Error gettings params for timer")
			}
		}
	} else {
		excecuteArgsApp(&duration, &msg, &initColor, &endColor)
		if !validateArgsApp(duration, msg) {
			log.Fatal("Error gettings params for timer")
		}
	}

	fmt.Print("\033[H\033[2J")

	timerApp := timer.InitialTimer(duration, msg, initColor, endColor)
	p := timer.CreateTimer(timerApp)
	if _, err := p.Run(); err != nil {
		log.Fatalf("Error starting timer: %v", err)
	}
	time.Sleep(time.Second * 5)
}
