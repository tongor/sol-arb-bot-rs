package types

import "encoding/json"

type QuoteParams struct {
	InputMint        string `json:"inputMint"`
	OutputMint       string `json:"outputMint"`
	Amount           string `json:"amount"`
	OnlyDirectRoutes bool   `json:"onlyDirectRoutes"`
	SlippageBps      uint64 `json:"slippageBps"`
	MaxAccounts      uint64 `json:"maxAccounts"`
}

type QuoteResponse struct {
	InputMint            string            `json:"inputMint"`
	InAmount             string            `json:"inAmount"`
	OutputMint           string            `json:"outputMint"`
	OutAmount            string            `json:"outAmount"`
	OtherAmountThreshold string            `json:"otherAmountThreshold"`
	PriceImpactPct       string            `json:"priceImpactPct"`
	RoutePlan            []json.RawMessage `json:"routePlan"`
	SwapMode             string            `json:"swapMode"`
	SlippageBps          uint64            `json:"slippageBps"`
}

type SwapData struct {
	UserPublicKey                 string        `json:"userPublicKey"`
	WrapAndUnwrapSol              bool          `json:"wrapAndUnwrapSol"`
	UseSharedAccounts             bool          `json:"useSharedAccounts"`
	ComputeUnitPriceMicroLamports uint64        `json:"computeUnitPriceMicroLamports"`
	DynamicComputeUnitLimit       bool          `json:"dynamicComputeUnitLimit"`
	SkipUserAccountsRpcCalls      bool          `json:"skipUserAccountsRpcCalls"`
	QuoteResponse                 QuoteResponse `json:"quoteResponse"`
}

type SwapInstructionResponse struct {
	ComputeUnitLimit            uint32            `json:"computeUnitLimit"`
	SetupInstructions           []InstructionData `json:"setupInstructions"`
	SwapInstruction             InstructionData   `json:"swapInstruction"`
	AddressLookupTableAddresses []string          `json:"addressLookupTableAddresses"`
	TokenLedgerInstruction      *InstructionData  `json:"tokenLedgerInstruction"`
	ComputeBudgetInstructions   []InstructionData `json:"computeBudgetInstructions"`
	CleanupInstruction          *InstructionData  `json:"cleanupInstruction"`
	OtherInstructions           []InstructionData `json:"otherInstructions"`
	PrioritizationFeeLamports   uint64            `json:"prioritizationFeeLamports"`
}

type InstructionData struct {
	ProgramID string        `json:"programId"`
	Accounts  []AccountData `json:"accounts"`
	Data      string        `json:"data"`
}

type AccountData struct {
	Pubkey     string `json:"pubkey"`
	IsSigner   bool   `json:"isSigner"`
	IsWritable bool   `json:"isWritable"`
}
