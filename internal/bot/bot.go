package bot

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"time"

	gsolana "github.com/gagliardetto/solana-go"

	"sol-arb-bot/internal/config"
	"sol-arb-bot/internal/jito"
	"sol-arb-bot/internal/jupiter"
	"sol-arb-bot/internal/solana"
	"sol-arb-bot/internal/types"
)

const (
	defaultAmountLamports = 10_000_000 // 0.01 SOL
	profitThreshold       = 3000
)

type ArbitrageBot struct {
	cfg     config.Config
	jupiter *jupiter.Client
	solana  *solana.Service
	jito    *jito.Client
}

func New(cfg config.Config) (*ArbitrageBot, error) {
	solService, err := solana.NewService(cfg)
	if err != nil {
		return nil, err
	}

	return &ArbitrageBot{
		cfg:     cfg,
		jupiter: jupiter.NewClient(cfg.JupBaseURL, nil),
		solana:  solService,
		jito:    jito.NewClient(cfg.JitoRPCURL, nil),
	}, nil
}

func (b *ArbitrageBot) Run(ctx context.Context) error {
	start := time.Now()

	quote0Params := types.QuoteParams{
		InputMint:        config.WSOLMint,
		OutputMint:       config.USDCMint,
		Amount:           fmt.Sprintf("%d", defaultAmountLamports),
		OnlyDirectRoutes: false,
		SlippageBps:      0,
		MaxAccounts:      20,
	}

	quote0, err := b.jupiter.GetQuote(ctx, quote0Params)
	if err != nil {
		return fmt.Errorf("quote0 failed: %w", err)
	}

	quote1Params := types.QuoteParams{
		InputMint:        config.USDCMint,
		OutputMint:       config.WSOLMint,
		Amount:           quote0.OutAmount,
		OnlyDirectRoutes: false,
		SlippageBps:      0,
		MaxAccounts:      20,
	}

	quote1, err := b.jupiter.GetQuote(ctx, quote1Params)
	if err != nil {
		return fmt.Errorf("quote1 failed: %w", err)
	}

	quote1Out, err := parseLamports(quote1.OutAmount)
	if err != nil {
		return err
	}
	quote0In, err := parseLamports(quote0Params.Amount)
	if err != nil {
		return err
	}

	if quote1Out < quote0In {
		log.Printf("not profitable, diff lamports: -%d", quote0In-quote1Out)
		return nil
	}

	diff := quote1Out - quote0In
	log.Printf("diff lamports: %d", diff)

	jitoTip := diff / 2
	if diff <= profitThreshold {
		log.Printf("below threshold (%d), skipping", profitThreshold)
		return nil
	}

	mergedQuote := quote0
	mergedQuote.OutputMint = quote1.OutputMint
	mergedQuote.OutAmount = quote1.OutAmount
	baseThreshold, err := strconv.ParseUint(quote0.OtherAmountThreshold, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid otherAmountThreshold: %w", err)
	}
	mergedQuote.OtherAmountThreshold = fmt.Sprintf("%d", baseThreshold+jitoTip)
	mergedQuote.PriceImpactPct = "0.0"
	mergedQuote.RoutePlan = append(mergedQuote.RoutePlan, quote1.RoutePlan...)

	swapData := types.SwapData{
		UserPublicKey:                 b.solana.PublicKey().String(),
		WrapAndUnwrapSol:              false,
		UseSharedAccounts:             false,
		ComputeUnitPriceMicroLamports: 1,
		DynamicComputeUnitLimit:       true,
		SkipUserAccountsRpcCalls:      true,
		QuoteResponse:                 mergedQuote,
	}

	instructions, err := b.jupiter.GetSwapInstructions(ctx, swapData)
	if err != nil {
		return fmt.Errorf("swap-instructions failed: %w", err)
	}

	tx, err := b.solana.BuildTransaction(ctx, instructions, jitoTip)
	if err != nil {
		return fmt.Errorf("build transaction failed: %w", err)
	}

	bundleID, err := b.jito.SendBundle(ctx, []gsolana.VersionedTransaction{tx})
	if err != nil {
		return fmt.Errorf("send bundle failed: %w", err)
	}

	elapsed := time.Since(start)
	log.Printf("bundle sent: %s, profit %d lamports, jito tip %d, duration %s", bundleID, diff, jitoTip, elapsed)

	return nil
}

func parseLamports(val string) (uint64, error) {
	parsed, err := strconv.ParseUint(val, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid lamports value: %s", val)
	}
	return parsed, nil
}
