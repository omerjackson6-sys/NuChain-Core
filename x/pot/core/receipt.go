package core

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ---------------------------------------------------------------- tasks
// ThoughtTask is a task a payer posted and paid for. A task with no
// payer has its receipts rejected (no payer, no mint).
type ThoughtTask struct {
	TaskID  string
	ModelID string
	Inputs  []int64
	Payer   string
	Reward  int64 // $NU paid to the thinker on acceptance
}

// InputCommit is the commitment to the task's model and inputs.
func (t *ThoughtTask) InputCommit() string {
	return SHA256Hex(Canon(map[string]interface{}{
		"model":  t.ModelID,
		"inputs": t.Inputs,
	}))
}

// ---------------------------------------------------------------- receipts
// Receipt is a signed Proof-of-Thought receipt. Field names match
// the Python prototype exactly so the canonical JSON — and therefore
// every hash over it — is byte-identical for the same values.
type Receipt struct {
	TaskID       string `json:"task_id"`
	ModelID      string `json:"model_id"`
	InputCommit  string `json:"input_commit"`
	OutputCommit string `json:"output_commit"`
	Output       int64  `json:"output"`
	Thinker      string `json:"thinker"`
	Nonce        int64  `json:"nonce"`
	Payer        string `json:"payer"`
	Reward       int64  `json:"reward"`
	Flops        int64  `json:"flops"`
	Signature    string `json:"signature"`
}

// canonMap returns the receipt as a map, so Canon sorts its keys
// exactly the way Python's json.dumps(sort_keys=True) does.
func (r *Receipt) canonMap() map[string]interface{} {
	return map[string]interface{}{
		"task_id":       r.TaskID,
		"model_id":      r.ModelID,
		"input_commit":  r.InputCommit,
		"output_commit": r.OutputCommit,
		"output":        r.Output,
		"thinker":       r.Thinker,
		"nonce":         r.Nonce,
		"payer":         r.Payer,
		"reward":        r.Reward,
		"flops":         r.Flops,
	}
}

// BodyHash is the hash of the receipt without its signature — the
// deterministic part, identical to Python's for the same inputs.
func (r *Receipt) BodyHash() string {
	return SHA256Hex(Canon(r.canonMap()))
}

// Hash is the hash of the full receipt, signature included.
func (r *Receipt) Hash() string {
	m := r.canonMap()
	m["signature"] = r.Signature
	return SHA256Hex(Canon(m))
}

// OutputCommitFor returns the commitment to a model output.
func OutputCommitFor(output int64) string {
	return SHA256Hex(Canon(map[string]interface{}{"output": output}))
}

// ---------------------------------------------------------------- keys
// Runtime thinker keys (v2). A thinker's Ed25519 keypair is generated
// once with crypto/rand and stored in a file under the node's home
// directory (<home>/thinker-keys/<name>.key, mode 0600); it is loaded
// from that file on every later use. Nothing is derived from a name:
// knowing a thinker's name must NOT let anyone derive its private
// key. The v1 demo derivation (sha256("nuchain-demo-key:"+name)) is
// gone from this codebase.
//
// What IS unchanged: the signatures themselves. They are genuine
// Ed25519 signatures, verified on-chain against the public key the
// thinker registered (see MsgRegisterThinker and
// VerifyReceiptWithPubKey). Only the key management changed.

// thinkerKeyDir returns the directory holding thinker key files.
func thinkerKeyDir(homeDir string) string {
	return filepath.Join(homeDir, "thinker-keys")
}

// thinkerKeyPath returns the key file for one thinker name.
func thinkerKeyPath(homeDir, name string) string {
	return filepath.Join(thinkerKeyDir(homeDir), name+".key")
}

