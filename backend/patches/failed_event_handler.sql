-- Which consumer an event failed in, and its message metadata (issue #60), on a
-- database created before failed_event had both. Run it before deploying the
-- worker that writes them: without the columns it cannot park an event, which is
-- then redelivered until it can.
--
-- The rows already there keep an empty handler: republishing one runs every
-- consumer of its stream, and it reports on no ingestion run.
BEGIN;

ALTER TABLE failed_event
    ADD COLUMN handler text NOT NULL DEFAULT '',
    ADD COLUMN metadata jsonb NOT NULL DEFAULT '{}',
    DROP CONSTRAINT failed_event_pkey,
    ADD CONSTRAINT failed_event_pkey PRIMARY KEY (event_id, handler);

COMMIT;
