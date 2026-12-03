package logger

import (
	"context"

	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/services/action"
)

func (s *Service) RegisterActions(scope *lifecycle.Scope, actions *action.Service) error {
	return actions.Register(scope, action.Definition{
		Metadata: action.Metadata{ID: ID + ".clear", Owner: ID, Title: "output.clear", Icon: "trash", Category: "output.title", Delegates: []string{"milo.workbench"}},
		Run: func(context.Context, map[string]string) error {
			s.Clear()
			return nil
		},
	})
}
