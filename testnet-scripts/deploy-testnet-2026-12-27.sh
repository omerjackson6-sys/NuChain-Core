#!/bin/bash
# NuChain public-testnet-ready genesis, Dec 27, 2026.
# Changes vs Nov 30 local dev genesis:
#  - DAO voting period 60 blocks (~5 min) -> 17280 blocks (~24h at 5s blocks)
#  - 4 validators, EQUAL self-delegation 100,000 NU each (losing any one
#    leaves 3/4 > 2/3 quorum; Nov 30 finding: unequal 3-validator set halted)
# Economic constants unchanged (treasury 10 tokens, mint 10,000 unut/FLOP,
# fee share 50%, lock multipliers 1/2/4/6/10x) — owner's decisions.
# Fresh genesis => new chain-id nuchain-testnet-2 (prevents tx replay
# against the Nov 30 incarnation). Old homes/ left untouched.
set -euo pipefail
cd ~/workspace/nuchain-v2
BIN=./nuchaind
CHAIN=nuchain-testnet-2
ROOT=homes-testnet
rm -rf "$ROOT"
mkdir -p "$ROOT"
for n in val1 val2 val3 val4; do
  $BIN init $n --chain-id $CHAIN --home ./$ROOT/$n >/dev/null 2>&1
done
declare -A ADDR
for n in val1 val2 val3 val4; do
  ADDR[$n]=$($BIN keys add validator --keyring-backend test --home ./$ROOT/$n --output json 2>/dev/null | python3 -c 'import json,sys; print(json.load(sys.stdin)["address"])')
  echo "$n addr ${ADDR[$n]}"
  $BIN genesis add-genesis-account ${ADDR[$n]} 1000000000000unu --home ./$ROOT/val1 >/dev/null
done
python3 - <<'EOF'
import json
p = "homes-testnet/val1/config/genesis.json"
g = json.load(open(p))
g["app_state"]["staking"]["params"]["bond_denom"] = "unu"
g["app_state"]["crisis"]["constant_fee"]["denom"] = "unu"
g["app_state"]["dao"]["params"]["voting_period_blocks"] = "17280"
json.dump(g, open(p, "w"), indent=2)
print("dao genesis params:", g["app_state"]["dao"]["params"])
print("treasury_allocation_unut:", g["app_state"]["dao"]["treasury_allocation_unut"])
EOF
for n in val2 val3 val4; do cp $ROOT/val1/config/genesis.json $ROOT/$n/config/genesis.json; done
for n in val1 val2 val3 val4; do
  $BIN genesis gentx validator 100000000000unu --chain-id $CHAIN --keyring-backend test --home ./$ROOT/$n >/dev/null
done
for n in val2 val3 val4; do cp $ROOT/$n/config/gentx/gentx-*.json $ROOT/val1/config/gentx/; done
$BIN genesis collect-gentxs --home ./$ROOT/val1 >/dev/null
$BIN genesis validate ./$ROOT/val1/config/genesis.json
for n in val2 val3 val4; do cp $ROOT/val1/config/genesis.json $ROOT/$n/config/genesis.json; done
echo "genesis sha256:"; sha256sum $ROOT/val*/config/genesis.json
declare -A ID
for n in val1 val2 val3 val4; do ID[$n]=$($BIN comet show-node-id --home ./$ROOT/$n); echo "$n node-id ${ID[$n]}"; done
python3 - "${ID[val1]}" "${ID[val2]}" "${ID[val3]}" "${ID[val4]}" <<'EOF'
import re, sys
ids = sys.argv[1:5]
# ports: valN rpc 26657+10*(N-1), p2p 26656+10*(N-1), grpc 9090+N-1, api 1317+N-1
for i, n in enumerate(["val1","val2","val3","val4"]):
    rpc, p2p, grpc, api = 26657+10*i, 26656+10*i, 9090+i, 1317+i
    peers = ",".join(f"{ids[j]}@127.0.0.1:{26656+10*j}" for j in range(4) if j != i)
    p = f"homes-testnet/{n}/config/config.toml"; t = open(p).read()
    t = re.sub(r'laddr = "tcp://127\.0\.0\.1:26657"', f'laddr = "tcp://127.0.0.1:{rpc}"', t, count=1)
    t = re.sub(r'laddr = "tcp://0\.0\.0\.0:26656"', f'laddr = "tcp://0.0.0.0:{p2p}"', t, count=1)
    t = re.sub(r'persistent_peers = ""', f'persistent_peers = "{peers}"', t, count=1)
    t = re.sub(r'addr_book_strict = true', 'addr_book_strict = false', t)
    t = re.sub(r'allow_duplicate_ip = false', 'allow_duplicate_ip = true', t)
    open(p, "w").write(t)
    p = f"homes-testnet/{n}/config/app.toml"; a = open(p).read()
    a = re.sub(r'address = "127\.0\.0\.1:9090"', f'address = "127.0.0.1:{grpc}"', a, count=1)
    a = re.sub(r'address = "tcp://0\.0\.0\.0:1317"', f'address = "tcp://127.0.0.1:{api}"', a, count=1)
    a = a.replace("enable = false", "enable = true", 1)  # REST API on val nodes (localhost only)
    a = re.sub(r'minimum-gas-prices = "[^"]*"', 'minimum-gas-prices = "0unu"', a, count=1)
    open(p, "w").write(a)
    print(n, "rpc", rpc, "p2p", p2p, "api", api)
EOF
echo "=== deploy genesis done ==="
