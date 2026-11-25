#!/usr/bin/env python3
"""NuChain prototype: a working Proof of Thought (PoT) consensus loop.

What this IS (real, running code):
  - A deterministic "thought task": a tiny fixed-weight integer model.
    Integer math only, so every node that runs it gets identical bytes.
  - Thinker Nodes that run tasks and build Proof-of-Thought receipts:
    task id, model id, input commitment, output commitment, thinker,
    nonce, and a signature.
  - Verifier nodes that check every receipt: signature, commitments,
    recomputed output, and nonce reuse (replay protection).
  - Blocks that bundle verified receipts, link by hash, and pay $NU
    rewards to thinkers on acceptance. A tampered receipt is rejected
    and never reaches a block.

What this is NOT yet (honest stand-ins, see README.md):
  - Real zk-STARK / zkML proofs. Verification here is deterministic
    recomputation, which is only practical for tiny models. Launch
    path is optimistic verification: receipts accepted, disputes
    settled by this same recomputation check, fraud slashed. Real
    zkML replaces recomputation with a proof; that is a later stage.
  - EVM execution (phase 2, after PoT is proven live), P2P
    networking, real digital signatures (HMAC is used as a stand-in),
    or the AI Security Sentinel.
  - Persistence: the chain lives in memory for the demo.

Design rules adopted 2026-10-24 (see TOKENOMICS.md):
  - No payer, no mint: tasks with no payer have receipts rejected.
  - Thinkers stake; fraudulent receipts slash the stake.

Run:  python3 nuchain.py
"""

import hashlib
import hmac
import json
import time

# ---------------------------------------------------------------- models
# Tiny deterministic models: integer weights, integer math, no floats.
# Every node running the same model on the same input gets the same output.
MODELS = {
    # score = sum(w_i * x_i) + bias, output = max(0, score) % 1000
    "tiny-1": {"weights": [3, -2, 5, 1], "bias": 7},
    "tiny-2": {"weights": [2, 4, -1, 3], "bias": -5},
}


def run_model(model_id, inputs):
    """Run a deterministic model. Raises on unknown model / bad input."""
    model = MODELS[model_id]
    if len(inputs) != len(model["weights"]):
        raise ValueError(f"{model_id} expects {len(model['weights'])} inputs")
    score = sum(w * x for w, x in zip(model["weights"], inputs)) + model["bias"]
    return max(0, score) % 1000


def model_flops(model_id):
    """FLOPs for one forward pass, by the protocol counting rule.

    One multiply-add counts as 2 FLOPs. Each weight is one
    multiply-add per inference, so a 4-weight model costs 8 FLOPs.
    The count is derivable from the model alone, so the verifier
    arrives at the same number independently — it is verified, not
    self-reported. (Decided 2026-10-24: FLOPs are the work unit.)
    """
    return 2 * len(MODELS[model_id]["weights"])


def canon(obj):
    """Canonical JSON for hashing and signing."""
    return json.dumps(obj, sort_keys=True, separators=(",", ":"))


def sha(text):
    return hashlib.sha256(text.encode()).hexdigest()


# ---------------------------------------------------------------- receipts
class ThoughtTask:
    def __init__(self, task_id, model_id, inputs, payer, reward):
        self.task_id = task_id
        self.model_id = model_id
        self.inputs = inputs
        self.payer = payer
        self.reward = reward  # $NU paid to the thinker on acceptance

    @property
    def input_commit(self):
        return sha(canon({"model": self.model_id, "inputs": self.inputs}))


class ThinkerNode:
    """A node that thinks (runs tasks) and signs receipts.

    NOTE: signing here is HMAC with a per-node demo secret, a stand-in
    for real digital signatures in the production design.
    """

    def __init__(self, name, stake=100):
        self.name = name
        self._secret = f"demo-secret-{name}".encode()
        self.balance = 0
        self.stake = stake
        self._nonce = 0

    def slash(self, amount):
        """Slash stake for fraud. Floors at zero; never goes negative."""
        self.stake = max(0, self.stake - amount)

    def think(self, task):
        """Run the task and build a signed Proof-of-Thought receipt."""
        output = run_model(task.model_id, task.inputs)
        self._nonce += 1
        receipt = {
            "task_id": task.task_id,
            "model_id": task.model_id,
            "input_commit": task.input_commit,
            "output_commit": sha(canon({"output": output})),
            "output": output,
            "thinker": self.name,
            "nonce": self._nonce,
            "payer": task.payer,
            "reward": task.reward,
            "flops": model_flops(task.model_id),
        }
        receipt["signature"] = hmac.new(
            self._secret, canon(receipt).encode(), hashlib.sha256
        ).hexdigest()
        return receipt

    def sign_check(self, receipt):
        """Verify a receipt's signature (needs the signer's secret).

        In this single-process demo, nodes know each other's demo secrets
        the way validators would know each other's public keys.
        """
        claimed = receipt["signature"]
        body = {k: v for k, v in receipt.items() if k != "signature"}
        expected = hmac.new(
            f"demo-secret-{receipt['thinker']}".encode(),
            canon(body).encode(),
            hashlib.sha256,
        ).hexdigest()
        return hmac.compare_digest(claimed, expected)


