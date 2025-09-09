package main

import (
	"context"
	"fmt"
	"github.com/redis/go-redis/v9"
	"log"
	"net/http"
	"os"
	"time"

)
var client *redis.Client

func main() {
	//redis
	client = redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "", // No password set
		DB:       0,    // Use default DB
	})
	//file
        filePath := "/data2/file.txt"
	writeCh, doneCh := setupAsyncFileWriter(filePath)
        //go fileWriter(filePath, dataChannel, done)

	//http
	http.HandleFunc("/", writeHandler(writeCh))
	fmt.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server failed: %v", err)
	}
	<-doneCh
	fmt.Println("Server shut down gracefully.")

	//finish
	go func() {
		time.Sleep(20 * time.Second)
		log.Println("Server shutting down...")
		close(writeCh) // Close the channel to signal the writer.
	}()
}

type writeRequest struct {
	content []byte
}

func setupAsyncFileWriter(filePath string) (chan<- writeRequest, <-chan struct{}) {
	// A buffered channel to send write requests. The buffer size can be tuned.
	dataChannel := make(chan writeRequest, 100)
	// A channel to signal that the writer has finished.
	done := make(chan struct{})

	// Start the file writing goroutine.
	go func() {
		file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			log.Fatalf("Failed to open file: %v", err)
		}
		defer file.Close()

		// The for...range loop on a channel automatically exits when the channel is closed.
		for req := range dataChannel {
			if _, err := file.Write(req.content); err != nil {
				log.Printf("Error writing to file: %v", err)
			}
			// Write a newline to separate log entries.
			if _, err := file.WriteString("\n"); err != nil {
				log.Printf("Error writing newline: %v", err)
			}
		}

		log.Println("File writer goroutine finished.")
		close(done) // Signal that the writer has shut down.
	}()

	return dataChannel, done
}

func writeHandler(dataCh chan<- writeRequest) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
	var messageString string
	ctx := context.Background()
	id := r.URL.Query().Get("id")
	if id != "" {
		// 1. Write to Redis (SET command)
		key := "foo" + id
		value := "bar" + id
		err := client.Set(ctx, key, value, 0).Err() // 0 for no expiration
		if err != nil {
			log.Fatalf("Error setting key: %v", err)
		}
		fmt.Printf("Successfully set key '%s' with value '%s'\n", key, value)
		// 2. Read from Redis (GET command)
		retrievedValue, err := client.Get(ctx, key).Result()
		if err == redis.Nil {
			fmt.Printf("Key '%s' does not exist\n", key)
		} else if err != nil {
			log.Fatalf("Error getting key: %v", err)
		} else {
			fmt.Printf("Successfully retrieved value for key '%s': '%s'\n", key, retrievedValue)
		}
		// 3. write to channel
                dataCh <- writeRequest{[]byte(id)}

	        messageString = "id= " + id + " was recieved and saved to redis and file"
	}else {
         	messageString = "id is empty. Please add ?/id=N to your request"
	}
        message := []byte(messageString)
        w.WriteHeader(http.StatusAccepted) // Respond immediately.
	w.Header().Set("Content-Type", "text/plain") // For plain text

        res, err := w.Write(message)
        if err != nil {
            http.Error(w, "Failed to write response", http.StatusInternalServerError)
            return
        }
	fmt.Printf("write was executed with exit code %v", res)

	}
}
