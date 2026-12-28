package audio

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/pavlith/milo/core/lifecycle"
	"github.com/pavlith/milo/services/data/blob"
	"github.com/pavlith/milo/services/settings"
	"github.com/pavlith/milo/services/task"
	"github.com/zalando/go-keyring"
)

const ID = "audio"
const vault = "Milo Audio"

type Service struct {
	stream                    *stream
	models                    *localModels
	tasks                     *task.Service
	modelTasks                *task.Owner
	running                   bool
	settings                  *settings.Service
	profile                   string
	fallbackKey, fallbackBase string
	initial                   Config
	mu                        sync.Mutex
	config                    Config
	lifetime                  context.Context
	cancel                    context.CancelFunc
	clients                   [2]*http.Client
	slots                     chan struct{}
	settingsMu                sync.Mutex
}

func New(prefs *settings.Service, tasks *task.Service, profile string, files blob.Files) (*Service, error) {
	if files != nil {
		specs := make([]blob.Metadata, 0, len(modelCatalog))
		for _, model := range modelCatalog {
			specs = append(specs, model.metadata())
		}
		if err := files.Register(ID, specs...); err != nil {
			return nil, err
		}
	}
	return &Service{settings: prefs, tasks: tasks, models: newLocalModels(files), profile: profile, initial: defaults(),
		clients: [2]*http.Client{transportClient(false), transportClient(true)}, slots: make(chan struct{}, 2)}, nil
}

func (s *Service) Definition() lifecycle.Definition {
	deps := []string{settings.ID, task.ID}
	if s.models.files != nil {
		deps = append(deps, "data")
	}
	return lifecycle.Definition{ID: ID, Dependencies: deps, Start: s.start, Stop: s.stop}
}

func (s *Service) start(_ context.Context, scope *lifecycle.Scope) error {
	schema := settings.Schema{ID: configID, Category: ID, Label: "audio.title",
		Kind: settings.Text, Default: settings.Value{Text: encodeConfig(s.initial)}}
	if err := s.settings.Register(scope, ID, schema); err != nil {
		return err
	}
	owner, err := s.tasks.AttachOwner(scope, ID)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.running = true
	s.modelTasks = owner
	s.mu.Unlock()
	err = s.settings.Observe(scope, configID, func(value settings.Value) {
		var next Config
		if json.Unmarshal([]byte(value.Text), &next) != nil || !validConfig(next) {
			next = s.initial
		}
		s.setRunningConfig(next)
	})
	if err != nil {
		_ = s.stop(context.Background())
	}
	return err
}

func (s *Service) setRunningConfig(next Config) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.running {
		return
	}
	if s.cancel != nil {
		if s.config == next {
			return
		}
		s.cancel()
	}
	s.config = next
	s.lifetime, s.cancel = context.WithCancel(context.Background())
}

func (s *Service) stop(context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel != nil {
		s.cancel()
	}
	s.lifetime, s.cancel, s.running = nil, nil, false
	s.modelTasks = nil
	for _, client := range s.clients {
		client.CloseIdleConnections()
	}
	return nil
}

func (s *Service) settingsSnapshot() (Config, context.Context) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.config, s.lifetime
}

func (s *Service) operation(ctx context.Context) (Config, context.Context, func(), error) {
	c, life := s.settingsSnapshot()
	if life == nil || !c.Enabled {
		return Config{}, nil, nil, errConfig
	}
	if err := ctx.Err(); err != nil {
		return Config{}, nil, nil, err
	}
	select {
	case s.slots <- struct{}{}:
	default:
		return Config{}, nil, nil, errBusy
	}
	op, cancel := combine(ctx, life)
	return c, op, func() { cancel(); <-s.slots }, nil
}

func combine(caller, life context.Context) (context.Context, func()) {
	ctx, cancel := context.WithCancel(caller)
	stop := context.AfterFunc(life, cancel)
	if life.Err() != nil {
		cancel()
	}
	return ctx, func() { stop(); cancel() }
}

func (s *Service) credentialID(base string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(s.profile+"\x00"+base)))
}

func (s *Service) key(base string, local bool) (string, error) {
	if s.fallbackBase == base && s.fallbackKey != "" {
		return s.fallbackKey, nil
	}
	key, err := keyring.Get(vault, s.credentialID(base))
	if err != nil {
		if local {
			return "", nil
		}
		if errors.Is(err, keyring.ErrNotFound) {
			return "", errConfig
		}
		return "", errVault
	}
	if key == "" && !local {
		return "", errConfig
	}
	return key, nil
}

var errVault = errors.New("audio credential store unavailable")

func resolve(c Config, id string) (string, bool, bool) {
	p := registry.find(id)
	if p.ID == "" {
		return "", false, false
	}
	if p.base != "" {
		return p.base, false, true
	}
	return validateEndpoint(c.Endpoint)
}

func (s *Service) compatible(c Config, id string) (*compatibleProvider, error) {
	base, local, ok := resolve(c, id)
	if !ok {
		return nil, errConfig
	}
	key, err := s.key(base, local)
	if err != nil {
		return nil, err
	}
	client := s.clients[0]
	if local {
		client = s.clients[1]
	}
	return &compatibleProvider{base: base, key: key, client: client, transcriptionModel: c.STTModel,
		speechModel: c.TTSModel, voice: c.Voice, language: c.Language}, nil
}

func (s *Service) useEnvironment(endpoint, key string) {
	s.fallbackBase, _, _ = validateEndpoint(endpoint)
	s.fallbackKey = strings.TrimSpace(key)
}
