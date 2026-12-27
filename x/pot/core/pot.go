// Package pot implements the NuChain Proof of Thought core in Go.
//
// This is a faithful port of the Python prototype (nuchain.py). The
// deterministic parts — model outputs, commitments, FLOP counts,
// canonical JSON, block hashing, rewards, staking/slashing — are
// byte-identical to the Python code, so the same demo inputs produce
// the same deterministic values (see cmd/node crosscheck). Two things
// differ by design and are documented where they occur:
//   - Signatures are real Ed25519 (the Python code used HMAC with a
//     demo secret as a stand-in). Receipt and block hashes therefore
//     differ from Python's, because the signature bytes differ.
//   - Block timestamps are wall-clock seconds, as in Python, so
//     block hashes change every run in both implementations.
//
// No external dependencies: standard library only.
package core

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
)

// ---------------------------------------------------------------- constants
// Tokenomics rules locked 2026-10-24 (see TOKENOMICS.md).

// MaxSupply is the Nu coin hard cap: 210,000,000 (10x Bitcoin's 21M).
// Enforced as a consensus rule: no block may push total minted past it.
const MaxSupply = 210_000_000

// HalvingYears: coin rewards halve every 4 years, Bitcoin-style.
const HalvingYears = 4

// StartReward is the coin reward per verified thought in era 0.
const StartReward = 10

// BlockBonus is the extra coin paid to a block proposer.
const BlockBonus = 1

// SlashFraud is the stake slashed per fraudulent receipt (wrong
// output, caught by recomputation). Replays are rejected but not
// slashed: a replay may be a retry, fraud is a lie.
const SlashFraud = 10

// GenesisTimestamp is pinned to 0 so every node computes the same
// genesis hash. A real chain fixes its genesis block by
// specification; the Python net code pins it the same way.
const GenesisTimestamp = 0

// UnuPerNu is the number of base-denom units (unu) in one $NU coin.
// On-chain amounts are math.Int in unu; the receipt's Reward field
// stays in $NU, exactly as in the prototype, and the keeper converts.
const UnuPerNu = 1_000_000

// RewardUnu is the on-chain reward per verified thought (10 $NU).
const RewardUnu = StartReward * UnuPerNu

// SlashUnu is the on-chain stake slashed per fraudulent receipt.
const SlashUnu = SlashFraud * UnuPerNu

// MinStakeUnu is the minimum stake a thinker must hold to submit
// receipts (100 $NU, the demo stake in the prototype).
const MinStakeUnu = 100 * UnuPerNu

// MaxSupplyUnu is the Nu coin hard cap in unu.
const MaxSupplyUnu = MaxSupply * UnuPerNu

// NodeNames are the thinker names in the demo network.
var NodeNames = []string{"Ada", "Ben", "Cara"}

// RewardForYear returns the coin reward per verified thought in a
// given year since launch (halves every HalvingYears).
func RewardForYear(year int) float64 {
	return float64(StartReward) / math.Pow(2, float64(year/HalvingYears))
}

// ---------------------------------------------------------------- canonical JSON
// Canon produces the exact bytes Python's
// json.dumps(obj, sort_keys=True, separators=(",", ":")) produces
// for the same value: keys sorted recursively, no spaces, no HTML
// escaping. All protocol data is ASCII, so Python's ensure_ascii
// escaping never fires on it either.
func Canon(v interface{}) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		panic(fmt.Sprintf("canon: %v", err))
	}
	return strings.TrimRight(buf.String(), "\n")
}

// SHA256Hex returns the lowercase hex SHA-256 of text.
func SHA256Hex(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

// ---------------------------------------------------------------- models
// Tiny deterministic models: integer weights, integer math, no
// floats. Every node running the same model on the same input gets
// the same output.

type model struct {
	Weights []int64
	Bias    int64
}

// Models mirrors nuchain.py MODELS.
var Models = map[string]model{
	// score = sum(w_i * x_i) + bias, output = max(0, score) % 1000
	"tiny-1": {Weights: []int64{3, -2, 5, 1}, Bias: 7},
	"tiny-2": {Weights: []int64{2, 4, -1, 3}, Bias: -5},
}

// RunModel runs a deterministic model. It returns an error on an
// unknown model or a wrong number of inputs, exactly like Python.
func RunModel(modelID string, inputs []int64) (int64, error) {
	m, ok := Models[modelID]
	if !ok {
		return 0, fmt.Errorf("unknown model %q", modelID)
	}
	if len(inputs) != len(m.Weights) {
		return 0, fmt.Errorf("%s expects %d inputs", modelID, len(m.Weights))
	}
	var score int64
	for i, w := range m.Weights {
		score += w * inputs[i]
	}
	score += m.Bias
	if score < 0 {
		score = 0
	}
	return score % 1000, nil
}

// ModelExists reports whether a model id is known.
func ModelExists(modelID string) bool {
	_, ok := Models[modelID]
	return ok
}

// ValidateTaskInputs checks a model's input count for a task.
func ValidateTaskInputs(modelID string, inputs []int64) error {
	m, ok := Models[modelID]
	if !ok {
		return fmt.Errorf("unknown model %q", modelID)
	}
	if len(inputs) != len(m.Weights) {
		return fmt.Errorf("%s expects %d inputs", modelID, len(m.Weights))
	}
	return nil
}

// ModelFlops returns the FLOPs for one forward pass, by the protocol
// counting rule: one multiply-add counts as 2 FLOPs.
func ModelFlops(modelID string) int64 {
	return 2 * int64(len(Models[modelID].Weights))
}

// ModelNames returns the model ids in sorted order (stable output).
func ModelNames() []string {
	names := make([]string, 0, len(Models))
	for name := range Models {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
