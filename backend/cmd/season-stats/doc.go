// Command season-stats recomputes the statistics of a season (season_stats and
// season_top_scorer) from the matches, goals, assists, bookings and lineups
// already stored, for seasons whose FIFA statistics are zero or missing (the
// running edition). By default it only fills what FIFA left empty; -force
// recomputes everything derivable. -season limits it to one season.
package main
