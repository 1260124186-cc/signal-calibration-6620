# Signal Calibration Service

Signal Calibration Service is a small Go HTTP service used by laboratory
operators to evaluate raw sensor readings against a calibration profile. A
reading is accepted, marked as drifting, or rejected when its labels do not
meet the profile requirements.

## Layout

- `cmd/calibrationd`: HTTP server entry point.
- `internal/domain`: shared reading, profile, result, and error types.
- `internal/catalog`: in-memory calibration profile catalog.
- `internal/normalize`: reading validation and delta calculation.
- `internal/policy`: verdict selection.
- `internal/audit`: evaluation lease and completed-result history.
- `internal/cleanup`: scoped resource accounting used by request stages.
- `internal/service`: orchestration layer.
- `internal/httpapi`: JSON API handler.

## Run

```bash
go run ./cmd/calibrationd
```

The service listens on `:8080` by default. Set `CALIBRATION_ADDR` to select a
different address.

## API

`POST /v1/evaluations` accepts a JSON reading:

```json
{"id":"run-17","channel":"optical","value":101.2,"labels":["stable","dry"]}
```

The response contains the profile revision, normalized delta, verdict, and
the labels that were used for the evaluation.

## Build And Test

```bash
go build ./...
go test ./...
```
