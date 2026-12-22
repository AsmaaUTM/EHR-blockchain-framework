# Revision experiments — summary

Across-run statistics use the Caliper average latency of each run (one value per run).
Per-transaction statistics (SD, p95, p99) come from the timed workload and are averaged over runs.

## Latency and throughput per configuration and round

| Config | Round | Runs | Avg latency ms (mean ± SD) | CV % | 95% CI ± | Throughput TPS (mean ± SD) | Tx SD ms | Tx p95 ms | Tx p99 ms |
|---|---|---|---|---|---|---|---|---|---|
| C | R2_write50 | 3 | 100 ± 0 | 0.0 | 0 | 50.1 ± 0.0 | 51 | 156 | 165 |
| C | R3_read100 | 3 | 10 ± 0 | 0.0 | 0 | 100.4 ± 0.1 | 2 | 15 | 18 |
| C | R4_stress300 | 3 | 1447 ± 38 | 2.6 | 94 | 208.5 ± 0.8 | 497 | 1909 | 1949 |
| C-synthea | R2_write50 | 3 | 100 ± 0 | 0.0 | 0 | 50.1 ± 0.0 | 51 | 157 | 168 |
| C-synthea | R3_read100 | 3 | 10 ± 0 | 0.0 | 0 | 100.3 ± 0.1 | 3 | 16 | 19 |
| C-synthea | R4_stress300 | 3 | 1360 ± 147 | 10.8 | 366 | 211.5 ± 7.0 | 468 | 1814 | 1847 |
| D | R2_write50 | 3 | 83 ± 6 | 6.9 | 14 | 50.2 ± 0.1 | 50 | 143 | 148 |
| D | R3_read100 | 3 | 10 ± 0 | 0.0 | 0 | 100.4 ± 0.0 | 3 | 16 | 19 |
| D | R4_stress300 | 3 | 57 ± 12 | 20.4 | 29 | 297.2 ± 1.5 | 24 | 114 | 135 |
| Dc | R2_write50 | 3 | 100 ± 0 | 0.0 | 0 | 50.1 ± 0.0 | 51 | 159 | 166 |
| Dc | R3_read100 | 3 | 10 ± 0 | 0.0 | 0 | 100.3 ± 0.1 | 2 | 13 | 15 |
| Dc | R4_stress300 | 3 | 1473 ± 25 | 1.7 | 63 | 204.8 ± 1.0 | 504 | 1906 | 1945 |
| E | R2_write50 | 5 | 84 ± 5 | 6.5 | 7 | 50.0 ± 0.1 | 23 | 120 | 166 |
| E | R3_read100 | 5 | 10 ± 0 | 0.0 | 0 | 100.3 ± 0.0 | 4 | 19 | 23 |
| E | R4_stress300 | 5 | 668 ± 96 | 14.4 | 120 | 267.7 ± 2.6 | 201 | 909 | 953 |
| Es | R2_write50 | 5 | 94 ± 21 | 22.1 | 26 | 50.0 ± 0.0 | 32 | 143 | 223 |
| Es | R3_read100 | 5 | 10 ± 0 | 0.0 | 0 | 100.4 ± 0.1 | 4 | 18 | 23 |
| Es | R4_stress300 | 5 | 2276 ± 180 | 7.9 | 223 | 177.1 ± 7.9 | 618 | 2732 | 2797 |
| R4 | R2_write50 | 5 | 1160 ± 7 | 0.6 | 9 | 48.2 ± 0.2 | 592 | 2059 | 2149 |
| R4 | R3_read100 | 5 | 10 ± 0 | 0.0 | 0 | 100.4 ± 0.0 | 2 | 15 | 18 |
| R4 | R4_stress300 | 5 | 1524 ± 104 | 6.8 | 129 | 228.4 ± 2.9 | 492 | 2277 | 2362 |
| Rs | R2_write50 | 5 | 100 ± 0 | 0.0 | 0 | 50.1 ± 0.0 | 51 | 159 | 176 |
| Rs | R3_read100 | 5 | 12 ± 4 | 37.3 | 6 | 100.3 ± 0.1 | 9 | 30 | 58 |
| Rs | R4_stress300 | 5 | 1658 ± 72 | 4.3 | 89 | 198.5 ± 3.0 | 581 | 2158 | 2206 |

