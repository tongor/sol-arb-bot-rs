package types

import (
	"encoding/json"
	"testing"
)

func TestSwapInstructionResponseUnmarshal(t *testing.T) {
	payload := `{
        "computeUnitLimit": 100000,
        "setupInstructions": [{
            "programId": "ComputeBudget111111111111111111111111111111",
            "accounts": [{"pubkey": "11111111111111111111111111111111", "isSigner": false, "isWritable": false}],
            "data": "AA=="
        }],
        "swapInstruction": {
            "programId": "2eHBz2iVohqbnzv8jqZaz9kG3MZpTHTX1Gx1d1ZQ5mqm",
            "accounts": [{"pubkey": "22222222222222222222222222222222", "isSigner": false, "isWritable": true}],
            "data": "AQ=="
        },
        "addressLookupTableAddresses": ["F8oYdHHBNVvFpnSFWVzUE7nMU36ZfmBrtSjzovU3FN5a"],
        "tokenLedgerInstruction": null,
        "computeBudgetInstructions": [],
        "cleanupInstruction": null,
        "otherInstructions": [],
        "prioritizationFeeLamports": 50
    }`

	var resp SwapInstructionResponse
	if err := json.Unmarshal([]byte(payload), &resp); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if resp.ComputeUnitLimit != 100000 {
		t.Fatalf("unexpected compute unit limit: %d", resp.ComputeUnitLimit)
	}
	if len(resp.SetupInstructions) != 1 {
		t.Fatalf("expected 1 setup instruction, got %d", len(resp.SetupInstructions))
	}
	if resp.SwapInstruction.ProgramID != "2eHBz2iVohqbnzv8jqZaz9kG3MZpTHTX1Gx1d1ZQ5mqm" {
		t.Fatalf("wrong swap program id")
	}
	if resp.PrioritizationFeeLamports != 50 {
		t.Fatalf("unexpected fee: %d", resp.PrioritizationFeeLamports)
	}
}
