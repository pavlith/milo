package backend
import (
	"context"
	"encoding/json"
	milo "github.com/pavlith/milo/sdk/go"
	"github.com/pavlith/milo/sdk/go/local"
)
func Handler()milo.Handler{
	return local.Handler(ID,Open,local.Operations[*Store]{
		Integrations:eventIntegrations(),
		Actions:map[string]func(*Store,context.Context,map[string]string)error{
			"calendar-save":local.ActionJSON((*Store).SaveCalendar),
			"calendar-delete":local.ActionJSON((*Store).DeleteCalendar),
			"event-save":local.ActionJSON((*Store).SaveEvent),
			"event-delete":local.ActionJSON((*Store).DeleteEvent),
		},
		Data:map[string]func(*Store,context.Context,json.RawMessage)(any,error){
			"calendars":local.DataJSON((*Store).Calendars),
			"event":local.DataJSON((*Store).Event),
			"events":local.DataJSON((*Store).Events),
		},
	})
}
