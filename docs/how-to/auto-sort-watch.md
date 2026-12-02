# How do I sort automatically while I write?

```sh
sokrat watch
```

The command stays in the foreground, waits until a list file has been unchanged for `watch.delay` and then sorts it. Press Ctrl-C to stop. It starts no background service, nothing keeps running after you close the terminal.

```
watching 1 file(s), sorting 1s after the last change; stop with Ctrl-C
l.tex: changed, sorting in 1s unless it changes again
l.tex: sorted 2 entries
stopped
```

## Which files does it watch?

The ones you name (`sokrat watch chapters/abbreviation.tex`), else `files` from the config, else every list found by scanning. The set is fixed when the command starts, so a list file created later is not picked up until you restart it.

## How do I choose the delay?

The default is 30 seconds. Set it once in `sokrat.toml`:

```toml
[watch]
delay = "2m"
poll_interval = "1s"
```

or per run with `--delay`:

```sh
sokrat watch --delay 90s
```

Every further change restarts the wait, so the delay is the pause after your last edit. Pick a value longer than the pause between two edits of the list. With autosave in your editor a short delay (a few seconds) may rewrite the file while you still type into it. `poll_interval` is how often the file times are read. A change is noticed within that interval, the default of one second is fine for everything.

## What happens when the list is broken?

A list that cannot be parsed is reported on standard error with its line, for example `l.tex: l.tex:2: unknown command \itemsep inside the list`. Nothing is written. The next change to the file triggers a new attempt. Other files keep being watched.

## Does my editor mind?

sokrat replaces the file in one rename, like most editors do on save. Editors usually reload a file that changed on disk if you have no unsaved edits, and ask otherwise. If your editor holds unsaved edits in the list, save before the delay ends.
