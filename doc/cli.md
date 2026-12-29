# GoPay CLI

GoPay provides a small operator CLI at `cmd/gopay`. It follows the repository's provider-first layout and emits one JSON object per invocation, which makes it suitable for shell scripts and AI operators.

## Build and run

```bash
go run ./cmd/gopay version
go build -o gopay ./cmd/gopay
```

The CLI does not read business databases, does not use application order state, and does not automatically retry payment operations.

## Safety model

Network and financial commands are dry-run by default. Dry-run validates the request and prints a plan without loading private keys or making a network request.

Financial submit commands require both flags below.

```text
--live --confirm LIVE
```

`--live` alone is rejected for submit operations. A live submit sends one request with the supplied immutable request number. The CLI does not create a second request number or retry after an unknown result. Private keys are read from files or environment variables and are never printed in JSON output.

If a live network operation times out or the transport result is unknown, the JSON result includes `unknown: true`. Stop and query the original request number before considering any further action.

Read-only query commands require `--live` before making a network request. They do not require `--confirm LIVE`.

## Current commands

### Version

```bash
go run ./cmd/gopay version
```

### 易宝企业付款

Offline validation and plan output

```bash
go run ./cmd/gopay yeepay payout-validate \
  --merchant-no MERCHANT_NO \
  --request-no TEST_PAYOUT_001 \
  --amount 0.01 \
  --receiver-account-no RECEIVER_ACCOUNT_NO \
  --receiver-account-name test \
  --bank-account-type DEBIT_CARD \
  --receiver-bank-code ICBC
```

The dry-run output contains the merchant, immutable request number and amount. It does not contain the account number or receiver name.

One live submit

```bash
go run ./cmd/gopay yeepay payout-submit \
  --live --confirm LIVE \
  --app-key "$GOPAY_YEEPAY_APP_KEY" \
  --merchant-private-key-file ./private.key \
  --platform-public-key-file ./platform-public.key \
  --merchant-no MERCHANT_NO \
  --request-no TEST_PAYOUT_001 \
  --amount 0.01 \
  --receiver-account-no RECEIVER_ACCOUNT_NO \
  --receiver-account-name test \
  --bank-account-type DEBIT_CARD \
  --receiver-bank-code ICBC
```

The CLI reports acceptance evidence. `UA00000` is an acceptance result and is not treated as final arrival.

Read-only query

```bash
go run ./cmd/gopay yeepay payout-query \
  --live \
  --app-key "$GOPAY_YEEPAY_APP_KEY" \
  --merchant-private-key-file ./private.key \
  --platform-public-key-file ./platform-public.key \
  --merchant-no MERCHANT_NO \
  --request-no TEST_PAYOUT_001
```

The query uses the original request number and reports `isReversed` when the provider returns a reversal.

### 汇聚聚合支付

Offline plan

```bash
go run ./cmd/gopay huiju aggregate-prepay \
  --merchant-no MERCHANT_NO \
  --order-no TEST_ORDER_001 \
  --amount 0.01 \
  --product-name test \
  --product-desc test \
  --trade-merchant-no TRADE_MERCHANT_NO
```

Live aggregate prepayment

```bash
go run ./cmd/gopay huiju aggregate-prepay \
  --live --confirm LIVE \
  --api-key-file ./huiju-api-key.txt \
  --merchant-no MERCHANT_NO \
  --order-no TEST_ORDER_001 \
  --amount 0.01 \
  --product-name test \
  --product-desc test \
  --trade-merchant-no TRADE_MERCHANT_NO
```

Read-only aggregate query

```bash
go run ./cmd/gopay huiju aggregate-query \
  --live \
  --api-key-env GOPAY_HUIJU_API_KEY \
  --merchant-no MERCHANT_NO \
  --order-no TEST_ORDER_001
```

The CLI only returns a whitelist of authenticated evidence fields. It does not print the provider response body or signing key.

### 汇聚委托付款

Single-remit submit and query use the frozen original order and receiver fields. Submit is dry-run by default.

```bash
go run ./cmd/gopay huiju remit-submit \
  --merchant-no MERCHANT_NO \
  --order-no TEST_REMIT_001 \
  --amount 0.01 \
  --account-no RECEIVER_ACCOUNT \
  --name test \
  --description test
```

Live remit submit requires `--live --confirm LIVE` plus the merchant private key and platform public key files. Query requires `--live` and the same frozen receiver and amount fields. The CLI does not expose the receiver account in its JSON result.

### 汇付

`huifu request` accepts one JSON object and an explicit operation. Dry-run reads and validates the object without keys or network access. Query is the only read-only operation. `submit`, `refund`, and `close` require `--live --confirm LIVE`.

```bash
go run ./cmd/gopay huifu request \
  --operation query \
  --path /v3/trade/payment/scanpay/query \
  --request-file ./huifu-query.json
```

For a live operation, provide `--product-id`, `--sys-id`, `--merchant-private-key-file`, and `--platform-public-key-file`. The output is a whitelist of request IDs, provider sequence IDs, amount, response code, and transaction state.

### 首信易单笔代付

```bash
go run ./cmd/gopay shouxinyi transfer-submit \
  --merchant-id MERCHANT_ID \
  --partner-id PARTNER_ID \
  --request-id TEST_TRANSFER_001 \
  --amount 100 \
  --payee-name test \
  --bank-card-num RECEIVER_ACCOUNT
```

The dry-run is the default. Live submission requires `--live --confirm LIVE` and both RSA key files. Query uses the original `--request-id` and requires `--live` before network access.

## Extension rules

New provider commands should follow the same shape.

1. Add a provider subcommand under `internal/gopaycli`.
2. Keep provider protocol validation in the provider package. The CLI should call exported provider methods instead of duplicating signatures or status rules.
3. Make dry-run the default.
4. Require an explicit live gate before financial side effects.
5. Emit stable JSON with whitelisted evidence only.
6. Add offline command tests and include the package in `internal/paycheck`.

The CLI is a protocol operator tool. Business database mutation, account balance updates, callback replay, and automatic retry belong to the business or payment service layer.
