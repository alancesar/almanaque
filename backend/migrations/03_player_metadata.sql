-- Curated names and photos of the players: FIFA's API sends the surname in upper
-- case, most of the time without diacritics ("Ivan PERISIC"), and has pictures of
-- the World Cups since 2022 only. FIFA's names and pictures stay in player.
--
-- Only the schema is here. The rows come from the CSVs uploaded to the admin
-- (tools/player-metadata: players.csv, then photos.csv for the photo_* columns),
-- before or after FIFA ingestion populates player: there is no foreign key to it.
-- While the table is empty, the API answers FIFA's names.
CREATE TABLE player_metadata (
    player_id bigint NOT NULL,
    -- The player's ID in the Fjelstul World Cup Database ("P-35894"), NULL when only
    -- the 2023 or 2026 World Cup had him. Neither ID is unique: FIFA gives a few
    -- players two of its own (Francisco Valdes is 59329 and 61449).
    fjelstul_id text,
    -- The player's Wikidata item ("Q12897").
    wikidata_id text,
    name text NOT NULL CHECK (name <> ''),
    -- The family name, or name when a teammate has the same family name. NULL keeps
    -- FIFA's.
    short_name text CHECK (short_name <> ''),
    -- "Edson Arantes do Nascimento" for Pelé, NULL when unknown.
    full_name text CHECK (full_name <> ''),
    -- The image in Wikimedia Commons, NULL when the player has none. The worker
    -- downloads it for the players FIFA has no picture of.
    photo_url text CHECK (photo_url <> ''),
    -- The file's page, where Commons keeps the full credit and the licence terms.
    photo_source_url text CHECK (photo_source_url <> ''),
    -- NULL when unknown, which only happens with a photo free of copyright.
    photo_author text CHECK (photo_author <> ''),
    -- The licence as Commons names it ("CC BY-SA 4.0").
    photo_license text CHECK (photo_license <> ''),
    -- NULL for the ones with no text to link to ("Public domain").
    photo_license_url text CHECK (photo_license_url <> ''),
    -- When photo_url was downloaded, NULL until it is: a new photo_url clears it, so
    -- the old file is not shown with the credit of the new one.
    photo_downloaded_at timestamp with time zone,
    -- Why the last download failed, NULL when it did not.
    photo_error text CHECK (photo_error <> ''),
    CONSTRAINT player_metadata_pkey PRIMARY KEY (player_id),
    CONSTRAINT player_metadata_photo_credit_check CHECK (
        photo_url IS NULL OR (photo_source_url IS NOT NULL AND photo_license IS NOT NULL))
);
