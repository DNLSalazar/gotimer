package main

import (
	"d_timer/timer"
	"fmt"
	"log"
	"time"
)

func createTicker() {
	ticker := time.NewTicker(500 * time.Millisecond)
	done := make(chan bool)

	go func() {
		for {
			select {
			case <-done:
				return

			case t := <-ticker.C:
				fmt.Println("Tick at", t)
			}
		}
	}()

	time.Sleep(2900 * time.Millisecond)

	ticker.Stop()
	done <- true

	fmt.Println("Ticker stopped")
}

func createTimer() {
	timer := time.NewTimer(1500 * time.Millisecond)

	go func() {
		<-timer.C
		fmt.Println("Timer!")
	}()

	fmt.Println("Timer started")

	time.Sleep(2000 * time.Millisecond)
}

func createTimerTicker(initTime, endTime time.Time) {
	waitTime := 1000 * time.Millisecond
	ticker := time.NewTicker(waitTime)
	globalUntil := time.Until(endTime)

	done := make(chan bool)

	go func() {
		for {
			select {
			case <-done:
				return
			case tickerData := <-ticker.C:
				durationSince := time.Since(initTime)
				durationUntil := time.Until(endTime)
				percent := durationSince.Seconds() * 100 / globalUntil.Seconds()
				fmt.Printf("TICKER %v --- Time Since %v --- Time until %v -- ", tickerData, durationSince, durationUntil)
				fmt.Printf("Percent: %v\n", percent)
			}
		}
	}()

	time.Sleep(globalUntil)
	done <- true
	ticker.Stop()

	fmt.Println("All timers done!")
}

func main() {
// createTimerTicker(time.Now(), time.Now().Add(20*time.Second))

	timerApp := timer.InitialTimer(time.Now(), time.Now().Add(20 * time.Second), "Test")
	fmt.Println("CREATING APP")
	fmt.Println(timerApp)

	p := timer.CreateTimer(timerApp)
	if _, err := p.Run(); err != nil {
		log.Fatalf("Error starting timer: %v", err)
	}	
}
