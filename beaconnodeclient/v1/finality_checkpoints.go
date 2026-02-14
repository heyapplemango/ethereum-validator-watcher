package v1

type FinalityCheckpoints struct {
	PreviousJustified struct {
		Epoch string `json:"epoch"`
		Root  string `json:"root"`
	} `json:"previous_justified"`
	CurrentJustified struct {
		Epoch string `json:"epoch"`
		Root  string `json:"root"`
	} `json:"current_justified"`
	Finalized struct {
		Epoch string `json:"epoch"`
		Root  string `json:"root"`
	} `json:"finalized"`
}
