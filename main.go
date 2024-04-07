package main

import (
	"d_timer/args"
	"d_timer/timer"
	"fmt"
	"log"
)

func main() {
	duration, message := args.GetArgs()
	fmt.Println(duration, message)

	timerApp := timer.InitialTimer(duration, message)
	p := timer.CreateTimer(timerApp)
	if _, err := p.Run(); err != nil {
		log.Fatalf("Error starting timer: %v", err)
	}
}
