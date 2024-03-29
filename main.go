package main

import (
	"fmt"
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
	// timer := time.NewTimer(waitTime)
	ticker := time.NewTicker(waitTime)

	done := make(chan bool)

	go func() {
		for {
			select {
			case <-done:
				return
			// case timerData := <-timer.C:
			// 	fmt.Println("Timer fired", timerData)
			case tickerData := <-ticker.C:
				durationSince := time.Since(initTime)
				durationUntil := time.Until(endTime)
				fmt.Printf("TICKER %v --- Time Since %v --- Time until %v -- PERCENT %v\n", tickerData, durationSince, durationUntil, durationSince*100/durationUntil)
				// TODO: Use time.Since() and time.Until() to test input and channels info
				// It'll be the core functionality of the applicatino
			}
		}
	}()

	time.Sleep(10 * time.Second)
	done <- true
	ticker.Stop()

	fmt.Println("All timers done!")
}

func main() {
	createTimerTicker(time.Now(), time.Now().Add(15*time.Minute))
}
