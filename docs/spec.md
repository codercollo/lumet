# Lumet: Spec

Sales and audience software for independent billboard operators (about 20 to 300 faces). It is also a free planning workspace for the agencies and brands those operators sell to. Every board carries the same defensible audience and CPM range, so quotes from different operators can be compared on equal terms.

Operators are the paying users, under their own brand with a "Powered by Lumet" footer. Agencies and direct clients can read and accept a quote with no account, and can claim a free workspace from it. Software only: no sensors, no poster uploads. Commercial data (rates, prices, clients, notes) is never shared between operators.

First market: Nairobi urban arterials. Counted modes: car, matatu, bus, motorbike, pedestrian (truck optional).

## 1. Actors

| Actor | Auth | Permissions | Does |
|---|---|---|---|
| Rep | token | `structures:read` `proposals:read` `proposals:write` | Browse map, build and send proposals, mark won/lost, add bookings |
| Manager | token | Rep + `structures:write` | Edit/import structures, photos, bookings; upload traffic counts |
| Operator admin | token | Manager + `users:write` `operator:write` | Invite team, branding, public page, network opt-in, pay the subscription |
| Buyer (agency or brand, free) | token, `buyer_id` | `buyer:read` `buyer:write` | Claims a workspace from a quote, compares and accepts quotes, sends briefs, groups quotes into campaigns, reads exposure reports |
| Client viewer: agency or direct client (no account) | none (secret link) | none | Opens the quote link, accepts or requests changes, claims a workspace, sends a request from an operator's public page |
| Lumet admin | token, both ids NULL | `admin:all` | Onboard operators, review flagged count uploads, approve method changes, extend trials, view payments |
| System | none | none | Validates count uploads, recomputes estimates, routes briefs, releases expired holds, closes expired briefs, reconciles payments, sends renewal notices, moves overdue subscriptions to past due and suspended, sends emails and the vacancy digest |

## 2. System design

```
Browser -> Caddy (TLS, headers) -+-> web  Nuxt 4 SSR :3000
                                 +-> api  Go :4000 -> Postgres 16 + PostGIS
                                          |  uploads volume /data/uploads
                                          +-> SMTP (Mailpit in dev)
                                          +-> PayHero (M-Pesa STK push) -> webhook back to api
```

Docker Compose services: `db`, `migrate` (one-shot, runs before `api`), `api`, `web`, `caddy`, `mailpit` (dev profile). One `api` replica: background jobs run in-process.

**Growth loop.** An operator adopts Lumet to quote faster. Each quote link offers the agency a free workspace. From it a buyer can send a brief to opted-in operators that have free, calibrated boards. When the flight ends, the same link becomes the exposure report.

**Rules**
- **Tenancy.** `operator_id` (operators) or `buyer_id` (buyers) comes from the token's user, never from client input. Every tenant query filters by it. A foreign ID returns 404. A user belongs to an operator, to a buyer, or to neither (Lumet admin). A buyer reads only proposals carrying its `buyer_id`, plus its own briefs and campaigns. Corridors, road segments, counts, methods and estimates are platform-owned. Counts are traffic facts with no rates or bookings, so sharing them pools no commercial data.
- **Structure status** (derived, for a date range, default today): `offline` / `under_renewal` (from `structures.state`) > `booked` > `on_hold` > `available`.
- **Reservations** hold both holds and bookings. A DB exclusion constraint on `(structure_id, daterange)` where `status='active'` is the conflict guard, so double-booking is impossible.
- **Proposal lifecycle:** `draft` > `sent` > `won` | `lost` | `cancelled`.
  - Each item stores `weekly_p10/p50/p90` and `method_version_id`, refreshed on every save while draft and frozen at `send`. Activating a new method never changes a sent quote.
  - `send`: needs `client_email`. Freezes the snapshots, creates one hold per board (expires after `hold_hours`, 48 or 72), issues an unguessable slug and `link_expires_at`, and sets `buyer_id` if the email matches a buyer user. Returns 409 if dates conflict.
  - `won`: holds become `booked`, each storing the item price in `reservations.price_kes`, and `link_expires_at` moves to flight end + 90 days. Fails with 409 if a hold expired and someone else took the dates.
  - `lost` / `cancelled`: holds released, link returns 410.
