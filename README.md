# OlliOlli NEX server

Replacement NEX game server for **OlliOlli** on Wii U (eShop, Roll7 / Curve Digital, 2015). It brings back the **online leaderboards** and the **Daily Grind**.

Written in Go on top of the [Pretendo Network](https://github.com/PretendoNetwork) libraries, based on Protarium's [sonic-lost-world-nex](https://github.com/Protarium-Network/sonic-lost-world-nex).

**Status: working.** Tested on real Wii U hardware and on Cemu (EUR, game update v16): login, score upload, leaderboards and Daily Grind.

## How it works

```
Wii U ──HTTPS──> account server ──(NEX token + IP:port)──> Wii U
Wii U ──UDP 60510──> authentication server (this repo)
Wii U ──UDP 60511──> secure server: leaderboards, Daily Grind (this repo)
                         └── PostgreSQL
```

**The account server is not included.** You need a working one, for example [Protarium-Network/account-server](https://github.com/Protarium-Network/account-server), and consoles that can already connect to it. Both servers share two secrets used to verify NEX tokens.

## Requirements

- A machine with a public IPv4 and **UDP ports 60510 and 60511** open.
- Docker with the Compose plugin (or Go 1.25+ and PostgreSQL 16).
- The account server's `PN_NEX_TOKEN_AES_KEY` and `PN_NEX_PASSWORD_SECRET`.
- The game **updated to v16** on the console. Without it, the Wii U shows error 105-4069 or 105-7307 at launch.

## Install with Docker

```bash
git clone https://github.com/Protarium-Network/OlliOlli.git olliolli-nex
cd olliolli-nex
cp .env.example .env   # then fill it in
docker compose up -d --build
docker compose logs -f nex
```

This starts two containers, `nex` and `postgres`, which restart on their own. Tables are created on first start. To update: `git pull && docker compose up -d --build`.

## Install on a Linux VPS (starts on boot)

```bash
git clone https://github.com/Protarium-Network/OlliOlli.git olliolli-nex
cd olliolli-nex
sudo bash deploy/linux/install.sh
```

The script installs Docker if needed, copies the server to `/opt/nex-olliolli`, creates `.env` (detects the public IP, generates passwords, asks for the two account server secrets), builds the image and enables the `nex-olliolli` systemd service. Running it again never overwrites an existing `.env`. Remember to open UDP 60510-60511 in your host's firewall.

Useful commands: `systemctl status nex-olliolli`, `cd /opt/nex-olliolli && sudo docker compose logs -f nex`.

## Account server setup

1. `PN_OLLI_NEX_TOKEN_AES_KEY` and `PN_OLLI_NEX_PASSWORD_SECRET` must match the account server's `PN_NEX_TOKEN_AES_KEY` and `PN_NEX_PASSWORD_SECRET`.
2. The account server must route OlliOlli to this server's **port 60510**. With Protarium's account server, add to `PN_GAME_SERVERS` (entries separated by `;`):

```ini
PN_GAME_SERVERS=101A5E00=203.0.113.10:60510:00050000101A5E00,00050000101A6900;101A6900=203.0.113.10:60510:00050000101A5E00,00050000101A6900
```

Then restart the account server.

## Configuration (`.env`)

| Variable | Description |
|---|---|
| `PN_OLLI_SECURE_HOST` | **Required.** Public IPv4 sent to consoles (an IP, not a hostname). |
| `OLLI_POSTGRES_PASSWORD` | **Required with Docker.** PostgreSQL password. |
| `PN_OLLI_KERBEROS_PASSWORD` | Password of the NEX system accounts. Any random value. |
| `PN_OLLI_NEX_TOKEN_AES_KEY` | **Required.** Same as the account server, 64 hex characters. |
| `PN_OLLI_NEX_PASSWORD_SECRET` | **Required.** Same as the account server, at least 64 hex characters. |
| `PN_OLLI_DAILY_OFFSET_DAYS` | Shifts the date sent to consoles, in days (see below). Default `0`. |
| `PN_OLLI_LOCAL_MODE` | `1` = isolated test mode, passwords read from `settings.json`. Default `0`. Do not use on a public server. |
| `PN_OLLI_NEX_VERSION`, `PN_OLLI_LEGACY_SIGNATURE`, `PN_OLLI_STRUCTURE_HEADER` | Transport overrides (defaults `3.6.16`, `0`, `1`). Only for troubleshooting. |

Without Docker, also set `PN_OLLI_AUTH_PORT`, `PN_OLLI_SECURE_PORT` and `PN_OLLI_POSTGRES_URI` (see `compose.yaml`).

## Daily Grind

Read from the game executable (v16):

- The game takes the date from the time the server sends at login, not from the console clock.
- The day changes at **03:00 UTC**. Day number = days since 2013-10-01.
- Level of the day = entry `day % 51` of a 51-level table (`globals/daily.go`).
- Leaderboard category = `101 + day % 7`, so categories 101-107 are reused every week. The server clears old scores from a category when its new day starts.

Nothing needs to be done daily. To pick a specific level, set `PN_OLLI_DAILY_OFFSET_DAYS`: the startup log lists the offset for each level (`13=+0 4=+1 24=+2 ...`). Restart the server, then restart the game (it only reads the time at login). Only move the offset forward: a console that has played a later day refuses an earlier one.

## Implemented protocols

| Protocol | Methods |
|---|---|
| TicketGranting | `Login`, `LoginEx`, `RequestTicket` |
| SecureConnection | `Register`, `RegisterEx`, `RequestURLs`, `ReplaceURL`, `SendReport` |
| Ranking | `UploadScore`, `UploadCommonData`, `GetRanking`, `GetCommonData`, `GetCachedTopXRanking(s)` |
| Utility | `AcquireNexUniqueID` |

Any other call is logged as `UNHANDLED` with its protocol name and raw bytes.

## Building

```bash
go test ./...
CGO_ENABLED=0 go build -o build/server .
```

GitHub Actions runs tests and builds on every push. Pushing a tag like `v1.0.0` publishes a release with Linux (amd64, arm64) and Windows binaries.

## Troubleshooting

| Symptom | Likely cause |
|---|---|
| Error 105-4069 / 105-7307 at game launch | Game not updated to v16. |
| Nothing reaches port 60510 | Ports not forwarded, firewall, outdated `PN_GAME_SERVERS`, or a VPN on the host. |
| `Checksum did not match` | Secrets differ from the account server's. |
| Login works, then fails on the secure server | Wrong `PN_OLLI_SECURE_HOST` or UDP 60511 closed. |
| Error 106-0502 or repeated `CONNECT` | Try `PN_OLLI_LEGACY_SIGNATURE=1`. |
| `LoginEx` decode error | Try `PN_OLLI_STRUCTURE_HEADER=0`. |
| `UNHANDLED` in logs | Call not implemented yet: open an issue with the log line. |

## Game constants

| | Value | Source |
|---|---|---|
| NEX access key | `60e5df12` | [kinnay's nexwiiu.json](https://kinnay.github.io/data/nexwiiu.json) |
| NEX version | 3.6.16 | nexwiiu.json |
| Game server ID EUR / USA | `101A5E00` / `101A6900` (USA is a guess, untested) | nexwiiu.json |
| Title ID EUR / USA | `00050000101A5E00` / `00050000101A6900` | [WiiUBrew](https://wiiubrew.org/wiki/Title_database) |

No Nintendo, Roll7 or Curve Digital code or assets are included.

## License

[AGPL-3.0](LICENSE), inherited from sonic-lost-world-nex and the Pretendo libraries. See [NOTICE](NOTICE). If you run a modified version publicly, you must publish its source code.
