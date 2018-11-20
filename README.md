cloudpipe-plugins
==================

Go plugins for CloudPipe (CI/CD). A plugin is a small
binary that implements the `plugin.Plugin` interface;
CloudPipe loads it at job start.

Layout
------
    plugin.go            interface + registry
    plugins/slack/       notify Slack on job state
    plugins/webhook/     generic HTTP webhook

Build a plugin
--------------

    go build -o out/slack ./plugins/slack

Put the binary on the CloudPipe host in
/opt/cloudpipe/plugins/ and reference it from the
pipeline YAML:

    jobs:
      - build
    notify:
      slack:
        channel: "#deploys"
