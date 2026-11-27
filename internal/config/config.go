package config

import (
	"bufio"
	"errors"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	DiscordToken      string
	GuildID           string
	AnnounceChannelID string
	AdminRoleID       string
	AdminUserIDs      map[string]bool
	AllowedUserIDs    map[string]bool

	RconAddr     string
	RconPassword string

	CFToken      string
	CFZoneID     string
	CFRecordName string
	MCPort       int
	DNSInterval  time.Duration

	BlockedMCCommands map[string]bool
}

func (c *Config) CFEnabled() bool {
	return c.CFToken != "" && c.CFZoneID != "" && c.CFRecordName != ""
}

// Address players should use to join.
func (c *Config) PublicAddress() string {
	if c.MCPort == 25565 {
		return c.CFRecordName
	}
	return c.CFRecordName + ":" + strconv.Itoa(c.MCPort)
}

func Load() (*Config, error) {
	loadDotEnv(".env")

	port, err := strconv.Atoi(getenv("MC_PORT", "25565"))
	if err != nil {
		return nil, errors.New("MC_PORT must be a number")
	}
	interval, err := time.ParseDuration(getenv("DNS_INTERVAL", "5m"))
	if err != nil || interval < 30*time.Second {
		return nil, errors.New("DNS_INTERVAL must be a duration of at least 30s (e.g. 5m)")
	}

	c := &Config{
		DiscordToken:      os.Getenv("DISCORD_TOKEN"),
		GuildID:           os.Getenv("DISCORD_GUILD_ID"),
		AnnounceChannelID: os.Getenv("ANNOUNCE_CHANNEL_ID"),
		AdminRoleID:       os.Getenv("ADMIN_ROLE_ID"),
		AdminUserIDs:      set(os.Getenv("ADMIN_USER_IDS")),
		AllowedUserIDs:    set(os.Getenv("ALLOWED_USER_IDS")),
		RconAddr:          getenv("RCON_ADDR", "127.0.0.1:25575"),
		RconPassword:      os.Getenv("RCON_PASSWORD"),
		CFToken:           os.Getenv("CF_API_TOKEN"),
		CFZoneID:          os.Getenv("CF_ZONE_ID"),
		CFRecordName:      os.Getenv("CF_RECORD_NAME"),
		MCPort:            port,
		DNSInterval:       interval,
		BlockedMCCommands: set(strings.ToLower(getenv("BLOCKED_MC_COMMANDS", "stop,op,deop"))),
	}

	if c.DiscordToken == "" {
		return nil, errors.New("DISCORD_TOKEN is required")
	}
	if c.RconPassword == "" {
		return nil, errors.New("RCON_PASSWORD is required")
	}
	if c.AdminRoleID == "" && len(c.AdminUserIDs) == 0 {
		return nil, errors.New("set ADMIN_ROLE_ID or ADMIN_USER_IDS, otherwise nobody can run /mc")
	}
	return c, nil
}

func getenv(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func set(csv string) map[string]bool {
	m := map[string]bool{}
	for _, p := range strings.Split(csv, ",") {
		if p = strings.TrimSpace(p); p != "" {
			m[p] = true
		}
	}
	return m
}

// Minimal .env loader; real environment variables win.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		if os.Getenv(k) == "" {
			os.Setenv(k, v)
		}
	}
}
