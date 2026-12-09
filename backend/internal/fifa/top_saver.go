package fifa

import "fifa-dataset/pkg/football"

type (
	// TopSaverResponse is a goalkeeper entry in FIFA's season top savers payload.
	TopSaverResponse struct {
		PlayerStatResponse
		Saves     uint    `json:"Saves"`
		SavesRate float64 `json:"SavesRate"`
	}
)

// ToDomain maps the response entry to its domain entity.
func (tr TopSaverResponse) ToDomain(seasonID uint) football.TopSaver {
	return football.TopSaver{
		PlayerRanking: tr.toRanking(seasonID),
		Saves:         tr.Saves,
		SavesRate:     tr.SavesRate,
	}
}