- **Public link** `/p/:slug` renders the operator logo and name plus "Powered by Lumet". It shows proposed prices only, never `list_rate_kes` or internal notes. PDF = browser print stylesheet, no server rendering. For clients who are not media specialists, each board states its audience in plain words ("about 40,000 to 90,000 people pass each week, estimated") with the CPM lower on the page. After sending, the rep gets Copy link, Share on WhatsApp (a `wa.me` link the browser opens; Lumet sends nothing) and Email.
- **Link phases.** Until the flight ends the link is in the `quote` phase. For a won proposal it becomes the `report` phase after the flight (section 3) until `link_expires_at`. Lost or cancelled returns 410.
- **Accept or request changes.** From the link (no account) or the buyer workspace, a viewer sends a name and note. It is stored in `proposal_responses` and emailed to the rep. Accepting changes neither the status nor the hold, so the rep marks the proposal won before the hold expires.
- **Workspace claim.** "Save this quote to your free workspace" emails an activation link to the quote's `client_email` only, never to an address typed on the page, and always returns 202. Activation creates the buyer and attaches every quote already sent to that email.
- **Private vault and beacon.** List rates, prices, discounts, clients, notes and sales history are read only inside the operator's tenant. A buyer sees quotes addressed to them, with the quoted price. A buyer or visitor sees the beacon of `discoverable` boards: corridor, location, open dates and calibrated audience range. Only calibrated boards can be set `discoverable`.
- **Briefs.** A `public_page` brief comes from the form on an operator's page, and that operator is its only target. A `network` brief comes from a buyer and is routed to every operator with `network_opt_in` that has a discoverable, calibrated board in the brief's corridors with no active reservation in the flight dates. Before sending, the buyer sees only anonymous counts. An operator is named to the buyer only when it responds, and operators never see briefs sent to others. An operator answers in one click: a draft prefilled with its matching free boards, which it prices and sends. Briefs expire after 14 days.
- **Opt-in is reciprocal.** Only operators with `network_opt_in` receive network briefs, and only their discoverable boards are matched.
- **Packages:** named board lists that prefill a proposal.
- **Today dashboard:** holds expiring within 24 hours, accepted quotes not yet won, renewals due within 60 days, vacancies in the next 30 days, occupancy over the next 30 days, and stale listings (no edit for 90 days, no photo, or not calibrated).
- **Renewals:** active bookings ending within a window (30, 60 or 90 days). Renewing creates a draft for the same board starting the day after, for the same length, priced at the last known price.
- **Reports:** by board, corridor, client or month. Revenue is the won price spread by day over the flight; bookings entered without a price are counted but left out of revenue. Occupancy is booked days over days in the period.
- **Campaigns:** a buyer groups quotes from different operators. The campaign's exposure report is computed on read.
- **Subscriptions.** Each operator has one subscription (`trialing`, `active`, `past_due`, `suspended`, `cancelled`) with a monthly period. Prices and structure limits come from `plans`. Paying is an M-Pesa STK push to a number the operator enters. The payer approves with their PIN each time, so there is no auto-debit: renewal is a reminder email 3 days before `current_period_end` plus a Pay button. After the period ends the subscription is `past_due`, and `suspended` after a 7-day grace period. A plan change takes effect on payment, with no proration. Suspended operators keep read access, exports and billing; write routes return 402. Existing client links and holds keep working. Staff can extend a trial or record an offline payment with `PATCH /admin/operators/:id`.
- **Payment flow.** `POST /billing/checkout` computes the amount from `plans` (the client never sends it), stores a `pending` payment with a unique `reference`, and asks the provider for an STK push. PayHero then calls `POST /v1/webhooks/payhero/:secret`. The handler never trusts the callback body: it finds the payment by reference, asks PayHero for the transaction status, and only then settles in one transaction (payment `succeeded`, subscription `active`, period extended a month, structure limit set, receipt emailed). A replay changes nothing, because the reference and M-Pesa receipt are unique. A job checks pending payments against the provider every 5 minutes and fails those older than 15 minutes. One pending payment per operator at a time.
- **Provider interface.** `internal/billing` defines `Provider` with `Charge` and `Status`. The `payhero` adapter calls `POST /api/v2/payments` (`amount`, `phone_number`, `channel_id`, `provider: m-pesa`, `external_reference`, `callback_url`) and `GET /api/v2/transaction-status?reference=` (QUEUED, SUCCESS, FAILED). The `fake` adapter is in memory, for development and tests. `PAYMENTS_PROVIDER` selects one.
- **Devtools (development only).** With `DEVTOOLS=true` the API registers `/v1/dev/*` and the web app serves `/dev/billing`. They list pending payments, simulate success, failure or cancel through the same settlement code as the webhook, and move a subscription back N days to test reminders, `past_due` and suspension. `BILLING_TEST_AMOUNT_KES` swaps the plan price for a small amount so the real PayHero path can be tried cheaply; no PayHero sandbox is documented. The API refuses to start with `DEVTOOLS=true` and `APP_ENV=production`, and Caddy blocks `/v1/dev/*` too.
- **Existing contracts:** operators enter or CSV-import current bookings, otherwise availability and the vacancy radar are wrong.
- **Jobs** (goroutines with a WaitGroup for graceful shutdown): release expired holds every minute; vacancy digest Mondays 07:00 Africa/Nairobi; close expired briefs hourly; reconcile pending payments every 5 minutes; billing run daily 06:00 Africa/Nairobi (renewal notices, past due, suspension); emails sent in background.
- **Vacancy radar:** free date ranges per structure within 30, 45 or 60 days, computed from reservations.
- **Sales history:** per structure, computed from proposals, items, reservations and link events (proposed, opened, held, won, price vs list).

