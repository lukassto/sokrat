# Erste Schritte

Diese Anleitung führt durch eine Abschlussarbeit mit einer `acronym`-Liste, von der Installation bis zur CI-Prüfung. Die Ausgaben stammen vom Beispielprojekt in `testdata/project`.

## Was brauche ich?

Ein LaTeX-Projekt, das seine Akronyme in einer `acronym`-Umgebung auflistet:

```latex
\begin{acronym}[ECoJ]\itemsep0pt
	\acro{ecoj}[ECoJ]{European Court of Justice}
	\acro{eu}[EU]{European Union}
\end{acronym}
```

## 1. Wie installiere ich es?

Folge den Installationsschritten in der [README](../../README.de.md#installation), und prüfe dann, ob das Programm läuft:

```sh
sokrat version
```

## 2. Wie sage ich sokrat, wo die Liste liegt?

Starte `sokrat init` im Projektverzeichnis und gib den Pfad der `.tex`-Datei an, die die Liste enthält oder enthalten soll:

```sh
sokrat init --file abbreviation.tex
```

```
abbreviation.tex: vorhandene Akronymliste wird verwendet (2 Einträge)
.sokrat.toml: geschrieben
Nächste Schritte:
  sokrat add eu EU "Europäische Union"   Eintrag an der richtigen Stelle hinzufügen
  sokrat sort                            abbreviation.tex sortieren
  sokrat check                           ungenutzte und undefinierte Akronyme finden
  sokrat doctor                          die Einrichtung prüfen
```

Ohne `--file` fragt es im Terminal nach dem Pfad und schlägt die gefundene Liste vor. Eine fehlende Datei wird mit einer leeren Liste angelegt. Eine vorhandene Datei wird nie verändert, und eine ohne `acronym`-Umgebung wird abgelehnt. Das Ergebnis ist eine `.sokrat.toml` wie diese, die du auch von Hand schreiben kannst:

```toml
files = ["abbreviation.tex"]
language = "de"
```

Dateinamen in `files` gelten relativ zur Konfigurationsdatei. `language = "de"` stellt die Meldungen auf Deutsch. `sokrat config` zeigt die wirksame Konfiguration, die [Konfigurationsreferenz](../reference/config.md) erklärt jeden Schlüssel (englisch).

## 3. Wie prüfe ich, ob alles passt?

```sh
sokrat doctor
```

```
ok   Config: .sokrat.toml
ok   Sprache: de
ok   Version: 0.1.0
ok   abbreviation.tex: 2 Einträge, sortiert
4 ok, 0 Warnungen, 0 Fehler
```

Ohne Konfigurationsdatei ist die erste Zeile eine Warnung, und ein selbst gebautes Programm warnt vor seiner Version. Warnungen ergeben Exit-Code 1, Fehler Exit-Code 3.

## 4. Wie sortiere ich die Liste?

Erst ansehen, dann schreiben:

```sh
sokrat sort --diff
sokrat sort
```

`--diff` zeigt die Änderung und schreibt nichts. `sort` ordnet die Einträge nach der Kurzform, setzt die Breite in `\begin{acronym}[...]` auf die längste Kurzform und lässt alles andere in der Datei unberührt. Umlaute werden wie ihr Grundbuchstabe einsortiert: `Ärzte` steht bei `A`, `ÖPNV` bei `O`.

## 5. Wie füge ich einen Eintrag hinzu?

```sh
sokrat add db DB Database
```

```
abbreviation.tex: "db" (DB) hinzugefügt, 3 Einträge
```

Der Eintrag landet an seiner sortierten Stelle. `add` braucht genau eine Listendatei, entweder durch `files` oder mit `--file`. Ein Schlüssel, den es schon gibt, wird mit Exit-Code 2 abgelehnt.

## 6. Wie finde ich unbenutzte und undefinierte Akronyme?

```sh
sokrat check
```

```
abbreviation.tex:5: ungenutztes Akronym "db"
1 ungenutzt, 0 undefiniert, 0 doppelt
```

`check` liest alle Dateien, die zu `scan.include` passen, sammelt Definitionen und Verwendungen (`\ac`, `\acs`, `\acl` und die übrigen `usage_commands`) und vergleicht sie. Bei einem Fund endet es mit Exit-Code 1. Starte es im Projektstamm oder gib `--root` an.

## 7. Wie automatisiere ich das?

- Beim Schreiben: `sokrat watch` sortiert eine Liste, sobald sie sich einige Zeit nicht geändert hat, siehe [Automatisch sortieren](../how-to/auto-sort-watch.md) (englisch).
- Bei jedem Commit: [Pre-commit-Hook](../how-to/pre-commit.md) (englisch).
- Bei jedem Push: [CI](../how-to/ci.md) (englisch).
