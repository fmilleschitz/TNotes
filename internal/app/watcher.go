package app

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

// FileChangeEvent is emitted to the frontend when a file inside the workspace changes on disk.
type FileChangeEvent struct {
	Path string `json:"path"`
	Op   string `json:"op"`
}

type workspaceWatcher struct {
	root          string
	watcher       *fsnotify.Watcher
	onTreeChanged func()
	onFileChanged func(FileChangeEvent)

	done      chan struct{}
	closeOnce sync.Once
	wg        sync.WaitGroup
}

func newWorkspaceWatcher(
	root string,
	onTreeChanged func(),
	onFileChanged func(FileChangeEvent),
) (*workspaceWatcher, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	ww := &workspaceWatcher{
		root:          absRoot,
		watcher:       w,
		onTreeChanged: onTreeChanged,
		onFileChanged: onFileChanged,
		done:          make(chan struct{}),
	}

	if err := ww.addDirRecursive(absRoot); err != nil {
		_ = w.Close()
		return nil, err
	}

	ww.wg.Add(1)
	go ww.loop()
	return ww, nil
}

func (ww *workspaceWatcher) addDirRecursive(base string) error {
	return filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !d.IsDir() {
			return nil
		}
		if path != base && isIgnoredDir(d.Name()) {
			return filepath.SkipDir
		}
		_ = ww.watcher.Add(path)
		return nil
	})
}

func (ww *workspaceWatcher) shouldIgnorePath(absPath string) bool {
	rel, err := filepath.Rel(ww.root, absPath)
	if err != nil || strings.HasPrefix(rel, "..") {
		return true
	}
	parts := strings.Split(filepath.ToSlash(rel), "/")
	for _, part := range parts {
		if isIgnoredDir(part) {
			return true
		}
	}
	return false
}

func (ww *workspaceWatcher) loop() {
	defer ww.wg.Done()

	const treeDebounce = 150 * time.Millisecond
	const fileDebounce = 120 * time.Millisecond

	var (
		mu          sync.Mutex
		treeTimer   *time.Timer
		fileTimers  = make(map[string]*time.Timer)
		pendingOps  = make(map[string]string)
	)

	triggerTree := func() {
		mu.Lock()
		defer mu.Unlock()
		if treeTimer != nil {
			treeTimer.Stop()
		}
		treeTimer = time.AfterFunc(treeDebounce, func() {
			select {
			case <-ww.done:
				return
			default:
				if ww.onTreeChanged != nil {
					ww.onTreeChanged()
				}
			}
		})
	}

	triggerFile := func(relPath, op string) {
		mu.Lock()
		defer mu.Unlock()
		pendingOps[relPath] = op
		if t, ok := fileTimers[relPath]; ok {
			t.Stop()
		}
		fileTimers[relPath] = time.AfterFunc(fileDebounce, func() {
			mu.Lock()
			finalOp := pendingOps[relPath]
			delete(pendingOps, relPath)
			delete(fileTimers, relPath)
			mu.Unlock()

			select {
			case <-ww.done:
				return
			default:
				if ww.onFileChanged != nil {
					ww.onFileChanged(FileChangeEvent{Path: relPath, Op: finalOp})
				}
			}
		})
	}

	cleanupTimers := func() {
		mu.Lock()
		defer mu.Unlock()
		if treeTimer != nil {
			treeTimer.Stop()
		}
		for _, t := range fileTimers {
			t.Stop()
		}
	}
	defer cleanupTimers()

	for {
		select {
		case <-ww.done:
			return
		case event, ok := <-ww.watcher.Events:
			if !ok {
				return
			}
			if ww.shouldIgnorePath(event.Name) {
				continue
			}

			// Watch newly created subdirectories automatically.
			if event.Has(fsnotify.Create) {
				if info, err := os.Stat(event.Name); err == nil && info.IsDir() {
					_ = ww.addDirRecursive(event.Name)
				}
			}

			relPath, err := toSlashRel(ww.root, event.Name)
			if err != nil {
				continue
			}

			if event.Has(fsnotify.Create) || event.Has(fsnotify.Remove) || event.Has(fsnotify.Rename) {
				triggerTree()
			}
			if event.Has(fsnotify.Write) {
				triggerFile(relPath, "write")
			} else if event.Has(fsnotify.Create) {
				triggerFile(relPath, "create")
			} else if event.Has(fsnotify.Remove) {
				triggerFile(relPath, "remove")
			} else if event.Has(fsnotify.Rename) {
				triggerFile(relPath, "rename")
			}

		case _, ok := <-ww.watcher.Errors:
			if !ok {
				return
			}
		}
	}
}

func (ww *workspaceWatcher) Close() error {
	var closeErr error
	ww.closeOnce.Do(func() {
		close(ww.done)
		closeErr = ww.watcher.Close()
		ww.wg.Wait()
	})
	return closeErr
}
