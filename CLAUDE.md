# CLAUDE.md

Two [Vale](https://vale.sh) style packages, one YAML rule per file: the house rules in [`BenBalter/`](BenBalter/) and the AI-tell rules in [`AIPatterns/`](AIPatterns/) (moved here from ben.balter.com so the blog, the book, and other repos share one copy). Consumers download a release's `BenBalter.zip` and/or `AIPatterns.zip` through `Packages` in their `.vale.ini`, plus `BenBalterConfig.zip`, a [config package](https://docs.vale.sh/keys/packages) ([`BenBalterConfig/.vale.ini`](BenBalterConfig/.vale.ini)) that turns off the write-good and proselint rules every consumer was disabling by hand. [`config_test.go`](config_test.go) serves it locally, runs `vale sync` against it as a consumer would, and checks what it turns off.

## Commands

- `script/lint && script/test` is what CI runs: yamllint and gofmt, then [go-cmdtest](https://github.com/google/go-cmdtest) golden-file tests ([`main_test.go`](main_test.go)). They need `yamllint`, `go`, and `vale` on `PATH`. Keep the local Vale version in step with `VALE_VERSION` in [`ci.yml`](.github/workflows/ci.yml), since output can change between releases.
- Every rule needs a [`fixtures/<Style>.<Rule>/`](fixtures/) (a `.vale.ini` enabling only that rule, plus a `test.md` with `## Flag`, `## Leave alone`, and any `## Known false positives` or `## Known misses`) and a matching [`testdata/<Style>.<Rule>.ct`](testdata/) case; `TestEveryRuleHasACase` fails otherwise. After changing a rule or fixture, run `script/test -update` and review the `.ct` diff line by line before committing: it's the record of exactly what each rule flags. [`fixtures/clean`](fixtures/clean/) runs every rule at once and must stay empty.
- [`rules_test.go`](rules_test.go) checks the rule files themselves:
  - Every plain-text token fires, and no other rule flags the same words. One phrase gets one alert, so when two rules overlap, keep the token in the rule that owns it. `Buzzwords` owns words with a suggested replacement; `BenBalter.So` and `But` are the only allowed overlaps.
  - Every rule has a `link:` to its own file, and its level matches the README table.
  - Levels: `error` is for near-zero-false-positive AI tells; house style is `warning`; judgment calls are `suggestion`.
  - Tokens with an apostrophe use `['’]`, so curly quotes match too. Inside a character class, write `'’` (not `['’]`).

## Calibrating a rule

Before adding or broadening a rule, run [`script/calibrate`](script/calibrate) (source in [`cmd/calibrate`](cmd/calibrate/main.go)) over Ben's posts, e.g. `script/calibrate -rules AIPatterns.MicDrop ~/projects/benbalter.github.com/src/content/posts`. It splits files by their `YYYY-MM` prefix at ChatGPT's release and reports hits per 1,000 words for each era. An AI-tell rule ships only if it's at or below about 0.05 before and rises after; a rule that's flat across eras is flagging Ben's voice, so cut it or make it a suggestion. The corpus stays outside this repo.

## Releasing

Pushing a `v*` tag runs [`release.yml`](.github/workflows/release.yml), which runs CI, then zips `BenBalter/`, `AIPatterns/`, and `BenBalterConfig/` and publishes the release. Consumers only get changes when they bump the version in their `Packages` URL. Tag only after the owner's explicit go-ahead, and bump the version in the README's usage example in the same change. Push branches with `--no-follow-tags`.

## Gotchas

- A rule's file name is its ID (`BenBalter.<Name>` or `AIPatterns.<Name>`), which consumers reference in their own `.vale.ini`. Don't rename rules, even the misspelled `SentanceSpacing`.
- An invalid rule doesn't just miss matches: Vale refuses to load the config, which breaks linting for every consumer. Vale 3 dropped `scope: link`, for example; [`MeaningfulLinkWords.yml`](BenBalter/MeaningfulLinkWords.yml) matches link syntax with a `raw` scope instead.
- [`BenBalter/Cliches.yml`](BenBalter/Cliches.yml) is generated: [`script/cliches`](script/cliches) ([`cmd/cliches`](cmd/cliches/main.go)) rebuilds it from the cliché rules in pinned proselint and write-good releases, and `TestClichesUpToDate` fails if it's stale. Edit the generator, not the file. The copy is deliberate, since Claude sometimes runs Vale with BenBalter but without proselint; Renovate bumps the pins, and a bump PR stays red until you rerun `script/cliches`.
- [`CulturalInclusion.yml`](BenBalter/CulturalInclusion.yml) is a `substitution` rule: each `swap` key is a case-insensitive regex, and the value is the suggested replacement.
