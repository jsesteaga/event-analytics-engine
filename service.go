package main

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"time"
)

var ErrUserNotFound = errors.New("user not found")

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

type RetentionResponse struct {
	EntryEvent  string   `json:"entry_event"`
	ReturnEvent string   `json:"return_event"`
	From        string   `json:"from"`
	To          string   `json:"to"`
	Weeks       int      `json:"weeks"`
	Cohorts     []Cohort `json:"cohorts"`
}

type Cohort struct {
	Week       string     `json:"week"`
	CohortSize int        `json:"cohort_size"`
	Retention  []*float64 `json:"retention"`
}

type TimelineResponse struct {
	UserID     string          `json:"user_id"`
	From       string          `json:"from,omitempty"`
	To         string          `json:"to,omitempty"`
	EventCount int             `json:"event_count"`
	Events     []TimelineEvent `json:"events"`
}

func isoWeekKey(t time.Time) string {
	year, week := t.UTC().ISOWeek()
	return fmt.Sprintf("%d-W%02d", year, week)
}

func startOfISOWeek(t time.Time) time.Time {
	t = t.UTC()
	weekday := int(t.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	monday := t.AddDate(0, 0, -(weekday - 1))
	return time.Date(monday.Year(), monday.Month(), monday.Day(), 0, 0, 0, 0, time.UTC)
}

func roundToTwoDecimals(val float64) float64 {
	return math.Round(val*100) / 100
}

func (s *Service) GetRetention(entryEvent, returnEvent string, from, to time.Time, weeks int) (RetentionResponse, error) {
	entryEvents, err := s.repo.GetEntryEvents(entryEvent, from, to)
	if err != nil {
		return RetentionResponse{}, err
	}

	firstEntryByUser := make(map[string]time.Time)
	for _, event := range entryEvents {
		existing, ok := firstEntryByUser[event.UserID]
		if !ok || event.OccurredAt.Before(existing) {
			firstEntryByUser[event.UserID] = event.OccurredAt
		}
	}

	cohortUsers := make(map[string][]string)
	for userID, entryTime := range firstEntryByUser {
		week := isoWeekKey(entryTime)
		cohortUsers[week] = append(cohortUsers[week], userID)
	}

	allUserIDs := make([]string, 0, len(firstEntryByUser))
	for userID := range firstEntryByUser {
		allUserIDs = append(allUserIDs, userID)
	}

	returnEvents, err := s.repo.GetReturnEvents(returnEvent, allUserIDs)
	if err != nil {
		return RetentionResponse{}, err
	}

	returnsByUser := make(map[string][]time.Time)
	for _, event := range returnEvents {
		returnsByUser[event.UserID] = append(returnsByUser[event.UserID], event.OccurredAt)
	}

	weekKeys := make([]string, 0, len(cohortUsers))
	for week := range cohortUsers {
		weekKeys = append(weekKeys, week)
	}
	sort.Strings(weekKeys)

	cohorts := make([]Cohort, 0, len(weekKeys))
	for _, week := range weekKeys {
		users := cohortUsers[week]
		cohortSize := len(users)

		retention := make([]*float64, weeks)
		weekZero := 1.0
		retention[0] = &weekZero

		entryWeekStart, err := parseISOWeekKey(week)
		if err != nil {
			return RetentionResponse{}, err
		}

		for w := 1; w < weeks; w++ {
			targetWeekStart := entryWeekStart.AddDate(0, 0, 7*w)
			returned := 0

			for _, userID := range users {
				entryTime := firstEntryByUser[userID]
				for _, returnTime := range returnsByUser[userID] {
					if returnTime.Before(entryTime) {
						continue
					}
					if startOfISOWeek(returnTime).Equal(targetWeekStart) {
						returned++
						break
					}
				}
			}

			var rate float64
			if cohortSize > 0 {
				rate = roundToTwoDecimals(float64(returned) / float64(cohortSize))
			}
			retention[w] = &rate
		}

		cohorts = append(cohorts, Cohort{
			Week:       week,
			CohortSize: cohortSize,
			Retention:  retention,
		})
	}

	return RetentionResponse{
		EntryEvent:  entryEvent,
		ReturnEvent: returnEvent,
		From:        from.Format("2006-01-02"),
		To:          to.Format("2006-01-02"),
		Weeks:       weeks,
		Cohorts:     cohorts,
	}, nil
}

func parseISOWeekKey(weekKey string) (time.Time, error) {
	var year, week int
	_, err := fmt.Sscanf(weekKey, "%d-W%d", &year, &week)
	if err != nil {
		return time.Time{}, err
	}

	jan4 := time.Date(year, time.January, 4, 0, 0, 0, 0, time.UTC)
	weekday := int(jan4.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	weekOneMonday := jan4.AddDate(0, 0, -(weekday - 1))
	return weekOneMonday.AddDate(0, 0, (week-1)*7), nil
}

func (s *Service) GetTimeline(userID, fromStr, toStr string) (TimelineResponse, error) {
	exists, err := s.repo.UserExists(userID)
	if err != nil {
		return TimelineResponse{}, err
	}
	if !exists {
		return TimelineResponse{}, ErrUserNotFound
	}

	var fromPtr, toPtr *time.Time
	if fromStr != "" {
		fromTime, err := time.Parse("2006-01-02", fromStr)
		if err != nil {
			return TimelineResponse{}, fmt.Errorf("invalid from date: %w", err)
		}
		fromPtr = &fromTime
	}
	if toStr != "" {
		toTime, err := time.Parse("2006-01-02", toStr)
		if err != nil {
			return TimelineResponse{}, fmt.Errorf("invalid to date: %w", err)
		}
		toPtr = &toTime
	}

	events, err := s.repo.GetUserEvents(userID, fromPtr, toPtr)
	if err != nil {
		return TimelineResponse{}, err
	}

	return TimelineResponse{
		UserID:     userID,
		From:       fromStr,
		To:         toStr,
		EventCount: len(events),
		Events:     events,
	}, nil
}