## 3. Audience and CPM

Method parameters live in `method_versions.params` (JSON). One method is `active`.

1. **Visibility:** for each structure, build a viewing sector from position, `facing_deg`, a legibility range from panel size and a half-angle. Road segments whose heading faces the board and that fall in the sector, minus any blocked by buildings, go to `structure_segments` with `visible_m`.
2. **Weekly audience** = 7 x sum over visible segments, hours and modes of `mean_count x occupancy[mode] x p_see`. `p_see` is a visibility factor scaled by dwell time (`visible_m` / segment speed).
3. **Range:** Monte Carlo over the uncertain parameters (`mc_draws`, default 1000) gives `weekly_p10/p50/p90`.
4. **Calibrated** only if the corridor's approved counts cover at least 12 distinct hours over at least 2 days. Otherwise `calibrated=false` and no numbers are shown.
5. **CPM:** `weeks = flight_days / 7`. `cpm_low = price / (weekly_p90 x weeks) x 1000`, `cpm_high = price / (weekly_p10 x weeks) x 1000`. Blended CPM uses sum of prices over sum of audience.
6. **List CPM** (map and structure page) uses `list_rate_kes` as the monthly price and 4.33 weeks.
7. **Validation:** hold-out count sites are excluded from calibration; `validate` writes the error (MAPE) to `validation_runs`. A method can be activated only after a passing run.

### Count intake

Operators calibrate their own corridors. Staff approval is needed only for method changes (occupancy, `p_see`, ranges), not for routine counts.

1. A Manager uploads a CSV for one corridor: `site, lat, lng, counted_on, hour, mode, total`. The pin snaps to the nearest road segment in that corridor and creates the count site on first use.
2. The upload is **staged**: its rows are stored but ignored by the engine until approved.
3. Automatic checks run on upload:
   - **Reject** (rows not stored, reasons in the report): malformed rows, future dates, hour outside 0 to 23, unknown mode, pin not on the corridor, duplicate `(site, counted_on, hour, mode)` in the file or already stored.
   - **Flag** for staff review: any hour above 3x the median for its mode in the file, or a total of 0 for hours 7 to 18.
4. A clean upload is auto-approved and attached to the active `method_version_id`. A flagged upload waits in the admin queue for approve or reject.
5. On approval, the corridor's coverage (distinct hours and days) is recounted. If it now meets the rule, `calibrated` flips and the estimates of its structures are recomputed in the background. Each corridor shows progress, for example "8 of 12 hours, 1 of 2 days".

### Count playbook (one weekend per corridor)

- Count by corridor, not by board: one stretch between two junctions often feeds several faces.
- Calibrate the highest-rate boards first. The rest stay "Not calibrated" rather than show false precision.
- One weekday and one weekend day, six one-hour blocks each, using different hours so the two days together give 12 distinct hours.

| Day | Hours (start of block) |
|---|---|
| Weekday | 07, 09, 11, 13, 15, 17 |
| Weekend | 08, 10, 12, 14, 16, 18 |

- Tally per mode, copy into the CSV template (`web/public/counts-template.csv`), upload.

### Exposure report (link and campaigns)

