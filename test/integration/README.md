## Integration tests

Integration tests cover cross-layer behavior with temporary git repos and the ingest/notify/status pipeline.

Run:

```bash
make test-integration
```

Equivalent direct command:

```bash
go test -tags=integration ./test/integration/...
```

When to run:
- changes in `internal/ingest`
- changes in `internal/storage`
- changes in `internal/notifier`
- changes that wire multiple layers together
