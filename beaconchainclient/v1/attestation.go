package v1

type Attestation struct {
	AggregationBits string `json:"aggregationbits"`
	BeaconBlockRoot string `json:"beaconblockroot"`
	BlockIndex      int    `json:"block_index"`
	BlockRoot       string `json:"block_root"`
	BlockSlot       int    `json:"block_slot"`
	CommitteeIndex  int    `json:"committeeindex"`
	Signature       string `json:"signature"`
	Slot            int    `json:"slot"`
	SourceEpoch     int    `json:"source_epoch"`
	SourceRoot      string `json:"source_root"`
	TargetEpoch     int    `json:"target_epoch"`
	TargetRoot      string `json:"target_root"`
	Validators      []int  `json:"validators"`
}
