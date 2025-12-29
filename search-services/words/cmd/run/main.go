package main

import (
	"log"
	"os"

	"yadro.com/course/words/internal/app"
)

func main() {
	appWords, err := app.New()
	if err != nil {
		log.Printf("Failed to create a new app: %s", err.Error())
		os.Exit(1)
	}

	if err := appWords.Run(); err != nil {
		log.Printf("Failed to start the app: %s", err.Error())
		os.Exit(1)
	}
}
