package rconx

import (
	"time"

	"github.com/gorcon/rcon"
)

type Client struct {
	addr string
	pass string
}

func New(addr, pass string) *Client { return &Client{addr: addr, pass: pass} }

// Exec opens a fresh connection per command; RCON connections drop when the
// Minecraft server restarts, so reconnecting each time is more reliable.
func (c *Client) Exec(cmd string) (string, error) {
	conn, err := rcon.Dial(c.addr, c.pass,
		rcon.SetDialTimeout(5*time.Second),
		rcon.SetDeadline(10*time.Second))
	if err != nil {
		return "", err
	}
	defer conn.Close()
	return conn.Execute(cmd)
}
