package main

import (
	"encoding/json"
	"testing"
)

func TestInsertPulse(t *testing.T) {

	path := ":memory:"
	db := InitializeDB(path)

	defer db.Close()

	jsonInsertPulse := `[
	{
		"event_name": "page_view",
		"user_id": "u_8821",
		"occurred_at": "2024-03-15T14:22:00Z",
		"properties": {
		"page": "/pricing"
		}
	},
	{
		"event_name": "signup",
		"user_id": "u_8821",
		"occurred_at": "2024-03-15T14:23:41Z",
		"properties": {
		"plan": "free"
		}
	}
	]`

	var testEvents []Event

	err := json.Unmarshal([]byte(jsonInsertPulse), &testEvents)
	if err != nil {
		t.Fatalf("error message: %v", err)
	}

	query := "INSERT INTO events (event_name, user_id, occurred_at, properties) VALUES (?, ?, ?, ?)"

	for _, event := range testEvents {

		InputTime := event.OccurredAt
		jsonBytes, err := json.Marshal(event.Properties)
		if err != nil {
			t.Fatalf("Failed to Marshal event.Properties: %v", err)
		}
		NewEventString := string(jsonBytes)
		_, err = db.Exec(query, event.EventName, event.UserID, InputTime, NewEventString)
		if err != nil {
			t.Fatalf("Failed to insert data: %v", err)
		}
	}

	var count int

	err = db.QueryRow("SELECT COUNT(*) FROM events").Scan(&count)
	if err != nil {
		t.Fatalf("Failed to count rows: %v", err)
	}

	if count != 2 {
		t.Errorf("Expected exactly 2 events in the database, but got %d", count)
	}

}
