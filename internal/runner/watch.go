package runner

import (
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
)

// Debounce is how long the watcher waits for writes to settle. Editors often
// save via several events (write temp file, rename, chmod).
const Debounce = 250 * time.Millisecond

// Watcher reports changes to Go sources and input files in one directory.
type Watcher struct {
	C  <-chan string // name of the last changed file in each burst
	fw *fsnotify.Watcher
}

// Watch starts watching dir. Close the Watcher when done.
func Watch(dir string) (*Watcher, error) {
	fw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	if err := fw.Add(dir); err != nil {
		fw.Close()
		return nil, err
	}
	c := make(chan string, 1)
	w := &Watcher{C: c, fw: fw}
	go w.loop(c)
	return w, nil
}

func (w *Watcher) loop(c chan<- string) {
	defer close(c)
	var (
		timer   *time.Timer
		fire    <-chan time.Time
		changed string
	)
	for {
		select {
		case e, ok := <-w.fw.Events:
			if !ok {
				return
			}
			if !relevant(e) {
				continue
			}
			changed = filepath.Base(e.Name)
			if timer == nil {
				timer = time.NewTimer(Debounce)
			} else {
				timer.Reset(Debounce)
			}
			fire = timer.C
		case <-fire:
			fire = nil
			select {
			case c <- changed:
			default: // a change is already pending; one rerun covers both
			}
		case _, ok := <-w.fw.Errors:
			if !ok {
				return
			}
		}
	}
}

func relevant(e fsnotify.Event) bool {
	if !e.Has(fsnotify.Write) && !e.Has(fsnotify.Create) && !e.Has(fsnotify.Rename) {
		return false
	}
	name := filepath.Base(e.Name)
	if strings.HasPrefix(name, ".") {
		return false
	}
	return strings.HasSuffix(name, ".go") || (strings.HasPrefix(name, "input") && strings.HasSuffix(name, ".txt"))
}

// Close stops watching; C is closed shortly after.
func (w *Watcher) Close() error { return w.fw.Close() }
