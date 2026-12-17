package main
import (
	"context"
	"fmt"
	"os"
	"github.com/pavlith/milo/plugins/calendar/backend"
	milo "github.com/pavlith/milo/sdk/go"
)
func main(){
	if err:=milo.Serve(context.Background(),backend.Handler());err!=nil{
		fmt.Fprintln(os.Stderr,"Calendar plugin transport failed")
		os.Exit(1)
	}
}
