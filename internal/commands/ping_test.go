package commands

import (
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bwmarrin/discordgo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/the-sanctuary/waddles/pkg/cfg"
	"github.com/the-sanctuary/waddles/pkg/cmd"
	"github.com/the-sanctuary/waddles/pkg/db"
	"github.com/the-sanctuary/waddles/pkg/permissions"
	"github.com/the-sanctuary/waddles/pkg/util"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type pingTransport struct {
	role    string
	replies []string
}

func (p *pingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	body := "{}"
	if req.Method == http.MethodGet {
		body = `{"user":{"id":"user"},"roles":["` + p.role + `"]}`
	} else {
		defer req.Body.Close()
		var msg discordgo.MessageSend
		if err := json.NewDecoder(req.Body).Decode(&msg); err != nil {
			return nil, err
		}
		p.replies = append(p.replies, msg.Content)
	}
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
}

func TestPingRouter(t *testing.T) {
	util.SetupLogging()
	const config = `
[[sets]]
name = "basic"
description = "plain ping"
nodes = ["ping"]
[[sets]]
name = "counted"
description = "legacy count permission"
nodes = ["ping.count"]
[[groups]]
name = "basic"
description = "ping only"
role = "basic"
sets = ["basic"]
[[groups]]
name = "counted"
description = "count only"
role = "counted"
sets = ["counted"]
`
	path := filepath.Join(t.TempDir(), "permissions.toml")
	require.NoError(t, os.WriteFile(path, []byte(config), 0600))
	perms := permissions.BuildPermissionSystem(path)
	// The router records activity after dispatch. Never open a database connection.
	dry, err := gorm.Open(postgres.New(postgres.Config{Conn: &sql.DB{}}), &gorm.Config{DryRun: true, DisableAutomaticPing: true, SkipDefaultTransaction: true})
	require.NoError(t, err)
	old := db.Instance
	db.Instance = &db.WadlDB{DB: dry}
	t.Cleanup(func() { db.Instance = old })
	conf := &cfg.Config{}
	conf.Wadl.Prefix = "!"
	conf.Wadl.GuildID = "guild"
	router := cmd.BuildRouter(db.Instance, &perms, conf)
	router.RegisterCommands([]*cmd.Command{ping})
	router.SetupPermissions()
	assert.Equal(t, "ping [n]", ping.Usage)
	denied := []string{"You don't have the required permission node `ping.count` for this cmd."}
	tooMany := []string{"That's too many!"}
	for _, tc := range []struct {
		role, command string
		want          []string
	}{
		{"basic", "ping", []string{"Pong!"}},
		{"basic", "pong", []string{"Pong!"}},
		{"basic", "ping  ", []string{"Pong!"}},
		{"basic", "pong ", []string{"Pong!"}},
		{"basic", "ping  3", denied},
		{"basic", "ping  count  2", denied},
		{"counted", "ping  3", []string{"Pong!", "Pong!", "Pong!"}},
		{"counted", "ping  count  2", []string{"Pong!", "Pong!"}},
		{"basic", "ping 3", denied},
		{"basic", "pong -2", denied},
		{"basic", "ping count 2", denied},
		{"counted", "ping count 2", []string{"Pong!", "Pong!"}},
		{"counted", "ping", []string{"You don't have the required permission node `ping` for this cmd."}},
		{"counted", "ping 3", []string{"Pong!", "Pong!", "Pong!"}},
		{"counted", "pong -2", []string{"Pong!", "Pong!"}},
		{"counted", "ping 5", []string{"Pong!", "Pong!", "Pong!", "Pong!", "Pong!"}},
		{"counted", "ping 6", tooMany},
		{"counted", "pong -6", tooMany},
		{"counted", "pong count 6", tooMany},
		{"counted", "ping 0", nil},
		{"counted", "ping invalid", []string{"The argument to ping must be an integer"}},
	} {
		t.Run(tc.role+"/"+tc.command, func(t *testing.T) {
			session, err := discordgo.New()
			require.NoError(t, err)
			session.State.User = &discordgo.User{ID: "bot"}
			transport := &pingTransport{role: tc.role}
			session.Client.Transport = transport
			router.Handler()(session, &discordgo.MessageCreate{Message: &discordgo.Message{Author: &discordgo.User{ID: "user"}, Content: "!" + tc.command, ChannelID: "channel"}})
			assert.Equal(t, tc.want, transport.replies)
		})
	}
}
