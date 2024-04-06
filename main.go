package main

import (
	"d_timer/timer"
	"log"
	"time"
)

func main() {
	timerApp := timer.InitialTimer(time.Second * 20, "Pomotest")
	p := timer.CreateTimer(timerApp)
	if _, err := p.Run(); err != nil {
		log.Fatalf("Error starting timer: %v", err)
	}
}
