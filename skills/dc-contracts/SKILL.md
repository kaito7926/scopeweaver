---
name: dc-contracts
description: Smart contract audit lane — Solidity/EVM pattern scanner, Slither ingestion, Foundry PoC generation, DeFi attack playbooks.
---


# Smart Contract Audit Catalog

## Playbooks
| Skill | Use for |
|---|---|
| ``dc-reentrancy``         | Classic + read-only reentrancy |
| ``dc-oracle-manipulation``| Single-block TWAP / spot price abuse |
| ``dc-flash-loan``         | Flash-loan callback + unauth gadgets |
| ``dc-access-control``     | Missing modifiers, wrong msg.sender |
| ``dc-upgradeable-proxy``  | Uninitialized impl, storage clash |
| ``dc-signature-replay``   | Cross-chain, ecrecover zero address |

## Workflow
1. Map the target: `bash("find /workspace/src -name '*.sol' | head -50")`
2. `solidity_scan_file` on each file
3. Run slither: `bash("cd /workspace && slither . --json slither.json")`
4. `slither_ingest("/workspace/slither.json")`
5. `kg_query(kind="vulnerability", min_severity="high")` to see the highs
6. For each high, generate a Foundry PoC via `foundry_reentrancy_test` etc.
7. `bash("forge test -vvv --match-contract Test_")` to run
8. Promote passing PoCs as validated findings

## Default severity floor
| Impact                         | CVSS / Reward tier |
|--------------------------------|--------------------|
| Loss of user funds             | Critical (9.8+)    |
| Locked funds / permanent DoS   | High (7.5-9.0)     |
| Temporary DoS / griefing       | Medium (5-7)       |
| View-only data leak            | Low (3-5)          |
