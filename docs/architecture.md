# Architecture

The package `internal/commandcenter` is a deterministic, in-memory domain layer for a government operations dashboard. `BuildOverview` accepts program, service, incident, and resource-capacity records and returns aggregate operating indicators without external dependencies.

## Domain rules

- Programs have unique identifiers and one of planned, active, paused, or completed status.
- Services reference a known program, have unique identifiers, and are active or paused.
- Incidents reference a known service and have a supported severity and lifecycle status. Open and investigating incidents count as active; critical incidents are separately highlighted.
- Capacity is expressed as total and committed units per named resource. Negative values, duplicate resource names, and over-commitment are rejected. Remaining units are calculated as total minus committed.

All invalid records return an error wrapping `ErrInvalidRecord`. Inputs are not mutated; capacity output is sorted by resource name for stable JSON and tests. The demo is a local example only, not a production case-management or emergency-dispatch service.