// LoadOrCreateThinkerKey loads a thinker's Ed25519 private key from
// its key file, generating and storing a fresh random key
// (crypto/rand) on first use. The file holds the 32-byte seed as
// hex, written mode 0600.
func LoadOrCreateThinkerKey(homeDir, name string) (ed25519.PrivateKey, error) {
	if homeDir == "" {
		return nil, fmt.Errorf("home directory is required for thinker keys")
	}
	if name == "" {
		return nil, fmt.Errorf("thinker name is required")
	}
	path := thinkerKeyPath(homeDir, name)
	seedHex, err := os.ReadFile(path)
	if err == nil {
		seed, err := hex.DecodeString(strings.TrimSpace(string(seedHex)))
		if err != nil {
			return nil, fmt.Errorf("thinker key file %s is not hex: %w", path, err)
		}
		if len(seed) != ed25519.SeedSize {
			return nil, fmt.Errorf("thinker key file %s has %d bytes, want %d", path, len(seed), ed25519.SeedSize)
		}
		return ed25519.NewKeyFromSeed(seed), nil
	}
	if !os.IsNotExist(err) {
		return nil, fmt.Errorf("reading thinker key file %s: %w", path, err)
	}
	seed := make([]byte, ed25519.SeedSize)
	if _, err := rand.Read(seed); err != nil {
		return nil, fmt.Errorf("generating thinker key: %w", err)
	}
	if err := os.MkdirAll(thinkerKeyDir(homeDir), 0o700); err != nil {
		return nil, fmt.Errorf("creating thinker key directory: %w", err)
	}
	if err := os.WriteFile(path, []byte(hex.EncodeToString(seed)), 0o600); err != nil {
		return nil, fmt.Errorf("writing thinker key file %s: %w", path, err)
	}
	return ed25519.NewKeyFromSeed(seed), nil
}

// PublicKeyHexForKey returns the hex-encoded Ed25519 public key for
// a private key.
func PublicKeyHexForKey(priv ed25519.PrivateKey) string {
	pub := priv.Public().(ed25519.PublicKey)
	return hex.EncodeToString(pub)
}

// SignReceiptBody signs a receipt's canonical body with a private
// key and returns the hex signature. Test tooling (fraud receipts)
// uses this; the normal think path signs inside ThinkerNode.Think.
func SignReceiptBody(priv ed25519.PrivateKey, r *Receipt) string {
	sig := ed25519.Sign(priv, []byte(Canon(r.canonMap())))
	return hex.EncodeToString(sig)
}

// ---------------------------------------------------------------- thinkers
// ThinkerNode is a node that thinks (runs tasks) and signs receipts.
type ThinkerNode struct {
	Name    string
	ID      string // on-chain identity used in receipts (bech32 address); defaults to Name
	Balance int64
	Stake   int64
	nonce   int64
	priv    ed25519.PrivateKey
}

// NewThinker creates a thinker with the given stake and a fresh
// random Ed25519 keypair generated at runtime. Two thinkers with
// the same name get different keys; the name is only a label.
func NewThinker(name string, stake int64) *ThinkerNode {
	seed := make([]byte, ed25519.SeedSize)
	if _, err := rand.Read(seed); err != nil {
		panic(fmt.Sprintf("generating thinker key: %v", err))
	}
	return &ThinkerNode{Name: name, ID: name, Stake: stake, priv: ed25519.NewKeyFromSeed(seed)}
}

// NewThinkerWithID creates a thinker whose receipts carry id (an
// on-chain address) with a fresh random runtime key. Prefer
// NewThinkerWithKey with a key from LoadOrCreateThinkerKey when the
// key must survive restarts.
func NewThinkerWithID(name, id string, stake int64) *ThinkerNode {
	n := NewThinker(name, stake)
	n.ID = id
	return n
}

// NewThinkerWithKey creates a thinker whose receipts carry id and
// are signed with the given private key (loaded from a key file).
func NewThinkerWithKey(id string, priv ed25519.PrivateKey, stake int64) *ThinkerNode {
	return &ThinkerNode{ID: id, Stake: stake, priv: priv}
}

// Nonce returns the thinker's next-receipt nonce counter (how many
// receipts it has signed so far).
func (n *ThinkerNode) Nonce() int64 { return n.nonce }

// SetNonce restores the nonce counter (used when loading a saved chain).
func (n *ThinkerNode) SetNonce(v int64) { n.nonce = v }

// Slash reduces the stake for fraud. It floors at zero.
func (n *ThinkerNode) Slash(amount int64) {
	n.Stake -= amount
	if n.Stake < 0 {
		n.Stake = 0
	}
}

// Think runs the task and builds a signed Proof-of-Thought receipt.
func (n *ThinkerNode) Think(task *ThoughtTask) (*Receipt, error) {
	output, err := RunModel(task.ModelID, task.Inputs)
	if err != nil {
		return nil, err
	}
	n.nonce++
	r := &Receipt{
		TaskID:       task.TaskID,
		ModelID:      task.ModelID,
		InputCommit:  task.InputCommit(),
		OutputCommit: OutputCommitFor(output),
		Output:       output,
		Thinker:      n.ID,
		Nonce:        n.nonce,
		Payer:        task.Payer,
		Reward:       task.Reward,
		Flops:        ModelFlops(task.ModelID),
	}
	sig := ed25519.Sign(n.priv, []byte(Canon(r.canonMap())))
	r.Signature = hex.EncodeToString(sig)
	return r, nil
}

