package commandcenter

import (
	"errors"
	"fmt"
	"sort"
)

var ErrInvalidRecord = errors.New("invalid government operations record")

type Program struct {
	ID     string
	Name   string
	Status string
}

const (
	ProgramPlanned   = "planned"
	ProgramActive    = "active"
	ProgramPaused    = "paused"
	ProgramCompleted = "completed"
)

type Service struct {
	ID        string
	ProgramID string
	Name      string
	Status    string
}

const (
	ServiceActive = "active"
	ServicePaused = "paused"
)

type Incident struct {
	ID        string
	ServiceID string
	Severity  string
	Status    string
}

const (
	SeverityLow      = "low"
	SeverityModerate = "moderate"
	SeverityHigh     = "high"
	SeverityCritical = "critical"

	IncidentOpen          = "open"
	IncidentInvestigating = "investigating"
	IncidentResolved      = "resolved"
	IncidentClosed        = "closed"
)

type Capacity struct {
	Resource  string
	Total     int
	Committed int
}

type CapacityStatus struct {
	Resource  string
	Total     int
	Committed int
	Available int
}

type Overview struct {
	Programs          int
	ActivePrograms    int
	Services          int
	ActiveServices    int
	OpenIncidents     int
	CriticalIncidents int
	Capacity          []CapacityStatus
}

// BuildOverview validates and summarizes the current operational portfolio.
func BuildOverview(programs []Program, services []Service, incidents []Incident, capacity []Capacity) (Overview, error) {
	programIDs := make(map[string]struct{}, len(programs))
	overview := Overview{Programs: len(programs), Services: len(services)}
	for _, program := range programs {
		if program.ID == "" || program.Name == "" || !oneOf(program.Status, ProgramPlanned, ProgramActive, ProgramPaused, ProgramCompleted) {
			return Overview{}, fmt.Errorf("program %q: %w", program.ID, ErrInvalidRecord)
		}
		if _, exists := programIDs[program.ID]; exists {
			return Overview{}, fmt.Errorf("duplicate program %q: %w", program.ID, ErrInvalidRecord)
		}
		programIDs[program.ID] = struct{}{}
		if program.Status == ProgramActive {
			overview.ActivePrograms++
		}
	}

	serviceIDs := make(map[string]struct{}, len(services))
	for _, service := range services {
		if service.ID == "" || service.Name == "" || !oneOf(service.Status, ServiceActive, ServicePaused) {
			return Overview{}, fmt.Errorf("service %q: %w", service.ID, ErrInvalidRecord)
		}
		if _, exists := programIDs[service.ProgramID]; !exists {
			return Overview{}, fmt.Errorf("service %q references unknown program %q: %w", service.ID, service.ProgramID, ErrInvalidRecord)
		}
		if _, exists := serviceIDs[service.ID]; exists {
			return Overview{}, fmt.Errorf("duplicate service %q: %w", service.ID, ErrInvalidRecord)
		}
		serviceIDs[service.ID] = struct{}{}
		if service.Status == ServiceActive {
			overview.ActiveServices++
		}
	}

	incidentIDs := make(map[string]struct{}, len(incidents))
	for _, incident := range incidents {
		if incident.ID == "" || !oneOf(incident.Severity, SeverityLow, SeverityModerate, SeverityHigh, SeverityCritical) ||
			!oneOf(incident.Status, IncidentOpen, IncidentInvestigating, IncidentResolved, IncidentClosed) {
			return Overview{}, fmt.Errorf("incident %q: %w", incident.ID, ErrInvalidRecord)
		}
		if _, exists := serviceIDs[incident.ServiceID]; !exists {
			return Overview{}, fmt.Errorf("incident %q references unknown service %q: %w", incident.ID, incident.ServiceID, ErrInvalidRecord)
		}
		if _, exists := incidentIDs[incident.ID]; exists {
			return Overview{}, fmt.Errorf("duplicate incident %q: %w", incident.ID, ErrInvalidRecord)
		}
		incidentIDs[incident.ID] = struct{}{}
		if incident.Status == IncidentOpen || incident.Status == IncidentInvestigating {
			overview.OpenIncidents++
			if incident.Severity == SeverityCritical {
				overview.CriticalIncidents++
			}
		}
	}

	resourceNames := make(map[string]struct{}, len(capacity))
	for _, resource := range capacity {
		if resource.Resource == "" || resource.Total < 0 || resource.Committed < 0 || resource.Committed > resource.Total {
			return Overview{}, fmt.Errorf("capacity for %q: %w", resource.Resource, ErrInvalidRecord)
		}
		if _, exists := resourceNames[resource.Resource]; exists {
			return Overview{}, fmt.Errorf("duplicate capacity resource %q: %w", resource.Resource, ErrInvalidRecord)
		}
		resourceNames[resource.Resource] = struct{}{}
		overview.Capacity = append(overview.Capacity, CapacityStatus{
			Resource: resource.Resource, Total: resource.Total, Committed: resource.Committed,
			Available: resource.Total - resource.Committed,
		})
	}
	sort.Slice(overview.Capacity, func(i, j int) bool { return overview.Capacity[i].Resource < overview.Capacity[j].Resource })
	return overview, nil
}

func oneOf(value string, choices ...string) bool {
	for _, choice := range choices {
		if value == choice {
			return true
		}
	}
	return false
}
