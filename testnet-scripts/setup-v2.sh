#!/bin/bash
# NuChain v2 — fresh 3-validator genesis for chain-id nuchain-testnet-1.
# Fresh genesis ONLY (no data-dir copy, no old genesis). Run from ~/workspace/nuchain-v2.
set -euo pipefail
cd ~/workspace/nuchain-v2
export PATH=$PATH:/usr/local/go/bin
BIN=./nuchaind
CHAIN=nuchain-testnet-1
LOG=~/workspace/nuchain-v2/v2-setup.log
exec > >(tee -a "$LOG") 2>&1

echo "=== $(date -u +%FT%TZ) nuchain-v2 setup, chain $CHAIN ==="
rm -rf homes
for n in val1 val2 val3; do
  $BIN init $n --chain-id $CHAIN --home ./homes/$n >/dev/null
done

ADDR1=$($BIN keys add validator --keyring-backend test --home ./homes/val1 --output json 2>/dev/null | python3 -c 'import json,sys; print(json.load(sys.stdin)["address"])')
ADDR2=$($BIN keys add validator --keyring-backend test --home ./homes/val2 --output json 2>/dev/null | python3 -c 'import json,sys; print(json.load(sys.stdin)["address"])')
ADDR3=$($BIN keys add validator --keyring-backend test --home ./homes/val3 --output json 2>/dev/null | python3 -c 'import json,sys; print(json.load(sys.stdin)["address"])')
echo "val1 addr $ADDR1"
echo "val2 addr $ADDR2"
echo "val3 addr $ADDR3"

# Fund each validator with 1,000,000 NU (1e12 unu) in val1's genesis.
for A in $ADDR1 $ADDR2 $ADDR3; do
  $BIN genesis add-genesis-account $A 1000000000000unu --home ./homes/val1 >/dev/null
done

# Bond denom stake -> unu (staking + crisis) in val1's genesis.
python3 - <<'EOF'
import json
p = "homes/val1/config/genesis.json"
g = json.load(open(p))
g["app_state"]["staking"]["params"]["bond_denom"] = "unu"
g["app_state"]["crisis"]["constant_fee"]["denom"] = "unu"
json.dump(g, open(p, "w"), indent=2)
print("genesis bond_denom:", g["app_state"]["staking"]["params"]["bond_denom"])
print("dao genesis:", g["app_state"]["dao"])
print("pot genesis params:", g["app_state"]["pot"].get("params", g["app_state"]["pot"]))
EOF

# Gentx with UNEQUAL self-delegation: val1 150,000 NU, val2 100,000 NU, val3 50,000 NU.
# Each validator signs its gentx against the shared genesis (which holds
# the funded accounts), so copy val1's genesis into the other homes first.
cp homes/val1/config/genesis.json homes/val2/config/genesis.json
cp homes/val1/config/genesis.json homes/val3/config/genesis.json
$BIN genesis gentx validator 150000000000unu --chain-id $CHAIN --keyring-backend test --home ./homes/val1 >/dev/null
$BIN genesis gentx validator 100000000000unu --chain-id $CHAIN --keyring-backend test --home ./homes/val2 >/dev/null
$BIN genesis gentx validator 50000000000unu --chain-id $CHAIN --keyring-backend test --home ./homes/val3 >/dev/null
cp homes/val2/config/gentx/gentx-*.json homes/val1/config/gentx/
cp homes/val3/config/gentx/gentx-*.json homes/val1/config/gentx/
$BIN genesis collect-gentxs --home ./homes/val1 >/dev/null
$BIN genesis validate ./homes/val1/config/genesis.json
cp homes/val1/config/genesis.json homes/val2/config/genesis.json
cp homes/val1/config/genesis.json homes/val3/config/genesis.json
echo "genesis sha256: $(sha256sum homes/val1/config/genesis.json | cut -d' ' -f1)"
echo "genesis identical across homes:"
sha256sum homes/val1/config/genesis.json homes/val2/config/genesis.json homes/val3/config/genesis.json

# Node IDs (for seeds / persistent peers).
ID1=$($BIN comet show-node-id --home ./homes/val1)
ID2=$($BIN comet show-node-id --home ./homes/val2)
ID3=$($BIN comet show-node-id --home ./homes/val3)
echo "node ids: val1=$ID1 val2=$ID2 val3=$ID3"

# --- config: ports, PEX, seeds (val3 joins via seeds ONLY, no persistent_peers) ---
python3 - "$ID1" <<'EOF'
import sys
def edit(path, rpc_port, p2p_port, grpc_port, api_port, peers, seeds):
    t = open(path).read()
    import re
    t = re.sub(r'laddr = "tcp://127\.0\.0\.1:26657"', f'laddr = "tcp://127.0.0.1:{rpc_port}"', t, count=1)
    t = re.sub(r'laddr = "tcp://0\.0\.0\.0:26656"', f'laddr = "tcp://0.0.0.0:{p2p_port}"', t, count=1)
    t = re.sub(r'persistent_peers = ""', f'persistent_peers = "{peers}"', t, count=1)
    t = re.sub(r'seeds = ""', f'seeds = "{seeds}"', t, count=1)
    t = re.sub(r'addr_book_strict = true', 'addr_book_strict = false', t)
    t = re.sub(r'allow_duplicate_ip = false', 'allow_duplicate_ip = true', t)
    open(path, "w").write(t)
    a = open(path.replace("config.toml", "app.toml")).read()
    a = re.sub(r'address = "127\.0\.0\.1:9090"', f'address = "127.0.0.1:{grpc_port}"', a, count=1)
    a = re.sub(r'address = "tcp://0\.0\.0\.0:1317"', f'address = "tcp://0.0.0.0:{api_port}"', a, count=1)
    open(path.replace("config.toml", "app.toml"), "w").write(a)

id1 = sys.argv[1]
seed1 = f"{id1}@127.0.0.1:26656"
edit("homes/val1/config/config.toml", 26657, 26656, 9090, 1317, "", "")
edit("homes/val2/config/config.toml", 26667, 26666, 9091, 1318, seed1, "")
edit("homes/val3/config/config.toml", 26677, 26676, 9092, 1319, "", seed1)
print("configs written; val3 seeds =", seed1, "(no persistent_peers)")
EOF

echo "=== setup done ==="
grep -E "persistent_peers|seeds =" homes/val1/config/config.toml homes/val2/config/config.toml homes/val3/config/config.toml | grep -v "^.*#"
