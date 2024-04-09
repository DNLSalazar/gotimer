package main

import (
	appargs "d_timer/appArgs"
	flagargs "d_timer/flagArgs"
	"fmt"
	"log"
)

func main() {
	duration, message := flagargs.GetFlagArgs()
	fmt.Println(duration, message)

	// timerApp := timer.InitialTimer(duration, message)
	// p := timer.CreateTimer(timerApp)
	// if _, err := p.Run(); err != nil {
	// 	log.Fatalf("Error starting timer: %v", err)
	// }

	argsModel := appargs.InitialModel()
	p := appargs.CreateArgsApp(argsModel)

	result, err := p.Run()

	if err != nil {
		log.Fatal("Error starting app for args: ", err)
	}

	fmt.Println("This is the result: ", result)
}
