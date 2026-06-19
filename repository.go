package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type Repository struct {
	db *sql.DB
}

type SummaryEvents struct {
	EventName string `json:"event_name"`
	Totals    int    `json:"totals"`
}

type DailyCount struct {
	Date      string
	EventName string
	Count     int
}

type Event struct {
	EventName  string         `json:"event_name"`
	UserID     string         `json:"user_id"`
	OccurredAt time.Time      `json:"occurred_at"`
	Properties map[string]any `json:"properties"`
}

type FunnelEventRow struct {
	UserID     string
	EventName  string
	OccurredAt time.Time
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) StoreEvents(events []Event) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	query := "INSERT INTO events (event_name, user_id, occurred_at, properties) VALUES (?, ?, ?, ?)"

	for _, event := range events {

		InputTime := event.OccurredAt
		jsonBytes, err := json.Marshal(event.Properties)
		if err != nil {
			tx.Rollback()
			return err
		}
		NewEventString := string(jsonBytes)
		_, err = tx.Exec(query, event.EventName, event.UserID, InputTime, NewEventString)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

func (r *Repository) GetDailyCounts(from time.Time, to time.Time) ([]DailyCount, error) {
	exclusiveTo := to.AddDate(0, 0, 1)

	query := `
        SELECT 
            DATE(occurred_at) as day, 
            event_name, 
            COUNT(*) as count
        FROM events
        WHERE occurred_at >= ? AND occurred_at < ?
        GROUP BY day, event_name
        ORDER BY day ASC;
    `

	rows, err := r.db.Query(query, from, exclusiveTo)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := []DailyCount{}

	for rows.Next() {
		var dc DailyCount
		err := rows.Scan(&dc.Date, &dc.EventName, &dc.Count)
		if err != nil {
			return nil, err
		}
		counts = append(counts, dc)
	}

	return counts, nil
}

func (r *Repository) GetFunnelEvents(steps []string, from time.Time, to time.Time) ([]FunnelEventRow, error) {
	exclusiveTo := to.AddDate(0, 0, 1)

	placeholders := make([]string, len(steps))
	queryArgs := make([]interface{}, len(steps)+2)
	queryArgs[0] = from
	queryArgs[1] = exclusiveTo

	for i, step := range steps {
		placeholders[i] = "?"
		queryArgs[i+2] = step
	}

	query := fmt.Sprintf(`
		SELECT user_id, event_name, occurred_at
		FROM events
		WHERE occurred_at >= ? AND occurred_at < ? AND event_name IN (%s)
		ORDER BY user_id, occurred_at ASC;
	`, strings.Join(placeholders, ", "))

	rows, err := r.db.Query(query, queryArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var eventRows []FunnelEventRow
	for rows.Next() {
		var row FunnelEventRow
		if err := rows.Scan(&row.UserID, &row.EventName, &row.OccurredAt); err != nil {
			return nil, err
		}
		eventRows = append(eventRows, row)
	}

	return eventRows, nil
}
