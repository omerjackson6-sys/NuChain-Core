# NuChain Tokenomics — design as locked so far (2026-10-24)

Two assets, two jobs. Neither compromises for the other.

## Nu coin — the Bitcoin-like asset

- **Role:** hard money, store of value, thinker rewards.
- **Supply:** fixed hard cap, enforced as a consensus rule.
  Cap: **210,000,000** (10x Bitcoin's 21M) — decided 2026-10-24.
- **Reward:** FIXED amount per verified thought — **10 coin to start**
  (the prototype's number), halving every **4 years** (decided
  2026-10-24, Bitcoin-style), with task-payer fees gradually taking
  over from minting as rewards shrink — and, once the cap binds, a
  share of token gas fees routes to thinkers so their incentive does
  not die when the subsidy ends (see hardening rule 4).
- **Fair launch note:** Bitcoin's scarcity story works partly because
  there was no premine. Any founder/DAO allocation should be small
  and public, or it undercuts the story.

## Nu token — the Ethereum-like asset

- **Role:** pays gas for the EVM layer, powers contracts and apps,
  DAO governance asset.
- **Supply:** NO fixed cap, by design — uncapped so infrastructure
  scales infinitely and gas supply never hits a wall as usage grows.
- **Mint control:** governed by zkML, not by DAO votes or a fixed
  schedule. Only zkML-verified thoughts authorize minting, so supply
  grows with real, verified work — uncapped but not printable at will.
  And only thoughts on tasks a payer actually posted and paid for
  qualify at all: no payer, no mint (see hardening rule 1).
- **Mint rate:** SCALED to the size of the work:
  `mint = rate × work units`, where the work-unit count is committed
  inside the zkML proof so it cannot be inflated after the fact.
- **Work unit (decided 2026-10-24): FLOPs.** One work unit is a
  floating-point operation executed, denominated in GFLOPs (billions)
  for real-scale minting: `mint = rate × GFLOPs`. Counting convention
  (protocol rule): one multiply-add counts as 2 FLOPs; inference
  counts the forward pass; training counts forward + backward, about
  3× the forward pass. Only ops actually executed count (sparse and
  mixture-of-experts models count activated work only). FLOPs are
  derivable from the model plus the input, so the verifier arrives at
  the same count independently — it is verified, not self-reported.
  The prototype counts the same way: each tiny model runs 4
  multiply-adds per inference, so 8 FLOPs per thought.

## The split in one line

- Coin: fixed scarcity, shrinking rewards, capped.
- Token: work-scaled supply, uncapped, zkML-gated.

## Design hardening — adopted 2026-10-24

Five changes proposed on review and adopted by the creator, to make
the mechanism demand-backed, shippable, and incentive-sound past the
cap.

1. **No payer, no mint.** A verified thought earns rewards only if it
   answers a task a payer posted and paid for. Mint subsidizes real
   demand; it never replaces it. The prototype enforces this: a task
   with no payer has its receipts rejected.
2. **Optimistic verification first, zkML later.** Full recomputation
   of every model does not scale, and real zkML proofs for large
   models are still slow and expensive. Launch path: thinkers stake,
   receipts are accepted optimistically, anyone may dispute by
   recomputation, and a wrong thinker is slashed. The prototype's
   recomputation check is exactly that dispute function. Full zkML
   proofs replace it as an upgrade, not a launch requirement.
3. **Staking for thinkers.** A thinker must stake to participate, and
   a fraudulent receipt slashes the stake. Without this, fixed coin
   rewards are farmable by spinning up many nodes. The prototype
   implements stake + slashing (fraud costs 10 stake in the demo).
4. **Token gas fees flow to thinkers.** Coin rewards end when the cap
   binds, but users pay gas in token — so a share of token gas fees
   routes to thinkers, converted or paid directly. This is what keeps
   the network thinking after the subsidy runs out. (Spec rule; the
   prototype has no gas/token layer yet, so this part is not coded.)
5. **Prove PoT first, add EVM second.** Roadmap order: a minimal chain
   that proves thoughts are real and rewards work ships first; the
   EVM execution layer bolts on once that is live. Building all three
   (EVM + novel consensus + zkML) at once is how projects never ship.

## Distribution — decided 2026-10-24

The ongoing distribution is the work mint itself: tokens enter
circulation only through verified work, scaled to GFLOPs. On top of
that, three rules:

1. **No ongoing discretionary minting, ever.** After launch, the only
   way new tokens exist is the zkML-gated work mint. No team minting,
   no DAO votes printing tokens. That rule is what makes "uncapped"
   trustworthy.
2. **One small, public genesis allocation to the DAO treasury only.**
   Sized in absolute token terms (a percentage is meaningless for an
   uncapped supply), disclosed on day one, and never repeated. It
   funds development, audits, and grants. No founder allocation, no
   private sale — the fair-launch story stays intact.
3. **Governance power comes from locked tokens, not held tokens.**
   Vote weight is earned by locking tokens for governance, with
   longer locks worth more weight. Raw holdings do not govern. This
   stops the biggest compute provider from capturing the DAO by
   accumulation alone, and stops anyone from buying votes overnight.
   Skipped deliberately: an airdrop to early supporters, which would
   put governance in the hands of people who never did work on the
   chain.

## Open questions (still to decide)

1. Genesis treasury amount: how many tokens, in absolute terms?
2. Lock-weight curve: how much more vote weight per lock length?
3. Token mint rate constant: how much token per GFLOP?

## Prototype status

`nuchain.py` currently implements the coin side: fixed 10 coin per
verified thought, 1 coin block bonus, hash-linked blocks, receipt
verification by recomputation, tamper + replay rejection, the 210M
cap rule, the 4-year halving schedule function, payer-gating (no
payer, no acceptance), thinker staking with slashing on fraud, and
FLOP counting on every receipt (8 FLOPs per tiny-model thought).
The token mint module (rate × GFLOPs, zkML-gated) is the next build
once the mint rate constant is set.
