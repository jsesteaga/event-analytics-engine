package main

import (
	"math"
	"time"
)

type Service struct {
	repo *Repository
}

type EventCount = map[string]int

type EventError struct {
	Index  int    `json:"index"`
	Reason string `json:"reason"`
}

type PostEventsResponse struct {
	Inserted int          `json:"inserted"`
	Errors   []EventError `json:"errors"`
}

type DaySummary struct {
	Date   string         `json:"date"`
	Counts map[string]int `json:"counts"`
}

type GetSummaryResponse struct {
	From   string         `json:"from"`
	To     string         `json:"to"`
	Events []string       `json:"events"`
	Days   []DaySummary   `json:"days"`
	Totals map[string]int `json:"totals"`
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ProcessEvents(events []Event) (PostEventsResponse, error) {
	var validEvents []Event
	eventErrors := []EventError{}
	for i, event := range events {
		if event.EventName == "" {
			eventErrors = append(eventErrors, EventError{Index: i, Reason: "event_name is required"})
			continue
		}
		if event.UserID == "" {
			eventErrors = append(eventErrors, EventError{Index: i, Reason: "user_id is required"})
			continue
		}
		if event.OccurredAt.IsZero() {
			eventErrors = append(eventErrors, EventError{Index: i, Reason: "occurred_at is required"})
			continue
		}

		validEvents = append(validEvents, event)
	}

	if len(validEvents) > 0 {
		err := s.repo.StoreEvents(validEvents)
		if err != nil {
			return PostEventsResponse{}, err
		}
	}

	return PostEventsResponse{
		Inserted: len(validEvents),
		Errors:   eventErrors,
	}, nil
}

func (s *Service) GetSummary(from time.Time, to time.Time) (GetSummaryResponse, error) {
	dbCounts, err := s.repo.GetDailyCounts(from, to)
	if err != nil {
		return GetSummaryResponse{}, err
	}

	// type EventCount := make(map[string]int)  event name to count map + cleanup for later

	totals := make(map[string]int)
	eventsMap := make(map[string]bool)
	countsByDate := make(map[string]EventCount) // Maps Date -> EventName -> Count

	for _, row := range dbCounts {
		eventsMap[row.EventName] = true
		totals[row.EventName] += row.Count

		if countsByDate[row.Date] == nil {
			countsByDate[row.Date] = make(EventCount)
		}
		countsByDate[row.Date][row.EventName] = row.Count
	}

	eventsList := []string{}
	for eventName := range eventsMap {
		eventsList = append(eventsList, eventName)
	}

	var days []DaySummary

	for current := from; !current.After(to); current = current.AddDate(0, 0, 1) {
		dateString := current.Format("2006-01-02")

		dayCounts := countsByDate[dateString]
		if dayCounts == nil {
			dayCounts = make(EventCount)
		}

		for _, ev := range eventsList {
			if _, exists := dayCounts[ev]; !exists {
				dayCounts[ev] = 0
			}
		}

		days = append(days, DaySummary{
			Date:   dateString,
			Counts: dayCounts,
		})
	}

	return GetSummaryResponse{
		From:   from.Format("2006-01-02"),
		To:     to.Format("2006-01-02"),
		Events: eventsList,
		Days:   days,
		Totals: totals,
	}, nil
}

type FunnelStep struct {
	EventName              string   `json:"event_name"`
	Users                  int      `json:"users"`
	ConversionFromPrevious *float64 `json:"conversion_from_previous"`
	ConversionFromTop      *float64 `json:"conversion_from_top"`
}

type GetFunnelResponse struct {
	From  string       `json:"from"`
	To    string       `json:"to"`
	Steps []FunnelStep `json:"steps"`
}

func roundToThreeDecimals(val float64) float64 {
	return math.Round(val*1000) / 1000
}

func (s *Service) GetFunnel(steps []string, from time.Time, to time.Time) (GetFunnelResponse, error) {
	dbEvents, err := s.repo.GetFunnelEvents(steps, from, to)
	if err != nil {
		return GetFunnelResponse{}, err
	}

	userProgress := make(map[string]int) //all step 0

	for _, event := range dbEvents {
		// _, exists := userProgress[event.UserID]
		// if !exists{
		// 	userProgress[event.UserID] = 0
		// }
		currentStepIndex := userProgress[event.UserID]

		if currentStepIndex >= len(steps) {
			continue
		}

		targetEventName := steps[currentStepIndex]

		if event.EventName == targetEventName {
			userProgress[event.UserID] = currentStepIndex + 1
		}
	}

	stepCounts := make([]int, len(steps))

	for _, finalStepIndex := range userProgress {
		for i := 0; i < finalStepIndex; i++ {
			stepCounts[i]++
		}
	}

	var funnelSteps []FunnelStep

	for i := 0; i < len(steps); i++ {
		step := FunnelStep{
			EventName: steps[i],
			Users:     stepCounts[i],
		}

		if i == 0 {
			// SPEC REQUIREMENT FOR STEP 1:
			// 'conversion_from_previous' is null (handled by leaving it nil)
			// 'conversion_from_top' is always 1.0
			topDefault := 1.0
			step.ConversionFromTop = &topDefault
		} else {
			// FOR ALL OTHER STEPS: Calculate the drop-off math
			var convPrev float64 = 0
			var convTop float64 = 0

			// Prevent division by zero! Only divide if the previous step had > 0 users.
			if stepCounts[i-1] > 0 {
				convPrev = float64(stepCounts[i]) / float64(stepCounts[i-1])
			}

			// Prevent division by zero! Only divide if the very first step had > 0 users.
			if stepCounts[0] > 0 {
				convTop = float64(stepCounts[i]) / float64(stepCounts[0])
			}

			// Round the results to 3 decimal places using your helper function
			roundedPrev := roundToThreeDecimals(convPrev)
			roundedTop := roundToThreeDecimals(convTop)

			// Assign the pointers to the struct
			step.ConversionFromPrevious = &roundedPrev
			step.ConversionFromTop = &roundedTop
		}

		// Add this finished step to our final list
		funnelSteps = append(funnelSteps, step)
	}

	return GetFunnelResponse{
		From:  from.Format("2006-01-02"),
		To:    to.Format("2006-01-02"),
		Steps: funnelSteps,
	}, nil
}
