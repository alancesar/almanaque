-- Curated names of the players: FIFA's API sends the surname in upper case, most
-- of the time without diacritics ("Ivan PERISIC"). FIFA's names stay in player.
--
-- Only the schema is here. tools/player-metadata fills the table, before or after
-- FIFA ingestion populates player: there is no foreign key to it. While the table
-- is empty, the API answers FIFA's names.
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
    CONSTRAINT player_metadata_pkey PRIMARY KEY (player_id)
);
