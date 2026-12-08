package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-government-command-center/internal/commandcenter"
)

func main() {
	result, err := commandcenter.Execute([]commandcenter.Command{
		{ID: "primary", Action: "process-step", Priority: 5},
		{ID: "secondary", Action: "process-step", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Public administration: %v\n", result.Accepted)
}
