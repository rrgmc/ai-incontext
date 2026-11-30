### Security

- The viewer needs an access key. Without it, any program on the machine,
  including other users' programs, could read the questions, specs and code the
  viewer shows, and answer Claude's questions as you. The links Claude gives
  you and the one `ai-incontext serve` prints carry the key, and the browser
  keeps it after the first visit.
- The viewer refuses to listen on, or answer, an address other than loopback,
  even when `--addr` or `AI_INCONTEXT_ADDR` names one.
- Other sites can no longer show the viewer in a frame, and a spec can no
  longer load images from the web.
