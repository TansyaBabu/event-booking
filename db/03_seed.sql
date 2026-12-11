-- Sample data for trying the required queries in psql.
-- (The API itself starts empty; use the Postman collection to add data.)
BEGIN;

INSERT INTO venues (name, address, max_capacity) VALUES
  ('Grand Hall',       'MG Road, Kochi, Kerala',            500),
  ('Tech Park Arena',  'Infopark Phase 1, Kakkanad, Kochi', 200),
  ('Riverside Lounge', 'Marine Drive, Kochi',                50);

INSERT INTO events (name, description, event_date, start_time, end_time,
                    total_tickets, available_tickets, status, venue_id) VALUES
  ('GoLang Kochi Meetup',  'Monthly Go community meetup',  CURRENT_DATE + 10,
     (CURRENT_DATE + 10) + TIME '18:00', (CURRENT_DATE + 10) + TIME '21:00', 100, 100, 'scheduled', 2),
  ('PostgreSQL Deep Dive', 'Indexes, MVCC and transactions', CURRENT_DATE + 20,
     (CURRENT_DATE + 20) + TIME '10:00', (CURRENT_DATE + 20) + TIME '13:00',  10,  10, 'scheduled', 3),
  ('Kerala Music Night',   'Live fusion concert',           CURRENT_DATE + 30,
     (CURRENT_DATE + 30) + TIME '19:00', (CURRENT_DATE + 30) + TIME '23:00', 400, 400, 'scheduled', 1),
  ('Startup Pitch Day',    'Already happened',              CURRENT_DATE - 5,
     (CURRENT_DATE - 5) + TIME '09:00',  (CURRENT_DATE - 5) + TIME '17:00',  150, 150, 'completed', 2);

INSERT INTO attendees (name, email, phone_number) VALUES
  ('Asha Nair',  'asha@mail.com',  '+919876543210'),
  ('Ravi Kumar', 'ravi@mail.com',  '+919876543211'),
  ('Meera Das',  'meera@mail.com', '+919876543212'),
  ('John Paul',  'john@mail.com',  '+919876543213');

COMMIT;
