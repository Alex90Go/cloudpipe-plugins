// Command slack — Slack notifier for CloudPipe.
//
// Posts a short message on job state change. Requires
// SLACK_WEBHOOK in the CloudPipe service environment.
package main

import (
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "os"
    "time"

    "cloudpipe-plugins"
)

type slackPlugin struct {
    webhook string
    channel string
}

func (s *slackPlugin) Name() string { return "slack" }

func (s *slackPlugin) Handle(e plugin.Event) error {
    if s.webhook == "" {
        return fmt.Errorf("slack: SLACK_WEBHOOK not set")
    }
    text := fmt.Sprintf(
        "%s `%s/%s` — %s <%s|open>",
        stateEmoji(e.State), e.Pipeline, e.Job, e.State, e.URL)
    body, _ := json.Marshal(map[string]string{
        "channel": s.channel,
        "text":    text,
})
   client := &http.Client{Timeout: 5 * time.Second}
    resp, err := client.Post(
        s.webhook, "application/json",
        strings.NewReader(string(body)))
    if err != nil {
        return err
    }
    defer resp.Body.Close()
    if resp.StatusCode >= 300 {
        return fmt.Errorf("slack: %s", resp.Status)
    }
    return nil
}

func stateEmoji(s string) string {
    switch s {
    case "passed":
        return "✅"
    case "failed":
        return "❌"
    default:
        return "▶️"
    }
}

func main() {
    // Standalone smoke test: plugin | slack
    if len(os.Args) > 1 && os.Args[1] == "--smoke" {
        p, _ := New(map[string]string{})
        err := p.Handle(plugin.Event{
            Pipeline: "demo", Job: "build",
            State: "passed", URL: "http://ci/job/1",
        })
        log.Print("smoke:", err)
    }
}
