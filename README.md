# sol-arb-bot-rs
rust fork of https://github.com/ChainBuff/sol-arb-bot

## Go arbitrage bot

A Go entrypoint is available at `cmd/arb-bot/main.go` that mirrors the Rust bot loop. Build or run it with:

```bash
go build ./cmd/arb-bot
# or
go run ./cmd/arb-bot
```

Environment variables:

| Name | Default | Description |
| --- | --- | --- |
| `KEYPAIR_PATH` | _(required)_ | Path to a Solana keypair JSON (compatible with `solana-keygen`). |
| `RPC_URL` | `https://mainnet-ams.chainbuff.com` | Solana RPC endpoint. |
| `JUP_V6_API_BASE_URL` | `http://127.0.0.1:8080` | Jupiter v6 API base URL. |
| `JITO_RPC_URL` | `https://frankfurt.mainnet.block-engine.jito.wtf/api/v1/bundles` | Jito bundle endpoint. |

A full end-to-end run requires access to live Jupiter, Jito, and Solana RPC services.
