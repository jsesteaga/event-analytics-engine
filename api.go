package main

import (
	"encoding/json"
	"net/http"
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
