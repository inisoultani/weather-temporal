package main

import (
	"context"
	"log"
	"os"

	"go.temporal.io/sdk/client"
)

func main() {
	if len(os.Args) < 3 {
		log.Fatalln("You must provide the workflow id to approve. Usage: go run approval/starter.go <workflow-id> <run-id>")
	}

	targetWorkflowId := os.Args[1]
	runId := os.Args[2]

	c, err := client.Dial(client.Options{})
	if err != nil {
		log.Fatalln("Unable to create client", err)
	}
	defer c.Close()

	signalName := "WEATHER_ACK_ALERT_SIGNAL"
	approvalDecision := true

	// sending signal
	log.Printf("Sending approval signal for workflow id : %s\n", targetWorkflowId)
	err = c.SignalWorkflow(context.Background(), targetWorkflowId, runId, signalName, approvalDecision)
	if err != nil {
		log.Fatalln("Error sending signal", err)
	}
	log.Printf("Successfully sending signal to %s with signalName : %s and decisiion : %s", targetWorkflowId, signalName, approvalDecision)
}
