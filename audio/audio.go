package audio

import (
	"bytes"
	"embed"
	"fmt"
	"io"
	"log"
	"time"

	_ "embed"

	"github.com/gopxl/beep"
	"github.com/gopxl/beep/mp3"
	"github.com/gopxl/beep/speaker"
)

//go:embed sound_2.mp3
var embedFile embed.FS

func PlaySound() {
	// f, err := os.Open("sound_2.mp3")
	f, err := embedFile.ReadFile("sound_2.mp3")
	
	if err != nil {
		log.Fatal(fmt.Sprintf("Error opening file %v", err))
	}

	reader := bytes.NewReader(f)
	streamer, format, err := mp3.Decode(io.NopCloser(reader))
	if err != nil {
		log.Fatal(fmt.Sprintf("Error decoding file %e", err))
	}

	defer streamer.Close()

	speaker.Init(format.SampleRate, format.SampleRate.N(time.Second/10))
	done := make(chan bool)
	speaker.Play(beep.Seq(streamer, beep.Callback(func() {
		done <- true
	})))
	<- done
}
