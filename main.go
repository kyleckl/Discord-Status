package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"golang.org/x/oauth2/google"
	"google.golang.org/api/calendar/v3"
	"google.golang.org/api/option"
)

func main() {
	ctx := context.Background()

	client, err := google.DefaultClient(ctx, calendar.CalendarReadonlyScope)
	if err != nil {
		log.Fatalf("Unable to get Google client %v", err)
	}

	service, err := calendar.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		log.Fatalf("Unable to create Google Calendar Serviec %v", err)
	}

	for {
		// Infinite loop to poll calendar every minute
		checkAndUpdateStatus(ctx, service)
		time.Sleep(1 * time.Minute)
	}
}

func checkAndUpdateStatus(ctx context.Context, srv *calendar.Service) {
	now := time.Now().Format(time.RFC3339)
	events, err := srv.Events.List("primary").
		ShowDeleted(false).
		SingleEvents(true).
		TimeMin(now).
		MaxResults(1).
		OrderBy("startTime").
		Do()
	if err != nil {
		log.Fatalf("Unable to retrieve next event: %v", err)
	}

	if len(events.Items) == 0 {
		fmt.Println("No events found.")
		// TODO: Set an availability status indicating free time
		return
	}

	event := events.Items[0]
	start, _ := time.Parse(time.RFC3339, event.Start.DateTime)
	end, _ := time.Parse(time.RFC3339, event.End.DateTime)

	// Check to see if the closest event is happening now
	if time.Now().After(start) && time.Now().Before(end) {
		fmt.Printf("Currently busy %s\n", event.Summary)
		// Update discord status here
	}

	fmt.Println("Free!")
	// TODO: set an availability status
}
