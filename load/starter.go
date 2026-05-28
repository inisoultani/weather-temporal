package main

import (
	"context"
	"fmt"
	"log"
	"sync"

	"go.temporal.io/sdk/client"
)

func main() {
	c, err := client.Dial(client.Options{})
	if err != nil {
		log.Fatalln("Unable to create client", err)
	}
	defer c.Close()

	var wg sync.WaitGroup
	totalWorkflows := 100

	fmt.Printf("Firing off %d concurrent workflows...\n", totalWorkflows)

	for i := 1; i <= totalWorkflows; i++ {
		wg.Add(1)

		// Fire off workflows concurrently in goroutines
		go func(id int) {
			defer wg.Done()

			workflowID := fmt.Sprintf("weather-test-%d", id)
			options := client.StartWorkflowOptions{
				ID:        workflowID,
				TaskQueue: "WEATHER_TASK_QUEUE", // Must match your worker's queue
			}

			// Assuming your workflow takes a city string
			_, err := c.ExecuteWorkflow(context.Background(), options, "WeatherWorkflow", "Jakarta")
			if err != nil {
				log.Printf("Failed to start workflow %d: %v", id, err)
			}
		}(i)
	}

	wg.Wait()
	fmt.Println("All workflow executions started successfully.")
}
