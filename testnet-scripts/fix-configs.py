#!/usr/bin/env python3
"""Fix v2 node configs: distinct ports, PEX, seeds (val3 via seeds only).
collect-gentxs writes persistent_peers from gentx files with the
default --ip (198.19.0.2) — wrong for localhost — so overwrite them.
Usage: python3 fix-configs.py <val1-node-id> <val2-node-id> <val3-node-id>
"""
import re
import sys

id1, id2, id3 = sys.argv[1], sys.argv[2], sys.argv[3]


def edit_config(path, rpc_port, p2p_port, peers, seeds):
    t = open(path).read()
    t = re.sub(r'laddr = "tcp://127\.0\.0\.1:26657"',
               f'laddr = "tcp://127.0.0.1:{rpc_port}"', t, count=1)
    t = re.sub(r'laddr = "tcp://0\.0\.0\.0:26656"',
               f'laddr = "tcp://0.0.0.0:{p2p_port}"', t, count=1)
    t = re.sub(r'persistent_peers = ".*?"',
               f'persistent_peers = "{peers}"', t, count=1)
    t = re.sub(r'\nseeds = ".*?"',
               f'\nseeds = "{seeds}"', t, count=1)
    t = re.sub(r'addr_book_strict = true', 'addr_book_strict = false', t)
    t = re.sub(r'allow_duplicate_ip = false', 'allow_duplicate_ip = true', t)
    open(path, "w").write(t)


def edit_app(path, grpc_port, api_port):
    t = open(path).read()
    t = re.sub(r'address = "localhost:9090"',
               f'address = "localhost:{grpc_port}"', t, count=1)
    t = re.sub(r'address = "tcp://localhost:1317"',
               f'address = "tcp://localhost:{api_port}"', t, count=1)
    open(path, "w").write(t)


p1 = f"{id1}@127.0.0.1:26656"
p2 = f"{id2}@127.0.0.1:26666"
p3 = f"{id3}@127.0.0.1:26676"

# val1 dials the other two persistently; val2 dials val1 persistently;
# val3 has NO persistent peers — it joins via seeds (val1) + PEX only.
edit_config("homes/val1/config/config.toml", 26657, 26656, f"{p2},{p3}", "")
edit_config("homes/val2/config/config.toml", 26667, 26666, p1, "")
edit_config("homes/val3/config/config.toml", 26677, 26676, "", p1)
edit_app("homes/val1/config/app.toml", 9090, 1317)
edit_app("homes/val2/config/app.toml", 9091, 1318)
edit_app("homes/val3/config/app.toml", 9092, 1319)
print("val1 peers:", p2, p3)
print("val2 peers:", p1)
print("val3 seeds:", p1, "(no persistent_peers)")
