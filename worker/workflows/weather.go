package worfklow

import (
	"fmt"
	"time"

	weatherActivity "cityweather/worker/activity"
	weatherTypes "cityweather/worker/types"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

var (
	// set retry policy in case the weather api is down
	retryPolicy = temporal.RetryPolicy{
		InitialInterval:    3 * time.Second,
		BackoffCoefficient: 2.0,
		MaximumAttempts:    3,
	}

	opts = workflow.ActivityOptions{
		// Max time for a SINGLE API call attempt (e.g., if the HTTP request hangs)
		StartToCloseTimeout: 5 * time.Second,
		// Max time for the ENTIRE process (Attempt 1 + Wait + Attempt 2 + Wait...)
		ScheduleToCloseTimeout: 20 * time.Second,
		RetryPolicy:            &retryPolicy,
	}
)

func WeatherWorkflow(ctx workflow.Context, city string) (string, error) {
	ctx = workflow.WithActivityOptions(ctx, opts)

	var coord weatherTypes.Coordinates
	var temp float64
	var finalReport string

	// step 1 - execute coordinates
	err := workflow.ExecuteActivity(ctx, weatherActivity.GetCoordinatesActivity, city).Get(ctx, &coord)
	if err != nil {
		return "", err
	}

	// step 2 - execute get weather (depend on step 1)
	err = workflow.ExecuteActivity(ctx, weatherActivity.GetWeatherActivity, coord).Get(ctx, &temp)
	if err != nil {
		return "", err
	}

	// child workflow
	childOpts := workflow.ChildWorkflowOptions{
		WorkflowID: fmt.Sprintf("%s-escalation-alert", workflow.GetInfo(ctx).WorkflowExecution.ID),
	}
	childCtx := workflow.WithChildOptions(ctx, childOpts)
	err = workflow.ExecuteChildWorkflow(childCtx, WeatherAlertEscalationWorkflow, city, temp).Get(childCtx, nil)
	if err != nil {
		return "", err
	}

	// step 3 - execute generate report
	err = workflow.ExecuteActivity(ctx, weatherActivity.GenerateReportActivity, city, temp).Get(ctx, &finalReport)
	if err != nil {
		return "", err
	}

	return finalReport, nil
}
