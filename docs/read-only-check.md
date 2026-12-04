# Check a List response before starting a copier

This example checks **both** the Go error and the SDK reply's `Ok` field. In the
current GoCopier wrapper, a failed RPC can be returned as `Ok: false` with its
message in `Error`, while the Go error is nil. A nil Go error alone is not proof
that the request succeeded. An empty successful list is not an error.

## Run locally without credentials

Requires Go 1.21 or later. From the repository root:

```bash
go test ./...
go run ./examples/list-status
```

The default mode uses local fixtures and makes no service calls:

```text
request error: request_failed
nil reply: missing_reply
refused with nil Go error: operation_failed
successful empty list: list_ok total=0 paused=0
successful list: list_ok total=2 paused=1
malformed summary: invalid_summary
```

This exercises the application's response handling, not a live authentication
or trading test. The regression test also injects four gRPC failures into the
actual SDK wrapper: Unauthenticated, PermissionDenied, DeadlineExceeded and
Unavailable. All remain unsuccessful replies despite a nil Go error.

## Optional read-only service check

Set your real owner key in `MRPC_API_KEY` using your normal secret-management
workflow, then opt in explicitly:

```bash
go run ./examples/list-status --live
```

This makes one List call to `copy.mrpc.pro:443` with TLS and a ten-second deadline.
It does not create accounts, start/pause/remove copiers, or place trades. Existing
hosted terminals and running copiers continue their normal service billing.
The example works as a Go client on Windows, macOS or Linux; it does not install
a local MetaTrader terminal.

The SDK supplies `apikey` metadata and the request's `user_key`. Use a real owner
API key; `TRIAL`, copier IDs and broker logins are not substitutes. See
[authentication](authentication.md) for the transport-specific contract.

The output contains only a result category and counts, never keys, copier IDs,
broker logins, servers or raw remote error messages. If a call fails, investigate
its details privately with redaction. These broad categories do not identify the
root cause and are not an automatic retry policy. Fix authentication/ownership
before retrying a refused call. Do not copy a read retry policy onto Start or
other operations with side effects; first reconcile the actual server state.

List success establishes only that this read succeeded. It does not prove that
your account pair can copy trades. Follow the [demo validation recipes](recipes.md)
to separately verify sizing, opening/closing, pause/resume and logs.

## Next steps

- [Choose a copier setup](https://mrpc.pro/start/copier?lang=en&utm_source=github&utm_medium=referral&utm_campaign=go_reply_check_dec03&utm_content=docs_setup).
- [Review follower lot sizing](https://mrpc.pro/tools/copier-sizing?lang=en&utm_source=github&utm_medium=referral&utm_campaign=go_reply_check_dec03&utm_content=docs_sizing).

MetaRPC supplies APIs and software infrastructure. It does not hold, manage or
invest customers' trading funds. This guide validates software behavior, not
investment outcomes.
