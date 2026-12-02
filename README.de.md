<p align="center">
  <img src="assets/logo.svg" alt="sokrat" width="380">
</p>

<p align="center"><b>Sortiert und prüft die Akronymliste deiner LaTeX-Arbeit.</b></p>

<p align="center">
  <a href="README.md">English</a> · Deutsch · <a href="README.ru.md">Русский</a>
</p>

<p align="center">
  <a href="https://github.com/lukassto/latex-acronym-automatic-sorter-test/actions/workflows/ci.yml"><img src="https://github.com/lukassto/latex-acronym-automatic-sorter-test/actions/workflows/ci.yml/badge.svg" alt="ci"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache--2.0-0F766E" alt="License: Apache-2.0"></a>
  <a href="https://github.com/lukassto/latex-acronym-automatic-sorter-test/releases"><img src="https://img.shields.io/github/v/release/lukassto/latex-acronym-automatic-sorter-test?include_prereleases&color=868DA6" alt="release"></a>
</p>

sokrat hält das Abkürzungsverzeichnis einer LaTeX-Arbeit in Ordnung. Es sortiert die `\acro`-Einträge des Pakets `acronym`, setzt das Breitenargument der Umgebung, fügt neue Einträge an der richtigen Stelle ein und prüft das ganze Projekt auf Abkürzungen, die definiert aber nie benutzt oder benutzt aber nie definiert sind. Es ist eine einzelne statische Binary ohne Laufzeitumgebung, und jede Regel kommt aus einer Konfigurationsdatei.

Der Name kommt vom russischen Wort für Abkürzung, *сокращение*.

## Warum es das gibt

Das Paket `acronym` druckt die Liste in der Reihenfolge, in der du sie geschrieben hast. Sie von Hand alphabetisch zu halten ist mühsam, und ein vergessener oder veralteter Eintrag fällt erst im fertigen PDF auf. sokrat sortiert bei jedem Speichern oder Commit, und die Prüfung lässt einen CI-Job fehlschlagen, sobald Liste und Text auseinanderlaufen.

<p align="center">
  <img src="assets/demo.svg" alt="Animiertes Terminal: sokrat sort --check meldet eine unsortierte Liste, sokrat sort korrigiert sie, sokrat check findet nichts Ungenutztes oder Undefiniertes." width="760">
</p>

## Was es macht

<p align="center">
  <img src="assets/before-after.svg" alt="Eine LaTeX-Akronymliste vor und nach sokrat sort: alphabetisch, Ö als O einsortiert, Breitenargument auf die längste Kurzform gesetzt." width="880">
</p>

Die Liste wird nach der Kurzform sortiert, ohne Beachtung der Groß- und Kleinschreibung. Umlaute und andere Akzentbuchstaben sortieren neben ihrem Grundbuchstaben, `ÖPNV` steht also bei den `O`-Einträgen, und das kyrillische `Ё` sortiert bei `Е`. Die Ersetzungstabelle gehört zur Konfiguration und lässt sich ändern. Kommentare, Leerzeilen und alles außerhalb der Umgebung bleiben unverändert.

## Installation

Skript herunterladen, lesen, dann ausführen. Nichts wird in eine Shell gepipet.

```sh
curl -fsSLO https://github.com/lukassto/latex-acronym-automatic-sorter-test/releases/latest/download/install.sh
less install.sh
sh install.sh
```

Das Skript prüft SHA-256 und die signierte Build-Herkunft des Archivs (dafür braucht es die GitHub CLI `gh`), installiert eine Datei, `~/.local/bin/sokrat`, und ändert sonst nichts. Es nutzt nie `sudo` und ändert keine Shell-Dateien.

Mit Go: `go install github.com/lukassto/latex-acronym-automatic-sorter-test/cmd/sokrat@latest`.

## Schnellstart

```sh
sokrat init --file chapters/abbreviation.tex # sokrat auf die .tex-Datei mit deiner Liste zeigen (wird angelegt, falls sie fehlt)
sokrat sort                                  # die in der Konfiguration genannten Dateien sortieren
sokrat add eu EU "Europäische Union"         # einen Eintrag an die richtige Stelle setzen
sokrat sort --check                          # Exit 1, wenn eine Datei nicht sortiert ist (CI, pre-commit)
sokrat check                                 # ungenutzte und undefinierte Abkürzungen im Projekt
```