Shown as **estimated exposure**, never as measured delivery. Per board it compares the frozen quote (p10/p50/p90 and method label) with the current estimate from the active method and the latest approved counts. Effective CPM is `price / (weekly audience x weeks) x 1000`, with p90 for the low end and p10 for the high end. A campaign sums boards per percentile, which gives a wider, more cautious range than the true one. It counts passings, not unique people, so no reach or frequency is claimed. Each report shows the method version and its last validation error (MAPE).

## 4. API (`/v1`)

Access: **P** public, **A** any authenticated user (operator, buyer or admin), otherwise the permission.

| Method | Path | Access | Notes |
|---|---|---|---|
| GET | `/healthcheck` | P | status, env, version |
| GET | `/debug/vars` | internal | expvar metrics, blocked at Caddy |
| GET | `/files/*` (outside `/v1`) | P | serves uploaded photos and logos from the uploads volume |
| POST | `/users` | P | signup: creates operator + first admin, emails activation token |
| PUT | `/users/activated` | P | activate with token |
| PUT | `/users/password` | P | reset with token, revokes auth tokens |
| POST | `/tokens/authentication` | P | email + password, token valid 24h |
| POST | `/tokens/activation` | P | resend, always 202 |
| POST | `/tokens/password-reset` | P | request, always 202 |
| GET | `/me` | A | user, permissions, operator or buyer branding |
| GET | `/operator` | A | name, logo, plan, structure usage |
| PATCH | `/operator` | `operator:write` | name, brand color, `public_page_enabled`, `network_opt_in` |
| POST | `/operator/logo` | `operator:write` | multipart image |
| GET | `/operator/users` | `users:write` | team |
| POST | `/operator/users` | `users:write` | invite with preset rep, manager or admin; activation email |
| GET | `/structures` | `structures:read` | filters `corridor` `format` `state` `status` `q` `free_from` `free_to`; `sort`; `page` `page_size` |
| GET | `/structures/map` | `structures:read` | all pins: id, lat, lng, status, audience range, list CPM range; same filters |
| GET | `/structures/:id` | `structures:read` | detail, photos, estimate, next 90 days of reservations |
| POST | `/structures` | `structures:write` | |
| PATCH | `/structures/:id` | `structures:write` | partial; stale `version` returns 409; `discoverable=true` returns 422 unless calibrated |
| DELETE | `/structures/:id` | `structures:write` | |
| POST | `/structures/import` | `structures:write` | CSV, all-or-nothing, plan limit |
| POST | `/structures/:id/photos` | `structures:write` | multipart |
| DELETE | `/structures/:id/photos/:photoId` | `structures:write` | |
| GET | `/structures/:id/history` | `proposals:read` | proposals, opens, outcomes for this board |
| GET | `/corridors` | A | filter options, plus `calibrated`, `hours_covered`, `days_covered` |
| POST | `/counts/uploads` | `structures:write` | multipart CSV + `corridor_id`; staged, checked, returns status and report |
| GET | `/counts/uploads` | `structures:write` | this operator's uploads with status and report |
| GET | `/reservations` | `structures:read` | `from`, `to`, `structure_id` |
| POST | `/reservations` | `proposals:write` | manual booking for an existing contract |
| POST | `/reservations/import` | `structures:write` | CSV of existing bookings |
| DELETE | `/reservations/:id` | `proposals:write` | release |
| GET | `/proposals` | `proposals:read` | filters `status` `q`; sort; page |
| POST | `/proposals` | `proposals:write` | draft: client name and email, flight dates, items (structure, price), optional `package_id` |
| GET | `/proposals/:id` | `proposals:read` | items, CPM per item, blended CPM, link stats |
| PATCH | `/proposals/:id` | `proposals:write` | draft only; `version` check |
| POST | `/proposals/:id/send` | `proposals:write` | needs `client_email`; holds + slug + expiry |
| PUT | `/proposals/:id/status` | `proposals:write` | `won` `lost` `cancelled`; won books the holds and extends the link to flight end + 90 days |
| DELETE | `/proposals/:id` | `proposals:write` | drafts only |
| GET | `/public/proposals/:slug` | P | branded read-only view with `phase` (`quote` or `report`), logs `opened`; 404 unknown, 410 expired or closed |
| POST | `/public/proposals/:slug/events` | P | `board_viewed`: structure_id, duration_ms, viewer_key |
| POST | `/public/proposals/:slug/response` | P | `accept` or `changes` with name and note; emails the rep |
| POST | `/public/proposals/:slug/claim` | P | emails workspace activation to the quote's `client_email`; always 202 |
| GET | `/public/operators/:slug` | P | branding and listed (discoverable, calibrated) boards; optional `from`, `to` for free boards only; 404 if page disabled |
| POST | `/public/operators/:slug/requests` | P | quote request: name, email, org, corridors, dates, budget, note; honeypot; creates a `public_page` brief |
| GET | `/vacancies` | `proposals:read` | `window=30\|45\|60` |
| GET | `/sales-history` | `proposals:read` | `group=board\|client`; aggregates |
| GET | `/dashboard` | `proposals:read` | Today view: expiring holds, accepted not won, renewals, vacancies, occupancy, stale listings |
| GET | `/renewals` | `proposals:read` | `window=30\|60\|90` |
| POST | `/reservations/:id/renew` | `proposals:write` | creates the renewal draft |
| GET | `/packages` | `proposals:read` | |
| POST | `/packages` | `proposals:write` | name + structure ids |
| PATCH | `/packages/:id` | `proposals:write` | |
| DELETE | `/packages/:id` | `proposals:write` | |
| GET | `/reports` | `proposals:read` | `group=board\|corridor\|client\|month`, `from`, `to`: revenue, booked days, occupancy |
| GET | `/export/:kind` | by kind | CSV for `structures` (`structures:read`), `proposals`, `reservations`, `report` (`proposals:read`) |
| GET | `/billing` | `operator:write` | plan, status, price, period end, structure usage |
| POST | `/billing/checkout` | `operator:write` | `plan`, `phone`; creates a pending payment and sends the STK push; 202; 409 if one is pending |
| GET | `/billing/payments` | `operator:write` | history |
| GET | `/billing/payments/:id` | `operator:write` | status, polled by the UI |
| POST | `/webhooks/payhero/:secret` | P | PayHero callback; verified with a status check; always 200 for known references, 404 otherwise |
| GET | `/dev/payments` | `admin:all` | devtools only: pending payments |
| POST | `/dev/payments/:id/simulate` | `admin:all` | devtools only: `success`, `failed` or `cancelled` through the webhook's settlement code |
| POST | `/dev/subscriptions/:operatorId/advance` | `admin:all` | devtools only: `days`; moves the period back and runs the billing job |
| GET | `/briefs` | `proposals:read` | inbound network briefs and public page requests |
| POST | `/briefs/:id/proposal` | `proposals:write` | draft prefilled with this operator's matching free boards |
| PUT | `/briefs/:id/decline` | `proposals:write` | |
| GET | `/buyer/quotes` | `buyer:read` | inbox; filters `status` `q`; page |
| GET | `/buyer/quotes/:id` | `buyer:read` | same fields as the public link, plus `phase` |
| GET | `/buyer/compare` | `buyer:read` | `ids` (up to 4): totals, blended CPM low and high, boards, calibration, same math for all |
| POST | `/buyer/quotes/:id/response` | `buyer:write` | `accept` or `changes` |
| GET | `/buyer/availability` | `buyer:read` | `corridor_ids`, `from`, `to`: anonymous counts of matching boards and operators |
| GET | `/buyer/briefs` | `buyer:read` | with each target's status and the quotes received |
| POST | `/buyer/briefs` | `buyer:write` | creates and routes a network brief |
| PUT | `/buyer/briefs/:id/close` | `buyer:write` | |
| GET | `/buyer/campaigns` | `buyer:read` | |
| POST | `/buyer/campaigns` | `buyer:write` | name + quote ids |
| GET | `/buyer/campaigns/:id` | `buyer:read` | quotes and the exposure report |
| PATCH | `/buyer/campaigns/:id` | `buyer:write` | rename, add or remove quotes |
| GET | `/admin/operators` | `admin:all` | |
| PATCH | `/admin/operators/:id` | `admin:all` | plan, structure_limit, active, subscription status and period end (extend a trial, record an offline payment) |
| GET | `/admin/payments` | `admin:all` | filters `status` `operator_id`; page |
| GET | `/admin/count-sites` | `admin:all` | |
| PATCH | `/admin/count-sites/:id` | `admin:all` | set `holdout` |
| GET | `/admin/count-uploads` | `admin:all` | exception queue, default `status=flagged` |
| PUT | `/admin/count-uploads/:id/review` | `admin:all` | `approve` or `reject` with note; approve recomputes the corridor async |
| GET | `/admin/method-versions` | `admin:all` | |
| POST | `/admin/method-versions` | `admin:all` | draft with params |
| POST | `/admin/method-versions/:id/validate` | `admin:all` | hold-out error |
| POST | `/admin/method-versions/:id/activate` | `admin:all` | needs passing validation; recompute async, 202 |
| GET | `/admin/validation` | `admin:all` | latest runs |