# ---------------------------------------------------------------- chain
def verify_receipt(receipt, tasks, used_nonces, checker):
    """Full receipt verification. Returns (ok, reason)."""
    task = tasks.get(receipt["task_id"])
    if task is None:
        return False, "unknown task"
    if not task.payer:
        return False, "no payer: thought has no paying task"
    if receipt["model_id"] != task.model_id:
        return False, "model mismatch"
    if receipt.get("flops") != model_flops(task.model_id):
        return False, "flop count mismatch"
    if receipt["input_commit"] != task.input_commit:
        return False, "input commitment mismatch"
    if receipt["output_commit"] != sha(canon({"output": receipt["output"]})):
        return False, "output commitment mismatch"
    try:
        expected = run_model(task.model_id, task.inputs)
    except ValueError as e:
        return False, str(e)
    if receipt["output"] != expected:
        return False, f"output wrong: got {receipt['output']}, expected {expected}"
    if not checker.sign_check(receipt):
        return False, "bad signature"
    key = (receipt["thinker"], receipt["nonce"])
    if key in used_nonces:
        return False, "nonce already used (replay)"
    return True, "verified"


class Block:
    def __init__(self, index, prev_hash, proposer, receipts):
        self.index = index
        self.prev_hash = prev_hash
        self.proposer = proposer
        self.receipts = receipts
        self.timestamp = int(time.time())
        self.hash = self.compute_hash()

    def compute_hash(self):
        return sha(canon({
            "index": self.index,
            "prev_hash": self.prev_hash,
            "proposer": self.proposer,
            "receipts": self.receipts,
            "timestamp": self.timestamp,
        }))


# Nu coin hard cap, decided 2026-10-24: 210,000,000 (10x Bitcoin's 21M).
# Enforced as a consensus rule: no block may push total minted past it.
MAX_SUPPLY = 210_000_000

# Coin halving schedule, decided 2026-10-24: rewards halve every 4 years,
# Bitcoin-style. The demo runs in era 0 (year 0-3), so it uses START_REWARD.
HALVING_YEARS = 4
START_REWARD = 10


