package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-marketing-analytics-engine/internal/analyticsengine"
)

func main() {
	result, err := analyticsengine.Execute([]analyticsengine.Command{
		{ID: "primary", Action: "campaign-event", Priority: 5},
		{ID: "secondary", Action: "campaign-event", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Marketing operations: %v\n", result.Accepted)
}
