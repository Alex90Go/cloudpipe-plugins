// Command webhook — generic HTTP webhook for CloudPipe.
// POSTs the raw event JSON to the configured URL.
package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
    "time"

    "cloudpipe-plugins"
)

type webhookPlugin struct {
    url string
}

func (w *webhookPlugin) Name() string { return "webhook" }

func (w *webhookPlugin) Handle(e plugin.Event) error {
    b, _ := json.Marshal(e)
    resp, err := http.Post(w.url, "application/json",
        bytes.NewReader(b))
    if err != nil {
        return err
    }
    defer resp.Body.Close()
    if resp.StatusCode >= 300 {
        return fmt.Errorf("webhook: %s", resp.Status)
    }
    return nil
}

func New(cfg map[string]string) (plugin.Plugin, error) {
    if cfg["url"] == "" {
        return nil, fmt.Errorf("webhook: url required")
    }
    return &webhookPlugin{url: cfg["url"]}, nil
}

var _ = time.Second
