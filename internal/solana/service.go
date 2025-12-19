package solana

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"log"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/address_lookup_table"
	"github.com/gagliardetto/solana-go/programs/compute_budget"
	"github.com/gagliardetto/solana-go/programs/system"
	"github.com/gagliardetto/solana-go/rpc"

	"sol-arb-bot/internal/config"
	"sol-arb-bot/internal/types"
)

type Service struct {
	rpcClient *rpc.Client
	payer     solana.PrivateKey
}

func NewService(cfg config.Config) (*Service, error) {
	if cfg.KeypairPath == "" {
		return nil, errors.New("KEYPAIR_PATH must be provided")
	}

	keyBytes, err := ioutil.ReadFile(cfg.KeypairPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read keypair: %w", err)
	}

	var keyArray []byte
	if err := json.Unmarshal(keyBytes, &keyArray); err != nil {
		return nil, fmt.Errorf("failed to parse keypair json: %w", err)
	}

	if len(keyArray) == 0 {
		return nil, errors.New("keypair file is empty")
	}

	payer := solana.PrivateKey(keyArray)

	log.Printf("payer: %s", payer.PublicKey().String())

	return &Service{
		rpcClient: rpc.New(cfg.RPCURL),
		payer:     payer,
	}, nil
}

func (s *Service) PublicKey() solana.PublicKey {
	return s.payer.PublicKey()
}

func (s *Service) BuildTransaction(ctx context.Context, resp types.SwapInstructionResponse, jitoTip uint64) (solana.VersionedTransaction, error) {
	blockhash, err := s.rpcClient.GetLatestBlockhash(ctx, rpc.CommitmentProcessed)
	if err != nil {
		return solana.VersionedTransaction{}, fmt.Errorf("failed to fetch blockhash: %w", err)
	}

	instructions := make([]solana.Instruction, 0, 8+len(resp.SetupInstructions)+len(resp.OtherInstructions))
	// compute budget limit
	instructions = append(instructions, compute_budget.NewSetComputeUnitLimitInstruction(resp.ComputeUnitLimit).Build())

	for _, ix := range resp.ComputeBudgetInstructions {
		converted, err := convertInstruction(ix)
		if err != nil {
			return solana.VersionedTransaction{}, err
		}
		instructions = append(instructions, converted)
	}

	for _, ix := range resp.SetupInstructions {
		converted, err := convertInstruction(ix)
		if err != nil {
			return solana.VersionedTransaction{}, err
		}
		instructions = append(instructions, converted)
	}

	if resp.TokenLedgerInstruction != nil {
		converted, err := convertInstruction(*resp.TokenLedgerInstruction)
		if err != nil {
			return solana.VersionedTransaction{}, err
		}
		instructions = append(instructions, converted)
	}

	swapIx, err := convertInstruction(resp.SwapInstruction)
	if err != nil {
		return solana.VersionedTransaction{}, err
	}
	instructions = append(instructions, swapIx)

	for _, ix := range resp.OtherInstructions {
		converted, err := convertInstruction(ix)
		if err != nil {
			return solana.VersionedTransaction{}, err
		}
		instructions = append(instructions, converted)
	}

	if resp.CleanupInstruction != nil {
		converted, err := convertInstruction(*resp.CleanupInstruction)
		if err != nil {
			return solana.VersionedTransaction{}, err
		}
		instructions = append(instructions, converted)
	}

	tipIx := system.NewTransferInstruction(jitoTip, s.payer.PublicKey(), mustPubkeyFromBase58(config.JitoTipAccount)).Build()
	instructions = append(instructions, tipIx)

	lookupTables, err := s.fetchLookupTables(ctx, resp.AddressLookupTableAddresses)
	if err != nil {
		return solana.VersionedTransaction{}, err
	}

	message, err := solana.NewMessage(
		solana.NewMessageParams{
			FeePayer:            s.payer.PublicKey(),
			RecentBlockhash:     blockhash.Value.Blockhash,
			Instructions:        instructions,
			AddressLookupTables: lookupTables,
		},
	)
	if err != nil {
		return solana.VersionedTransaction{}, err
	}

	tx, err := solana.NewVersionedTransaction(message, []solana.PrivateKey{s.payer})
	if err != nil {
		return solana.VersionedTransaction{}, err
	}

	return tx, nil
}

func (s *Service) fetchLookupTables(ctx context.Context, addresses []string) ([]solana.AddressLookupTableAccount, error) {
	tables := make([]solana.AddressLookupTableAccount, 0, len(addresses))
	for _, address := range addresses {
		tablePubkey := mustPubkeyFromBase58(address)
		info, err := s.rpcClient.GetAccountInfoWithOpts(ctx, tablePubkey, &rpc.GetAccountInfoOpts{
			Encoding:   rpc.EncodingBase64,
			Commitment: rpc.CommitmentProcessed,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to fetch lookup table %s: %w", address, err)
		}
		if info == nil || info.Value == nil {
			return nil, fmt.Errorf("lookup table %s not found", address)
		}

		data, err := info.Value.Data.GetBinary()
		if err != nil {
			return nil, fmt.Errorf("failed to decode lookup table data: %w", err)
		}

		parsed, err := address_lookup_table.DeserializeAddressLookupTable(data)
		if err != nil {
			return nil, fmt.Errorf("failed to parse lookup table: %w", err)
		}

		tables = append(tables, solana.AddressLookupTableAccount{Key: tablePubkey, Addresses: parsed.Addresses})
	}

	return tables, nil
}

func convertInstruction(ix types.InstructionData) (solana.Instruction, error) {
	programID, err := solana.PublicKeyFromBase58(ix.ProgramID)
	if err != nil {
		return nil, fmt.Errorf("invalid program id: %w", err)
	}

	accounts := make([]*solana.AccountMeta, 0, len(ix.Accounts))
	for _, acc := range ix.Accounts {
		pubkey, err := solana.PublicKeyFromBase58(acc.Pubkey)
		if err != nil {
			return nil, fmt.Errorf("invalid account key: %w", err)
		}
		accounts = append(accounts, &solana.AccountMeta{
			PublicKey:  pubkey,
			IsSigner:   acc.IsSigner,
			IsWritable: acc.IsWritable,
		})
	}

	data, err := base64.StdEncoding.DecodeString(ix.Data)
	if err != nil {
		return nil, fmt.Errorf("failed to decode instruction data: %w", err)
	}

	return solana.NewInstruction(programID, accounts, data), nil
}

func mustPubkeyFromBase58(val string) solana.PublicKey {
	pk, err := solana.PublicKeyFromBase58(val)
	if err != nil {
		panic(err)
	}
	return pk
}
