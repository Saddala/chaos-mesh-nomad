# Nomad Client

This package provides a minimal client for interacting with the [Nomad Jobs API](https://developer.hashicorp.com/nomad/api-docs/jobs) and basic Node queries.

## Usage

```go
logger := logr.Discard() // replace with real logger
client := nomad.NewClient("http://127.0.0.1:4646", nil, logger)

job := &nomad.Job{ID: "example", Name: "example"}
if err := client.SubmitJob(context.Background(), job); err != nil {
    // handle error
}
```

The client exposes helper methods for submitting, retrieving, listing and deleting jobs. It can also list cluster nodes and query a single node. Each method returns detailed errors and emits logs for successful operations.
