package main

import (
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	// 1. Catch the --db flag from the command line
	dbPath := flag.String("db", "./pulse.db", "Path to the SQLite database")
	flag.Parse()

	fmt.Printf("Seeding database at %s...\n", *dbPath)

	// 2. Open the database and create the table
	db, err := sql.Open("sqlite3", *dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	createTableSQL := `CREATE TABLE IF NOT EXISTS events (
		event_name TEXT,
		user_id TEXT,
		occurred_at INTEGER,
		properties TEXT
	);`

	if _, err := db.Exec(createTableSQL); err != nil {
		log.Fatalf("Failed to create table: %v", err)
	}

	// 3. Start a transaction for lightning-fast bulk inserts
	tx, err := db.Begin()
	if err != nil {
		log.Fatalf("Failed to begin transaction: %v", err)
	}

	query := "INSERT INTO events (event_name, user_id, occurred_at, properties) VALUES (?, ?, ?, ?)"
	stmt, err := tx.Prepare(query)
	if err != nil {
		log.Fatalf("Failed to prepare statement: %v", err)
	}
	defer stmt.Close()

	// 4. Set up our random data pools
	eventTypes := []string{"page_view", "signup", "subscription_started", "feature_used", "churned"}
	pages := []string{"/home", "/pricing", "/dashboard", "/settings", "/blog"}
	features := []string{"export_csv", "invite_user", "dark_mode", "create_dashboard"}
	plans := []string{"free", "pro"}

	// 5. Generate 60,000 events
	for i := 0; i < 60000; i++ {
		// Random user between u_1 and u_600
		userID := fmt.Sprintf("u_%d", rand.Intn(600)+1)

		// Random time within the last 90 days (90 days * 24 hours)
		hoursAgo := rand.Intn(90 * 24)
		occurredAt := time.Now().Add(-time.Duration(hoursAgo) * time.Hour).Unix()

		// Pick a random event
		eventName := eventTypes[rand.Intn(len(eventTypes))]
		properties := make(map[string]any)

		// Assign properties based on the spec
		switch eventName {
		case "page_view":
			properties["page"] = pages[rand.Intn(len(pages))]
		case "signup":
			properties["plan"] = plans[rand.Intn(len(plans))]
		case "subscription_started":
			plan := plans[rand.Intn(len(plans))]
			properties["plan"] = plan
			if plan == "pro" {
				properties["amount_cents"] = 900
			} else {
				properties["amount_cents"] = 0
			}
		case "feature_used":
			properties["feature_name"] = features[rand.Intn(len(features))]
		case "churned":
			// no properties
		}

		// Marshal the properties map to a JSON string
		propBytes, _ := json.Marshal(properties)
		propString := string(propBytes)

		// Execute the insert into the transaction wrapper
		_, err = stmt.Exec(eventName, userID, occurredAt, propString)
		if err != nil {
			log.Fatalf("Failed to insert row: %v", err)
		}
	}

	// 6. Commit the transaction to save all 60,000 rows to the hard drive at once
	if err := tx.Commit(); err != nil {
		log.Fatalf("Failed to commit transaction: %v", err)
	}

	fmt.Println("Successfully seeded 60,000 events!")
}