## Resource use during the stress round (per container, mean over runs)

| Config | Container | CPU mean % | CPU max % | Memory mean MB | Memory max MB |
|---|---|---|---|---|---|
| C | ca_orderer | 0.0 | 0.0 | 15 | 17 |
| C | couchdb0 | 67.7 | 113.1 | 98 | 101 |
| C | couchdb1 | 66.8 | 106.6 | 97 | 99 |
| C | ehr-cc-org1 | 20.5 | 44.3 | 50 | 51 |
| C | ehr-cc-org2 | 20.7 | 43.0 | 50 | 51 |
| C | orderer.example.com | 16.1 | 33.7 | 80 | 92 |
| C | peer0.org1.example.com | 39.0 | 60.2 | 134 | 144 |
| C | peer0.org2.example.com | 36.8 | 57.0 | 124 | 128 |
| C-synthea | ca_orderer | 0.0 | 0.0 | 15 | 16 |
| C-synthea | couchdb0 | 61.8 | 98.0 | 97 | 100 |
| C-synthea | couchdb1 | 63.5 | 95.1 | 98 | 102 |
| C-synthea | ehr-cc-org1 | 19.0 | 42.0 | 50 | 51 |
| C-synthea | ehr-cc-org2 | 21.7 | 46.1 | 50 | 51 |
| C-synthea | orderer.example.com | 13.3 | 27.1 | 75 | 80 |
| C-synthea | peer0.org1.example.com | 39.1 | 65.3 | 130 | 140 |
| C-synthea | peer0.org2.example.com | 37.4 | 59.3 | 127 | 140 |
| D | couchdb0 | 0.7 | 3.2 | 67 | 71 |
| D | couchdb1 | 0.7 | 2.9 | 68 | 74 |
| D | ehr-cc-org1 | 20.7 | 43.5 | 57 | 88 |
| D | ehr-cc-org2 | 20.5 | 45.1 | 41 | 41 |
| D | orderer1.example.com | 14.3 | 30.7 | 54 | 59 |
| D | orderer2.example.com | 3.2 | 7.7 | 49 | 55 |
| D | orderer3.example.com | 3.4 | 6.7 | 52 | 60 |
| D | peer0.org1.example.com | 32.8 | 67.0 | 101 | 122 |
| D | peer0.org2.example.com | 30.7 | 62.0 | 96 | 104 |
| Dc | couchdb0 | 70.9 | 102.8 | 74 | 80 |
| Dc | couchdb1 | 71.4 | 97.7 | 73 | 76 |
| Dc | ehr-cc-org1 | 15.8 | 34.7 | 66 | 98 |
| Dc | ehr-cc-org2 | 19.0 | 43.1 | 50 | 50 |
| Dc | orderer1.example.com | 12.3 | 25.7 | 57 | 64 |
| Dc | orderer2.example.com | 2.6 | 6.3 | 53 | 62 |
| Dc | orderer3.example.com | 2.9 | 7.3 | 51 | 55 |
| Dc | peer0.org1.example.com | 33.2 | 54.2 | 109 | 127 |
| Dc | peer0.org2.example.com | 30.8 | 51.6 | 103 | 112 |
| E | couchdb0_bft4 | 56.7 | 94.6 | 71 | 78 |
| E | couchdb1_bft4 | 56.0 | 91.3 | 69 | 73 |
| E | ehr-cc-org1 | 20.1 | 42.9 | 60 | 98 |
| E | ehr-cc-org2 | 19.4 | 40.7 | 51 | 51 |
| E | orderer1.example.com | 22.8 | 53.3 | 80 | 99 |
| E | orderer2.example.com | 8.6 | 18.9 | 66 | 77 |
| E | orderer3.example.com | 8.7 | 19.1 | 64 | 73 |
| E | orderer4.example.com | 8.8 | 19.8 | 64 | 70 |
| E | peer0.org1.example.com_bft4 | 39.8 | 69.5 | 135 | 157 |
| E | peer0.org2.example.com_bft4 | 38.0 | 68.5 | 127 | 135 |
| Es | couchdb0_bft4 | 80.5 | 117.7 | 73 | 85 |
| Es | couchdb1_bft4 | 77.0 | 117.4 | 71 | 85 |
| Es | ehr-cc-org1 | 20.5 | 50.8 | 53 | 61 |
| Es | ehr-cc-org2 | 20.2 | 54.6 | 54 | 68 |
| Es | orderer1.example.com | 22.4 | 52.3 | 83 | 94 |
| Es | orderer2.example.com | 14.3 | 37.0 | 68 | 81 |
| Es | orderer3.example.com | 13.6 | 30.1 | 68 | 78 |
| Es | orderer4.example.com | 13.9 | 30.4 | 62 | 75 |
| Es | peer0.org1.example.com_bft4 | 42.4 | 61.9 | 129 | 137 |
| Es | peer0.org2.example.com_bft4 | 39.7 | 60.4 | 124 | 134 |
| R4 | couchdb0_bft4 | 46.6 | 94.3 | 78 | 90 |
| R4 | couchdb1_bft4 | 48.1 | 98.0 | 74 | 82 |
| R4 | ehr-cc-org1 | 24.0 | 56.1 | 53 | 90 |
| R4 | ehr-cc-org2 | 26.4 | 55.4 | 46 | 50 |
| R4 | orderer1.example.com | 15.9 | 32.8 | 91 | 119 |
| R4 | orderer2.example.com | 3.6 | 10.3 | 80 | 101 |
| R4 | orderer3.example.com | 1.8 | 4.7 | 68 | 80 |
| R4 | orderer4.example.com | 2.4 | 5.6 | 73 | 94 |
| R4 | peer0.org1.example.com_bft4 | 47.6 | 103.0 | 155 | 194 |
| R4 | peer0.org2.example.com_bft4 | 46.3 | 100.4 | 144 | 167 |
| Rs | couchdb0_bft4 | 91.1 | 114.9 | 69 | 75 |
| Rs | couchdb1_bft4 | 90.0 | 115.9 | 72 | 78 |
| Rs | ehr-cc-org1 | 19.5 | 46.8 | 50 | 51 |
| Rs | ehr-cc-org2 | 19.9 | 49.5 | 50 | 51 |
| Rs | orderer1.example.com | 15.0 | 32.8 | 84 | 93 |
| Rs | orderer2.example.com | 2.7 | 5.9 | 64 | 70 |
| Rs | orderer3.example.com | 3.0 | 7.0 | 67 | 73 |
| Rs | orderer4.example.com | 4.1 | 12.3 | 73 | 86 |
| Rs | peer0.org1.example.com_bft4 | 41.8 | 56.8 | 129 | 136 |
| Rs | peer0.org2.example.com_bft4 | 39.3 | 58.1 | 124 | 130 |

