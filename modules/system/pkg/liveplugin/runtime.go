package liveplugin

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
	"github.com/tetratelabs/wazero/sys"
	"sync"
	"time"
)

// Request and Result cross the WASI boundary as one JSON document on stdin/stdout.
type Request struct {
	Action string          `json:"action"`
	State  json.RawMessage `json:"state"`
	Input  json.RawMessage `json:"input"`
}
type Result struct {
	Data  json.RawMessage `json:"data"`
	State json.RawMessage `json:"state,omitempty"`
	Error string          `json:"error,omitempty"`
}

const MaxState = 256 << 10

type output struct {
	bytes.Buffer
	exceeded bool
}

func (o *output) Write(p []byte) (int, error) {
	if o.Len()+len(p) > 1<<20 {
		o.exceeded = true
		return 0, errors.New("module output limit exceeded")
	}
	return o.Buffer.Write(p)
}

// Each deployed module owns one compiled program per process. Readers keep its
// runtime alive until their isolated instances finish.
var programs sync.Map // module ID -> *programSlot

type programSlot struct {
	sync.RWMutex
	version      int
	installation int64
	program      *program
}
type program struct {
	runtime wazero.Runtime
	code    wazero.CompiledModule
}

func compile(ctx context.Context, code []byte) (*program, error) {
	rt := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfig().WithMemoryLimitPages(1024).WithCloseOnContextDone(true))
	if _, err := wasi_snapshot_preview1.Instantiate(ctx, rt); err != nil {
		rt.Close(ctx)
		return nil, err
	}
	module, err := rt.CompileModule(ctx, code)
	if err != nil {
		rt.Close(ctx)
		return nil, err
	}
	return &program{rt, module}, nil
}
func deployedProgram(ctx context.Context, id string, version int, installation int64, loadCode func() ([]byte, error)) (*program, func(), error) {
	value, _ := programs.LoadOrStore(id, &programSlot{})
	slot := value.(*programSlot)
	for {
		slot.RLock()
		if slot.program != nil && slot.version == version && slot.installation == installation {
			return slot.program, slot.RUnlock, nil
		}
		slot.RUnlock()
		slot.Lock()
		if slot.program == nil || slot.version != version || slot.installation != installation {
			code, err := loadCode()
			if err != nil {
				slot.Unlock()
				return nil, nil, err
			}
			next, err := compile(ctx, code)
			if err != nil {
				slot.Unlock()
				return nil, nil, err
			}
			if slot.program != nil {
				slot.program.runtime.Close(context.Background())
			}
			slot.program = next
			slot.version = version
			slot.installation = installation
		}
		slot.Unlock()
	}
}
func retireBefore(id string, version int) {
	value, ok := programs.Load(id)
	if !ok {
		return
	}
	slot := value.(*programSlot)
	slot.Lock()
	defer slot.Unlock()
	if slot.program != nil && slot.version < version {
		slot.program.runtime.Close(context.Background())
		slot.program = nil
	}
}

var slots = make(chan struct{}, 4)

func Run(ctx context.Context, code []byte, req Request) (Result, error) {
	ctx, release, err := admit(ctx)
	if err != nil {
		return Result{}, err
	}
	defer release()
	p, err := compile(ctx, code)
	if err != nil {
		return Result{}, err
	}
	defer p.runtime.Close(context.Background())
	return p.run(ctx, req)
}

// Acquire before any database connection or row lock. One deadline covers queueing,
// database access and execution.
func admit(ctx context.Context) (context.Context, func(), error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	select {
	case slots <- struct{}{}:
		return ctx, func() { <-slots; cancel() }, nil
	case <-ctx.Done():
		cancel()
		return nil, nil, ctx.Err()
	}
}

func (p *program) run(ctx context.Context, req Request) (Result, error) {
	var out Result
	input, err := json.Marshal(req)
	if err != nil {
		return out, err
	}
	var buf output
	instance, err := p.runtime.InstantiateModule(ctx, p.code, wazero.NewModuleConfig().WithName("").WithStdin(bytes.NewReader(input)).WithStdout(&buf))
	if instance != nil {
		defer instance.Close(context.Background())
	}
	var exit *sys.ExitError
	if err != nil && !(errors.As(err, &exit) && exit.ExitCode() == 0) {
		return out, err
	}
	if buf.exceeded {
		return out, errors.New("module output limit exceeded")
	}
	if err = json.Unmarshal(buf.Bytes(), &out); err != nil {
		return out, err
	}
	if out.Error != "" {
		return out, errors.New(out.Error)
	}
	if len(out.Data) == 0 || len(out.State) > MaxState || req.Action != "write" && len(out.State) > 0 {
		return out, errors.New("invalid module response")
	}
	return out, nil
}
