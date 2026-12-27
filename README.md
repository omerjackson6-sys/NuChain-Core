# NuChain — Free Thinker Chain (testnet-2)

A Cosmos SDK Layer 1 built around **Proof of Thought**: useful AI
compute work instead of wasted hashing, with a DAO governance module.

Created by Omer Jackson, Chief Organizer.

## Status — honest version

- Chain-id **`nuchain-testnet-2`**, launched Dec 27, 2026.
- **Running locally only** (4 validators on one machine). It is
  **not a public testnet yet** — no public RPC, seed, or faucet.
  Going public needs hosted servers; that step has not happened.
- **No mainnet. No token sale. No zkML proofs or EVM compatibility
  yet** — those are design goals, not shipped features.
- Verified Dec 27, 2026: 4 bonded validators with equal stake,
  blocks ~every 6s, end-to-end bank transaction confirmed,
  DAO voting period 17,280 blocks (~1 day).

## Genesis

- `genesis.json` in this repo is the public testnet-2 genesis.
- SHA-256:
  `7d6bb124410e5b1239d4845f0ff9c22c00683f50fadbf21a7f38d590ee3ac961`

## Build & run a node

Requires Go 1.23+.

```sh
go build -o nuchaind ./cmd/nuchaind
./nuchaind init <your-moniker> --chain-id nuchain-testnet-2
cp genesis.json ~/.nuchaind/config/genesis.json
./nuchaind start
```

Until public seeds/RPC exist, a fresh node will not find peers —
this is for building and inspecting the code, not joining a live
network yet.

## Layout

- `x/pot/` — Proof of Thought module (tasks, receipts, rewards)
- `x/dao/` — Nu token / DAO governance module
- `proto/` — protobuf definitions
- `scripts/` — local testnet setup/deploy scripts
- `tools/` — receipt-building utilities

## DAO defaults (current genesis)

Treasury 10 tokens (genesis allocation, DAO treasury only — no
founder allocation, sale, or airdrop) · mint 10,000 unut/FLOP ·
fee share 50% · voting period 17,280 blocks · lock multipliers
1x/2x/4x/6x/10x for 1/7/30/90/365 days · pass = yes > no · no quorum.

Validator keys and node homes are never committed to this repo.
