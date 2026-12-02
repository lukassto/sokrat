# Why is it built this way?

Short records of the decisions that shape the tool. Each states the choice, the reason and the cost.

## Why Go?

The old tool was a Python script, which asks every LaTeX user to have a matching Python. A Go program compiles to one static binary for Linux, macOS and Windows, starts fast and needs no runtime. The installer then has one file to place and verify. The cost is a compile step for contributors.

## Why a parser and not a regular expression?

The script used one regular expression for `\acro{..}[..]{..}`. It broke on a long form with nested braces, on an entry across two lines and on comments. sokrat reads braces by depth and keeps comments with their entries. The cost is more code, which a fuzz test and table tests cover.

## Why does sokrat fail on text it does not understand?

A list sits in the middle of a thesis, next to text the tool must not damage. When something inside the environment is not an entry, a comment or whitespace, sokrat reports the line and exits with code 3 without writing. Silently dropping it would lose the author's text. The cost is that an unusual list needs a small edit or a config change first, and the [error table](../reference/file-format.md#what-does-sokrat-refuse-and-why) says which.

## Why is everything in the configuration?

Projects differ: other command names, other fold rules, a tab or four spaces. If those were constants, each difference would be a patch. With the defaults in one embedded file and a project file on top, a change is one line, and the reference lists every key. Unknown keys are rejected so a typo cannot pass. The cost is a larger configuration surface to document, which a rule in `AGENTS.md` keeps in step.

## Why does `watch` poll?

`watch` compares modification times and sizes once a second. File system notification APIs differ between operating systems, miss events on network drives and in containers, and need a dependency. Polling works the same everywhere, has no dependencies and, with a few list files, costs almost nothing. The cost is up to one poll interval of delay, which is irrelevant next to a quiet time of seconds.

## Why a quiet time instead of sorting on every save?

Editors with autosave write the file while you type. Sorting at once would move the line you are editing. Waiting until the file has stayed unchanged for `watch.delay` leaves a list that is still in progress alone. Our own write is recorded so it does not start another round.

## Why no background service?

`watch` runs in a terminal and ends with Ctrl-C. A resident service would need installation, a place to log and a way to stop it, for a tool that sorts a text file. Hooks and CI cover unattended use.

## Why three languages, and why are flag errors English?

Thesis writers work in different languages, so messages exist in English, German and Russian. They sit in a catalog that a test keeps complete. Flag parsing errors come from the Go library before the language is known, so they stay English.

## Why does `update` check only the checksum?

`update` has to work with a plain HTTPS download and no extra tool. Verifying the signed provenance needs the `gh` command, which the installer uses. The [update guide](../how-to/update-and-verify.md) says which tool gives which guarantee.