// SignCheckWithPubKey verifies a receipt's signature against an
// explicit Ed25519 public key. This is the check the Cosmos keeper
// uses: the thinker's public key is registered on-chain (see
// MsgRegisterThinker), so the signature is verified against the
// registered key, not against a name-derived one.
func SignCheckWithPubKey(r *Receipt, pub ed25519.PublicKey) (bool, string) {
	sig, err := hex.DecodeString(r.Signature)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return false, "legacy signature scheme (not Ed25519)"
	}
	if len(pub) != ed25519.PublicKeySize {
		return false, "no public key registered for thinker"
	}
	if !ed25519.Verify(pub, []byte(Canon(r.canonMap())), sig) {
		return false, "bad signature"
	}
	return true, ""
}

// VerifyReceiptWithPubKey runs the full receipt verification
// against an explicit public key, in the same order and with the
// same reason strings as VerifyReceipt. The keeper calls this with
// the thinker's on-chain registered public key.
func VerifyReceiptWithPubKey(r *Receipt, tasks map[string]*ThoughtTask, usedNonces map[NonceKey]bool, pub ed25519.PublicKey) (bool, string) {
	task, ok := tasks[r.TaskID]
	if !ok {
		return false, "unknown task"
	}
	if task.Payer == "" {
		return false, "no payer: thought has no paying task"
	}
	if r.ModelID != task.ModelID {
		return false, "model mismatch"
	}
	if r.Flops != ModelFlops(task.ModelID) {
		return false, "flop count mismatch"
	}
	if r.InputCommit != task.InputCommit() {
		return false, "input commitment mismatch"
	}
	if r.OutputCommit != OutputCommitFor(r.Output) {
		return false, "output commitment mismatch"
	}
	expected, err := RunModel(task.ModelID, task.Inputs)
	if err != nil {
		return false, err.Error()
	}
	if r.Output != expected {
		return false, fmt.Sprintf("output wrong: got %d, expected %d", r.Output, expected)
	}
	if ok, reason := SignCheckWithPubKey(r, pub); !ok {
		return false, reason
	}
	key := NonceKey{Thinker: r.Thinker, Nonce: r.Nonce}
	if usedNonces[key] {
		return false, "nonce already used (replay)"
	}
	return true, "verified"
}

// SignCheck verifies a receipt's signature against this node's own
// public key. It is a self-check only: receipts from another thinker
// must be checked with SignCheckWithPubKey against the public key
// that thinker registered on-chain. (v1 derived the signer's key
// from its name; that derivation is removed.)
func (n *ThinkerNode) SignCheck(r *Receipt) (bool, string) {
	return SignCheckWithPubKey(r, n.priv.Public().(ed25519.PublicKey))
}

// NonceKey identifies one signed receipt for replay protection:
// (thinker, nonce), the same pair the Python prototype stores in
// its `used_nonces` set.
type NonceKey struct {
	Thinker string
	Nonce   int64
}

// ---------------------------------------------------------------- verification
// VerifyReceipt runs the full receipt verification, in the same
// order and with the same reason strings as the Python prototype.
// Returns (ok, reason).
func VerifyReceipt(r *Receipt, tasks map[string]*ThoughtTask, usedNonces map[NonceKey]bool, checker *ThinkerNode) (bool, string) {
	task, ok := tasks[r.TaskID]
	if !ok {
		return false, "unknown task"
	}
	if task.Payer == "" {
		return false, "no payer: thought has no paying task"
	}
	if r.ModelID != task.ModelID {
		return false, "model mismatch"
	}
	if r.Flops != ModelFlops(task.ModelID) {
		return false, "flop count mismatch"
	}
	if r.InputCommit != task.InputCommit() {
		return false, "input commitment mismatch"
	}
	if r.OutputCommit != OutputCommitFor(r.Output) {
		return false, "output commitment mismatch"
	}
	expected, err := RunModel(task.ModelID, task.Inputs)
	if err != nil {
		return false, err.Error()
	}
	if r.Output != expected {
		return false, fmt.Sprintf("output wrong: got %d, expected %d", r.Output, expected)
	}
	if ok, reason := checker.SignCheck(r); !ok {
		return false, reason
	}
	key := NonceKey{Thinker: r.Thinker, Nonce: r.Nonce}
	if usedNonces[key] {
		return false, "nonce already used (replay)"
	}
	return true, "verified"
}