`sokrat init` schreibt eine `.sokrat.toml` neben deine `main.tex`, die die Listendatei nennt. Ohne `--file` fragt es nach dem Pfad oder schlägt die gefundene Liste vor. Siehe [Getting started](docs/tutorials/getting-started.md) (englisch).

## Befehle

| Befehl | Wirkung |
| --- | --- |
| `sokrat init [--file PFAD]` | Das Projekt einrichten: die Listendatei bei Bedarf anlegen und eine `.sokrat.toml` schreiben, die sie nennt. |
| `sokrat sort [Dateien...]` | Einträge sortieren und Breitenargument setzen. `--check` meldet nur, `--diff` zeigt die Änderung. |
| `sokrat add <key> <kurz> <lang>` | Einen Eintrag hinzufügen und die Liste sortiert halten. `--file` wählt die Datei. |
| `sokrat check [--root DIR]` | Abkürzungen melden, die definiert aber ungenutzt oder benutzt aber undefiniert sind. |
| `sokrat watch [--delay 30s]` | Eine Liste automatisch sortieren, sobald sie sich nicht mehr ändert. |
| `sokrat doctor` | Die Einrichtung prüfen: Config, Sprache, Version und jede Akronymliste. |
| `sokrat update [--check]` | Auf das neueste Release aktualisieren, nach Prüfung der SHA-256. |
| `sokrat config` | Die wirksame Konfiguration ausgeben. |
| `sokrat version` | Die Version ausgeben. |

Globale Optionen sind `--config DATEI` und `--lang en|de|ru`. Die Umgebungsvariablen `SOKRAT_CONFIG` und `SOKRAT_LANG` tun dasselbe. Meldungen gibt es auf Englisch, Deutsch und Russisch. Die Exit-Codes stehen in [docs/reference/exit-codes.md](docs/reference/exit-codes.md). KI-Coding-Agenten finden eine kurze Anleitung in [docs/agents/README.md](docs/agents/README.md) (englisch) und einen Index für Sprachmodelle in [llms.txt](llms.txt).

## Konfiguration

sokrat sucht `.sokrat.toml` oder `sokrat.toml` ab dem aktuellen Verzeichnis aufwärts. Die Standardwerte sind eingebaut, die Datei nennt also nur Abweichungen.

```toml
language = "auto"         # "auto", "en", "de" or "ru"
files = ["chapters/abbreviation.tex"]

[scan]
include = ["**/*.tex"]
exclude = ["build/**"]

[sort]
by = "short"              # "short" or "key"
case_sensitive = false

[sort.fold]
"ä" = "a"
"ö" = "o"
"ü" = "u"
"ß" = "ss"
"ё" = "е"

[format]
indent = "\t"
environment_options = '\itemsep0pt'
width = "longest"         # "longest" or "none"

[watch]
delay = "30s"
```

Die vollständige Referenz steht in [docs/reference/config.md](docs/reference/config.md).

## Vergleich

| Werkzeug | Sortiert die Liste | Fügt Einträge hinzu | Findet Ungenutztes oder Undefiniertes | Arbeitet an der Quelldatei |
| --- | --- | --- | --- | --- |
| sokrat | ja | ja | ja | ja |
| [acro](https://ctan.org/pkg/acro), Option `sort` | beim Kompilieren, als experimentell markiert | nein | Option `list` druckt nur Benutztes | nein, die Datei behält ihre Reihenfolge |
| bib2gls mit [glossaries-extra](https://ctan.org/pkg/glossaries-extra) | ja, aus einer `.bib`-Datei | nein | wählt benutzte Einträge | nein, braucht Java und ein anderes Paket |
| [LaTex-Sort-Acronym-List](https://github.com/rahilchughtai/LaTex-Sort-Acronym-List) | ja | nein | nein | kopiert über `acro.txt` und `output.txt` |

Das Paket `acronym` selbst sortiert nicht, siehe [Issue 43](https://github.com/oetiker/acronym/issues/43). sokrat lässt deine Pakete, wie sie sind, und korrigiert die Quelldatei.

## Roadmap

Unterstützung für `acro`- und `glossaries-extra`-Definitionen, ein Konverter zwischen den Paketen und eine Editor-Aufgabe für [texlab](https://github.com/latex-lsp/texlab) und VS Code. Details in [docs/explanation/roadmap.md](docs/explanation/roadmap.md).

## Herkunft

sokrat begann als kleines Python-Skript, `sortAbbreviation.py`. Dessen Verlauf ist Teil dieses Repositorys.

## Lizenz

Apache-2.0, siehe [LICENSE](LICENSE).
