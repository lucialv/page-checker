package main

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

const (
	urlToCheck     = "https://lucia-dev.com"
	checkInterval  = 10 * time.Second
	timeoutSeconds = 15
)

func main() {
	client := http.Client{
		Timeout: timeoutSeconds * time.Second,
	}

	fmt.Println("Starting page monitoring:", urlToCheck)

	for {
		resp, err := client.Get(urlToCheck)
		currentTime := time.Now().Format("2006-01-02 15:04:05")

		if err != nil {
			if os.IsTimeout(err) {
				fmt.Printf("[%s] Timeout: no response within %d seconds.\n", currentTime, timeoutSeconds)
			} else {
				fmt.Printf("[%s] Connection error: %v\n", currentTime, err)
			}
		} else {
			defer resp.Body.Close()

			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				fmt.Printf("[%s] Page is now available! Status: %d\n", currentTime, resp.StatusCode)
				break
			} else {
				fmt.Printf("[%s] Page responded with status: %d %s\n", currentTime, resp.StatusCode, http.StatusText(resp.StatusCode))
			}
		}

		time.Sleep(checkInterval)
	}
}
