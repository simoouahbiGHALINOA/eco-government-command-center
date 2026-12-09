package main

import (
	"encoding/json"
	"log"
	"os"

	"github.com/simoouahbiGHALINOA/eco-government-command-center/internal/commandcenter"
)

func main() {
	overview, err := commandcenter.BuildOverview(
		[]commandcenter.Program{{ID: "housing", Name: "Housing assistance", Status: commandcenter.ProgramActive}, {ID: "mobility", Name: "Mobility access", Status: commandcenter.ProgramActive}},
		[]commandcenter.Service{{ID: "housing-intake", ProgramID: "housing", Name: "Housing intake", Status: commandcenter.ServiceActive}, {ID: "transit-pass", ProgramID: "mobility", Name: "Transit passes", Status: commandcenter.ServiceActive}},
		[]commandcenter.Incident{{ID: "case-backlog", ServiceID: "housing-intake", Severity: commandcenter.SeverityHigh, Status: commandcenter.IncidentInvestigating}},
		[]commandcenter.Capacity{{Resource: "caseworkers", Total: 40, Committed: 34}, {Resource: "service desks", Total: 12, Committed: 10}},
	)
	if err != nil {
		log.Fatal(err)
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(overview); err != nil {
		log.Fatal(err)
	}
}
