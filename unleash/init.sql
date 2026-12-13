-- Separate database for the Unleash feature flag server, so its tables stay out
-- of the application's schema. Postgres only runs init scripts on an empty data
-- volume; on an existing one, run this once with `make db-psql`.
CREATE DATABASE unleash;