**Conventions:** JSON envelope per resource (`{"structure": {...}}`); lists add `metadata` (`current_page`, `page_size`, `first_page`, `last_page`, `total_records`); errors `{"error": ...}`, 422 returns a field map, 402 means the subscription is suspended; money is whole KES; dates are ISO 8601; sorts are whitelisted.

## 5. Frontend contract (Nuxt 4, `web/app/`)

| Page | Endpoints |
|---|---|
| `login`, `signup`, `activate`, `reset-password` | `/users`, `/users/activated`, `/users/password`, `/tokens/*` |
| `index` (map) | `/me`, `/structures/map`, `/corridors`, `/structures/:id` |
| `structures/index` | `/structures`, `/structures/import`, `/reservations/import` |
| `structures/[id]` | `/structures/:id`, photos, `/structures/:id/history`, `/reservations` |
| `proposals/new` | `/structures/map`, `/proposals`, `/proposals/:id/send` |
| `proposals/index`, `[id]` | `/proposals`, `/proposals/:id`, `/proposals/:id/status`; share buttons are client-side |
| `vacancies`, `sales-history` | `/vacancies`, `/sales-history` |
| `counts` | `/corridors`, `/counts/uploads` |
| `today` | `/dashboard` |
| `renewals` | `/renewals`, `/reservations/:id/renew` |
| `packages` | `/packages` |
| `reports` | `/reports`, `/export/:kind` |
| `inbox` | `/briefs`, `/briefs/:id/proposal`, `/briefs/:id/decline` |
| `billing` | `/billing`, `/billing/checkout`, `/billing/payments`, `/billing/payments/:id` |
| `dev/billing` | `/dev/*` (development builds only; 404 otherwise) |
| `settings` | `/operator`, `/operator/logo`, `/operator/users` |
| `admin/*` | `/admin/*` |
| `p/[slug]` | `/public/proposals/:slug`, `/events`, `/response`, `/claim` |
| `o/[slug]` | `/public/operators/:slug`, `/requests` |
| `buyer/index`, `buyer/quotes/[id]` | `/buyer/quotes`, `/buyer/quotes/:id`, `/buyer/quotes/:id/response` |
| `buyer/compare` | `/buyer/compare` |
| `buyer/briefs` | `/buyer/briefs`, `/buyer/availability`, `/corridors` |
| `buyer/campaigns` | `/buyer/campaigns` |

