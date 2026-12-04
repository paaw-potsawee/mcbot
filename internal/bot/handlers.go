package bot

import (
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"

	"mcbot/internal/netinfo"
)

var noMentions = &discordgo.MessageAllowedMentions{}

func (b *Bot) onInteraction(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Type != discordgo.InteractionApplicationCommand {
		return
	}
	data := i.ApplicationCommandData()
	switch data.Name {
	case "domain":
		b.cmdDomain(s, i)
	case "ip":
		b.cmdIP(s, i)
	case "status":
		b.cmdStatus(s, i)
	case "list":
		b.cmdList(s, i)
	case "mc":
		b.cmdMC(s, i, data)
	case "updatedns":
		b.cmdUpdateDNS(s, i)
	}
}

// ---- auth ----

func userID(i *discordgo.InteractionCreate) string {
	if i.Member != nil && i.Member.User != nil {
		return i.Member.User.ID
	}
	return ""
}

func (b *Bot) isAdmin(i *discordgo.InteractionCreate) bool {
	if i.Member == nil {
		return false
	}
	if b.cfg.AdminUserIDs[userID(i)] {
		return true
	}
	if b.cfg.AdminRoleID != "" {
		for _, r := range i.Member.Roles {
			if r == b.cfg.AdminRoleID {
				return true
			}
		}
	}
	return false
}

func (b *Bot) isAllowed(i *discordgo.InteractionCreate) bool {
	return b.isAdmin(i) || b.cfg.AllowedUserIDs[userID(i)]
}

// ---- reply helpers ----

func (b *Bot) respond(s *discordgo.Session, i *discordgo.InteractionCreate, msg string, ephemeral bool) {
	var flags discordgo.MessageFlags
	if ephemeral {
		flags = discordgo.MessageFlagsEphemeral
	}
	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Content: msg, Flags: flags, AllowedMentions: noMentions},
	})
	if err != nil {
		slog.Error("respond failed", "err", err)
	}
}

func (b *Bot) deferReply(s *discordgo.Session, i *discordgo.InteractionCreate, ephemeral bool) error {
	var flags discordgo.MessageFlags
	if ephemeral {
		flags = discordgo.MessageFlagsEphemeral
	}
	return s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Flags: flags},
	})
}

func (b *Bot) edit(s *discordgo.Session, i *discordgo.InteractionCreate, msg string) {
	_, err := s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
		Content:         &msg,
		AllowedMentions: noMentions,
	})
	if err != nil {
		slog.Error("edit response failed", "err", err)
	}
}

// ---- commands ----

func (b *Bot) cmdDomain(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if b.cfg.CFRecordName == "" {
		b.respond(s, i, "No domain configured.", true)
		return
	}
	b.respond(s, i, "Join with: `"+b.cfg.PublicAddress()+"`", false)
}

func (b *Bot) cmdIP(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if !b.isAllowed(i) {
		b.respond(s, i, "⛔ You don't have permission to use this command.", true)
		return
	}
	if err := b.deferReply(s, i, true); err != nil {
		slog.Error("defer failed", "err", err)
		return
	}
	ctx, cancel := context.WithTimeout(b.ctx, 15*time.Second)
	defer cancel()
	ip, err := netinfo.PublicIP(ctx)
	if err != nil {
		b.edit(s, i, "❌ Could not get the public IP: "+err.Error())
		return
	}
	b.edit(s, i, "Current public IP: `"+ip+"`")
}

var playersRe = regexp.MustCompile(`There are (\d+) of a max of (\d+) players online`)

func (b *Bot) cmdStatus(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if err := b.deferReply(s, i, false); err != nil {
		slog.Error("defer failed", "err", err)
		return
	}
	out, err := b.rc.Exec("list")
	if err != nil {
		b.edit(s, i, "🔴 Minecraft server is **offline** (RCON unreachable).")
		return
	}
	out = clean(out)
	if m := playersRe.FindStringSubmatch(out); m != nil {
		b.edit(s, i, fmt.Sprintf("🟢 Minecraft server is **online**: %s/%s players.", m[1], m[2]))
		return
	}
	b.edit(s, i, "🟢 Minecraft server is **online**.\n```\n"+truncate(out, 1800)+"\n```")
}

func (b *Bot) cmdList(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if err := b.deferReply(s, i, false); err != nil {
		slog.Error("defer failed", "err", err)
		return
	}
	out, err := b.rc.Exec("list")
	if err != nil {
		b.edit(s, i, "🔴 Minecraft server is **offline** (RCON unreachable).")
		return
	}
	out = clean(out)
	m := playersRe.FindStringSubmatch(out)
	if m == nil {
		b.edit(s, i, "🟢 Minecraft server is **online**.\n```\n"+truncate(out, 1800)+"\n```")
		return
	}
	names := ""
	if idx := strings.Index(out, ":"); idx != -1 {
		names = strings.TrimSpace(out[idx+1:])
	}
	if m[1] == "0" || names == "" {
		b.edit(s, i, fmt.Sprintf("🟢 Minecraft server is **online** — nobody is on right now. (%s/%s)", m[1], m[2]))
		return
	}
	b.edit(s, i, fmt.Sprintf("🟢 **%s/%s online:** %s", m[1], m[2], truncate(names, 1700)))
}

func (b *Bot) cmdMC(s *discordgo.Session, i *discordgo.InteractionCreate, data discordgo.ApplicationCommandInteractionData) {
	if !b.isAdmin(i) {
		b.respond(s, i, "⛔ Admins only.", true)
		return
	}
	if len(data.Options) == 0 {
		b.respond(s, i, "Missing command.", true)
		return
	}
	cmd := strings.TrimPrefix(strings.TrimSpace(data.Options[0].StringValue()), "/")
	if cmd == "" || len(cmd) > 200 || strings.ContainsAny(cmd, "\r\n") {
		b.respond(s, i, "Invalid command.", true)
		return
	}
	first := strings.ToLower(strings.Fields(cmd)[0])
	if b.cfg.BlockedMCCommands[first] {
		slog.Warn("blocked mc command", "user", userID(i), "cmd", first)
		b.respond(s, i, "⛔ `"+first+"` is blocked from Discord.", true)
		return
	}

	if err := b.deferReply(s, i, false); err != nil {
		slog.Error("defer failed", "err", err)
		return
	}
	slog.Info("mc command", "user", userID(i), "cmd", cmd)

	out, err := b.rc.Exec(cmd)
	if err != nil {
		b.edit(s, i, "❌ RCON error: "+err.Error())
		return
	}
	out = clean(out)
	if out == "" {
		out = "(no output)"
	}
	b.edit(s, i, "`/"+cmd+"`\n```\n"+truncate(out, 1700)+"\n```")
}

func (b *Bot) cmdUpdateDNS(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if !b.isAdmin(i) {
		b.respond(s, i, "⛔ Admins only.", true)
		return
	}
	if b.dns == nil {
		b.respond(s, i, "Cloudflare is not configured.", true)
		return
	}
	if err := b.deferReply(s, i, true); err != nil {
		slog.Error("defer failed", "err", err)
		return
	}
	changed, ip, err := b.syncDNS(true)
	switch {
	case err != nil:
		b.edit(s, i, "❌ DNS update failed: "+err.Error())
	case changed:
		b.edit(s, i, "✅ `"+b.cfg.CFRecordName+"` updated to `"+ip+"`.")
	default:
		b.edit(s, i, "✅ `"+b.cfg.CFRecordName+"` already points to `"+ip+"`.")
	}
}
