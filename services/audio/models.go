package audio

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/pavlith/milo/services/task"
)

const modelBase = "https://huggingface.co/ggerganov/whisper.cpp/resolve/5359861c739e955e79d9a303bcbc70fb988958b1/"
const maxRedirects = 5

var modelCatalog = [...]modelSpec{
	{"tiny", 77691713, "be07e048e1e599ad46341c8d2a135645097a538221678b7acdd1b1919c6e1b21"},
	{"base", 147951465, "60ed5bc3dd14eea856493d334349b405782ddcaf0028d4b5df4088345fba2efe"},
}

type modelSpec struct {
	id     string
	size   int64
	digest string
}

type ModelInfo struct {
	ID     string
	Bytes  int64
	Status string
}

type localModels struct {
	dir    string
	locks  [len(modelCatalog)]sync.Mutex
	client http.Client
}

func (m modelSpec) filename() string              { return "ggml-" + m.id + ".bin" }
func (m *localModels) path(spec modelSpec) string { return filepath.Join(m.dir, spec.filename()) }

func newLocalModels(data string) *localModels {
	m := &localModels{}
	if filepath.IsAbs(data) {
		m.dir = filepath.Join(data, "audio", "models")
	}
	m.client = http.Client{Timeout: 40 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || req.URL.User != nil || len(via) >= maxRedirects {
			return http.ErrUseLastResponse
		}
		return nil
	}}
	return m
}

func (m *localModels) lock(id string) (modelSpec, func(), error) {
	for index, spec := range modelCatalog {
		if spec.id != id {
			continue
		}
		if !m.locks[index].TryLock() {
			return modelSpec{}, nil, errBusy
		}
		return spec, m.locks[index].Unlock, nil
	}
	return modelSpec{}, nil, errInvalid
}

func (m *localModels) status(spec modelSpec) string {
	if m.dir == "" {
		return "unsupported"
	}
	info, err := os.Lstat(m.path(spec))
	switch {
	case errors.Is(err, os.ErrNotExist):
		return "missing"
	case err != nil || !info.Mode().IsRegular() || info.Size() != spec.size:
		return "invalid"
	default:
		return "installed"
	}
}

func (w *Workbench) Models(ctx context.Context) []ModelInfo {
	models := w.service.models
	result := make([]ModelInfo, 0, len(modelCatalog))
	for _, spec := range modelCatalog {
		status := models.status(spec)
		if status == "installed" {
			file, err := os.Open(models.path(spec))
			if err == nil {
				err = verifyModel(ctx, file, spec, io.Discard, nil)
				file.Close()
			}
			if err != nil {
				status = "invalid"
			}
		}
		result = append(result, ModelInfo{spec.id, spec.size, status})
	}
	return result
}

func (w *Workbench) DownloadModel(id string) error {
	s := w.service
	s.mu.Lock()
	owner := s.modelTasks
	s.mu.Unlock()
	if owner == nil || !localRuntimeSupported() || s.models.dir == "" {
		return errConfig
	}
	spec, unlock, err := s.models.lock(id)
	if err != nil {
		return err
	}
	if s.models.status(spec) != "missing" {
		unlock()
		return errInvalid
	}
	initial := 0.0
	// Acquire the model lease inside the task so cancellation before start
	// cannot leave the model locked.
	unlock()
	_, err = owner.Start(task.Options{ID: "model-" + id,
		Title: "Download Whisper " + id, TitleRU: "Загрузка модели Whisper " + id,
		Cancellable: true, Progress: &initial, NotifyOnSuccess: true,
	}, func(ctx context.Context, report task.Report) error {
		spec, release, err := s.models.lock(id)
		if err != nil {
			return err
		}
		defer release()
		if s.models.status(spec) != "missing" {
			return errInvalid
		}
		return s.models.download(ctx, spec, modelBase+spec.filename(), report)
	})
	return err
}

func (w *Workbench) RemoveModel(id string) error {
	m := w.service.models
	if m.dir == "" {
		return errConfig
	}
	spec, unlock, err := m.lock(id)
	if err != nil {
		return err
	}
	defer unlock()
	info, err := os.Lstat(m.path(spec))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil || !info.Mode().IsRegular() {
		return errInvalid
	}
	if err := os.Remove(m.path(spec)); err != nil {
		return errStorage
	}
	return nil
}

var errStorage = errors.New("audio model storage unavailable")
var errIntegrity = errors.New("audio model integrity check failed")

func (m *localModels) download(ctx context.Context, spec modelSpec, endpoint string, report task.Report) error {
	if err := os.MkdirAll(m.dir, 0700); err != nil {
		return errStorage
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return errProvider
	}
	resp, err := m.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errProvider
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return errProvider
	}
	if resp.ContentLength >= 0 && resp.ContentLength != spec.size {
		return errIntegrity
	}
	file, err := os.CreateTemp(m.dir, ".download-"+spec.id+"-")
	if err != nil {
		return errStorage
	}
	defer os.Remove(file.Name())
	defer file.Close()
	if err := verifyModel(ctx, resp.Body, spec, file, report); err != nil {
		return err
	}
	if file.Sync() != nil || file.Close() != nil {
		return errStorage
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// Link publishes the complete bytes without replacing an existing file.
	if err := os.Link(file.Name(), m.path(spec)); err != nil {
		return errStorage
	}
	return nil
}

func verifyModel(ctx context.Context, reader io.Reader, spec modelSpec, dst io.Writer, report task.Report) error {
	hash := sha256.New()
	writer := io.MultiWriter(hash, dst)
	reader = io.LimitReader(reader, spec.size+1)
	var written, checkpoint int64
	buffer := make([]byte, 128<<10)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		n, err := reader.Read(buffer)
		if _, writeErr := writer.Write(buffer[:n]); writeErr != nil {
			return errStorage
		}
		written += int64(n)
		if report != nil && written-checkpoint >= 512<<10 && written < spec.size {
			progress := float64(written) / float64(spec.size)
			if err := report(&progress); err != nil {
				return err
			}
			checkpoint = written
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return errProvider
		}
	}
	if written != spec.size || hex.EncodeToString(hash.Sum(nil)) != spec.digest {
		return errIntegrity
	}
	return nil
}

func localRuntimeSupported() bool {
	return (runtime.GOOS == "linux" || runtime.GOOS == "windows" || runtime.GOOS == "darwin") &&
		(runtime.GOARCH == "amd64" || runtime.GOARCH == "arm64")
}