Layouts: `default` for operators, `buyer` for buyers, `public` for the quote link and operator page. Every page is responsive, since reps work from phones. A banner links to `billing` when a subscription is past due or suspended.

## 6. Security

- **Passwords:** bcrypt, 8 to 72 bytes. **Tokens:** opaque, 128-bit random, only the SHA-256 hash stored. Scopes and lifetimes: activation 3 days, authentication 24 hours, password reset 45 minutes. Password reset revokes all authentication tokens. The user must be activated to log in.
- **Authorization:** permission middleware on every route, plus tenant scoping (section 2). The first Lumet admin is created by signing up and running `make promote EMAIL=...`.
- **Token storage in the browser:** `SameSite=Strict`, `Secure` cookie read by the app and sent as `Authorization: Bearer`. XSS is the residual risk, so use a strict CSP, never `v-html`, and keep the 24-hour lifetime.
- **Public link:** 128-bit slug, expiry, closed on lost or cancelled. It never exposes list rate, internal notes, user emails or other tenants. Events accept only structures in that proposal.
- **Payments:** amounts are computed server-side. The webhook URL carries a secret (`PAYHERO_WEBHOOK_SECRET`, constant-time compare) and its body is never trusted: settlement follows a status check with PayHero, which is required because no callback signature is documented. API credentials (`PAYHERO_BASIC_TOKEN`, `PAYHERO_CHANNEL_ID`) are environment variables and never logged. Payer phone numbers live only on payment rows and are masked in logs. Checkout is rate-limited per operator.
- **Devtools:** off unless `DEVTOOLS=true`. The routes are not registered otherwise, the API refuses to start with them on in production, Caddy blocks `/v1/dev/*`, and they need `admin:all`.
- **Buyer scope:** buyer endpoints filter by the token's `buyer_id`. A buyer reaches a proposal only through its `buyer_id`, so an operator's other quotes, prices and clients stay invisible. Quote views carry only the fields the public link carries.
- **Beacon:** matching and availability queries read only `discoverable` boards and calibrated audience fields, never rates, prices or notes. `/buyer/availability` returns counts without operator names. Tests assert that no vault field appears in any buyer, public or brief response.
- **Public forms:** quote request, claim and response endpoints are rate-limited per IP and per email, carry a honeypot field, and send mail only to the operator's reps or to the quote's `client_email`.
- **Privacy (Kenya Data Protection Act):** store only user name and email. Link events keep an anonymous `viewer_key` and user agent, no IP address.
- **Input limits:** JSON body 1 MB with strict decoding (unknown fields rejected); CSV 5 MB and 5,000 rows (structures, bookings and counts); images 5 MB, content-sniffed jpeg/png/webp, saved under random names, served with `nosniff`.
- **Account enumeration:** activation resend and password reset always return 202.
- **Rate limiting:** per IP (global), stricter on `/tokens/*`, `/users` and the public endpoints. The real IP is trusted only from Caddy.
- **Transport and headers (Caddy):** TLS, HSTS, CSP, `nosniff`; `/debug/*` not exposed. CORS allows only listed origins (used in dev; production is same-origin).
- **Secrets:** environment variables, `.env` never committed. The API connects as a limited DB role, not a superuser.
- **Audit and logs:** `audit_log` records logins, invites, imports, count uploads and reviews, proposal status changes, briefs sent and answered, payments settled, subscription changes and method activation. Logs are JSON via `slog` with no tokens, passwords or emails.
- **Quality gates:** `make audit` runs `go vet`, `staticcheck`, `govulncheck` and `go mod verify`; `make test` runs the suite. Nightly `pg_dump` to off-host storage is an ops task.

