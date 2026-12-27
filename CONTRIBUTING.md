# GoPay provider development

This repository is a private maintained GoPay fork. The official GoPay remote
is retained as `origin`. Provider work is developed and reviewed in the private
CNB repository before any decision about upstream integration.

## Before changing a provider

1. Read the provider's official API document and identify request, response,
   callback, signing and encryption rules.
2. Record the exact protocol version and the fields whose lexical form is part
   of a signature. Amounts must remain strings or `json.Number` where the
   provider signs the original representation.
3. Use a provider-specific package. Keep business order state, accounting,
   retry policy, and callback idempotency outside the SDK.
4. Do not put merchant credentials, certificates, callback bodies, or live
   transaction identifiers in source, fixtures, logs, or pull requests.

## Required local checks

The CI entry point is also available locally through the Makefile.

```bash
make mod-verify
make fmt-check
make vet
make test
make race
make build
```

`make test` and `make race` must pass without network access to a payment
provider. Use `httptest` or a controlled `RoundTripper` for protocol fixtures.
Live merchant tests belong in an explicitly gated, separate environment and
must never be part of the default CI job.

## Provider API expectations

Provider clients should expose the smallest useful operations with context
support and injectable HTTP policy. They should preserve the exact signed
response evidence, reject missing or invalid signatures before returning
financial data, cap response bodies, and keep error messages free of raw
provider bodies or sensitive fields.

An accepted request is not automatically a successful payment, refund, or
payout. The SDK should return enough signed status evidence for the caller to
query or reconcile the original request.

## Commit scope

Keep one provider or one clearly bounded SDK capability per commit. Include the
provider tests and documentation in the same commit. Run `git diff --cached
--name-status` before committing and verify that only source, tests, CI, and
long-term documentation are staged.
