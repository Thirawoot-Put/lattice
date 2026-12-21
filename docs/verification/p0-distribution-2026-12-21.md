# KTB v9 unresolved distribution (read-only diagnostic)

Active isolated view `view-939af7f6f60fe2b1`. Counts come from its SQLite observation and resolution records plus the supported `evidence list` output. No source payloads were read into this report.

## Resolution classification

| Entity type | Resolved | Unresolved | Reason |
|---|---:|---:|---|
| go-call | 1,541 | 35,098 | call receiver or target is not statically known (32,296); callee not found in analyzed package (2,802) |
| http-outbound | 8 | 301 | missing accepted service binding (301) |
| sql-operation | 0 | 33 | physical environment binding not supplied (33) |
| redis-operation | 0 | 167 | physical environment binding not supplied (167) |

The 32,296 unknown call receivers and 2,802 callees absent from the analyzed package are static analyzer/extraction limits. The latter does not prove a missing downstream repository. The 301 missing accepted service bindings require human mapping evidence. The 200 physical environment bindings are unavailable from source analysis; they are not automatically equivalent to HTTP mapping requests. Eight HTTP operations resolve through the accepted binding.

Evidence requests: 53 pending, comprising 41 mapping, 12 source. Requests are deduplicated and do not equal unresolved resolution count.

## By repository

| Repository | Resolved | Unresolved | Mapping requests | Source requests |
|---|---:|---:|---:|---:|
| consumer-account-statistic | 129 | 1,509 | 0 | 0 |
| consumer-lending-account-creation | 15 | 254 | 1 | 0 |
| consumer-lending-bill-generation | 35 | 759 | 1 | 0 |
| consumer-lending-bill-repayment | 52 | 829 | 1 | 0 |
| consumer-lending-operation-repayment | 26 | 1,061 | 1 | 0 |
| consumer-lending-repayment | 26 | 960 | 1 | 0 |
| consumer-lending-repayment-postprocessor | 68 | 1,236 | 0 | 5 |
| orch-lending-account-maintenance | 15 | 75 | 0 | 0 |
| orch-lending-account-restriction | 21 | 607 | 1 | 0 |
| orch-lending-billing | 27 | 512 | 1 | 0 |
| orch-lending-credit-limit | 16 | 144 | 0 | 1 |
| orch-lending-disbursement | 34 | 1,639 | 9 | 0 |
| orch-lending-document | 29 | 1,074 | 1 | 1 |
| orch-lending-installment | 33 | 889 | 5 | 0 |
| orch-lending-loc-account-closure | 15 | 312 | 1 | 0 |
| orch-lending-loc-account-creation | 17 | 865 | 1 | 0 |
| orch-lending-loc-account-inquiry | 18 | 1,147 | 1 | 0 |
| orch-lending-operation-account-inquiry | 131 | 4,012 | 1 | 0 |
| orch-lending-operation-account-set | 65 | 2,537 | 1 | 0 |
| orch-lending-operation-document | 20 | 251 | 1 | 0 |
| orch-lending-operation-payment | 22 | 1,786 | 0 | 1 |
| orch-lending-operation-repayment | 87 | 1,404 | 1 | 0 |
| orch-lending-operation-restructure-inquiry | 20 | 713 | 1 | 0 |
| orch-lending-operation-restructure-set | 144 | 2,212 | 1 | 3 |
| orch-lending-product | 19 | 186 | 1 | 0 |
| orch-lending-repayment | 65 | 870 | 1 | 0 |
| orch-lending-replay-transaction | 19 | 179 | 0 | 0 |
| orch-lending-reversal-drawdown | 26 | 974 | 7 | 1 |
| proc-lending-account | 355 | 6,603 | 1 | 0 |

The project has one active schema v3 mapping. Archived loan-pilot schema v2 files contain observation IDs but are not listed by this manifest; review them before any future reactivation. The active v3 binding is configuration scoped and remained applicable across v8→v9.
