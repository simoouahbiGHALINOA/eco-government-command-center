package commandcenter

import (
	"errors"
	"reflect"
	"testing"
)

func TestBuildOverviewSummarizesProgramsServicesIncidentsAndCapacity(t *testing.T) {
	got, err := BuildOverview(
		[]Program{{ID: "p1", Name: "Housing", Status: ProgramActive}, {ID: "p2", Name: "Transit", Status: ProgramPaused}},
		[]Service{{ID: "s1", ProgramID: "p1", Name: "Intake", Status: ServiceActive}, {ID: "s2", ProgramID: "p2", Name: "Passes", Status: ServicePaused}},
		[]Incident{
			{ID: "i1", ServiceID: "s1", Severity: SeverityCritical, Status: IncidentInvestigating},
			{ID: "i2", ServiceID: "s2", Severity: SeverityHigh, Status: IncidentResolved},
		},
		[]Capacity{{Resource: "caseworkers", Total: 12, Committed: 9}, {Resource: "vehicles", Total: 7, Committed: 2}},
	)
	if err != nil {
		t.Fatal(err)
	}
	want := Overview{
		Programs: 2, ActivePrograms: 1, Services: 2, ActiveServices: 1,
		OpenIncidents: 1, CriticalIncidents: 1,
		Capacity: []CapacityStatus{{Resource: "caseworkers", Total: 12, Committed: 9, Available: 3}, {Resource: "vehicles", Total: 7, Committed: 2, Available: 5}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("BuildOverview() = %#v, want %#v", got, want)
	}
}

func TestBuildOverviewRejectsBrokenReferencesAndOvercommittedCapacity(t *testing.T) {
	_, err := BuildOverview([]Program{{ID: "p1", Name: "Housing", Status: ProgramActive}}, []Service{{ID: "s1", ProgramID: "missing", Name: "Intake", Status: ServiceActive}}, nil, nil)
	if !errors.Is(err, ErrInvalidRecord) {
		t.Fatalf("unknown program error = %v, want ErrInvalidRecord", err)
	}
	_, err = BuildOverview(nil, nil, nil, []Capacity{{Resource: "staff", Total: 4, Committed: 5}})
	if !errors.Is(err, ErrInvalidRecord) {
		t.Fatalf("overcommitted capacity error = %v, want ErrInvalidRecord", err)
	}
}