def reward_for_year(year):
    """Coin reward per verified thought in a given year since launch."""
    return START_REWARD / (2 ** (year // HALVING_YEARS))


# Stake slashed per fraudulent receipt (wrong output, caught by
# recomputation). Replays are rejected but not slashed: a replay may
# be a retry, fraud is a lie. Adopted 2026-10-24.
SLASH_FRAUD = 10


class Chain:
    def __init__(self):
        genesis = Block(0, "0" * 64, "genesis", [])
        self.blocks = [genesis]
        self.used_nonces = set()
        self.balances = {}

    def propose(self, proposer, receipts, tasks, checker, nodes=None):
        """Verify every receipt; only verified ones enter the block.

        The cap is checked before anything is applied: a block that would
        push total minted past MAX_SUPPLY is rejected whole, and none of
        its receipts are consumed — and no slashing is applied either.
        Fraudulent receipts (wrong output) slash the thinker's stake
        once the block is accepted; replays are rejected, not slashed.
        """
        accepted, rejected = [], []
        fraud_thinkers = []
        for r in receipts:
            ok, reason = verify_receipt(r, tasks, self.used_nonces, checker)
            if ok:
                accepted.append(r)
            else:
                rejected.append((r["task_id"], reason))
                if reason.startswith("output wrong"):
                    fraud_thinkers.append(r["thinker"])
        new_total = (sum(self.balances.values())
                     + sum(r["reward"] for r in accepted) + 1)  # block bonus
        if new_total > MAX_SUPPLY:
            return None, [], [("cap", f"would exceed {MAX_SUPPLY} cap")]
        if nodes is not None:
            for name in fraud_thinkers:
                if name in nodes:
                    nodes[name].slash(SLASH_FRAUD)
        for r in accepted:
            self.used_nonces.add((r["thinker"], r["nonce"]))
        block = Block(len(self.blocks), self.blocks[-1].hash, proposer, accepted)
        self.blocks.append(block)
        for r in accepted:
            self.balances[r["thinker"]] = self.balances.get(r["thinker"], 0) + r["reward"]
        self.balances[proposer] = self.balances.get(proposer, 0) + 1  # block bonus
        return block, accepted, rejected

    def valid(self, tasks, checker):
        """Re-validate the whole chain from genesis."""
        if sum(self.balances.values()) > MAX_SUPPLY:
            return False, "total minted exceeds cap"
        for i, block in enumerate(self.blocks):
            if block.hash != block.compute_hash():
                return False, f"block {i} hash mismatch"
            if i > 0 and block.prev_hash != self.blocks[i - 1].hash:
                return False, f"block {i} not linked to block {i - 1}"
        seen = set()
        for block in self.blocks[1:]:
            for r in block.receipts:
                ok, reason = verify_receipt(r, tasks, seen, checker)
                if not ok:
                    return False, f"block {block.index}: {reason}"
                seen.add((r["thinker"], r["nonce"]))
        return True, "chain valid"


# ---------------------------------------------------------------- demo
def main():
    print("=== NuChain prototype: Proof of Thought loop ===\n")
    nodes = {name: ThinkerNode(name) for name in ("Ada", "Ben", "Cara")}
    chain = Chain()
    checker = nodes["Ada"]  # any node can verify; secrets are demo-known

    tasks = {
        f"task-{i}": ThoughtTask(f"task-{i}", model, inputs, "payer-1", START_REWARD)
        for i, (model, inputs) in enumerate([
            ("tiny-1", [4, 3, 2, 5]),
            ("tiny-2", [1, 6, 3, 2]),
            ("tiny-1", [7, 0, 4, 1]),
            ("tiny-2", [2, 2, 8, 3]),
            ("tiny-1", [5, 5, 5, 5]),
        ], start=1)
    }

    # Round 1: Ada and Ben think; Cara proposes the block.
    round1 = [nodes["Ada"].think(tasks["task-1"]),
              nodes["Ben"].think(tasks["task-2"]),
              nodes["Ada"].think(tasks["task-3"])]
    block, accepted, rejected = chain.propose("Cara", round1, tasks, checker,
                                              nodes=nodes)
    print(f"Block {block.index} proposed by Cara: "
          f"{len(accepted)} receipts accepted, {len(rejected)} rejected, "
          f"{sum(r['flops'] for r in accepted)} FLOPs of verified work.")
    for r in accepted:
        print(f"  + {r['task_id']} thought by {r['thinker']} "
              f"(output {r['output']}) -> {r['reward']} $NU")

    # Round 2: Ben and Cara think; Ada proposes.
    receipts = [nodes["Ben"].think(tasks["task-4"]),
                nodes["Cara"].think(tasks["task-5"])]
    block, accepted, rejected = chain.propose("Ada", receipts, tasks, checker,
                                              nodes=nodes)
    print(f"\nBlock {block.index} proposed by Ada: "
          f"{len(accepted)} receipts accepted, {len(rejected)} rejected, "
          f"{sum(r['flops'] for r in accepted)} FLOPs of verified work.")

    # Attack: a tampered copy of a real receipt (wrong output) and an
    # exact replay of an already-accepted receipt (nonce reuse).
    tampered = dict(round1[0])
    tampered["output"] = round1[0]["output"] + 1  # lie about the result
    # Recommit to the lie, so it must be caught by recomputation, not by
    # a mismatched commitment. (Its old signature no longer covers it.)
    tampered["output_commit"] = sha(canon({"output": tampered["output"]}))
    replay = dict(round1[0])  # byte-identical resubmission
    block, accepted, rejected = chain.propose("Cara", [tampered, replay],
                                              tasks, checker, nodes=nodes)
    print(f"\nBlock {block.index} proposed by Cara (attack round): "
          f"{len(accepted)} accepted, {len(rejected)} rejected.")
    for task_id, reason in rejected:
        print(f"  - {task_id} rejected: {reason}")

    ok, msg = chain.valid(tasks, checker)
    print(f"\nChain validation: {msg}")
    print(f"Chain height: {len(chain.blocks)} blocks "
          f"(genesis + {len(chain.blocks) - 1} thought blocks)")
    print("Balances ($NU):")
    for name in ("Ada", "Ben", "Cara"):
        print(f"  {name}: {chain.balances.get(name, 0)}")
    print("Stakes (fraud slashes 10; Ada lied in the attack round):")
    for name in ("Ada", "Ben", "Cara"):
        print(f"  {name}: {nodes[name].stake}")
    print("\nPrototype complete. See README.md for what is real vs simulated.")


if __name__ == "__main__":
    main()
