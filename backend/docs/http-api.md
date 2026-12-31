# HTTP API

Routes served by `cmd/api`, and how the admin ones are protected.

## Routes

All resource routes are mounted under `/api` and return JSON:

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/healthz` | Health check (`200 OK`). |
| `GET` | `/api/admin/competitions` | Lists available FIFA field-football competitions from the FIFA API annotated with local ingestion status. |
| `POST` | `/api/admin/competitions/{competitionID}/ingest` | Enqueues an `INGESTION_REQUESTED` command for `cmd/worker` (`202 Accepted`). |
| `GET` | `/api/admin/competitions/{competitionID}/ingestion` | Latest ingestion run of a competition with the steps of each season. |
| `GET` | `/api/admin/seasons/stats` | Lists every season with the source of its statistics (`fifa`, `derived` or empty) and its last recompute run. |
| `POST` | `/api/admin/seasons/{seasonID}/stats/recompute?force=` | Enqueues a `SEASON_STATS_RECOMPUTE_REQUESTED` command and records the run in `admin_job_run` (`202 Accepted`; `409` when the season already has a run queued or running). |
| `POST` | `/api/admin/seasons/stats/recompute?force=` | Does the same for every season, skipping the ones with an active run; answers `{queued, skipped}`. |
| `GET` | `/api/admin/seasons/{seasonID}/stadium-photos` | Lists the stadiums of the edition's matches with the state of their photo (`stored`, `missing`, `failed`, no source), the last attempt of each and the last download run. |
| `POST` | `/api/admin/seasons/{seasonID}/stadium-photos/download` | Enqueues a `STADIUM_PHOTOS_DOWNLOAD_REQUESTED` command for the photos the edition is missing and records the run in `admin_job_run` (`202 Accepted`; `409` while any stadium photos run is queued or running, since the photo source's rate limit is global). |
| `POST` | `/api/admin/seasons/{seasonID}/stadium-photos/{stadiumID}/download` | Does the same for one stadium, downloading its photo again even when stored (`404` if the stadium played no match in the edition, `400` without a source URL). |
| `PUT` | `/api/admin/stadiums` | Takes the CSV of `tools/stadium-metadata/stadiums.csv` (up to 10 MB), stores it in `stadium_metadata` and queues the download of the photos not stored yet, of every edition (`202 Accepted`; `400` with the line of a bad row; `409` while a stadium photos run is queued or running). |
| `PUT` | `/api/admin/players` | Takes the CSV of `tools/player-metadata/players.csv` (up to 10 MB) and stores the names in `player_metadata`, keeping the photos (`200 OK`; `400` with the line of a bad row). |
| `GET` | `/api/admin/player-photos` | How many players have a photo from FIFA, from Wikimedia Commons, pending, failed or none, and the last download run. |
| `PUT` | `/api/admin/player-photos` | Takes the CSV of `tools/player-metadata/photos.csv` (up to 10 MB), stores the sources and credits in `player_metadata` and queues the download (`202 Accepted`; `400` with the line of a bad row; `409` while a download is queued or running). |
| `POST` | `/api/admin/player-photos/download` | Enqueues a `PLAYER_PHOTOS_DOWNLOAD_REQUESTED` command for the photos still pending (`202 Accepted`; `409` while one is queued or running). |
| `GET` | `/api/admin/events` | Server-Sent Events stream: `event: changed` with `{"topic":"job"\|"photos"}` when a job run, a step or a stadium photo changes (no payload, re-read the endpoints), plus a ping every 25 s. |
| `GET` | `/api/admin/rankings` | Latest stored FIFA ranking publication and team count per gender, and the last refresh run. |
| `POST` | `/api/admin/rankings/refresh` | Enqueues a `TEAM_RANKINGS_REFRESH_REQUESTED` command that stores the approved FIFA ranking of both genders in `team_ranking` (`202 Accepted`; `409` while a refresh is queued or running). |
| `GET` | `/api/admin/broadcast-countries` | Countries whose broadcasts are fetched. |
| `PUT` | `/api/admin/broadcast-countries/{countryCode}` | Adds a country to the list (`400` for a code that is not three letters). |
| `DELETE` | `/api/admin/broadcast-countries/{countryCode}` | Takes a country off the list, keeping the broadcasts already stored (`404` when it is not on the list). |
| `GET` | `/api/admin/seasons/{seasonID}/broadcasts` | Stored broadcasts of an edition per country, and the last refresh run. |
| `POST` | `/api/admin/seasons/{seasonID}/broadcasts/refresh` | Queues the refresh of an edition's broadcasts (`409` while a run is active for it). |
| `GET` | `/api/admin/substitution-reviews` | Substitutions FIFA sent without one of their players, with the squad players that can fill the gap. |
| `PUT` | `/api/admin/substitution-reviews/{matchID}/{teamID}/{sequence}` | Names the missing player (`player_id` in the body; `404` for an unknown review, `400` for a player outside its candidates). |
| `GET` | `/api/admin/flags` | Feature flags and their state. |
| `PUT` | `/api/admin/flags/{name}` | Turns a flag on or off from the `enabled` field of the body (`404` when it does not exist). |
| `GET` | `/api/admin/failed-events` | Newest 200 events parked in `failed_event` (stream, handler, error, payload, date) and the `total`. |
| `POST` | `/api/admin/failed-events/{eventID}/republish?handler=` | Sends the event back to its stream for the handler it failed in and takes it off the list (`202 Accepted`; `404` when it is not parked). |
| `DELETE` | `/api/admin/failed-events/{eventID}?handler=` | Drops the event without running it again (`204`; `404` when it is not parked). |
| `GET` | `/api/competitions` | Lists competitions with edition, match, and goal counts (excluding shootout kicks). |
| `GET` | `/api/competitions/{competitionID}/seasons` | Lists editions of a competition (newest first) with champion and host countries. |
| `GET` | `/api/seasons/{seasonID}/overview` | Edition metadata, stored FIFA competition statistics, total attendance, and ordered stages. |
| `GET` | `/api/seasons/{seasonID}/top-scorers` | Season scoring table ordered by FIFA's official `rank`, with player and team details. |
| `GET` | `/api/seasons/{seasonID}/top-assists` | Top assisters. |
| `GET` | `/api/seasons/{seasonID}/top-attempts` | Top attempts. |
| `GET` | `/api/seasons/{seasonID}/top-cards` | Disciplinary cards ranking. |
| `GET` | `/api/seasons/{seasonID}/top-savers` | Goalkeeper saves ranking. |
| `GET` | `/api/seasons/{seasonID}/awards` | Individual awards of the edition. |
| `GET` | `/api/seasons/{seasonID}/standings` | Group tables per stage and group. |
| `GET` | `/api/seasons/{seasonID}/third-place` | Ranking of the third-placed teams, best first (empty for an edition without one). |
| `GET` | `/api/seasons/{seasonID}/bracket` | Knockout stages in playing order with their matches and shootout scores. |
| `GET` | `/api/seasons/{seasonID}/probabilities` | Win/draw/loss probability of each upcoming match with both sides decided and ranked, from the latest stored FIFA ranking (empty when none). |
| `GET` | `/api/seasons/{seasonID}/player-rankings/{metric}` | Player ranking on one advanced metric, such as `xg`, `saves`, `top-speed` or `distance` (`400` for an unknown one). |
| `GET` | `/api/seasons/{seasonID}/team-rankings/{metric}` | Team ranking on one advanced metric. |
| `GET` | `/api/seasons/{seasonID}/team-profiles` | Tactical profile of every team: each metric with its value and rank. |
| `GET` | `/api/seasons/{seasonID}/power-ranking` | Top of a power ranking category (`category` query parameter, attacking by default). |
| `GET` | `/api/seasons/{seasonID}/matches` | Match list in kickoff order; optional query filters: `stage_id`, `group_id`, `team_id`, `status`. |
| `GET` | `/api/seasons/{seasonID}/teams` | Participating teams in an edition with group standing summary and champion flag. |
| `GET` | `/api/seasons/{seasonID}/stadiums` | Venues used in an edition with match count, total/average attendance, and enriched metadata. |
| `GET` | `/api/matches/{matchID}` | Single match record. |
| `GET` | `/api/matches/{matchID}/details` | Both team sheets: lineups (with starter `lineup_x`/`lineup_y` when available), goals, bookings, and substitutions. |
| `GET` | `/api/matches/{matchID}/timeline` | In-game and shootout penalties (in kick order, including misses) and real assists. |
| `GET` | `/api/matches/{matchID}/statistics` | Advanced statistics and power ranking of a match. |
| `GET` | `/api/matches/{matchID}/broadcasts` | Channels that show a match in the `country` query parameter (Brazil when absent; `400` when it is not configured). |
| `GET` | `/api/teams/{teamID}` | Single team record. |
| `GET` | `/api/teams` | Stored teams; optional query filters: `gender`, `type`, `age_type`. |
| `GET` | `/api/teams/summaries` | Every team's record in a competition (`competition_id`, required). |
| `GET` | `/api/teams/{teamID}/history` | A team's record edition by edition (`competition_id`, required). |
| `GET` | `/api/teams/{teamID}/seasons/{seasonID}/squad` | Registered squad for a team in a given edition. |
| `GET` | `/api/teams/{teamID}/seasons/{seasonID}/coaches` | Coaches of a team in an edition, the manager first. |
| `GET` | `/api/teams/{teamID}/head-to-head/{opponentID}` | Historical head-to-head record between two teams (wins, draws, shootout wins, goals, clean sheets, form, biggest wins, recent matches, competition breakdown, top scorers); optional query filters: `limit` (1–50, default 10), `competition_id`. |
| `GET` | `/api/teams/{teamID}/head-to-head/{opponentID}/international` | Record and matches between two national teams in every competition, friendlies included, read from FIFA on demand and cached in Redis for 24 h; optional query filter: `limit` (latest matches only, the record always covers all). `502` when FIFA does not answer. |
| `GET` | `/api/players/search` | Players whose name contains the `q` query parameter. |
| `GET` | `/api/players/awards` | Every individual award, newest edition first. |
| `GET` | `/api/players/{playerID}` | A player with every award won, and the credit of the photo when it comes from Wikimedia Commons. |
| `GET` | `/api/players/{playerID}/statistics` | A player's advanced statistics, one entry per edition, newest first. |
| `GET` | `/api/players/{playerID}/photo` | Stored photo of a player (`404` when there is none). |
| `GET` | `/api/stadiums/{stadiumID}` | A stadium with the seasons it hosted. |
| `GET` | `/api/stadiums/{stadiumID}/photo` | Stored photo of a stadium (`404` when there is none). |



## Admin authentication

`/api/admin/*` is open only to members of one Pocket ID group. The API itself runs the OIDC login (authorization code + PKCE, confidential client) and keeps the session in a signed, encrypted, `HttpOnly` cookie, so the rule holds on every path that reaches the API; the public site's nginx (`web/default.conf.template`) also answers `404` for `/api/admin/`, and the API should not be published directly (only `web` should be exposed through your reverse proxy). The public routes and `/healthz` stay open.

| Variable | Purpose |
|----------|---------|
| `OIDC_ISSUER` | Pocket ID's URL. |
| `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET` | The client registered in Pocket ID. |
| `OIDC_REDIRECT_URL` | `https://<admin host>/api/admin/auth/callback`; an `https` URL makes the cookies `Secure`. |
| `OIDC_ADMIN_GROUP` | The group allowed in (the `groups` claim of the ID token). |
| `SESSION_SECRET` | At least 32 characters; derives the cookie signing and encryption keys. |
| `ADMIN_AUTH_DISABLED` | `true` skips the whole check. Local development only; off unless set. |

In Pocket ID, create an OIDC client with the callback above and, on its **Access** tab, choose "Selected user groups" with only the admin group. The sessions last 8 hours (no refresh token); writes (`POST`, `PUT`, ...) need the `X-Admin-Request` header, which `admin/` sends. The API does not contact Pocket ID at startup, only at the first login.

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/api/admin/auth/login` | Redirects to Pocket ID. |
| `GET` | `/api/admin/auth/callback` | Finishes the login, opens the session and redirects to `/` (`403` outside the group). |
| `POST` | `/api/admin/auth/logout` | Ends the session (`204`). |
| `GET` | `/api/admin/auth/me` | `{email, name}` of the session; `401` without one. |

Without a session, every other `/api/admin/*` route answers `401` (`403` outside the group, or on a write without the header).


