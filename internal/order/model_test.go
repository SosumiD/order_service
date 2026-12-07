package order

import "testing"

func TestCanTransition(t *testing.T) {
	allowed := map[[2]Status]bool{
		{StatusNew, StatusProcessing}:       true,
		{StatusNew, StatusCancelled}:        true,
		{StatusProcessing, StatusCompleted}: true,
		{StatusProcessing, StatusCancelled}: true,
	}
	statuses := []Status{StatusNew, StatusProcessing, StatusCompleted, StatusCancelled, "unknown"}
	for _, from := range statuses {
		for _, to := range statuses {
			if got := CanTransition(from, to); got != allowed[[2]Status{from, to}] {
				t.Fatalf("%s -> %s: %v", from, to, got)
			}
		}
	}
}
