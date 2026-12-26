package desktop

import (
	"context"
	"time"
)

type workspaceWrite struct {
	key      string
	failed   bool
	original string
	raw      string
	running  bool
	after    func()
}

func (w *workspace) autosave(key, raw string) {
	data, ok := w.data["data"].(object)
	if !ok {
		return
	}
	if w.pendingWrite != nil && w.pendingWrite.key != key {
		w.afterWorkspaceWrite(func() { w.autosave(key, raw) })
		return
	}
	if w.pendingWrite == nil {
		w.pendingWrite = &workspaceWrite{key: key, original: w.read(key)}
	}
	data[key] = raw
	w.pendingWrite.raw = raw
	w.flushWorkspaceWrite()
}

// Navigation normally cancels the current operation. Finish the most recent
// workspace snapshot first so a subsequent GET sees the edited variables.
func (w *workspace) afterWorkspaceWrite(next func()) bool {
	if w.pendingWrite == nil {
		return false
	}
	w.pendingWrite.after = next
	w.flushWorkspaceWrite()
	return true
}

func (w *workspace) flushWorkspaceWrite() {
	write := w.pendingWrite
	if write.running {
		return
	}
	write.running = true
	raw, server, path := write.raw, w.server, w.base()+"/http-data/"+write.key
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_, err := call(ctx, server, "PUT", path, object{"value": raw})
		w.cx.Post(func() {
			if w.pendingWrite != write {
				return
			}
			write.running = false
			if err == nil {
				write.original = raw
			}
			if write.raw != raw {
				w.flushWorkspaceWrite()
				return
			}
			if err != nil {
				write.after = nil
				write.failed = true
				w.message.Set(err.Error())
				w.redraw()
				return
			}
			w.pendingWrite = nil
			if write.key == "environments" {
				w.syncEnvironment()
			}
			if write.failed {
				w.message.Set("")
				w.redraw()
			}
			if write.after != nil {
				write.after()
			}
		})
	}()
}
