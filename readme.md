# Weather-Temporal Orchestration

A proof-of-concept distributed application demonstrating fault-tolerant orchestration using **Golang** and **Temporal**.

This repository serves as a practical implementation guide for migrating away from fragile, traditional message-queue-based choreography towards **Durable Execution**. It specifically highlights how to handle external API flakiness, complex retry policies, and Human-in-the-Loop (HITL) interactions without compromising system state or requiring manual database cleanup.

## 🏗️ Architecture & Workflow Lifecycle

The application orchestrates a weather reporting and alert escalation process through a master workflow and a child workflow:

1. **Geocoding Activity**: Fetches coordinates for a target city using the Open-Meteo API.
2. **Weather Fetching Activity**: Retrieves current temperatures. _Note: This activity intentionally simulates a network timeout on the first two attempts to demonstrate Temporal's automatic `RetryPolicy` and `ScheduleToCloseTimeout` capabilities._
3. **Escalation Child Workflow**: Evaluates the temperature.
   - **Normal**: Skips escalation.
   - **Extreme (> 35°C or < 2°C)**:
     - Triggers an initial SMS alert.
     - **Human-in-the-Loop (Signal):** Pauses execution and waits for a human operator to acknowledge the alert via a Signal (`WEATHER_ACK_ALERT_SIGNAL`).
     - **Durable Timer (Fallback):** If no signal is received within 1 minute, it breaks the pause using a `Selector` and escalates to a Phone Call activity.
4. **Report Generation**: Formats and finalizes the run data.

## 📂 Project Structure

- `/worker` - Contains the Temporal Worker, Workflow definitions, and Activity implementations.
  - `/cmd/main.go` - The entry point to boot the worker and register all functions to `WEATHER_TASK_QUEUE`.
  - `/workflows/weather.go` - The main deterministic workflow orchestrating the process.
  - `/workflows/weatherEscalation.go` - The child workflow handling the alert logic and human signals.
  - `/activity/activities.go` - Non-deterministic side effects (External HTTP calls, simulated SMS/Phone calls).
  - `/types/types.go` - Shared data structures.
- `/client/starter.go` - A script to trigger a single execution of the workflow.
- `/approval/starter.go` - A script to emit a `WEATHER_ACK_ALERT_SIGNAL` to a running workflow.
- `/load/starter.go` - A chaos/load-testing script that concurrently fires 100 workflows to demonstrate horizontal worker scaling and queue load balancing.

## 🚀 Getting Started

### Prerequisites

- [Go](https://golang.org/dl/) 1.24+
- A running Temporal Server. You can run this locally via the [Temporal CLI](https://docs.temporal.io/cli) or using the official Docker Compose setup.
  ```bash
  temporal server start-dev
  ```

### Running the System

**1. Start the Worker**
In a terminal, boot up the worker process to listen to the task queue.

```bash
go run worker/cmd/main.go

```

**2. Trigger a Workflow**
In a new terminal, initiate the workflow. By default, it targets "Norilsk" (which often triggers the freezing alert).

```bash
go run client/starter.go

```

_Observe the worker terminal: You will see the simulated API timeouts, automatic retries, and eventually the SMS alert firing, followed by the workflow pausing._

**3. Acknowledge the Alert (Human-in-the-Loop)**
Grab the `WorkflowID` and `RunID` from the client output, and use the approval script to send the acknowledgement signal:

```bash
go run approval/starter.go <workflow-id> <run-id>

```

_Observe the worker terminal: The workflow instantly resumes, logs the acknowledgement, and finishes the report._

**4. Test Horizontal Scaling**
Boot up 2 or 3 additional worker terminals (`go run worker/cmd/main.go`). Then run the load test:

```bash
go run load/starter.go

```

_Watch the tasks automatically load-balance across all active worker instances._

## 🧠 Key Temporal Concepts Demonstrated

- **Durable Execution**: The workflow state is continuously persisted. If you kill the worker mid-execution, it seamlessly resumes precisely where it left off upon restart.
- **Child Workflows**: Domain logic is cleanly separated. The escalation process is encapsulated in its own workflow (`WeatherAlertEscalationWorkflow`).
- **Selectors and Futures**: Using `workflow.Selector` to race a Human Signal (`WEATHER_ACK_ALERT_SIGNAL`) against a Durable Timer (`1*time.Minute`) to ensure SLAs are met if humans do not respond.
- **Idempotency & Retries**: Leveraging `StartToCloseTimeout` and `ScheduleToCloseTimeout` alongside a `RetryPolicy` to bound execution times and automatically retry flaky external HTTP requests.
