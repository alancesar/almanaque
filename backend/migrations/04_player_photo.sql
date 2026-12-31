-- Who to credit for the player photos that come from Wikimedia Commons, which
-- fill in for the players FIFA has no picture of.
--
-- Only the schema is here. tools/player-metadata/photos.py fills the table and
-- downloads the files, before or after FIFA ingestion populates player: there is
-- no foreign key to it. FIFA's own pictures are in player.photo_url.
CREATE TABLE player_photo (
    player_id bigint NOT NULL,
    -- The file's page, where Commons keeps the full credit and the licence terms.
    source_url text NOT NULL CHECK (source_url <> ''),
    -- NULL when unknown, which only happens with a photo free of copyright.
    author text CHECK (author <> ''),
    -- The licence as Commons names it ("CC BY-SA 4.0").
    license text NOT NULL CHECK (license <> ''),
    -- NULL for the ones with no text to link to ("Public domain").
    license_url text CHECK (license_url <> ''),
    CONSTRAINT player_photo_pkey PRIMARY KEY (player_id)
);
