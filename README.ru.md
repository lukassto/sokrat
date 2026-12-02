<p align="center">
  <img src="assets/logo.svg" alt="sokrat" width="380">
</p>

<p align="center"><b>Сортирует и проверяет список сокращений в вашем LaTeX-документе.</b></p>

<p align="center">
  <a href="README.md">English</a> · <a href="README.de.md">Deutsch</a> · Русский
</p>

<p align="center">
  <a href="https://github.com/lukassto/latex-acronym-automatic-sorter-test/actions/workflows/ci.yml"><img src="https://github.com/lukassto/latex-acronym-automatic-sorter-test/actions/workflows/ci.yml/badge.svg" alt="ci"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache--2.0-0F766E" alt="License: Apache-2.0"></a>
  <a href="https://github.com/lukassto/latex-acronym-automatic-sorter-test/releases"><img src="https://img.shields.io/github/v/release/lukassto/latex-acronym-automatic-sorter-test?include_prereleases&color=868DA6" alt="release"></a>
</p>

sokrat поддерживает порядок в списке сокращений LaTeX-документа. Он сортирует записи `\acro` пакета `acronym`, задаёт ширину в аргументе окружения, добавляет новые записи на нужное место и проверяет весь проект: какие сокращения определены, но не используются, и какие используются, но не определены. Это один статический бинарный файл без среды выполнения, а все правила берутся из файла конфигурации.

Название происходит от русского слова «сокращение».

## Зачем это нужно

Пакет `acronym` печатает список в том порядке, в каком вы его написали. Держать список по алфавиту вручную утомительно, а забытая или устаревшая запись обнаруживается только в готовом PDF. sokrat сортирует при каждом сохранении или коммите, а проверка роняет задачу CI, как только список и текст расходятся.

<p align="center">
  <img src="assets/demo.svg" alt="Анимация терминала: sokrat sort --check сообщает о несортированном списке, sokrat sort исправляет его, sokrat check не находит неиспользуемых и неопределённых сокращений." width="760">
</p>

## Что он делает

<p align="center">
  <img src="assets/before-after.svg" alt="Список сокращений LaTeX до и после sokrat sort: по алфавиту, Ö как O, ширина равна самой длинной краткой форме." width="880">
</p>

Список сортируется по краткой форме без учёта регистра. Буквы с диакритикой встают рядом с основной буквой: `ÖPNV` стоит среди записей на `O`, а кириллическая `Ё` сортируется как `Е`. Таблица замен входит в конфигурацию, её можно менять. Комментарии, пустые строки и всё вне окружения остаются без изменений.

## Установка

Скачайте скрипт, прочитайте его, затем запустите. Ничего не передаётся в оболочку по конвейеру.

```sh
curl -fsSLO https://github.com/lukassto/latex-acronym-automatic-sorter-test/releases/latest/download/install.sh
less install.sh
sh install.sh
```

Скрипт проверяет SHA-256 и подписанное происхождение сборки (нужен GitHub CLI `gh`), устанавливает один файл, `~/.local/bin/sokrat`, и больше ничего не меняет. Он не использует `sudo` и не правит файлы оболочки.

Через Go: `go install github.com/lukassto/latex-acronym-automatic-sorter-test/cmd/sokrat@latest`.

## Быстрый старт

```sh
sokrat init --file chapters/abbreviation.tex # указать sokrat .tex файл со списком (создаётся, если его нет)
sokrat sort                                  # отсортировать файлы, названные в конфигурации
sokrat add eu ЕС "Европейский союз"          # добавить запись на своё место
sokrat sort --check                          # код 1, если файл не отсортирован (CI, pre-commit)
sokrat check                                 # неиспользуемые и неопределённые сокращения в проекте
```

`sokrat init` записывает `.sokrat.toml` рядом с `main.tex`, в котором назван файл со списком. Без `--file` он спрашивает путь или предлагает найденный список. См. [Getting started](docs/tutorials/getting-started.md) (на английском).

## Команды

| Команда | Что делает |
| --- | --- |
| `sokrat init [--file ПУТЬ]` | Настраивает проект: при необходимости создаёт файл списка и записывает `.sokrat.toml` с его именем. |
| `sokrat sort [файлы...]` | Сортирует записи и задаёт ширину. `--check` только сообщает, `--diff` показывает изменение. |
| `sokrat add <ключ> <кратко> <полно>` | Добавляет запись и сохраняет порядок. `--file` выбирает файл. |
| `sokrat check [--root DIR]` | Сообщает о сокращениях, определённых, но неиспользуемых, и используемых, но неопределённых. |
| `sokrat watch [--delay 30s]` | Автоматически сортирует список, когда он перестал меняться. |
| `sokrat doctor` | Проверяет настройку: конфигурацию, язык, версию и каждый список сокращений. |
| `sokrat update [--check]` | Обновляет до последнего релиза после проверки SHA-256. |
| `sokrat config` | Печатает действующую конфигурацию. |
| `sokrat version` | Печатает версию. |

Глобальные флаги: `--config ФАЙЛ` и `--lang en|de|ru`. То же делают переменные окружения `SOKRAT_CONFIG` и `SOKRAT_LANG`. Сообщения доступны на английском, немецком и русском. Коды завершения описаны в [docs/reference/exit-codes.md](docs/reference/exit-codes.md). Для ИИ-агентов есть короткое руководство в [docs/agents/README.md](docs/agents/README.md) (на английском) и индекс для языковых моделей в [llms.txt](llms.txt).

## Конфигурация

sokrat ищет `.sokrat.toml` или `sokrat.toml` от текущего каталога вверх. Значения по умолчанию встроены, поэтому в файле нужны только отличия.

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

Полное описание в [docs/reference/config.md](docs/reference/config.md).

## Сравнение

| Инструмент | Сортирует список | Добавляет записи | Находит неиспользуемые и неопределённые | Правит исходный файл |
| --- | --- | --- | --- | --- |
| sokrat | да | да | да | да |
| [acro](https://ctan.org/pkg/acro), опция `sort` | при компиляции, помечена как экспериментальная | нет | опция `list` печатает только использованные | нет, файл сохраняет порядок |
| bib2gls с [glossaries-extra](https://ctan.org/pkg/glossaries-extra) | да, из файла `.bib` | нет | выбирает использованные записи | нет, нужны Java и другой пакет |
| [LaTex-Sort-Acronym-List](https://github.com/rahilchughtai/LaTex-Sort-Acronym-List) | да | нет | нет | копирует через `acro.txt` и `output.txt` |

Сам пакет `acronym` не сортирует, см. [issue 43](https://github.com/oetiker/acronym/issues/43). sokrat не трогает ваши пакеты и исправляет исходный файл.

## Планы

Поддержка определений `acro` и `glossaries-extra`, конвертер между пакетами и задача для редактора, для [texlab](https://github.com/latex-lsp/texlab) и VS Code. Подробности в [docs/explanation/roadmap.md](docs/explanation/roadmap.md).

## Происхождение

sokrat начинался как небольшой скрипт на Python, `sortAbbreviation.py`. История этого скрипта входит в этот репозиторий.

## Лицензия

Apache-2.0, см. [LICENSE](LICENSE).
