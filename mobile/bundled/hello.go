// Package bundled defines the extensions compiled into Milo for Android.
package bundled

import (
	"github.com/pavlith/milo/extensions/examples/hello-world/backend"
	"github.com/pavlith/milo/modules/extensions"
	"github.com/pavlith/milo/sdk/go/protocol"
)

func HelloWorld() extensions.Bundle {
	editor := protocol.Entry{ID: backend.ID + ".editor", Title: "Hello World", Icon: "file"}
	greet := protocol.Entry{ID: backend.ID + ".greet", Title: "Send a Hello World Greeting"}
	task := protocol.Entry{ID: backend.ID + ".start-task", Title: "Start Hello World Demo Task"}
	return extensions.Bundle{
		BundleInfo: extensions.BundleInfo{
			Description: "Send a greeting or try a cancellable task.",
			Platforms:   []string{"android-arm64", "android-amd64"},
		},
		Manifest: protocol.Manifest{
			ID: backend.ID, Name: "Hello World", Version: "0.1.0", APIVersion: protocol.Version,
			Permissions: []string{"action.register", "action.invoke", "search.register", "logger.write", "notify.publish", "task.run"},
			Contributes: protocol.Contributions{
				Editors: []protocol.Editor{{Entry: editor}},
				Actions: []protocol.Action{
					{Entry: protocol.Entry{ID: backend.ID + ".open", Title: "Open Hello World"}, Editor: editor.ID},
					{Entry: greet, AcceptsArguments: true},
					{Entry: task},
				},
				SearchProviders: []protocol.SearchProvider{{Entry: protocol.Entry{ID: backend.ID + ".search", Title: "Hello World"}}},
				HeaderActions: []protocol.HeaderAction{
					{Entry: protocol.Entry{ID: backend.ID + ".task-header", Title: task.Title}, Action: task.ID},
				},
			},
		},
		Backend: backend.Handler,
	}
}
