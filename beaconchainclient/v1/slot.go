package v1

type Slot struct {
	Epoch           int    `json:"epoch"`
	ExecBlockHash   string `json:"exec_block_hash"`
	ExecBlockNumber int    `json:"exec_block_number"`
	ExecTimestamp   int    `json:"exec_timestamp"`
	ExecTxCount     int    `json:"exec_transactions_count"`
	BlockRoot       string `json:"blockroot"`
	Proposer        int    `json:"proposer"`
	Slot            int    `json:"slot"`
	Status          string `json:"status"`
}

type SlotData = []Slot