Docker CPU % is relative to one CPU of the Docker VM (100% = one full core).

## Orderer log lines about view changes / leader elections

| Config | Run | Lines | Examples |
|---|---|---|---|
| C | run1 | 2 | orderer.example.com.log: 2026-12-16 08:13:05.784 UTC 0028 INFO [orderer.consensus.etcdraft] becomeLeader -> 1 became leader at term 2 channel=ehrchannel node=1<br>orderer.example.com.log: 2026-12-16 08:13:05.785 UTC 002b INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=1 |
| C | run2 | 2 | orderer.example.com.log: 2026-12-16 08:16:03.798 UTC 0028 INFO [orderer.consensus.etcdraft] becomeLeader -> 1 became leader at term 2 channel=ehrchannel node=1<br>orderer.example.com.log: 2026-12-16 08:16:03.799 UTC 002b INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=1 |
| C | run3 | 2 | orderer.example.com.log: 2026-12-16 08:19:01.727 UTC 0028 INFO [orderer.consensus.etcdraft] becomeLeader -> 1 became leader at term 2 channel=ehrchannel node=1<br>orderer.example.com.log: 2026-12-16 08:19:01.728 UTC 002b INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=1 |
| C-synthea | run1 | 2 | orderer.example.com.log: 2026-12-16 08:22:54.235 UTC 0028 INFO [orderer.consensus.etcdraft] becomeLeader -> 1 became leader at term 2 channel=ehrchannel node=1<br>orderer.example.com.log: 2026-12-16 08:22:54.237 UTC 002b INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=1 |
| C-synthea | run2 | 2 | orderer.example.com.log: 2026-12-16 08:25:52.387 UTC 0028 INFO [orderer.consensus.etcdraft] becomeLeader -> 1 became leader at term 2 channel=ehrchannel node=1<br>orderer.example.com.log: 2026-12-16 08:25:52.388 UTC 002b INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=1 |
| C-synthea | run3 | 2 | orderer.example.com.log: 2026-12-16 08:28:51.198 UTC 0028 INFO [orderer.consensus.etcdraft] becomeLeader -> 1 became leader at term 2 channel=ehrchannel node=1<br>orderer.example.com.log: 2026-12-16 08:28:51.199 UTC 002b INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=1 |
| D | run1 | 4 | orderer3.example.com.log: 2026-12-16 09:21:58.826 UTC 0031 INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=3<br>orderer2.example.com.log: 2026-12-16 09:21:58.335 UTC 0032 INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=2<br>orderer1.example.com.log: 2026-12-16 09:21:58.333 UTC 0055 INFO [orderer.consensus.etcdraft] becomeLeader -> 1 became leader at term 2 channel=ehrchannel node=1 |
| D | run2 | 4 | orderer3.example.com.log: 2026-12-16 09:25:24.231 UTC 0031 INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=3<br>orderer2.example.com.log: 2026-12-16 09:25:23.738 UTC 0032 INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=2<br>orderer1.example.com.log: 2026-12-16 09:25:23.736 UTC 0055 INFO [orderer.consensus.etcdraft] becomeLeader -> 1 became leader at term 2 channel=ehrchannel node=1 |
| D | run3 | 4 | orderer3.example.com.log: 2026-12-16 09:28:48.321 UTC 0031 INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=3<br>orderer2.example.com.log: 2026-12-16 09:28:47.824 UTC 0032 INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=2<br>orderer1.example.com.log: 2026-12-16 09:28:47.822 UTC 0055 INFO [orderer.consensus.etcdraft] becomeLeader -> 1 became leader at term 2 channel=ehrchannel node=1 |
| Dc | run1 | 4 | orderer3.example.com.log: 2026-12-16 09:48:39.147 UTC 0031 INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=3<br>orderer2.example.com.log: 2026-12-16 09:48:38.654 UTC 0032 INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=2<br>orderer1.example.com.log: 2026-12-16 09:48:38.653 UTC 0055 INFO [orderer.consensus.etcdraft] becomeLeader -> 1 became leader at term 2 channel=ehrchannel node=1 |
| Dc | run2 | 4 | orderer3.example.com.log: 2026-12-16 09:52:05.993 UTC 0031 INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=3<br>orderer2.example.com.log: 2026-12-16 09:52:05.498 UTC 0032 INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=2<br>orderer1.example.com.log: 2026-12-16 09:52:05.496 UTC 0055 INFO [orderer.consensus.etcdraft] becomeLeader -> 1 became leader at term 2 channel=ehrchannel node=1 |
| Dc | run3 | 4 | orderer3.example.com.log: 2026-12-16 09:55:32.877 UTC 0031 INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=3<br>orderer2.example.com.log: 2026-12-16 09:55:32.379 UTC 0032 INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=2<br>orderer1.example.com.log: 2026-12-16 09:55:32.376 UTC 0055 INFO [orderer.consensus.etcdraft] becomeLeader -> 1 became leader at term 2 channel=ehrchannel node=1 |
| E | run1 | 4 | orderer3.example.com.log: 2026-12-16 08:40:40.545 UTC 0061 INFO [orderer.consensus.smartbft.consensus] LoadViewChangeIfApplicable -> Nothing to restore channel=ehrchannel<br>orderer4.example.com.log: 2026-12-16 08:40:42.651 UTC 0061 INFO [orderer.consensus.smartbft.consensus] LoadViewChangeIfApplicable -> Nothing to restore channel=ehrchannel<br>orderer2.example.com.log: 2026-12-16 08:40:38.458 UTC 0064 INFO [orderer.consensus.smartbft.consensus] LoadViewChangeIfApplicable -> Nothing to restore channel=ehrchannel |
| E | run2 | 4 | orderer3.example.com.log: 2026-12-16 08:43:58.099 UTC 0061 INFO [orderer.consensus.smartbft.consensus] LoadViewChangeIfApplicable -> Nothing to restore channel=ehrchannel<br>orderer4.example.com.log: 2026-12-16 08:44:00.191 UTC 0067 INFO [orderer.consensus.smartbft.consensus] LoadViewChangeIfApplicable -> Nothing to restore channel=ehrchannel<br>orderer2.example.com.log: 2026-12-16 08:43:56.009 UTC 0061 INFO [orderer.consensus.smartbft.consensus] LoadViewChangeIfApplicable -> Nothing to restore channel=ehrchannel |
| E | run3 | 4 | orderer3.example.com.log: 2026-12-16 08:47:15.561 UTC 0061 INFO [orderer.consensus.smartbft.consensus] LoadViewChangeIfApplicable -> Nothing to restore channel=ehrchannel<br>orderer4.example.com.log: 2026-12-16 08:47:17.659 UTC 0061 INFO [orderer.consensus.smartbft.consensus] LoadViewChangeIfApplicable -> Nothing to restore channel=ehrchannel<br>orderer2.example.com.log: 2026-12-16 08:47:13.457 UTC 0067 INFO [orderer.consensus.smartbft.consensus] LoadViewChangeIfApplicable -> Nothing to restore channel=ehrchannel |
| E | run4 | 4 | orderer3.example.com.log: 2026-12-16 08:50:33.183 UTC 0061 INFO [orderer.consensus.smartbft.consensus] LoadViewChangeIfApplicable -> Nothing to restore channel=ehrchannel<br>orderer4.example.com.log: 2026-12-16 08:50:35.283 UTC 0064 INFO [orderer.consensus.smartbft.consensus] LoadViewChangeIfApplicable -> Nothing to restore channel=ehrchannel<br>orderer2.example.com.log: 2026-12-16 08:50:31.076 UTC 0067 INFO [orderer.consensus.smartbft.consensus] LoadViewChangeIfApplicable -> Nothing to restore channel=ehrchannel |
| E | run5 | 4 | orderer3.example.com.log: 2026-12-16 08:53:51.106 UTC 0061 INFO [orderer.consensus.smartbft.consensus] LoadViewChangeIfApplicable -> Nothing to restore channel=ehrchannel<br>orderer4.example.com.log: 2026-12-16 08:53:53.217 UTC 0064 INFO [orderer.consensus.smartbft.consensus] LoadViewChangeIfApplicable -> Nothing to restore channel=ehrchannel<br>orderer2.example.com.log: 2026-12-16 08:53:49.001 UTC 0064 INFO [orderer.consensus.smartbft.consensus] LoadViewChangeIfApplicable -> Nothing to restore channel=ehrchannel |
| Es | run1 | 4 | orderer3.example.com.log: 2026-12-16 08:57:09.019 UTC 0061 INFO [orderer.consensus.smartbft.consensus] LoadViewChangeIfApplicable -> Nothing to restore channel=ehrchannel<br>orderer4.example.com.log: 2026-12-16 08:57:11.122 UTC 0061 INFO [orderer.consensus.smartbft.consensus] LoadViewChangeIfApplicable -> Nothing to restore channel=ehrchannel<br>orderer2.example.com.log: 2026-12-16 08:57:06.916 UTC 0061 INFO [orderer.consensus.smartbft.consensus] LoadViewChangeIfApplicable -> Nothing to restore channel=ehrchannel |
| Es | run2 | 4 | orderer3.example.com.log: 2026-12-16 09:00:28.638 UTC 0061 INFO [orderer.consensus.smartbft.consensus] LoadViewChangeIfApplicable -> Nothing to restore channel=ehrchannel<br>orderer4.example.com.log: 2026-12-16 09:00:30.750 UTC 0061 INFO [orderer.consensus.smartbft.consensus] LoadViewChangeIfApplicable -> Nothing to restore channel=ehrchannel<br>orderer2.example.com.log: 2026-12-16 09:00:26.549 UTC 0061 INFO [orderer.consensus.smartbft.consensus] LoadViewChangeIfApplicable -> Nothing to restore channel=ehrchannel |
| Es | run3 | 4 | orderer3.example.com.log: 2026-12-16 09:03:51.720 UTC 0061 INFO [orderer.consensus.smartbft.consensus] LoadViewChangeIfApplicable -> Nothing to restore channel=ehrchannel<br>orderer4.example.com.log: 2026-12-16 09:03:53.818 UTC 0061 INFO [orderer.consensus.smartbft.consensus] LoadViewChangeIfApplicable -> Nothing to restore channel=ehrchannel<br>orderer2.example.com.log: 2026-12-16 09:03:49.626 UTC 0065 INFO [orderer.consensus.smartbft.consensus] LoadViewChangeIfApplicable -> Nothing to restore channel=ehrchannel |
| Es | run4 | 4 | orderer3.example.com.log: 2026-12-16 09:07:13.083 UTC 0061 INFO [orderer.consensus.smartbft.consensus] LoadViewChangeIfApplicable -> Nothing to restore channel=ehrchannel<br>orderer4.example.com.log: 2026-12-16 09:07:15.184 UTC 0061 INFO [orderer.consensus.smartbft.consensus] LoadViewChangeIfApplicable -> Nothing to restore channel=ehrchannel<br>orderer2.example.com.log: 2026-12-16 09:07:11.007 UTC 006d INFO [orderer.consensus.smartbft.consensus] LoadViewChangeIfApplicable -> Nothing to restore channel=ehrchannel |
| Es | run5 | 4 | orderer3.example.com.log: 2026-12-16 09:10:34.149 UTC 006a INFO [orderer.consensus.smartbft.consensus] LoadViewChangeIfApplicable -> Nothing to restore channel=ehrchannel<br>orderer4.example.com.log: 2026-12-16 09:10:36.259 UTC 006a INFO [orderer.consensus.smartbft.consensus] LoadViewChangeIfApplicable -> Nothing to restore channel=ehrchannel<br>orderer2.example.com.log: 2026-12-16 09:10:32.044 UTC 0061 INFO [orderer.consensus.smartbft.consensus] LoadViewChangeIfApplicable -> Nothing to restore channel=ehrchannel |
| R4 | run1 | 5 | orderer3.example.com.log: 2026-12-15 08:38:39.421 UTC 006b INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 2 channel=ehrchannel node=3<br>orderer4.example.com.log: 2026-12-15 08:38:39.421 UTC 006c INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 2 channel=ehrchannel node=4<br>orderer2.example.com.log: 2026-12-15 08:38:39.420 UTC 0078 INFO [orderer.consensus.etcdraft] becomeLeader -> 2 became leader at term 2 channel=ehrchannel node=2 |
| R4 | run2 | 5 | orderer3.example.com.log: 2026-12-16 07:37:27.623 UTC 006a INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=3<br>orderer4.example.com.log: 2026-12-16 07:37:29.616 UTC 0072 INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=4<br>orderer2.example.com.log: 2026-12-16 07:37:27.623 UTC 006a INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=2 |
| R4 | run3 | 5 | orderer3.example.com.log: 2026-12-16 07:41:55.225 UTC 006a INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=3<br>orderer4.example.com.log: 2026-12-16 07:41:55.722 UTC 006b INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=4<br>orderer2.example.com.log: 2026-12-16 07:41:55.225 UTC 006a INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=2 |
| R4 | run4 | 5 | orderer3.example.com.log: 2026-12-16 07:46:22.808 UTC 006a INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 4 channel=ehrchannel node=3<br>orderer4.example.com.log: 2026-12-16 07:46:22.807 UTC 0079 INFO [orderer.consensus.etcdraft] becomeLeader -> 4 became leader at term 2 channel=ehrchannel node=4<br>orderer4.example.com.log: 2026-12-16 07:46:22.807 UTC 007c INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 4 channel=ehrchannel node=4 |
| R4 | run5 | 5 | orderer3.example.com.log: 2026-12-16 07:50:49.976 UTC 006a INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 2 channel=ehrchannel node=3<br>orderer4.example.com.log: 2026-12-16 07:50:49.976 UTC 006c INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 2 channel=ehrchannel node=4<br>orderer2.example.com.log: 2026-12-16 07:50:49.974 UTC 0078 INFO [orderer.consensus.etcdraft] becomeLeader -> 2 became leader at term 2 channel=ehrchannel node=2 |
| Rs | run1 | 5 | orderer3.example.com.log: 2026-12-16 07:55:23.400 UTC 006a INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=3<br>orderer4.example.com.log: 2026-12-16 07:55:25.392 UTC 006c INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=4<br>orderer2.example.com.log: 2026-12-16 07:55:23.400 UTC 006a INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=2 |
| Rs | run2 | 5 | orderer3.example.com.log: 2026-12-16 07:58:58.031 UTC 006a INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=3<br>orderer4.example.com.log: 2026-12-16 07:58:58.031 UTC 006c INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=4<br>orderer2.example.com.log: 2026-12-16 07:58:58.031 UTC 006a INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=2 |
| Rs | run3 | 5 | orderer3.example.com.log: 2026-12-16 08:02:32.137 UTC 006a INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 4 channel=ehrchannel node=3<br>orderer4.example.com.log: 2026-12-16 08:02:32.136 UTC 0079 INFO [orderer.consensus.etcdraft] becomeLeader -> 4 became leader at term 2 channel=ehrchannel node=4<br>orderer4.example.com.log: 2026-12-16 08:02:32.136 UTC 007c INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 4 channel=ehrchannel node=4 |
| Rs | run4 | 5 | orderer3.example.com.log: 2026-12-16 08:06:04.004 UTC 006a INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=3<br>orderer4.example.com.log: 2026-12-16 08:06:05.996 UTC 0072 INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=4<br>orderer2.example.com.log: 2026-12-16 08:06:04.004 UTC 006a INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 1 channel=ehrchannel node=2 |
| Rs | run5 | 5 | orderer3.example.com.log: 2026-12-16 08:09:39.617 UTC 006a INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 4 channel=ehrchannel node=3<br>orderer4.example.com.log: 2026-12-16 08:09:39.615 UTC 0079 INFO [orderer.consensus.etcdraft] becomeLeader -> 4 became leader at term 2 channel=ehrchannel node=4<br>orderer4.example.com.log: 2026-12-16 08:09:39.616 UTC 007c INFO [orderer.consensus.etcdraft] run -> Raft leader changed: 0 -> 4 channel=ehrchannel node=4 |

Check the example lines by hand: start-up leader elections also match and are not view changes under load.
