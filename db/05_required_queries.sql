-- =====================================================================
-- Section 11 - required queries, as SQL. The API runs the same logic
-- with Ent predicates (see internal/repository/entrepo).
-- =====================================================================

-- 1. List all upcoming events                 GET /api/v1/reports/upcoming-events
SELECT e.id, e.name, e.event_date, v.name AS venue, e.available_tickets
FROM   events e JOIN venues v ON v.id = e.venue_id
WHERE  e.event_date >= CURRENT_DATE AND e.status = 'scheduled'
ORDER  BY e.event_date, e.start_time;

-- 2. Find events with available tickets       GET /api/v1/reports/events-with-available-tickets
SELECT id, name, event_date, available_tickets, total_tickets
FROM   events
WHERE  available_tickets > 0 AND status = 'scheduled' AND event_date >= CURRENT_DATE
ORDER  BY event_date;

-- 3. Find all bookings for a particular event GET /api/v1/events/:id/bookings
SELECT b.id, a.name AS attendee, a.email, b.number_of_tickets, b.status, b.booking_date
FROM   bookings b JOIN attendees a ON a.id = b.attendee_id
WHERE  b.event_id = 2
ORDER  BY b.booking_date DESC;

-- 4. Find all bookings made by an attendee    GET /api/v1/attendees/:id/bookings
SELECT b.id, e.name AS event, e.event_date, b.number_of_tickets, b.status
FROM   bookings b JOIN events e ON e.id = b.event_id
WHERE  b.attendee_id = 1
ORDER  BY b.booking_date DESC;

-- 5. Total tickets booked for each event      GET /api/v1/reports/tickets-per-event
SELECT e.id, e.name,
       COALESCE(SUM(b.number_of_tickets) FILTER (WHERE b.status = 'confirmed'), 0) AS booked_tickets,
       COUNT(b.id) FILTER (WHERE b.status = 'confirmed')                          AS confirmed_bookings,
       e.total_tickets, e.available_tickets
FROM   events e LEFT JOIN bookings b ON b.event_id = e.id
GROUP  BY e.id
ORDER  BY e.event_date, e.id;

-- 6. Events that have reached full capacity   GET /api/v1/reports/full-events
SELECT id, name, event_date, total_tickets
FROM   events
WHERE  available_tickets = 0 AND status <> 'cancelled';

-- 7. Attendees who booked the maximum number of tickets
--                                             GET /api/v1/reports/top-attendees
WITH totals AS (
    SELECT attendee_id, SUM(number_of_tickets) AS total_tickets
    FROM   bookings
    WHERE  status = 'confirmed'
    GROUP  BY attendee_id
)
SELECT a.id, a.name, a.email, t.total_tickets
FROM   totals t JOIN attendees a ON a.id = t.attendee_id
WHERE  t.total_tickets = (SELECT MAX(total_tickets) FROM totals)
ORDER  BY a.id;
