# Redfluz CRUD — Go

Redfluz is a Laravel for Go ([go.laravel.com](https://laravel.com/go)), Inertia, React, and Tailwind CSS CRUD application with custom role-based page permissions, activity history, direct messages with attachments and real-time updates, and self-service profile settings.

- YouTube: [youtube.com/@redfluz](https://youtube.com/@redfluz)
- GitHub: [github.com/redfluz](https://github.com/redfluz)

## Local setup

Requirements: the Go version in `go.mod`, Node.js 22.18+ (or 24.11+/26+), and a database configured in `.env`. The example environment uses PostgreSQL; SQLite works too (`DATABASE_URL=sqlite:storage/database.sqlite`).

```sh
cp .env.example .env
```

Set `DATABASE_URL` and review the session, queue, file-storage, and Reverb settings. Then:

```sh
go mod download
npm install
laravel migrate --seed
laravel dev
```

`laravel dev` starts the Go server, queue worker, and Vite. If the Laravel CLI is unavailable, run `go run . migrate --seed` for setup and `npm run dev` to start the same development processes. After adding a Go dependency with `go get`, run `go mod tidy` if needed. Open [http://localhost:8000](http://localhost:8000). Seeded accounts use `password`:

| Role | Email |
| --- | --- |
| Administrator | `admin@example.com` |
| Content Manager | `manager@example.com` |
| Read Only | `viewer@example.com` |

## Real-time chat

Messages broadcast through `go.laravel.com/broadcast` on the Go side and are subscribed to in React with `@laravel/echo-react`. Laravel Go ships its own Reverb WebSocket server, so no PHP process is needed — run it in a separate terminal alongside the app:

```sh
go run . reverb:start
```

`reverb:start --debug` prints each connection, subscription, and message, which helps when testing chat.

If chat events fail with `connection refused` while Reverb is running, the client may be resolving `localhost` to IPv6 (`::1`) while Reverb listens on IPv4. Point both sides at `127.0.0.1` in `.env`:

```env
REVERB_HOST=127.0.0.1
VITE_REVERB_HOST=127.0.0.1
```

Uploaded chat attachments are stored under `storage/app/public/attachments`.

## Checks

```sh
go test ./...
npm run types:check
npm run build
```

## License

Redfluz-authored project code is licensed for hobby and other noncommercial use under [PolyForm Noncommercial 1.0.0](https://polyformproject.org/licenses/noncommercial/1.0.0). Commercial use requires separate written permission from Redfluz. Third-party dependencies retain their own licenses. See `LICENSE` for the license notice.
