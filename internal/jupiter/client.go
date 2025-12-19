package jupiter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"sol-arb-bot/internal/types"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(baseURL string, httpClient *http.Client) *Client {
	client := httpClient
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}

	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: client,
	}
}

func (c *Client) GetQuote(ctx context.Context, params types.QuoteParams) (types.QuoteResponse, error) {
	values := url.Values{}
	values.Set("inputMint", params.InputMint)
	values.Set("outputMint", params.OutputMint)
	values.Set("amount", params.Amount)
	values.Set("onlyDirectRoutes", fmt.Sprintf("%v", params.OnlyDirectRoutes))
	values.Set("slippageBps", fmt.Sprintf("%d", params.SlippageBps))
	values.Set("maxAccounts", fmt.Sprintf("%d", params.MaxAccounts))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/quote"+"?"+values.Encode(), nil)
	if err != nil {
		return types.QuoteResponse{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return types.QuoteResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return types.QuoteResponse{}, fmt.Errorf("quote request failed: status %d", resp.StatusCode)
	}

	var quote types.QuoteResponse
	if err := json.NewDecoder(resp.Body).Decode(&quote); err != nil {
		return types.QuoteResponse{}, err
	}

	log.Printf("quote received: in %s -> out %s", quote.InAmount, quote.OutAmount)

	return quote, nil
}

func (c *Client) GetSwapInstructions(ctx context.Context, payload types.SwapData) (types.SwapInstructionResponse, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return types.SwapInstructionResponse{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/swap-instructions", bytes.NewReader(body))
	if err != nil {
		return types.SwapInstructionResponse{}, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return types.SwapInstructionResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return types.SwapInstructionResponse{}, fmt.Errorf("swap-instructions failed: status %d", resp.StatusCode)
	}

	var instructions types.SwapInstructionResponse
	if err := json.NewDecoder(resp.Body).Decode(&instructions); err != nil {
		return types.SwapInstructionResponse{}, err
	}

	log.Printf("swap instructions fetched: %d setup, %d other", len(instructions.SetupInstructions), len(instructions.OtherInstructions))

	return instructions, nil
}
