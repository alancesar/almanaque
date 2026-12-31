-- Curated stadium attributes that FIFA's API returns as null across every
-- World Cup season (capacity, opening year, coordinates and photo).
--
-- Only the schema is here. The rows come from the CSV uploaded to the admin
-- (tools/stadium-metadata/stadiums.csv), before or after FIFA ingestion populates
-- stadium: there is no foreign key to it.
CREATE TABLE stadium_metadata (
    stadium_id bigint NOT NULL,
    capacity bigint CHECK (capacity > 0),
    opened_year integer CHECK (opened_year BETWEEN 1850 AND 2100),
    latitude double precision CHECK (latitude BETWEEN -90 AND 90),
    longitude double precision CHECK (longitude BETWEEN -180 AND 180),
    photo_url text,
    -- The file's page, where Wikimedia keeps the full credit and the licence terms.
    photo_source_url text CHECK (photo_source_url <> ''),
    -- NULL when unknown, which only happens with a photo free of copyright.
    photo_author text CHECK (photo_author <> ''),
    -- The licence as Wikimedia names it ("CC BY-SA 4.0").
    photo_license text CHECK (photo_license <> ''),
    -- NULL for the ones with no text to link to ("Public domain").
    photo_license_url text CHECK (photo_license_url <> ''),
    CONSTRAINT stadium_metadata_pkey PRIMARY KEY (stadium_id),
    CONSTRAINT stadium_metadata_coords_pair CHECK ((latitude IS NULL) = (longitude IS NULL))
);