## 7. Stack (chosen to cut boilerplate)

Go with `chi` (route groups and middleware), `pgx` + `sqlc` (generated queries and scanning), `golang-migrate`, `log/slog`, `go-chi/httprate`, `go-mail`, `x/crypto/bcrypt`. Payments go to PayHero (M-Pesa STK push) over `net/http` behind the `Provider` interface. Nuxt 4 / Vue 3 / TypeScript with Nuxt UI (Tailwind) and Leaflet via `vue-leaflet`. Postgres 16 + PostGIS, Caddy, Mailpit, `osm2pgsql` (one-off import).

**Testing.** Integration tests are black-box. A SUT helper (`tests/sut`) uses testcontainers to start Postgres + PostGIS, Mailpit and the API (built from `docker/api.Dockerfile`) on one network, applies migrations and exposes the base URL. `TestMain` starts it once and always tears every container down at the end. Each test creates its own operator, so tests stay isolated. They cover auth and activation, permissions and tenant isolation, 409 conflicts, imports, hold and booking conflicts, and that the public link never leaks list rates or notes. Later suites cover buyer scope, brief routing (opted-in, calibrated, free boards only) and that no vault field reaches a buyer or visitor. Billing tests run on the `fake` provider and the dev simulate endpoint: settlement, replays, forged callbacks, failure, timeout, suspension. The `payhero` adapter is unit-tested against an `httptest` server. The exposure maths and the count gates have plain unit tests. `make test` needs Docker.

**Guide to the API**

| Area | How it works |
|---|---|
| Server | A `chi` router in `cmd/api`, versioned under `/v1`. A health check reports status, environment and version. |
| Responses | JSON in a named envelope. Errors come back as `{"error": ...}`, with a field map on 422. |
| Requests | Strict JSON decoding (unknown fields rejected, 1 MB cap), validated in `internal/validator`. |
| Database | Postgres through a `pgx` pool, queries generated by `sqlc`, schema changes as `golang-migrate` files run by the `migrate` service. |
| CRUD | Structures and proposals support create, read, update and delete. Updates are partial (`PATCH`), and a stale `version` returns 409. |
| Timeouts | Every request carries a deadline, so slow queries are cancelled. |
| Lists | Filtering, full-text search, whitelisted sorting and pagination, with a `metadata` block. |
| Logging and errors | JSON logs via `slog`. Panics are recovered into a clean 500 response. |
| Rate limiting | Per-IP limits, stricter on login, signup and public events, set by flags. |
| Shutdown | On a stop signal the server finishes in-flight requests and background tasks, then exits. |
| Users and email | Signup, activation and password reset by emailed token. Emails are sent in the background. |
| Authentication | Opaque Bearer tokens, 24-hour life, stored hashed. No JWT. |
| Permissions | Each route requires a permission such as `proposals:write`, granted by role preset. |
| CORS | Only listed origins are allowed. Used in development; production is same-origin. |
| Metrics | `expvar` counters at `/debug/vars`, internal only. |
| Build | `make` targets for run, audit, build, migrate and sqlc, with the version stamped at build. |
| Deployment | Docker Compose with Caddy in front. |

