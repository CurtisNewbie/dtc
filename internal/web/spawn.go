package web

import (
	"github.com/CurtisNewbie/ticketbox/internal/spawn"
	"github.com/curtisnewbie/miso/middleware/sqlite"
	"github.com/curtisnewbie/miso/miso"
)

var spawnLauncher spawn.Launcher = spawn.NewSystemLauncher()

type SpawnTicketReq struct {
	RecordId  string   `json:"id"`
	TicketIds []string `json:"ticketIds"`
	Agent     string   `json:"agent"`
}

// misoapi-http: POST /ticket/spawn
// misoapi-desc: Spawn an agent on one or more ready tickets
func SpawnTicket(inb *miso.Inbound, req SpawnTicketReq) (spawn.Result, error) {
	return spawn.Spawn(inb.Rail(), sqlite.GetDB(), spawn.Param{
		TicketId:  req.RecordId,
		TicketIds: req.TicketIds,
		Agent:     req.Agent,
	}, spawnLauncher)
}
