package bot

import "github.com/bwmarrin/discordgo"

var commands = []*discordgo.ApplicationCommand{
	{Name: "ip", Description: "Show the server's current public IP (only you see it)"},
	{Name: "domain", Description: "Show the address to join the Minecraft server"},
	{Name: "status", Description: "Show whether the Minecraft server is online"},
	{Name: "list", Description: "Show who's online on the Minecraft server"},
	{Name: "updatedns", Description: "Force-update the Cloudflare DNS record (admin)"},
	{
		Name:        "mc",
		Description: "Run a Minecraft console command via RCON (admin)",
		Options: []*discordgo.ApplicationCommandOption{{
			Type:        discordgo.ApplicationCommandOptionString,
			Name:        "command",
			Description: "Command without the leading /",
			Required:    true,
			MaxLength:   200,
		}},
	},
}
