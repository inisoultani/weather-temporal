package worfklow

import (
	"time"

	"go.temporal.io/sdk/workflow"

	weatherActivity "cityweather/worker/activity"
)

func WeatherAlertEscalationWorkflow(ctx workflow.Context, city string, temp float64) error {
	ctx = workflow.WithActivityOptions(ctx, opts)

	logger := workflow.GetLogger(ctx)
	var err error
	if temp > 35.0 || temp < 2.0 {
		var alertType string
		if temp > 35.0 {
			alertType = "HIGH_TEMPERATURE"
		} else {
			alertType = "FREEZING"
		}
		logger.Info("Extreme weather detected : %s, triggering SendWeatherAlertActivity...", alertType)

		// define signal channel
		signalChan := workflow.GetSignalChannel(ctx, "WEATHER_ACK_ALERT_SIGNAL")
		// pause the workflow and wait for the signal
		var isAcked bool

		// send sms alert
		err = workflow.ExecuteActivity(ctx, weatherActivity.SendSMSAlertActivity, city, temp, alertType).Get(ctx, nil)
		if err != nil {
			logger.Error("Failed executing SendSMSAlertActivity", err)
			return err
		}

		selector := workflow.NewSelector(ctx)
		// this is where we receive the ack signal
		selector.AddReceive(signalChan, func(c workflow.ReceiveChannel, more bool) {
			c.Receive(ctx, &isAcked)
			logger.Info("Alert acknowledged by human!")
		})

		// in case alert ignored after certain period of time, trigger escalation activity
		selector.AddFuture(workflow.NewTimer(ctx, 1*time.Minute), func(f workflow.Future) {
			logger.Info("Timeout reached, escalating to phone call now...")
			err = workflow.ExecuteActivity(ctx, weatherActivity.PhoneCallAlertActivity, city, temp, alertType).Get(ctx, nil)
			if err != nil {
				logger.Error("Failed executing PhoneCallAlertActivity", err)
			}
		})

		// blocking the workflow
		selector.Select(ctx)

	} else {
		logger.Info("Normal temperature detected, not triggering SendWeatherAlertActivity...")
	}

	return err
}
