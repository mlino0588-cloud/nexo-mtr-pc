// Run on an always-on device in the target LAN, never on the sleeping PC alone.
package main

import (
	"github.com/mlino0588-cloud/nexo-mtr-pc/internal/client"
	"github.com/mlino0588-cloud/nexo-mtr-pc/internal/wire"
	"github.com/mlino0588-cloud/nexo-mtr-pc/internal/wol"
	"log"
	"os"
	"time"
)

func main() {
	c, e := client.New(os.Getenv("MTR_SERVER"), os.Getenv("MTR_RELAY_TOKEN"))
	if e != nil {
		log.Fatal(e)
	}
	if _, e = wol.Packet(os.Getenv("MTR_WOL_MAC")); e != nil {
		log.Fatal(e)
	}
	var result *wire.Result
	for {
		cmd, e := c.Poll("/relay", wire.Payload{Result: result})
		if e == nil {
			result = nil
			if cmd.ID != "" && cmd.Action == "wake" && cmd.Expires > time.Now().Unix() {
				e = wol.Send(os.Getenv("MTR_WOL_MAC"), os.Getenv("MTR_WOL_BROADCAST"))
				d := "Magic packet enviado; aguarde confirmação do agente"
				if e != nil {
					d = e.Error()
				}
				result = &wire.Result{ID: cmd.ID, OK: e == nil, Detail: d}
			}
		}
		time.Sleep(15 * time.Second)
	}
}
