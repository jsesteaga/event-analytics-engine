package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

func parseOccurredAt(value any) (time.Time, error) {
	switch v := value.(type) {
	case time.Time:
		return v, nil
	case string:
		formats := []string{
			time.RFC3339,
			time.RFC3339Nano,
			"2006-01-02 15:04:05-07:00",
			"2006-01-02 15:04:05 +00:00",
			"2006-01-02 15:04:05 -0700 MST",
			"2006-01-02 15:04:05 +0000 UTC",
		}
		for _, layout := range formats {
			if t, err := time.Parse(layout, v); err == nil {
				return t, nil
			}
		}
		if unix, err := strconv.ParseInt(v, 10, 64); err == nil {
			return time.Unix(unix, 0), nil
		}
		return time.Time{}, fmt.Errorf("unsupported occurred_at string: %q", v)
	case int64:
		return time.Unix(v, 0), nil
	case int:
		return time.Unix(int64(v), 0), nil
	case float64:
		return time.Unix(int64(v), 0), nil
	case []byte:
		return parseOccurredAt(string(v))
	default:
		return time.Time{}, fmt.Errorf("unsupported occurred_at type: %T", value)
	}
}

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

type UserEventRow struct {
	UserID     string
	OccurredAt time.Time
}

type TimelineEvent struct {
	EventName  string         `json:"event_name"`
	OccurredAt time.Time      `json:"occurred_at"`
	Properties map[string]any `json:"properties"`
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
            CASE
                WHEN typeof(occurred_at) IN ('integer', 'real') THEN date(CAST(occurred_at AS INTEGER), 'unixepoch')
                ELSE substr(CAST(occurred_at AS TEXT), 1, 10)
            END as day,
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
		var day sql.NullString
		err := rows.Scan(&day, &dc.EventName, &dc.Count)
		if err != nil {
			return nil, err
		}
		if !day.Valid || day.String == "" {
			continue
		}
		dc.Date = day.String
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
		var occurredAt any
		if err := rows.Scan(&row.UserID, &row.EventName, &occurredAt); err != nil {
			return nil, err
		}
		row.OccurredAt, err = parseOccurredAt(occurredAt)
		if err != nil {
			return nil, err
		}
		eventRows = append(eventRows, row)
	}

	return eventRows, nil
}

func (r *Repository) GetEntryEvents(entryEvent string, from, to time.Time) ([]UserEventRow, error) {
	exclusiveTo := to.AddDate(0, 0, 1)

	rows, err := r.db.Query(`
		SELECT user_id, occurred_at
		FROM events
		WHERE event_name = ? AND occurred_at >= ? AND occurred_at < ?
		ORDER BY user_id, occurred_at ASC
	`, entryEvent, from, exclusiveTo)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []UserEventRow
	for rows.Next() {
		var row UserEventRow
		var occurredAt any
		if err := rows.Scan(&row.UserID, &occurredAt); err != nil {
			return nil, err
		}
		row.OccurredAt, err = parseOccurredAt(occurredAt)
		if err != nil {
			return nil, err
		}
		events = append(events, row)
	}

	return events, nil
}

func (r *Repository) GetReturnEvents(returnEvent string, userIDs []string) ([]UserEventRow, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}

	placeholders := make([]string, len(userIDs))
	args := make([]interface{}, len(userIDs)+1)
	args[0] = returnEvent
	for i, id := range userIDs {
		placeholders[i] = "?"
		args[i+1] = id
	}

	query := fmt.Sprintf(`
		SELECT user_id, occurred_at
		FROM events
		WHERE event_name = ? AND user_id IN (%s)
		ORDER BY user_id, occurred_at ASC
	`, strings.Join(placeholders, ", "))

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []UserEventRow
	for rows.Next() {
		var row UserEventRow
		var occurredAt any
		if err := rows.Scan(&row.UserID, &occurredAt); err != nil {
			return nil, err
		}
		row.OccurredAt, err = parseOccurredAt(occurredAt)
		if err != nil {
			return nil, err
		}
		events = append(events, row)
	}

	return events, nil
}

func (r *Repository) UserExists(userID string) (bool, error) {
	var exists int
	err := r.db.QueryRow("SELECT 1 FROM events WHERE user_id = ? LIMIT 1", userID).Scan(&exists)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (r *Repository) GetUserEvents(userID string, from, to *time.Time) ([]TimelineEvent, error) {
	query := "SELECT event_name, occurred_at, properties FROM events WHERE user_id = ?"
	args := []interface{}{userID}

	if from != nil {
		query += " AND occurred_at >= ?"
		args = append(args, *from)
	}
	if to != nil {
		exclusiveTo := to.AddDate(0, 0, 1)
		query += " AND occurred_at < ?"
		args = append(args, exclusiveTo)
	}

	query += " ORDER BY occurred_at ASC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []TimelineEvent
	for rows.Next() {
		var event TimelineEvent
		var occurredAt any
		var propsJSON sql.NullString
		if err := rows.Scan(&event.EventName, &occurredAt, &propsJSON); err != nil {
			return nil, err
		}
		event.OccurredAt, err = parseOccurredAt(occurredAt)
		if err != nil {
			return nil, err
		}
		if propsJSON.Valid && propsJSON.String != "" {
			if err := json.Unmarshal([]byte(propsJSON.String), &event.Properties); err != nil {
				return nil, err
			}
		}
		if event.Properties == nil {
			event.Properties = map[string]any{}
		}
		events = append(events, event)
	}

	return events, nil
}
