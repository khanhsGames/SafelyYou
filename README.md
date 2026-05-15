# SafelyYou

Fleet monitoring coding challenge: Go HTTP API for device heartbeats, upload stats, and aggregated metrics.

## Prerequisites

- [Go](https://go.dev/dl/) 1.22+

## Run the API

From this directory (with `devices.csv` present):

```powershell
go run .
```

Defaults:

- Listens on `127.0.0.1:6733`
- Reads `devices.csv`

Override:

```powershell
go run . -addr 127.0.0.1:8080 -csv path\to\devices.csv
```

## Run the simulator

Start the API first, then in another terminal:

```powershell
.\device-simulator-win-amd64.exe.exe
```

Use the same host/port your API uses (simulator flags per challenge PDF).

The simulator writes `results.txt` and prints progress to the console.

Uptime is computed to match the simulator: **`(heartbeat POST count / 480) * 100`** (fixed 480-minute window).

## Tests

```powershell
go test ./...
```
