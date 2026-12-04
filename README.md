# mcbot

Discord bot that controls a Minecraft server: runs RCON commands, shows the server address, keeps a Cloudflare DNS record in sync with your changing public IP, and announces when the server opens or closes.

## Commands

| Command         | Who                         | What it does                             |
| --------------- | --------------------------- | ---------------------------------------- |
| `/domain`       | Everyone                    | Show the address to join                 |
| `/status`       | Everyone                    | Online/offline and player count          |
| `/list`         | Everyone                    | Show who's online on the server          |
| `/ip`           | Admins + `ALLOWED_USER_IDS` | Show current public IP (only you see it) |
| `/mc <command>` | Admins                      | Run a command via RCON                   |
| `/updatedns`    | Admins                      | Force a Cloudflare DNS update            |

`stop`, `op` and `deop` are blocked from Discord by default (`BLOCKED_MC_COMMANDS`).

## Requirements

- Go 1.22+
- A Discord bot token (scopes: `bot`, `applications.commands`; permission: Send Messages)
- Minecraft server with RCON enabled, reachable from the bot
- Optional: Cloudflare API token (Edit zone DNS, one zone) for automatic DNS updates

## Setup

1. Enable RCON on the Minecraft server (the itzg Docker image enables it by default):

   ```
   enable-rcon=true
   rcon.port=25575
   rcon.password=<strong password>
   ```

   With Docker, publish it to localhost only: `"127.0.0.1:25575:25575/tcp"`.

2. Configure the bot:

   ```
   cp .env.example .env
   chmod 600 .env
   ```

   Fill in the Discord IDs, RCON password and, optionally, the Cloudflare values.
   Leave `CF_API_TOKEN` empty to disable DNS updates.

3. Build:

   ```
   go get github.com/bwmarrin/discordgo github.com/gorcon/rcon
   go mod tidy
   go build -o mcbot ./cmd/mcbot
   ```

   Cross-compile for Linux from Windows:

   ```
   $env:GOOS="linux"; $env:GOARCH="amd64"; go build -o mcbot ./cmd/mcbot
   ```

4. Run as a service:
   ```
   sudo useradd -r mcbot
   sudo mkdir -p /opt/mcbot
   sudo cp mcbot .env /opt/mcbot/
   sudo chown -R mcbot: /opt/mcbot
   sudo cp mcbot.service /etc/systemd/system/
   sudo systemctl enable --now mcbot
   ```

## Operations

```
sudo journalctl -u mcbot -f        # live logs
sudo systemctl restart mcbot       # after changing .env
sudo systemctl status mcbot
```

## Troubleshooting

| Error                                      | Cause                                                                              |
| ------------------------------------------ | ---------------------------------------------------------------------------------- |
| `connection refused` on port 25575         | RCON not enabled or port not published                                             |
| `EOF` / `connection reset` / `i/o timeout` | `RCON_ADDR` points at the game port (25565) instead of the RCON port               |
| `DNS update failed`                        | Check the Cloudflare token, zone ID and record name                                |
| Commands don't appear in Discord           | Check `DISCORD_GUILD_ID` and that the bot was invited with `applications.commands` |

## Security

- Never expose the RCON port to the internet.
- Keep `.env` out of Git and `chmod 600`.
- The DNS record must be DNS-only (grey cloud) for Minecraft traffic; the bot sets this.
- Open port 25565/tcp on your router to the server.
