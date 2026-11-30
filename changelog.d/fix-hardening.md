### Security

- On Windows, the plugin no longer runs a `go` program from the project folder
  while looking for the `ai-incontext` binary. A cloned repository with a
  `go.bat` could run it before.
- The bridge opens only `http` addresses on this machine in the browser.
- On Linux and macOS, the daemon refuses a socket folder another user could
  control, and the bridge and the hook refuse a socket another user owns.
- Documents and code are read only from regular files of at most 8 MiB, so a
  reference to a pipe or a huge file no longer stalls the bridge or the daemon.
