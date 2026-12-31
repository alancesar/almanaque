-- Curated names of the players: FIFA's API sends the surname in upper case, most
-- of the time without diacritics ("Ivan PERISIC"). FIFA's names stay in player.
--
-- Only the schema is here. tools/player-metadata fills the table, before or after
-- FIFA ingestion populates player: there is no foreign key to it. While the table
-- is empty, the API answers FIFA's names.
CREATE TABLE player_metadata (
    player_id bigint NOT NULL,
    -- The player's ID in the Fjelstul World Cup Database ("P-35894"). Not unique:
    -- FIFA gives a few players two IDs (Francisco Valdes is 59329 and 61449).
    fjelstul_id text NOT NULL,
    name text NOT NULL CHECK (name <> ''),
    -- The family name, or the full name when a teammate has the same family name.
    short_name text NOT NULL CHECK (short_name <> ''),
    CONSTRAINT player_metadata_pkey PRIMARY KEY (player_id)
);
