package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/slack-go/slack"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	api := slack.New(os.Getenv("SLACK_BOT_TOKEN"))
	channelArr := []string{os.Getenv("CHANNEL_ID")}

	fileArr := []string{"test.txt"}

	for i := 0; i < len(fileArr); i++ {

		// Upload the file using FilesUpload
		params := slack.FileUploadParameters{
			Channels: channelArr,
			File:     fileArr[i],
		}

		uploadedFile, err := api.UploadFile(params)
		if err != nil {
			log.Fatalf("Error uploading file: %v", err)
		}

		fmt.Printf("File uploaded successfully! Name: %s, URL: %s\n", uploadedFile.Name, uploadedFile.URL)
	}
}