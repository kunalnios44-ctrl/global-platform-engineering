# Svarga Mesh Core — Architecture Notes

## 1. Scope

Svarga Mesh Core is a Go-based distributed control-plane learning and engineering project. Its current implementation provides local durability and state primitives. It does not yet implement a complete distributed Raft protocol.

## 2. Logical architecture

```text
Operator / automation
        |
    svargactl
        |
  Management API (future)
        |
     svargad
        |
  +-----+-------------------------------+
  |             |             |         |
Consensus    State machine  Fencing   Observability
  |             |             |         |
Term/vote    Deterministic  Epoch     Metrics/traces
metadata     transitions    checks    (planned)
  |
WAL (durable local append log)
  |
Filesystem
```

## 3. Package responsibilities

### cmd/svargad

Daemon process boundary. Owns process lifecycle, HTTP listener, health/readiness endpoints, and graceful shutdown. It must not contain consensus or persistence business logic.

### cmd/svargactl

Operator CLI boundary. It should call a versioned management API when that API is introduced. The current status command is explicitly local/static and does not claim to report live cluster health.

### internal/wal

Append-only local record storage. Records use a length/checksum header, CRC32 integrity check, append synchronization, and torn-tail recovery. This is a local WAL primitive, not a replicated Raft log.

### internal/consensus

Holds the initial Raft role/term/vote state and durable metadata. The current state transition helper is not a complete election implementation. Future protocol work must add RequestVote and AppendEntries validation, election deadlines, heartbeat handling, quorum accounting, commit indexes, and persistent safety rules.

### internal/statemachine

Applies explicit events to deterministic state. Future committed log entries should be applied in index order, and replay must remain deterministic.

### internal/fencing

Provides a monotonic epoch guard to reject stale actors. In a distributed deployment, epoch authority and persistence must be tied to the consensus-backed ownership decision; an in-memory guard alone is not a distributed lock.

## 4. Safety invariants

1. A WAL append is acknowledged only after the record has been written and synced.
2. A malformed or incomplete WAL tail must never be interpreted as a valid record.
3. A node must never move to an older consensus term.
4. A vote must not be granted twice in one term once the full election protocol is implemented.
5. State-machine application must be deterministic and ordered by committed log index.
6. A stale fencing epoch must be rejected at the resource boundary, not merely by a caller-side check.
7. Health checks must not imply consensus quorum or application readiness unless those conditions are actually checked.

## 5. Planned runtime boundaries

- **Transport:** typed, versioned peer RPC; bounded request sizes; deadlines; authenticated peers.
- **Consensus:** election and replication protocol separated from transport and storage interfaces.
- **Storage:** WAL interface, metadata store, crash recovery, snapshots, and compaction.
- **State machine:** deterministic command validation and application.
- **Operations:** health/readiness semantics, structured logs, metrics, tracing, and configuration validation.
- **Security:** peer identity, authorization, key rotation, and strict network exposure defaults.

## 6. Delivery sequence

| Stage | Deliverable | Exit evidence |
|---|---|---|
| 1 | Local durability and state primitives | Unit tests, corruption and restart tests |
| 2 | Consensus protocol types and validation | Table-driven protocol tests |
| 3 | Election and heartbeat loop | Deterministic clock tests and multi-node tests |
| 4 | Replicated log and quorum commit | Partition and leader-change tests |
| 5 | State-machine integration | Replay and crash-recovery integration tests |
| 6 | Snapshots and membership changes | Restore, compaction, and reconfiguration tests |
| 7 | Secure operations | Authenticated peer tests, metrics, deployment and threat model |

## 7. Production-readiness boundary

Do not deploy this project as a production consensus database or use it as the sole authority for critical writes until replication, quorum safety, persistent vote/term integration, snapshot recovery, authenticated transport, resource-side fencing, and multi-node fault testing are implemented and independently reviewed.
