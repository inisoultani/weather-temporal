package main

import (
	"cityweather/worker/activity"
	weatherWorkflow "cityweather/worker/workflows"
	"log"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

func main() {
	// connect to local temporal server
	c, err := client.Dial(client.Options{})
	if err != nil {
		log.Fatalln("Unable to create client", err)
	}
	defer c.Close()

	// craete worker
	w := worker.New(c, "WEATHER_TASK_QUEUE_v1", worker.Options{
		UseBuildIDForVersioning: true,
		DeploymentOptions: worker.DeploymentOptions{
			UseVersioning: true,
			Version: worker.WorkerDeploymentVersion{
				DeploymentName: "deploy-v100",
				BuildID:        "v1.0.0",
			},
			DefaultVersioningBehavior: workflow.VersioningBehaviorPinned,
		},
	})

	// register workflow
	w.RegisterWorkflow(weatherWorkflow.WeatherWorkflow)
	w.RegisterWorkflow(weatherWorkflow.WeatherAlertEscalationWorkflow)

	// register activity
	w.RegisterActivity(activity.GetCoordinatesActivity)
	w.RegisterActivity(activity.GetWeatherActivity)
	w.RegisterActivity(activity.GenerateReportActivity)
	w.RegisterActivity(activity.SendWeatherAlertActivity)
	w.RegisterActivity(activity.SendSMSAlertActivity)
	w.RegisterActivity(activity.PhoneCallAlertActivity)

	// start listening
	log.Println("Worker is starting.. prest ctrl+C to exit")
	err = w.Run(worker.InterruptCh())
	if err != nil {
		log.Fatalln("Unable to start worker", err)
	}

}
