package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)

type Response struct {
	Items []struct {
		Statistics struct {
			SubscriberCount string `json:"subscriberCount"`
		} `json:"statistics"`
	} `json:"items"`
}

func main() {
	apiKey := "youtube kanal APIKeyni kiriting"
	channelID := "kanal idsini kiriting"

	url := fmt.Sprintf("https://www.googleapis.com/youtube/v3/channels?part=statistics&id=%s&key=%s", channelID, apiKey)

	resp, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		log.Fatalf("YouTube API xato: %v", resp.Status)
	}

	var data Response
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		log.Fatal(err)
	}

	if len(data.Items) == 0 {
		fmt.Println("Kanal topilmadi yoki ma'lumot yo'q")
		os.Exit(1)
	}

	fmt.Printf("Obunachilar soni: %s\n", data.Items[0].Statistics.SubscriberCount)
}
