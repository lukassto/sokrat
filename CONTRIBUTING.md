# Contributing

Thanks for helping. Small, focused changes are easiest to review.

## Set up

```sh
git clone https://github.com/lukassto/latex-acronym-automatic-sorter-test
cd latex-acronym-automatic-sorter-test
pre-commit install
make check
```

You need Go (see `go.mod`) and pre-commit. Linters are pinned in the repository, so `make check` and CI use the same versions.

## Making a change

1. Open an issue first for anything larger than a fix.
2. Branch from `main`, keep the change small.
3. Add or update tests. Parser and sorting changes need a table test case.
4. New wording goes into all three catalogs (`en.yml`, `de.yml`, `ru.yml`).
5. Behaviour that can be configured belongs in the config, not in code. See [AGENTS.md](AGENTS.md).
6. Use [conventional commits](https://www.conventionalcommits.org/) for commits and for the pull request title.
7. Run `make check` before you push.

## Documentation

English, plain and short. No em dashes. If you change `README.md`, update the German and Russian README too, or say in the pull request that a translation is missing.

## Code of conduct

See [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).
