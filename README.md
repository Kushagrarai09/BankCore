# BankCore — Banking Transaction & Account Management API

BankCore is an educational, portfolio-grade banking backend written in Go. It demonstrates customer authentication, account management, demo deposits, internal transfers, ledger entries, PostgreSQL transactions, row locking, idempotency keys, audit logs and Docker-based local development.

> **Important:** This is a learning/demo project, not production banking software. Do not use real customer data or real money. It has not undergone security, regulatory, penetration or independent financial-ledger audits.

## Architecture

```mermaid
flowchart TD
  Client[Web / API Client] --> API[Go + Gin REST API]
  API --> Auth[JWT Authentication]
  API --> Services[Banking Services]
  Services --> Repo[Repository Layer]
  Repo --> DB[(PostgreSQL)]
  Repo --> Ledger[Transfers + Ledger Entries]
  API -. optional future cache .-> Redis[(Redis)]
```

## Implemented features

- Customer registration and login with bcrypt password hashing.
- JWT authentication with customer/admin role claims.
- Savings and current account creation.
- Account listing scoped to the signed-in customer.
- Demo deposit endpoint.
- Internal account-to-account transfers.
- PostgreSQL transaction around transfer debit, credit, transfer record, ledger entries, idempotency record and audit log.
- Deterministic account-row locking to reduce deadlock risk.
- Idempotency-Key support to replay the original successful transfer response.
- Transaction history and an admin-only account listing endpoint.
- Database schema migration at startup.
- Health endpoint with database connectivity check.
- Docker Compose for API + PostgreSQL + Redis.

## Technology

Go 1.23, Gin, PostgreSQL 16, pgx, JWT, bcrypt, Docker Compose. Redis is included in the local stack for future cache/rate-limit extensions; it is not yet used by the API. Kubernetes, Kafka, Prometheus and Grafana are planned extensions, not claimed as implemented.

## Run locally (Docker)

Requirements: Docker Desktop with Compose.

```bash
docker compose up --build
```

API: `http://localhost:8080`  
Health: `GET http://localhost:8080/health`

Stop:

```bash
docker compose down
```

To remove local database data too (destructive):

```bash
docker compose down -v
```

## Run without Docker

1. Install Go 1.23+ and PostgreSQL 16+.
2. Create a database and user matching `.env.example`, or set `DATABASE_URL`.
3. Set a strong `JWT_SECRET`.
4. Run:

```bash
go mod tidy
go run ./cmd/api
```

The schema is applied automatically when the API starts.

## API quick start

All JSON requests use `Content-Type: application/json`. Authenticated endpoints require:

`Authorization: Bearer <token>`

### 1. Register a customer

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"full_name":"Aarav Sharma","email":"aarav@example.com","password":"StrongPass123"}'
```

Copy the returned `token`.

### 2. Create an account

```bash
curl -X POST http://localhost:8080/api/v1/accounts \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"account_type":"savings"}'
```

Create a second customer and account to test a transfer between two accounts.

### 3. List your accounts

```bash
curl http://localhost:8080/api/v1/accounts \
  -H "Authorization: Bearer YOUR_TOKEN"
```

### 4. Deposit demo funds

```bash
curl -X POST http://localhost:8080/api/v1/accounts/ACCOUNT_UUID/deposit \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"amount":10000}'
```

This is a demo funding endpoint. A real bank would require a verified funding source and a separate auditable cash-in process.

### 5. Transfer funds

```bash
curl -X POST http://localhost:8080/api/v1/transfers \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Idempotency-Key: transfer-order-0001" \
  -H "Content-Type: application/json" \
  -d '{"from_account":"SOURCE_UUID","to_account":"DESTINATION_UUID","amount":7000,"description":"Demo transfer"}'
```

Repeat the same request with the same customer and idempotency key. The original transfer response is returned and the balances are not changed again.

### 6. Transaction history

```bash
curl http://localhost:8080/api/v1/accounts/ACCOUNT_UUID/transactions \
  -H "Authorization: Bearer YOUR_TOKEN"
```

### 7. Admin account listing

`GET /api/v1/admin/accounts` requires a JWT whose role is `admin`. Public registration deliberately creates customer-role users only. For local admin testing, promote a test customer directly in your local database:

```sql
UPDATE customers SET role='admin' WHERE email='aarav@example.com';
```

Log in again to receive a token with the updated role.

## API reference

| Method | Endpoint | Auth | Purpose |
|---|---|---|---|
| GET | `/health` | No | API and DB health |
| POST | `/api/v1/auth/register` | No | Register |
| POST | `/api/v1/auth/login` | No | Login |
| POST | `/api/v1/accounts` | Yes | Create account |
| GET | `/api/v1/accounts` | Yes | List own accounts |
| POST | `/api/v1/accounts/:id/deposit` | Yes | Demo deposit |
| POST | `/api/v1/transfers` | Yes + idempotency key | Transfer |
| GET | `/api/v1/accounts/:id/transactions` | Yes | Account history |
| GET | `/api/v1/admin/accounts` | Admin | List all accounts |

## Tests and engineering notes

Run:

```bash
go test ./...
```

The project is structured for adding unit and integration tests. Before treating it as interview-ready, add integration tests using Testcontainers or a disposable PostgreSQL instance for successful transfers, insufficient funds, unauthorized source accounts, idempotency replay, concurrent transfers competing for a balance, and rollback when a ledger write fails.

Money is represented as PostgreSQL `NUMERIC(18,2)` but this starter currently accepts Go `float64` request amounts. For production-grade monetary precision, replace request and service amount types with integer minor units (paise) or a decimal library and add strict currency/scale validation.

## Suggested next milestones

1. Add a decimal-safe money type and currency support.
2. Add withdrawal and beneficiary CRUD.
3. Add transaction limits and transfer reversal as a compensating transaction (never edit ledger history).
4. Add integration tests and coverage reporting.
5. Add Redis-backed rate limiting and caching.
6. Split into independently deployable Go microservices only when there is a clear operational reason.
7. Add OpenTelemetry, Prometheus and Grafana.
8. Add Kubernetes manifests, Helm and CI/CD.
9. Add an admin dashboard frontend.

## Security checklist before any shared deployment

- Replace the default JWT secret with a strong secret manager-backed value.
- Add HTTPS and secure headers.
- Add rate limiting, account lockout and refresh-token strategy.
- Validate account ownership and authorization for every resource.
- Add request-size limits and structured security logging.
- Never expose password hashes, secrets or sensitive account details.
- Add audit review, threat modeling, dependency scanning and penetration testing.
- Do not treat this demo as compliant with RBI requirements or PCI DSS.
