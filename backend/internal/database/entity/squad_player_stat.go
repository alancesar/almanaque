package entity

import "almanaque/pkg/football"

type (
	// SquadPlayerStat is what the squad read derives for one squad player from
	// the stored matches: goals in the season and the lineup of the team's last
	// played match.
	SquadPlayerStat struct {
		PlayerID uint `db:"player_id"`
		Goals    uint `db:"goals"`
		Started  bool `db:"started"`
		Captain  bool `db:"captain"`
	}
)

// Apply copies the derived figures onto the squad player.
func (s SquadPlayerStat) Apply(p football.SquadPlayer) football.SquadPlayer {
	p.Goals = s.Goals
	p.Started = s.Started
	p.Captain = s.Captain

	return p
}
