package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

const defaultBaseURL = "http://localhost:8080"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	baseURL := os.Getenv("PULSE_URL")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}

	switch os.Args[1] {
	case "summary":
		runSummary(baseURL, os.Args[2:])
	case "funnel":
		runFunnel(baseURL, os.Args[2:])
	case "retention":
		runRetention(baseURL, os.Args[2:])
	case "timeline":
		runTimeline(baseURL, os.Args[2:])
	case "seed":
		runSeed(baseURL, os.Args[2:])
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`pulse - simple CLI for the event analytics API

Make sure the server is running first:  make run

Usage:
  pulse summary   --from YYYY-MM-DD --to YYYY-MM-DD
  pulse funnel    --steps a,b,c       --from YYYY-MM-DD --to YYYY-MM-DD
  pulse retention --entry EVENT       --return EVENT    --from YYYY-MM-DD --to YYYY-MM-DD [--weeks 4]
  pulse timeline  --user USER_ID      [--from YYYY-MM-DD] [--to YYYY-MM-DD]
  pulse seed

Environment:
  PULSE_URL   API base URL (default: http://localhost:8080)

Examples:
  pulse summary --from 2026-03-01 --to 2026-03-31
  pulse funnel --steps page_view,signup,subscription_started --from 2026-03-01 --to 2026-03-31
  pulse retention --entry signup --return feature_used --from 2026-03-01 --to 2026-03-31
  pulse timeline --user alice
  pulse seed`)
}

func runSummary(baseURL string, args []string) {
	fs := flag.NewFlagSet("summary", flag.ExitOnError)
	from := fs.String("from", "2026-03-01", "start date (YYYY-MM-DD)")
	to := fs.String("to", "2026-03-31", "end date (YYYY-MM-DD)")
	fs.Parse(args)

	url := fmt.Sprintf("%s/summary?from=%s&to=%s", baseURL, *from, *to)
	getJSON(url)
}

func runFunnel(baseURL string, args []string) {
	fs := flag.NewFlagSet("funnel", flag.ExitOnError)
	steps := fs.String("steps", "page_view,signup,subscription_started", "comma-separated funnel steps")
	from := fs.String("from", "2026-03-01", "start date (YYYY-MM-DD)")
	to := fs.String("to", "2026-03-31", "end date (YYYY-MM-DD)")
	fs.Parse(args)

	url := fmt.Sprintf("%s/funnel?steps=%s&from=%s&to=%s", baseURL, *steps, *from, *to)
	getJSON(url)
}

func runRetention(baseURL string, args []string) {
	fs := flag.NewFlagSet("retention", flag.ExitOnError)
	entry := fs.String("entry", "signup", "entry event name")
	ret := fs.String("return", "feature_used", "return event name")
	from := fs.String("from", "2026-03-01", "start date (YYYY-MM-DD)")
	to := fs.String("to", "2026-03-31", "end date (YYYY-MM-DD)")
	weeks := fs.Int("weeks", 4, "number of weeks (max 8)")
	fs.Parse(args)

	url := fmt.Sprintf("%s/retention?entry_event=%s&return_event=%s&from=%s&to=%s&weeks=%d",
		baseURL, *entry, *ret, *from, *to, *weeks)
	getJSON(url)
}

func runTimeline(baseURL string, args []string) {
	fs := flag.NewFlagSet("timeline", flag.ExitOnError)
	user := fs.String("user", "", "user id (required)")
	from := fs.String("from", "", "optional start date (YYYY-MM-DD)")
	to := fs.String("to", "", "optional end date (YYYY-MM-DD)")
	fs.Parse(args)

	if *user == "" {
		fmt.Fprintln(os.Stderr, "timeline requires --user")
		os.Exit(1)
	}

	url := fmt.Sprintf("%s/users/%s/timeline", baseURL, *user)
	params := []string{}
	if *from != "" {
		params = append(params, "from="+*from)
	}
	if *to != "" {
		params = append(params, "to="+*to)
	}
	if len(params) > 0 {
		url += "?" + strings.Join(params, "&")
	}
	getJSON(url)
}

func runSeed(baseURL string, args []string) {
	fs := flag.NewFlagSet("seed", flag.ExitOnError)
	fs.Parse(args)

	payload := []map[string]any{
		{"event_name": "page_view", "user_id": "alice", "occurred_at": "2026-03-02T10:00:00Z"},
		{"event_name": "signup", "user_id": "alice", "occurred_at": "2026-03-03T10:00:00Z"},
		{"event_name": "subscription_started", "user_id": "alice", "occurred_at": "2026-03-04T10:00:00Z"},
		{"event_name": "feature_used", "user_id": "alice", "occurred_at": "2026-03-10T10:00:00Z"},
		{"event_name": "page_view", "user_id": "bob", "occurred_at": "2026-03-05T10:00:00Z"},
		{"event_name": "signup", "user_id": "bob", "occurred_at": "2026-03-06T10:00:00Z"},
		{"event_name": "feature_used", "user_id": "bob", "occurred_at": "2026-03-20T10:00:00Z"},
		{"event_name": "page_view", "user_id": "charlie", "occurred_at": "2026-03-07T10:00:00Z"},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	resp, err := http.Post(baseURL+"/events", "application/json", bytes.NewReader(body))
	if err != nil {
		fmt.Fprintf(os.Stderr, "could not reach server at %s — is it running? (make run)\n", baseURL)
		os.Exit(1)
	}
	defer resp.Body.Close()

	out, _ := io.ReadAll(resp.Body)
	prettyPrint(out)
}

func getJSON(url string) {
	resp, err := http.Get(url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "could not reach server — is it running? (make run)\n")
		os.Exit(1)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if resp.StatusCode >= 400 {
		fmt.Fprintf(os.Stderr, "error %d: %s\n", resp.StatusCode, string(body))
		os.Exit(1)
	}

	prettyPrint(body)
}

func prettyPrint(body []byte) {
	var formatted json.RawMessage
	if err := json.Unmarshal(body, &formatted); err != nil {
		fmt.Println(string(body))
		return
	}
	pretty, err := json.MarshalIndent(formatted, "", "  ")
	if err != nil {
		fmt.Println(string(body))
		return
	}
	fmt.Println(string(pretty))
}
