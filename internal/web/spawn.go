package web

import (
	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
)

var spawnLauncher spawn.Launcher = spawn.NewSystemLauncher()

type SpawnTicketReq struct {
	RecordId string `json:"id"`
	Agent    string `json:"agent"`
}

// misoapi-http: POST /ticket/spawn
// misoapi-desc: Spawn an agent on a ready ticket
func SpawnTicket(inb *miso.Inbound, req SpawnTicketReq) (spawn.Result, error) {
	return spawn.Spawn(inb.Rail(), sqlite.GetDB(), spawn.Param{
		TicketId: req.RecordId,
		Agent:    req.Agent,
	}, spawnLauncher)
}
