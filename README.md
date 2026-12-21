# Lumet

Sales and audience software for independent billboard operators (about 20 to 300 faces). It is also a free planning workspace for the agencies and brands those operators sell to. Every board carries the same defensible audience and CPM range, so quotes from different operators can be compared on equal terms.

Operators are the paying users, under their own brand with a "Powered by Lumet" footer. No hardware, sensors or poster uploads are needed.

## For operators

Paid, unlimited users, works on a phone.

- **Today dashboard.** Expiring holds, accepted quotes not yet won, renewals, vacancies at 30, 45 and 60 days, occupancy and stale listings, plus a Monday 07:00 (Africa/Nairobi) digest.
- **Registry and map.** Record each board once and get a p10 / p50 / p90 weekly audience and a CPM range. Corridors with no traffic counts show "Not calibrated".
- **Proposals and holds.** 3 to 10 boards, your own price, 48 or 72 hour database-enforced holds, and saved packages.
- **Client link `/p/:slug`.** Branded, never showing list rates or notes. The client, whether an agency or a business buying direct, sees the audience in plain words and can accept or request changes without an account. Share it by copy link, WhatsApp or email.
- **Renewals and revenue.** One-click renewal drafts, plus sales, revenue and occupancy reports by board, corridor, client and month.
- **Self-serve calibration.** CSV count uploads with automatic checks. Quotes are frozen, so a later method change never rewrites them.
- **Subscription billing.** Operators pay by M-Pesa through PayHero (an STK push to their phone), see their plan and payment history, and get a renewal reminder before each period ends.
- **Public availability page.** Free calibrated boards on a map with a "Request a quote" form, plus Excel/CSV export.

## For agencies and brands

Free to start. Clients who buy straight from an operator use the same link. A workspace they can claim from any quote link, holding their quote inbox, side-by-side comparison, briefs, accepting and a campaign exposure report across every operator they bought from.

## How it grows

1. An operator adopts Lumet to quote faster, and it works from the first quote.
2. Every quote link offers the agency "Save this quote to your free workspace". An agency that claims one becomes a buyer.
3. From the workspace, the agency can send a brief to operators who have opted in and have free, calibrated faces on those roads. The operator answers with a one-click proposal and hold.
4. When a flight ends, the same link becomes an exposure report. It shows the frozen quote against the latest approved counts.

The network only starts to work where at least two operators share a corridor. Until then Lumet is a quoting tool, which is enough to sell.

## Rules that keep operators safe

- Each board has a **private vault** (list rate, quoted and won price, discounts, clients, notes) that is never queried across operators. It also has an **opt-in beacon**: corridor, open dates and the calibrated audience range, shown anonymously until the operator replies.
- Only calibrated boards can be listed, which gives operators a reason to upload counts.
- Only operators who opt in receive network briefs, and only their listed boards are matched.

## How the audience is estimated

```
weekly audience = 7 × Σ ( mean_count × occupancy[mode] × p_see )
CPM low  = price / (weekly_p90 × weeks) × 1000
CPM high = price / (weekly_p10 × weeks) × 1000
```

A corridor counts as calibrated only when its approved counts cover at least 12 distinct hours over at least 2 days. Uploads with duplicates are rejected; spikes above 3x the median, or zeros between 07:00 and 19:00, are flagged for review. Ranges come from a Monte Carlo run over PostGIS viewsheds on OSM road segments.

Reports call this **estimated exposure**. It is a validated model, not measured delivery, and it counts passings rather than unique people. Every figure shows its range, method version and validation error.

## Stack

| Layer | Choice |
|---|---|
| API | Go modular monolith: `chi`, `pgx` + `sqlc`, `golang-migrate`, `log/slog` |
| Database | PostgreSQL 16 with PostGIS, `citext`, `btree_gist` |
| Web | Nuxt 4, Vue 3, TypeScript, Nuxt UI, Leaflet |
| Edge | Caddy (TLS, security headers, routing) |
| Payments | PayHero (M-Pesa STK push) behind a `Provider` interface |
| Runtime | Docker Compose |
| Tests | Testcontainers, black-box integration tests |

## Repository layout

```
cmd/api/        HTTP handlers, routes, middleware, background jobs
internal/       data access, validation, mailer, exposure engine and reports
migrations/     SQL migrations
tests/          testcontainers SUT and integration tests
web/            Nuxt 4 app (source in web/app/)
docker/         Dockerfiles and Caddyfile
```

Full detail is in [`project-structure.txt`](project-structure.txt).

## Getting started

Requires Docker, Go 1.23+ and Node 20+.

```bash
cp .env.example .env
make up          # db, migrate, api, web, caddy, mailpit
make migrate     # apply migrations (also runs on up)
make promote     # create the first Lumet admin
```

Common targets:

| Command | Purpose |
|---|---|
| `make run` | Run the API locally |
| `make test` | Run the integration suite (needs Docker) |
| `make audit` | `go vet`, `staticcheck`, `govulncheck`, `go mod verify` |
| `make sqlc` | Regenerate typed queries |
| `make build` | Build the API binary |
| `make down` | Stop the stack |

## Security

- Opaque Bearer tokens, stored as SHA-256 hashes. Activation 3 days, auth 24 hours, password reset 45 minutes.
- Permission-based access: `structures:read|write`, `proposals:read|write`, `users:write`, `operator:write`, `buyer:read|write`, `admin:all`.
- Tenancy: `operator_id` or `buyer_id` is taken from the token, never from client input. Other tenants' IDs return 404. A buyer reaches only quotes addressed to them.
- Payments: amounts are set server-side, and the PayHero callback is verified with a status check before anything is settled. Public endpoints (quote link, claim, quote request) are rate-limited, honeypotted, and send mail only to the operator's reps or the quote's `client_email`.
- Optimistic concurrency through a `version` column (409 on conflict), request timeouts, bcrypt passwords, CSP, and `/debug/vars` blocked at the edge.

## Build plan

| | Milestone | Files |
|---|---|---|
| M1 | Foundation: stack, auth, structures, map | 67 |
| M2 | Audience and calibration | 22 |
| M3 | Proposals, holds, client link | 17 |
| M4 | Sales tools and billing: dashboard, renewals, packages, reports, PayHero subscriptions, devtools | 32 |
| M5 | Public page and buyer workspace | 20 |
| M6 | Network briefs and campaigns | 7 |

M1 to M4 make the operator product sellable on its own. 165 files in total.

## Documentation

| File | Contents |
|---|---|
| [`spec.md`](spec.md) | Actors, system design, API, frontend contract, security, milestones |
| [`db.dbml`](db.dbml) | Database schema (33 tables, 17 enums) |
| [`project-structure.txt`](project-structure.txt) | Prioritised file tree and file count |

## Out of scope

Hardware or sensors, poster or creative verification, proof-of-posting photos, cross-operator commercial data or benchmarks, payments and booking fees, programmatic buying, unique reach or frequency, contract generation and e-signature, and white-labelling.
