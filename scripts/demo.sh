#!/usr/bin/env bash
# Walks through the API with curl, printing each request and response.
# Useful for screenshots: run it against a running server.
#   ./scripts/demo.sh              (default http://localhost:8080)
#   BASE=http://host:port ./scripts/demo.sh
set -u
BASE=${BASE:-http://localhost:8080}/api/v1
DATE=$(date -d "+30 days" +%F 2>/dev/null || date -v+30d +%F)
TS=$(date +%s)

call() { # method path [json]
  printf '\n\033[1;34m==> %s %s\033[0m\n' "$1" "$2"
  [ -n "${3:-}" ] && printf '%s\n' "$3"
  if [ -n "${3:-}" ]; then
    curl -s -w '\n\033[1;33mHTTP %{http_code}\033[0m\n' -X "$1" "$BASE$2" -H 'Content-Type: application/json' -d "$3"
  else
    curl -s -w '\n\033[1;33mHTTP %{http_code}\033[0m\n' -X "$1" "$BASE$2"
  fi
}
id() { curl -s -X "$1" "$BASE$2" -H 'Content-Type: application/json' -d "$3" | sed -n 's/^{"id":\([0-9]*\).*/\1/p'; }

echo "### SUCCESS CASES"
VENUE=$(id POST /venues "{\"name\":\"Grand Hall $TS\",\"address\":\"MG Road, Kochi\",\"max_capacity\":100}")
call GET /venues/$VENUE
EVENT=$(id POST /events "{\"name\":\"GoLang Kochi Meetup\",\"event_date\":\"$DATE\",\"start_time\":\"18:00\",\"end_time\":\"21:00\",\"venue_id\":$VENUE,\"total_tickets\":10}")
call GET /events/$EVENT
ATT=$(id POST /attendees "{\"name\":\"Asha Nair\",\"email\":\"asha.$TS@mail.com\",\"phone_number\":\"+919876543210\"}")
call GET /attendees/$ATT
call POST /bookings "{\"attendee_id\":$ATT,\"event_id\":$EVENT,\"number_of_tickets\":4}"
call GET "/events?search=golang&date=$DATE&status=scheduled&page=1&limit=5"
call GET /attendees/$ATT/bookings
call GET /reports/tickets-per-event
call GET /reports/top-attendees

echo; echo "### FAILURE CASES"
call POST /bookings "{\"attendee_id\":$ATT,\"event_id\":$EVENT,\"number_of_tickets\":7}"
call POST /bookings "{\"attendee_id\":$ATT,\"event_id\":$EVENT,\"number_of_tickets\":-1}"
call POST /bookings "{\"attendee_id\":999999,\"event_id\":$EVENT,\"number_of_tickets\":1}"
call POST /attendees "{\"name\":\"Copy\",\"email\":\"asha.$TS@mail.com\",\"phone_number\":\"9876543210\"}"
call POST /attendees '{"name":"Bad","email":"not-an-email","phone_number":"9876543210"}'
call POST /attendees '{"name": "Broken", '
call POST /attendees ''
call POST /events "{\"name\":\"Typed\",\"event_date\":\"$DATE\",\"start_time\":\"10:00\",\"end_time\":\"11:00\",\"venue_id\":$VENUE,\"total_tickets\":\"ten\"}"
call POST /events "{\"name\":\"Too big\",\"event_date\":\"$DATE\",\"start_time\":\"10:00\",\"end_time\":\"11:00\",\"venue_id\":$VENUE,\"total_tickets\":500}"
call POST /events "{\"name\":\"Bad date\",\"event_date\":\"2026-02-30\",\"start_time\":\"10:00\",\"end_time\":\"11:00\",\"venue_id\":$VENUE,\"total_tickets\":5}"
call GET /events/999999
call DELETE /venues/$VENUE
