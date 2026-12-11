-- The booking transaction the service runs, written as plain SQL.
-- psql -v attendee=1 -v event=2 -v qty=3 -f db/04_book_ticket.sql
\set ON_ERROR_STOP on
BEGIN;
  -- 1. lock the event row: parallel bookings for this event wait here
  SELECT id, available_tickets, status FROM events WHERE id = :event FOR UPDATE;

  -- 2. take the tickets only if enough are left (0 rows => not enough)
  UPDATE events
     SET available_tickets = available_tickets - :qty, updated_at = now()
   WHERE id = :event AND status = 'scheduled' AND available_tickets >= :qty
  RETURNING id, available_tickets;

  -- 3. record the booking
  INSERT INTO bookings (attendee_id, event_id, number_of_tickets)
  VALUES (:attendee, :event, :qty)
  RETURNING id, status, booking_date;
COMMIT;
