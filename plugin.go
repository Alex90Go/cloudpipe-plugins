// Package plugin — the CloudPipe plugin contract.
//
// A plugin receives job events (state changes, artifacts)
// and can emit side effects (chat messages, webhooks).
// Plugins are loaded by name from a directory; a missing
// or failing plugin must never fail the pipeline.
package plugin

import (
    "fmt"
    "os"
    "path/filepath"
    "sort"
)

// Event is what CloudPipe hands to a plugin.
type Event struct {
    Pipeline string `json:"pipeline"`
    Job      string `json:"job"`
    State    string `json:"state"` // started | passed | failed
    URL      string `json:"url"`
}

// Plugin is the interface every CloudPipe plugin implements.
type Plugin interface {
    // Name returns the name used in pipeline YAML.
    Name() string
    // Handle processes one event. Return nil or an error
    // (logged by CloudPipe, job state unaffected).
    Handle(e Event) error
}

// Factory constructs a plugin from its config block.
type Factory func(cfg map[string]string) (Plugin, error)

var registry = map[string]Factory{}

// Register adds a plugin type (called from init).
func Register(name string, f Factory) {
    registry[name] = f
}

// LoadDir builds all plugins found in dir.
func LoadDir(dir string) (map[string]Plugin, error) {
    entries, err := os.ReadDir(dir)
    if err != nil {
        return nil, fmt.Errorf("load %s: %w", dir, err)
    }
    out := map[string]Plugin{}
    for _, e := range entries {
        if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
            continue
        }
        // 2018: config files were <name>.json next to the
        // registry; env-based config came in 2019.
        name := e.Name()[:len(e.Name())-len(".json")]
        f, ok := registry[name]
        if !ok {
            continue
        }
        p, err := f(map[string]string{})
        if err != nil {
            return nil, fmt.Errorf("%s: %w", name, err)
        }
        out[p.Name()] = p
    }
    var names []string
    for n := range out {
        names = append(names, n)
    }
    sort.Strings(names)
    return out, nil
}
