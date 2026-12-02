# Messages and languages

All text that sokrat prints for people, usage lines, findings and errors, exists in English, German and Russian.

## How is the language chosen?

The first match wins:

1. `--lang en|de|ru`
2. the environment variable `SOKRAT_LANG`
3. `language` in the config file, unless it is `auto`
4. the locale: `LC_ALL`, then `LC_MESSAGES`, then `LANG`, matched by prefix (`de_DE.UTF-8` gives German)
5. English

An unknown code is an error (exit code 2).

```sh
sokrat check --lang de
```

```
abbreviation.tex:5: ungenutztes Akronym "db"
1 ungenutzt, 0 undefiniert, 0 doppelt
```

## What is not translated?

- The error text of a mistyped flag, for example `flag provided but not defined: -nope`, comes from Go's flag parser, and the usage line printed with it and by `-h` is English, because they appear before the config and the language are known.
- File names, line numbers, the words of your own list and the system error text inside a message (`no such file or directory`) stay as they are.
- Output meant for programs does not change with the language: `sokrat config` and the diff of `sort --diff`.

## How does a message reach the screen?

The code asks a catalog for a key such as `check.unused` and fills in named values. The catalogs are the files `internal/messages/en.yml`, `de.yml` and `ru.yml`, embedded in the binary. A test fails if a key or a placeholder exists in one language but not in the others, and a missing key never crashes the program: it prints `[missing message key] key`. To add a language, add its file next to the others, list its code in `internal/messages/messages.go` and extend the config check for `language`.
