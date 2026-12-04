package main

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
)

// watch reloads the store whenever the content directory changes, debounced so
// that a burst of scp writes triggers a single rebuild.
func watch(dir string, store *Store) {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		log.Printf("watcher disabled: %v", err)
		return
	}
	defer w.Close()

	addTree(w, dir)

	var timer *time.Timer
	debounce := func() {
		if timer != nil {
			timer.Stop()
		}
		timer = time.AfterFunc(400*time.Millisecond, func() {
			if err := store.Reload(); err != nil {
				log.Printf("reload: %v", err)
			}
		})
	}

	for {
		select {
		case ev, ok := <-w.Events:
			if !ok {
				return
			}
			// Keep watching newly created sub-directories.
			if ev.Op&fsnotify.Create != 0 {
				if fi, err := os.Stat(ev.Name); err == nil && fi.IsDir() {
					addTree(w, ev.Name)
				}
			}
			if strings.HasSuffix(strings.ToLower(ev.Name), ".md") ||
				ev.Op&(fsnotify.Create|fsnotify.Remove|fsnotify.Rename) != 0 {
				debounce()
			}
		case err, ok := <-w.Errors:
			if !ok {
				return
			}
			log.Printf("watch error: %v", err)
		}
	}
}

func addTree(w *fsnotify.Watcher, root string) {
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			_ = w.Add(path)
		}
		return nil
	})
}
