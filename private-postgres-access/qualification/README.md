# PostgreSQL tunnel qualification

This pack exercises PostgreSQL through both sides of a private rstream TCP
tunnel. It keeps the short sample workflow unchanged while measuring the
properties required for database administration and application traffic:

- PostgreSQL TLS remains active through the tunnel;
- commit, rollback, bulk copy, and concurrent sessions preserve their exact
  semantics;
- a cancelled long query terminates promptly and leaves the path usable;
- PostgreSQL, the publishing tunnel, and the local client listener can each be
  interrupted and recovered independently;
- every process and Compose resource is removed after success, failure, signal,
  or timeout.

The runner uses an isolated Compose project, dynamic loopback ports, a unique
private tunnel name, and finite workloads. The server builds under the local tag
`rstream-postgres-qualification:18-alpine`. Each start generates a fresh
two-day test certificate and key in memory. The quick-start stack and
client containers continue to use `postgres:18-alpine` from Docker Hub.
Use `--skip-build` only after building the local server from the same
revision.

## Run

From `private-postgres-access`, use Python 3, Git, the rstream CLI and Docker Compose. The PostgreSQL client and `pgbench` run in containers. Those containers must be able to reach the host loopback relay through `host.docker.internal`, as on Docker Desktop. Use a non-production context with permission to create and dial private tunnels.

```bash
python3 qualification/run.py --context your-context
```

The result directory contains `manifest.json`, `measurements.json`,
`report.md`, and `recovery.svg`. A run fails when any semantic assertion fails,
average transaction latency exceeds 500 ms, p95 exceeds 750 ms, any transaction
exceeds 2 seconds, throughput falls below 20 transactions per second, bulk copy
falls below 250 kB/s, cancellation takes more than 5 seconds, or a failed
component does not recover within 20 seconds.

Use `--allow-dirty` only while developing the pack. Evidence proposed for the
repository must come from a clean revision.
