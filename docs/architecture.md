# Architecture and design notes

## Transfer consistency

Transfers use a single PostgreSQL transaction:

1. Acquire an idempotency-scope advisory lock.
2. Return the stored response if the same customer/key already succeeded.
3. Lock both account rows in deterministic UUID order.
4. Confirm both accounts exist, are active, and the caller owns the source.
5. Check available funds.
6. Debit source and credit destination.
7. Insert transfer record.
8. Insert debit and credit ledger entries.
9. Persist idempotent response and audit record.
10. Commit.

If any write fails, the transaction rolls back.

## Important limitations

- Demo deposit endpoint creates value without an external funding source.
- This starter does not include bank-grade KYC, AML, sanctions screening, payment rails, regulatory reporting or production secrets management.
- The idempotency implementation should be extended to store a request hash and reject reuse of a key with a different payload.
- Monetary values currently pass through Go float64. A production-grade implementation should use integer minor units or a decimal library.
- A high-scale implementation could separate identity, account, ledger, payments and notification bounded contexts with explicit event contracts.
