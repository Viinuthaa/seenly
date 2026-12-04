# Seenly

Seenly shows when a Gmail message has been opened, without leaving Gmail.

A switch next to Gmail's Send button turns tracking on for one email. When the recipient's mail client loads the tracking pixel, the backend records the open and rates it `human`, `automatic` or `unknown`, so bots and corporate scanners don't inflate your results.

> **Status:** backend and landing page are built. The Chrome extension is not started yet.

## Privacy

- Recipients are not notified
- Message bodies are never stored
- Tokens and IPs are stored only as keyed hashes
- Old data is deleted automatically after `RETENTION_DAYS` (default 90)

## Stack

- **Backend:** Go 1.22+, PostgreSQL 16
- **Website:** Next.js 15, Tailwind 3
- **Extension:** Chrome Manifest V3, TypeScript (not started)

## Run locally

```bash
cp .env.example .env
make db-up
cd backend
go run ./cmd/server
```

Website:

```bash
cd website
npm install
npm run dev
```

Required environment variables: `DATABASE_URL`, `TOKEN_PEPPER`, `IP_SALT`, `SESSION_SECRET`, `GOOGLE_CLIENT_ID`. See `.env.example`.

## Test

```bash
cd backend
go test -race ./...
```

Integration tests run when `TEST_DATABASE_URL` is set and are skipped otherwise.

## Known limitations

- Apple Mail Privacy Protection cannot be reliably detected yet
- The classifier is heuristic, not a measured accuracy
- No rate limiting on sign in yet

## License

To be decided.
