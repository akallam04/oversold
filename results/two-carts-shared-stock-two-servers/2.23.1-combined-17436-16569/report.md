# two-carts-shared-stock-two-servers

- Scenario file: `two-carts-shared-stock-two-servers.yaml`, sha256 `33d016ea9369fd8c16d093a42b0b840e9659851c1fdd7e049894d6398b9bc0cd`
- Medusa version in the file: 2.21.2. Version used: 2.23.1
- Oversold commit that ran it: `5d0f8dcb9da9b738767581d776049eadcd3633f9` (clean)
- Verdicts computed by Oversold commit: `5d0f8dcb9da9b738767581d776049eadcd3633f9` (clean)
- Variant `combined-17436-16569`: Medusa 2.23.1 with the source change of branch `fix/inventory-batch-for-update-17436-16569` of https://github.com/devedux/medusa by devedux, an unmerged branch shared in https://github.com/medusajs/medusa/issues/17436#issuecomment-7293011310, head commit `ab3ce2fdb5833c218c7ffd42885638a7d5fcc21d` on base `01f39c444b980bde087fdaeda1d7b54ba51a9f97`
  - Replaces `@medusajs/inventory/dist/services/inventory-module.js`, sha256 `f25083fbf9fc3f521b3fd13af7cd854b234a63f73c52eaa7dbac0c531b66f544` (was `b5e76a7df18a7180ac63104bed8d124e9d655674ba659af519eeea61fe34d478`)
- Server `medusa`: Medusa 2.23.1, image `sha256:712efbebfa406d951057951456c9cd824a6bb10302034b6c6854503d7f5b0966`
  - Image inputs sha256 `26a502b14824e96c4a94451379f2be5abaea67e0a8afcf8f8c7466932d3c4aa5`
- Server `medusa-2`: Medusa 2.23.1, image `sha256:712efbebfa406d951057951456c9cd824a6bb10302034b6c6854503d7f5b0966`
  - Image inputs sha256 `26a502b14824e96c4a94451379f2be5abaea67e0a8afcf8f8c7466932d3c4aa5`
- Postgres 15.19
- Locking: in-memory
- Runs: 30 of 30 recorded
- Exit code: 0

## Checks

| Check | Version | Fail | Pass | Inconclusive |
|---|---|---|---|---|
| no_oversell | 2 | 0 of 30 | 30 of 30 | 0 of 30 |
| reserved_matches_reservations | 2 | 0 of 30 | 30 of 30 | 0 of 30 |
| one_order_per_cart | 2 | 0 of 30 | 30 of 30 | 0 of 30 |
| no_orphaned_orders | 2 | 0 of 30 | 30 of 30 | 0 of 30 |
| no_missing_orders | 1 | 0 of 30 | 30 of 30 | 0 of 30 |

## Runs

| Run | no_oversell | reserved_matches_reservations | one_order_per_cart | no_orphaned_orders | no_missing_orders | History |
|---|---|---|---|---|---|---|
| 1 | pass | pass | pass | pass | pass | [run-001.json.gz](run-001.json.gz) |
| 2 | pass | pass | pass | pass | pass | [run-002.json.gz](run-002.json.gz) |
| 3 | pass | pass | pass | pass | pass | [run-003.json.gz](run-003.json.gz) |
| 4 | pass | pass | pass | pass | pass | [run-004.json.gz](run-004.json.gz) |
| 5 | pass | pass | pass | pass | pass | [run-005.json.gz](run-005.json.gz) |
| 6 | pass | pass | pass | pass | pass | [run-006.json.gz](run-006.json.gz) |
| 7 | pass | pass | pass | pass | pass | [run-007.json.gz](run-007.json.gz) |
| 8 | pass | pass | pass | pass | pass | [run-008.json.gz](run-008.json.gz) |
| 9 | pass | pass | pass | pass | pass | [run-009.json.gz](run-009.json.gz) |
| 10 | pass | pass | pass | pass | pass | [run-010.json.gz](run-010.json.gz) |
| 11 | pass | pass | pass | pass | pass | [run-011.json.gz](run-011.json.gz) |
| 12 | pass | pass | pass | pass | pass | [run-012.json.gz](run-012.json.gz) |
| 13 | pass | pass | pass | pass | pass | [run-013.json.gz](run-013.json.gz) |
| 14 | pass | pass | pass | pass | pass | [run-014.json.gz](run-014.json.gz) |
| 15 | pass | pass | pass | pass | pass | [run-015.json.gz](run-015.json.gz) |
| 16 | pass | pass | pass | pass | pass | [run-016.json.gz](run-016.json.gz) |
| 17 | pass | pass | pass | pass | pass | [run-017.json.gz](run-017.json.gz) |
| 18 | pass | pass | pass | pass | pass | [run-018.json.gz](run-018.json.gz) |
| 19 | pass | pass | pass | pass | pass | [run-019.json.gz](run-019.json.gz) |
| 20 | pass | pass | pass | pass | pass | [run-020.json.gz](run-020.json.gz) |
| 21 | pass | pass | pass | pass | pass | [run-021.json.gz](run-021.json.gz) |
| 22 | pass | pass | pass | pass | pass | [run-022.json.gz](run-022.json.gz) |
| 23 | pass | pass | pass | pass | pass | [run-023.json.gz](run-023.json.gz) |
| 24 | pass | pass | pass | pass | pass | [run-024.json.gz](run-024.json.gz) |
| 25 | pass | pass | pass | pass | pass | [run-025.json.gz](run-025.json.gz) |
| 26 | pass | pass | pass | pass | pass | [run-026.json.gz](run-026.json.gz) |
| 27 | pass | pass | pass | pass | pass | [run-027.json.gz](run-027.json.gz) |
| 28 | pass | pass | pass | pass | pass | [run-028.json.gz](run-028.json.gz) |
| 29 | pass | pass | pass | pass | pass | [run-029.json.gz](run-029.json.gz) |
| 30 | pass | pass | pass | pass | pass | [run-030.json.gz](run-030.json.gz) |
