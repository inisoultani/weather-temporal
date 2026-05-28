package main

import (
	weatherWorkflow "cityweather/worker/workflows"
	"context"
	"fmt"
	"log"
	"time"

	"go.temporal.io/api/enums/v1"
	"go.temporal.io/sdk/client"
)

func main() {
	// Connect to the local Temporal Server
	c, err := client.Dial(client.Options{})
	if err != nil {
		log.Fatalln("Unable to create client", err)
	}
	defer c.Close()

	targetCity := "Norilsk"
	uniqueId := fmt.Sprintf("weather-workflow-%s-%d", targetCity, time.Now().Unix())

	// define workflow option
	options := client.StartWorkflowOptions{
		ID:                    uniqueId,
		TaskQueue:             "WEATHER_TASK_QUEUE",
		WorkflowIDReusePolicy: enums.WORKFLOW_ID_REUSE_POLICY_REJECT_DUPLICATE,
	}

	// start the workflow
	log.Printf("Starting worfklow for city : %s\n", targetCity)
	we, err := c.ExecuteWorkflow(context.Background(), options, weatherWorkflow.WeatherWorkflow, targetCity)
	if err != nil {
		log.Fatalln("Unable to execute workflow", err)
	}

	log.Printf("Worfklow started, WorkflowID : %s, RunID : %s\n", we.GetID(), we.GetRunID())
	var result string
	err = we.Get(context.Background(), &result)
	if err != nil {
		log.Fatalln("Unable to get workflow result", err)
	}

	fmt.Println("\nWORKFLOW COMPLETED SUCCESSFULLY!")
	fmt.Println("Result:", result)
}
