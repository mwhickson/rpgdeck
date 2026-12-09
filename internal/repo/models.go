package repo

const (
	HexStateFogged   = "fogged"
	HexStateRumoured = "rumoured"
	HexStateRevealed = "revealed"

	ClockCategorySupply  = "supply"
	ClockCategoryFaction = "faction"
	ClockCategoryDanger  = "danger"

	RumourStatusActive   = "active"
	RumourStatusResolved = "resolved"
	RumourStatusExpired  = "expired"

	EntryTypeMove   = "move"
	EntryTypeRoll   = "roll"
	EntryTypeOracle = "oracle"
	EntryTypeClock  = "clock"
	EntryTypeNote   = "note"
)

// Campaign is the top-level saved game.
type Campaign struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	ActiveCartridge  string `json:"activeCartridge"`
	CartridgeVersion string `json:"cartridgeVersion"`
	CartridgeHash    string `json:"cartridgeHash"`
	WorldDay         int    `json:"worldDay"`
	WorldWatch       int    `json:"worldWatch"`
	PartyQ           int    `json:"partyQ"`
	PartyR           int    `json:"partyR"`
}

// Hex is one cell of the exploration board for a campaign.
type Hex struct {
	CampaignID        string `json:"campaignId"`
	Q                 int    `json:"q"`
	R                 int    `json:"r"`
	State             string `json:"state"`
	Terrain           string `json:"terrain"`
	Color             string `json:"color"`
	Landmark          string `json:"landmark"`
	EncounterGM       string `json:"encounterGm"`
	EncounterRevealed bool   `json:"encounterRevealed"`
	Notes             string `json:"notes"`
}

// Clock is a supply, faction, or danger track.
type Clock struct {
	ID            string `json:"id"`
	CampaignID    string `json:"campaignId"`
	Name          string `json:"name"`
	Category      string `json:"category"`
	Current       int    `json:"current"`
	Max           int    `json:"max"`
	PlayerVisible bool   `json:"playerVisible"`
}

// Rumour is a lead pointing at a target hex.
type Rumour struct {
	ID         string `json:"id"`
	CampaignID string `json:"campaignId"`
	TargetQ    int    `json:"targetQ"`
	TargetR    int    `json:"targetR"`
	Title      string `json:"title"`
	Stakes     string `json:"stakes"`
	Status     string `json:"status"`
}

// SessionLog is one chronological campaign event.
type SessionLog struct {
	ID          int64  `json:"id"`
	CampaignID  string `json:"campaignId"`
	Timestamp   string `json:"timestamp"`
	EntryType   string `json:"entryType"`
	Summary     string `json:"summary"`
	DetailsJSON string `json:"detailsJson"`
}
