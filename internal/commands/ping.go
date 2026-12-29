package commands

import (
	"strconv"

	"github.com/the-sanctuary/waddles/pkg/cmd"
	"github.com/the-sanctuary/waddles/pkg/util"
)

var ping *cmd.Command = &cmd.Command{
	Name:        "ping",
	Aliases:     *&[]string{"pong"},
	Description: "This pongs your ping(pong)!",
	Usage:       "ping [n]",
	Handler: func(c *cmd.Context) {
		c.ReplyString("Pong!")
	},
	SubCommands: []*cmd.Command{pingCount},
}

var pingCount = &cmd.Command{
	Name:        "count",
	Implicit:    true,
	Description: "how many times to reply with pong",
	Usage:       "count <num>",
	Handler: func(c *cmd.Context) {
		if len(c.Args) == 0 {
			c.ReplyHelp()
			return
		}
		n, err := strconv.Atoi(c.Args[0])
		if err != nil {
			c.ReplyString("The argument to ping must be an integer")
			return
		}

		// Check the limit before taking the absolute value of a signed count.
		if n > 5 || n < -5 {
			if c.Message.Author.ID == "90968241710563328" {
				c.ReplyString("Bad boy Tim! That's too many pongs!!")
			} else {
				c.ReplyString("That's too many!")
			}
			return
		}

		n = util.AbsInt(n)
		for i := 0; i < n; i++ {
			c.ReplyString("Pong!")
		}
	},
}
