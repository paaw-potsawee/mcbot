package bot

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/bwmarrin/discordgo"

	"mcbot/internal/cfdns"
	"mcbot/internal/config"
	"mcbot/internal/netinfo"
	"mcbot/internal/rconx"
)

type Bot struct {
	cfg *config.Config
	dg  *discordgo.Session
	rc  *rconx.Client
	dns *cfdns.Client // nil when Cloudflare is not configured

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

func New(cfg *config.Config) (*Bot, error) {
	dg, err := discordgo.New("Bot " + cfg.DiscordToken)
	if err != nil {
		return nil, err
	}
	dg.Identify.Intents = discordgo.IntentsGuilds

	ctx, cancel := context.WithCancel(context.Background())
	b := &Bot{cfg: cfg, dg: dg, rc: rconx.New(cfg.RconAddr, cfg.RconPassword), ctx: ctx, cancel: cancel}
	if cfg.CFEnabled() {
		b.dns = cfdns.New(cfg.CFToken, cfg.CFZoneID, cfg.CFRecordName)
	}
	return b, nil
}

func (b *Bot) Start() error {
	b.dg.AddHandler(b.onInteraction)
	if err := b.dg.Open(); err != nil {
		return fmt.Errorf("open discord session: %w", err)
	}

	if _, err := b.dg.ApplicationCommandBulkOverwrite(b.dg.State.User.ID, b.cfg.GuildID, commands); err != nil {
		return fmt.Errorf("register commands: %w", err)
	}
	slog.Info("slash commands registered")

	// Sync DNS once before announcing, so the domain is valid when people read it.
	if b.dns != nil {
		b.syncDNS(false)
		b.goLoop(b.dnsLoop)
	}
	b.announce("🟡 Control bot is online. Watching the Minecraft server…")
	b.goLoop(b.watchLoop)
	return nil
}

func (b *Bot) Stop() {
	b.cancel()
	b.wg.Wait()
	b.announce("🔴 Control bot is shutting down (host stopping or restarting).")
	b.dg.Close()
}

func (b *Bot) goLoop(f func()) {
	b.wg.Add(1)
	go func() {
		defer b.wg.Done()
		f()
	}()
}

func (b *Bot) announce(msg string) {
	if b.cfg.AnnounceChannelID == "" {
		return
	}
	_, err := b.dg.ChannelMessageSendComplex(b.cfg.AnnounceChannelID, &discordgo.MessageSend{
		Content:         msg,
		AllowedMentions: &discordgo.MessageAllowedMentions{},
	})
	if err != nil {
		slog.Error("announce failed", "err", err)
	}
}

// syncDNS looks up the public IP and updates Cloudflare. It never logs the IP.
func (b *Bot) syncDNS(force bool) (changed bool, ip string, err error) {
	ctx, cancel := context.WithTimeout(b.ctx, 30*time.Second)
	defer cancel()

	ip, err = netinfo.PublicIP(ctx)
	if err != nil {
		slog.Error("public ip lookup failed", "err", err)
		return false, "", err
	}
	changed, err = b.dns.Sync(ctx, ip, force)
	if err != nil {
		slog.Error("dns sync failed", "err", err)
		return false, ip, err
	}
	if changed {
		slog.Info("dns record updated", "name", b.cfg.CFRecordName)
	}
	return changed, ip, nil
}

func (b *Bot) dnsLoop() {
	t := time.NewTicker(b.cfg.DNSInterval)
	defer t.Stop()
	for {
		select {
		case <-b.ctx.Done():
			return
		case <-t.C:
			b.syncDNS(false)
		}
	}
}

// watchLoop polls RCON and announces when Minecraft opens or closes.
func (b *Bot) watchLoop() {
	const (
		unknown = iota
		up
		down
	)
	state, fails := unknown, 0

	check := func() {
		_, err := b.rc.Exec("list")
		if err == nil {
			fails = 0
			if state != up {
				state = up
				b.announce("🟢 Minecraft server is **open**: `" + b.cfg.PublicAddress() + "`")
			}
			return
		}
		fails++
		if fails >= 2 { // tolerate one blip
			if state == up {
				b.announce("🔴 Minecraft server is **closed**.")
			}
			state = down
		}
	}

	check()
	t := time.NewTicker(20 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-b.ctx.Done():
			return
		case <-t.C:
			check()
		}
	}
}
