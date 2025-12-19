package config

import "os"

const (
	DefaultRPCURL        = "https://mainnet-ams.chainbuff.com"
	DefaultJupAPIBaseURL = "http://127.0.0.1:8080"
	DefaultJitoRPCURL    = "https://frankfurt.mainnet.block-engine.jito.wtf/api/v1/bundles"
	WSOLMint             = "So11111111111111111111111111111111111111112"
	USDCMint             = "EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v"
	JitoTipAccount       = "Cw8CFyM9FkoMi7K7Crf6HNQqf4uEMzpKw6QNghXLvLkY"
)

type Config struct {
	KeypairPath string
	RPCURL      string
	JupBaseURL  string
	JitoRPCURL  string
}

func Load() Config {
	return Config{
		KeypairPath: os.Getenv("KEYPAIR_PATH"),
		RPCURL:      valueOrDefault("RPC_URL", DefaultRPCURL),
		JupBaseURL:  valueOrDefault("JUP_V6_API_BASE_URL", DefaultJupAPIBaseURL),
		JitoRPCURL:  valueOrDefault("JITO_RPC_URL", DefaultJitoRPCURL),
	}
}

func valueOrDefault(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
