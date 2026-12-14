-- Ball possession from api.fifa.com (issue #88) on a database created before the columns existed.
ALTER TABLE match
    ADD COLUMN home_possession double precision CHECK (home_possession >= 0 AND home_possession <= 100),
    ADD COLUMN away_possession double precision CHECK (away_possession >= 0 AND away_possession <= 100);
