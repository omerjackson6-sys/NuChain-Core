# NuChain Prototype — Proof of Thought, running

A working prototype of NuChain's core idea: nodes secure the chain by
performing useful, verifiable AI/ML tasks ("thoughts") instead of wasted
computation, and earn $NU for verified thoughts.

## Run it

```bash
python3 nuchain.py
```

No dependencies beyond Python 3.10+ (standard library only).

## What the demo shows

1. Three Thinker Nodes (Ada, Ben, Cara) run small deterministic model
   tasks and build signed Proof-of-Thought receipts.
2. Verifiers check every receipt: signature, input/output commitments,
   recomputed output, and nonce reuse (replay protection).
3. Verified receipts are bundled into blocks linked by hash. Thinkers
   earn $NU per accepted receipt; block proposers earn a small bonus.
   Every receipt carries its FLOP count (8 per tiny-model thought),
   verified against the model — the work unit for token minting.
4. Two attacks fail live: a tampered receipt (lied-about output) is
   caught by recomputation, and an exact replay is caught by nonce
   tracking. Neither reaches a block.
5. Thinkers stake to participate: the fraudulent receipt costs Ada 10
   stake, while the replay is rejected but not slashed. A task with no
   paying task-poster has its receipts rejected outright (no payer, no
   mint).
6. The full chain re-validates from genesis at the end.

## What is real vs. what is simulated

**Real in this prototype:** the PoT loop itself — deterministic task
execution, receipt structure, commitment scheme, verification rules,
block linkage, reward accounting, replay protection, the two attack
rejections, payer-gating, thinker staking with slashing on fraud, the
210M coin cap rule, the 4-year halving schedule function, and FLOP
counting on receipts.

**Simulated / stand-ins (later stages):**
- **zkML proofs:** verification here is deterministic recomputation,
  which only works for tiny models. Launch path is optimistic
  verification — receipts accepted, disputes settled by this same
  recomputation check, fraud slashed — and real zkML replaces
  recomputation with a zk-STARK proof as an upgrade, so big models
  can be verified cheaply. That proving stack is the hardest part of
  the real chain and is NOT in this prototype.
- **Signatures:** HMAC with demo secrets stands in for real digital
  signatures (e.g. Ed25519).
- **Networking:** nodes are objects in one process, not a P2P network.
- **EVM execution:** no smart contracts run here yet — EVM is phase 2,
  after PoT is proven live on a minimal chain.
- **Economics:** staking and slashing are in, but Sybil resistance is
  still partial (no minimum-stake or identity layer yet); no token
  gas-fee routing to thinkers yet (no gas/token layer); no AI
  Security Sentinel module yet.
- **Persistence:** the chain lives in memory for the demo.

## Path to a real node

Prototype (this) → whitepaper with the PoT/zkML math → Cosmos SDK
node (Go) implementing PoT as a custom module with real signatures
→ optimistic verification + staking live → zkML proving integration
→ EVM module → testnet.

## Files

- `nuchain.py` — the whole prototype (models, nodes, receipts,
  blocks, chain, demo). Read it top to bottom; it is documented.
- `TOKENOMICS.md` — the two-asset design and the five adopted
  hardening rules.
