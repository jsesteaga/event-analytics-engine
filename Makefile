# Run your local Go backend server
run:
	go run .

# Test the Funnel endpoint and pretty-print the JSON output
funnel:
	@curl -s "http://localhost:8080/funnel?steps=page_view,signup,subscription_started&from=2026-03-01&to=2026-03-31" | jq

# Test the Summary endpoint and pretty-print the JSON output
summary:
	@curl -s "http://localhost:8080/summary?from=2026-03-01&to=2026-03-31" | jq

seed:
	@curl -s -X POST http://localhost:8080/events -H "Content-Type: application/json" -d '[{"event_name": "page_view", "user_id": "alice", "occurred_at": "2026-03-02T10:00:00Z"}, {"event_name": "signup", "user_id": "alice", "occurred_at": "2026-03-03T10:00:00Z"}, {"event_name": "subscription_started", "user_id": "alice", "occurred_at": "2026-03-04T10:00:00Z"}, {"event_name": "page_view", "user_id": "bob", "occurred_at": "2026-03-05T10:00:00Z"}, {"event_name": "signup", "user_id": "bob", "occurred_at": "2026-03-06T10:00:00Z"}, {"event_name": "page_view", "user_id": "charlie", "occurred_at": "2026-03-07T10:00:00Z"}]' | jq