## 8. Milestones

`project-structure.txt` is the manifest: **165 files**, each tagged P1 to P6 (generated `internal/data/sqlc/` excluded). A milestone is finished only when all of its files exist, `make audit` and `make test` pass, and `docker compose up` brings every service healthy. Inside a milestone, build in this order: migration, `queries/*.sql` and `make sqlc`, handlers, tests, pages. M1 to M4 make the operator product sellable and payable on its own; M5 and M6 add the buyer side.

| | Milestone | Files | Delivers | Done when |
|---|---|---|---|---|
| M1 | Foundation (P1) | 67 | Compose stack, migrations 1 and 2, signup/activation/login, permissions, operator branding, structures (CRUD, CSV import, photos, filters), map and list pages, SUT and auth/structure tests, the four docs | A new operator signs up, activates by email, logs in, imports structures and sees pins on the map. Tenant isolation, 403 and stale-version 409 tests pass. |
| M2 | Audience and calibration (P2) | 22 | OSM road import, exposure engine, count upload gates, count pages, admin queue, method versions, validation | A clean count CSV is auto-approved, a spiky one is flagged, a duplicate one is rejected. The corridor flips to calibrated at 12 hours over 2 days and its boards show p10 to p90 and CPM. A method validates, then activates. Engine and gate unit tests pass. |
| M3 | Proposals and holds (P3) | 17 | Proposals, send with holds, reservations and import, client link with print view, accept and request changes | Sending creates holds and a link. Overlapping dates return 409, a lapsed hold cannot be won, lost or cancelled returns 410. The link never shows list rate or notes, and a sent quote ignores later method changes. Accept or request changes emails the rep and leaves the status alone. |
| M4 | Sales tools and billing (P4) | 32 | Today dashboard, vacancy radar, renewals, packages, sales history, reports and CSV export, exposure report on the link, subscription billing with PayHero M-Pesa, devtools, jobs, settings, audit log | Holds expire within a minute and the Monday digest sends. A booking ending soon yields a renewal draft. Reports match won prices and booked days. A won flight's link switches to the report phase. An operator pays by STK push: success activates and extends a month, failure does not, and replayed or forged callbacks change nothing. Overdue goes past due, then suspended with writes blocked (402) while billing stays open. Devtools exist only when enabled, and the server refuses to start in production with them on. |
| M5 | Public page and buyer workspace (P5) | 20 | Public availability page and quote requests, operator inbox, workspace claim, buyer login, quote inbox, compare, accept | A visitor requests a quote, the operator sees it and answers with a prefilled draft. Claiming from a quote link creates a buyer who sees only quotes sent to them. A second buyer sees none of them. Compare uses identical CPM math. No vault field appears in any public or buyer response. |
| M6 | Network (P6) | 7 | Network briefs with routing, anonymous availability counts, buyer briefs page, campaigns and the campaign exposure report | A brief reaches only opted-in operators with a free, calibrated, discoverable board in its corridors. The buyer sees counts until an operator responds. A campaign across two operators shows one combined report. Operators never see each other's briefs, prices or quotes. |

**Completeness check.** `git ls-files | grep -v '^internal/data/sqlc/' | wc -l` prints 165, and each area's count matches the table at the bottom of `project-structure.txt`. A missing or extra file means the tree or the build is out of step.

## 9. Out of scope

Pooled or cross-operator commercial data, benchmarks, payments and booking fees (wins are self-reported), poster uploads or checks, proof-of-posting photos, permit tracking, hardware, automated WhatsApp or SMS sending (a share button that opens WhatsApp is in scope), white-label domains, programmatic buying, unique reach or frequency (needs panel or device data), contract generation and e-signature (accepting a quote is the signature step for now), lease tracking, auto-debit or card billing, proration, refunds (done in the PayHero dashboard), KRA eTIMS invoices (a receipt is emailed), buyer team invites (one login per buyer to start), a mobile tally app (the CSV template is used) and paid count-collection services (handled manually).
