# eco-government-command-center

Offline Go operations engine for public-sector program, service, incident, and capacity visibility. `BuildOverview` validates cross-references and returns a deterministic operational snapshot; it does not persist or transmit constituent data.

## Run

```powershell
go run ./cmd/demo
```

The demo emits a JSON snapshot containing program and service activity, active incident counts (including critical incidents), and remaining capacity by resource.

## Validate

```powershell
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

## Project docs

- [Architecture](docs/architecture.md)
- [Project site](https://simoouahbighalinoa.github.io/eco-government-command-center/)

The GitHub Pages workflow publishes `docs/` from `main`.