package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type API struct {
	service *Service
}

func NewAPI(service *Service) *API {
	return &API{service: service}
}

func (a *API) HandlePostEvents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var events []Event

	err := json.NewDecoder(r.Body).Decode(&events)
	if err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	result, err := a.service.ProcessEvents(events)
	if err != nil {
		http.Error(w, "Failed to save events: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if len(result.Errors) > 0 {
		w.WriteHeader(http.StatusMultiStatus) //207
	} else {
		w.WriteHeader(http.StatusAccepted) //202
	}
	json.NewEncoder(w).Encode(result)
}

func (a *API) HandleSummary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")

	if fromStr == "" || toStr == "" {
		http.Error(w, "Missing 'from' or 'to' parameters", http.StatusBadRequest)
		return
	}

	fromTime, err := time.Parse("2006-01-02", fromStr)
	if err != nil {
		http.Error(w, "Invalid 'from' format. Use YYYY-MM-DD", http.StatusBadRequest)
		return
	}

	toTime, err := time.Parse("2006-01-02", toStr)
	if err != nil {
		http.Error(w, "Invalid 'to' format. Use YYYY-MM-DD", http.StatusBadRequest)
		return
	}

	summaryResponse, err := a.service.GetSummary(fromTime, toTime)
	if err != nil {
		http.Error(w, "Failed to get summary: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK) // 200 OK
	json.NewEncoder(w).Encode(summaryResponse)
}

func (a *API) HandleGetFunnel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var stepsRet []string

	steps := r.URL.Query().Get("steps")
	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")

	if steps == "" || fromStr == "" || toStr == "" {
		http.Error(w, "Missing 'from' or 'to' parameters", http.StatusBadRequest)
		return
	}

	stepsRet = strings.Split(steps, ",")

	fromTime, err := time.Parse("2006-01-02", fromStr)
	if err != nil {
		http.Error(w, "Invalid 'from' format. Use YYYY-MM-DD", http.StatusBadRequest)
		return
	}

	toTime, err := time.Parse("2006-01-02", toStr)
	if err != nil {
		http.Error(w, "Invalid 'to' format. Use YYYY-MM-DD", http.StatusBadRequest)
		return
	}

	funnelResponse, err := a.service.GetFunnel(stepsRet, fromTime, toTime)
	if err != nil {
		http.Error(w, "Failed to get funnel Response: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK) // 200 OK
	json.NewEncoder(w).Encode(funnelResponse)

}

func (a *API) HandleRetention(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	entryEvent := r.URL.Query().Get("entry_event")
	returnEvent := r.URL.Query().Get("return_event")
	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")
	weeksStr := r.URL.Query().Get("weeks")

	weeks := 4
	if weeksStr != "" {
		parsedWeeks, err := strconv.Atoi(weeksStr)
		if err != nil {
			http.Error(w, "Invalid 'weeks' parameter", http.StatusBadRequest)
			return
		}
		weeks = parsedWeeks
	}

	if entryEvent == "" || returnEvent == "" || fromStr == "" || toStr == "" {
		http.Error(w, "Missing required parameters", http.StatusBadRequest)
		return
	}
	if weeks > 8 {
		http.Error(w, "More than 8 weeks requested on retention", http.StatusBadRequest)
		return
	}
	if weeks < 1 {
		http.Error(w, "Invalid 'weeks' parameter", http.StatusBadRequest)
		return
	}

	fromTime, err := time.Parse("2006-01-02", fromStr)
	if err != nil {
		http.Error(w, "Invalid 'from' format. Use YYYY-MM-DD", http.StatusBadRequest)
		return
	}

	toTime, err := time.Parse("2006-01-02", toStr)
	if err != nil {
		http.Error(w, "Invalid 'to' format. Use YYYY-MM-DD", http.StatusBadRequest)
		return
	}

	response, err := a.service.GetRetention(entryEvent, returnEvent, fromTime, toTime, weeks)
	if err != nil {
		http.Error(w, "Failed to get retention: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func (a *API) HandleTimeline(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 3 || parts[0] != "users" || parts[2] != "timeline" {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}
	userID := parts[1]

	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")

	response, err := a.service.GetTimeline(userID, fromStr, toStr)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(map[string]string{"error": "user not found"})
			return
		}
		http.Error(w, "Failed to get timeline: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
