### Changed

- The project is renamed from ai-contextview to ai-incontext ("questions in
  context"). The binary, the Go module (`github.com/rrgmc/ai-incontext`), the
  Claude Code plugin and marketplace, the MCP tool names, the
  `/incontext-pane` command and the socket and cache folders all use the new
  name. The environment variables are now `AI_INCONTEXT_*`; the old
  `AI_CONTEXTVIEW_*` names are no longer read.
- To upgrade, stop the old daemon (`ai-contextview serve --stop`), uninstall
  the `ai-contextview` plugin and marketplace, then install the binary and the
  plugin under the new name as the README describes. Rename any
  `AI_CONTEXTVIEW_*` variables in your settings.
