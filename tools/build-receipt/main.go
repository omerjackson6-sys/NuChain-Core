// Command build-receipt builds a correctly signed receipt for a task
// (the model output is computed with core.RunModel) — the honest
// counterpart to fraud-receipt. Used for the replay and bad-signature
// negative tests: the receipt is deterministic, so submitting the
// same JSON twice must fail the second time with a replay error.
//
// Usage:
//   build-receipt --keyfile <home>/thinker-keys/Ben.key \
//     --task task-2 --model tiny-2 --inputs 1,6,3,2 \
//     --nonce 1 --payer payer-1 --reward 10 \
//     --thinker nuchain1...
// Prints the receipt JSON for `nuchaind tx pot submit-receipt '<json>'`.
package main

import (
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/nuchain/nuchain/x/pot/core"
)

func main() {
	keyFile := flag.String("keyfile", "", "path to thinker key file (hex seed)")
	taskID := flag.String("task", "", "task id")
	model := flag.String("model", "", "model id")
	inputs := flag.String("inputs", "", "comma-separated inputs")
	nonce := flag.Int64("nonce", 1, "nonce")
	payer := flag.String("payer", "", "payer")
	reward := flag.Int64("reward", 10, "reward in $NU")
	thinker := flag.String("thinker", "", "thinker address")
	flag.Parse()
	if *keyFile == "" || *taskID == "" || *model == "" || *inputs == "" || *thinker == "" {
		fmt.Fprintln(os.Stderr, "missing required flags")
		flag.Usage()
		os.Exit(2)
	}
	seedHex, err := os.ReadFile(*keyFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, "reading key file:", err)
		os.Exit(1)
	}
	seed, err := hex.DecodeString(strings.TrimSpace(string(seedHex)))
	if err != nil {
		fmt.Fprintln(os.Stderr, "key file is not hex:", err)
		os.Exit(1)
	}
	priv := ed25519.NewKeyFromSeed(seed)

	var in []int64
	for _, s := range strings.Split(*inputs, ",") {
		v, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
		if err != nil {
			fmt.Fprintln(os.Stderr, "bad input:", err)
			os.Exit(1)
		}
		in = append(in, v)
	}
	output, err := core.RunModel(*model, in)
	if err != nil {
		fmt.Fprintln(os.Stderr, "model error:", err)
		os.Exit(1)
	}
	task := &core.ThoughtTask{TaskID: *taskID, ModelID: *model, Inputs: in, Payer: *payer, Reward: *reward}
	r := &core.Receipt{
		TaskID:       *taskID,
		ModelID:      *model,
		InputCommit:  task.InputCommit(),
		OutputCommit: core.OutputCommitFor(output),
		Output:       output,
		Thinker:      *thinker,
		Nonce:        *nonce,
		Payer:        *payer,
		Reward:       *reward,
		Flops:        core.ModelFlops(*model),
	}
	r.Signature = core.SignReceiptBody(priv, r)
	out, _ := json.Marshal(r)
	fmt.Println(string(out))
}
