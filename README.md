# Vale styles

Personal prose style checks for [Vale](https://vale.sh): the house rules behind
[ben.balter.com](https://ben.balter.com) and the book *Open and Async*. They
catch buzzwords, clichés, corporate-speak, and other tells so the writing stays
plain and direct.

## Usage

Add the package to your `.vale.ini` and enable the style:

```ini
StylesPath = .github/styles
Packages = https://github.com/benbalter/vale-styles/releases/download/v0.0.23/BenBalter.zip, https://github.com/benbalter/vale-styles/releases/download/v0.0.23/AIPatterns.zip

[*.md]
BasedOnStyles = BenBalter, AIPatterns
```

Each release ships two styles. `BenBalter` holds the house rules below;
`AIPatterns` flags the cadence and vocabulary of AI-drafted prose. Use either or
both.

### Shared config

If you also load [write-good](https://github.com/vale-cli/write-good) or
[proselint](https://github.com/vale-cli/proselint), add
`BenBalterConfig.zip` after them in `Packages`. It turns off the rules that
flag deliberate voice choices, duplicate or contradict a `BenBalter` rule, or
assume curly quotes in Markdown source, and it drops rules with known false
positives to warning. [`BenBalterConfig/.vale.ini`](BenBalterConfig/.vale.ini)
lists each one with its reason, so each repo doesn't keep its own copy.

Pin write-good and proselint by release URL too. A bare package name means
"latest at the next sync," and the latest release can depend on the Vale
version, so CI and a laptop running different Vale releases end up enforcing
different rules.

```ini
Packages = https://github.com/vale-cli/write-good/releases/download/v0.5.2/write-good.zip, https://github.com/vale-cli/proselint/releases/download/v0.4.2/proselint.zip, https://github.com/benbalter/vale-styles/releases/download/v0.0.23/BenBalter.zip, https://github.com/benbalter/vale-styles/releases/download/v0.0.23/AIPatterns.zip, https://github.com/benbalter/vale-styles/releases/download/v0.0.23/BenBalterConfig.zip
```

Vale reads it before your own `.vale.ini`, so you can still turn any of those
rules back on (on Vale 3.25 or newer; Vale 3.14 ignores a consumer's `= YES`
for a rule a package turned off). It doesn't load styles itself.

Then `vale sync` to download it and `vale <files>` to lint. Override any rule's
severity (or turn it off) in your own `.vale.ini`. For example,
`BenBalter.Buzzwords = error` makes buzzwords block.

### Shared acronyms

`BenBalter.Acronyms` skips acronyms every reader knows (URL, CEO, PDF); they're
the `exceptions` in [`Acronyms.yml`](BenBalter/Acronyms.yml). `BenBalterConfig`
also ships a `BenBalterTechnical` vocabulary of acronyms technical readers know
(PR, CI, SLA), off by default. Turn it on with a top-level line in `.vale.ini`:

```ini
Vocab = BenBalterTechnical
```

Leave it off where readers need every piece of jargon defined, like a blog that
gives each one a tooltip. To add an acronym, put it in one tier:
`Acronyms.yml` if everyone knows it, or
[`accept.txt`](BenBalterConfig/styles/config/vocabularies/BenBalterTechnical/accept.txt)
if only technical readers do. A test fails if it's in both.

## Rules

| Rule | Level | Flags |
| --- | --- | --- |
| `Acronyms` | warning | Acronyms with no expansion in the file ("ROI" with no "return on investment (ROI)"). Common ones like URL and API pass, and a project's Vale vocabulary adds its own. |
| `AltText` | warning | Images with no alt text (`![](…)`). |
| `AskNoun` | warning | "Ask" used as a noun ("the ask", "a big ask", "two asks"). "Ask" is a verb; say "request" or "question". |
| `Assumptive` | warning | Reader-condescending throat-clearing ("simply", "of course", "needless to say"). |
| `AvoidJargon` | warning | Jargon with a plainer substitute. |
| `BoldHeadings` | warning | A short bold line standing in for a heading, which screen readers can't navigate to. |
| `Buzzwords` | warning | Corporate buzzwords ("leverage", "synergy", "robust", "holistic") with concrete replacements. |
| `ByVerbing` | suggestion | "By doing X, teams can" openers that credit the method instead of the people. |
| `But` | warning | Paragraphs that open with "but". |
| `Cliches` | warning | Clichés ("back to the drawing board", "think outside the box"). |
| `CorporateSpeak` | warning | Corporate-speak and idioms that don't translate ("circle back", "drop the ball", "boil the ocean"). |
| `CulturalInclusion` | warning | Non-inclusive language, with inclusive alternatives. |
| `DashStandIns` | warning | A double hyphen or spaced hyphen (" -- ", " - ") standing in for a dash. |
| `EditHistory` | suggestion | Docs that narrate their own edits ("now covers", "per your feedback", "the table is gone") instead of reading in their final state. |
| `FillerWords` | warning | Filler that adds no meaning. |
| `HeadingCase` | warning | Title Case Headings, where sentence case ("Content is king") reads easier. Common product names pass, and a project's Vale vocabulary adds its own. |
| `HedgeCascade` | warning | Two hedges where one does ("could potentially", "may be able to"). |
| `HyphenatedAdverbs` | warning | Unneeded hyphens after `-ly` adverbs. |
| `MeaningfulLinkWords` | warning | Non-descriptive link text ("click here", "here", "read more"). |
| `MonthNameDates` | warning | Dates with a month name ("June 5, 2026", "August 2026") where ISO 8601 ("2026-06-05", "2026-08") reads the same everywhere and sorts. |
| `NumericDates` | suggestion | All-numeric dates ("6/5/2026") that read differently across regions. |
| `OfChains` | suggestion | Chains of "of" phrases ("the optimization of the process of onboarding"). |
| `OpenSource` | warning | Hyphenated "open-source", which stays two words even before a noun. |
| `OxfordComma` | warning | Missing serial comma in lists of three or more. |
| `Redundancy` | suggestion | Wordy phrases with a shorter form ("in order to", "the vast majority of"). |
| `SentanceSpacing` | warning | Double spaces between sentences. |
| `SoloWe` | suggestion | "How we tested" and "we fixed" in work one person did, which should say "I". |
| `Terms` | warning | Product names spelled wrong ("Github", "Javascript", "Wordpress"). |
| `TimeZones` | warning | Clock times with no time zone or offset ("2:45 PM", "14:30"). ISO timestamps and times with a zone pass. |
| `TimelineOpeners` | suggestion | Sentences that open on the calendar ("By October,", "By the end of the year,"), the walk-the-calendar shape that buries a recap's result. "In September" narration passes. |
| `ThinSections` | suggestion | A heading over a section of under 25 words, where a heading adds structure the content doesn't need. |
| `So` | warning | Sentences that open with "so". |

## AIPatterns rules

Calibrated against pre-AI posts on ben.balter.com, so they fire on AI tells
rather than on Ben's deliberate voice. `ConsequenceClause`, `DisguiseMetaphors`,
`EmphaticItalics`, `FalseExclusivity`, `LabelAndExplain`, and `MicDrop`, plus
`ClippedNegation`'s "No setup required." token, are curated subsets of
[vale-ai-tells](https://github.com/tbhb/vale-ai-tells) rules (MIT), keeping only
the patterns that are near zero in Ben's pre-2023 posts. `ClippedNegation`,
`ShadowBoxing`, and `ThePart` come from patterns in
[humanizer](https://github.com/blader/humanizer) (MIT). `AnnouncedNoteworthiness`
and `CadenceFragment` are subsets of [deslop](https://github.com/JMill/deslop)
rules (MIT), as is `BenBalter.HedgeCascade`, and `NeverTag` comes from
Krishna Sunkam's [vale-ai-tells](https://github.com/krishnasunkam/vale-ai-tells)
(MIT).

| Rule | Level | Flags |
| --- | --- | --- |
| `AITics` | error | Throat-clearing ("it's worth noting that", "as previously mentioned"). |
| `AnnouncedNoteworthiness` | warning | Announcing that a point matters ("worth saying", "why this matters") instead of making it. |
| `Antithesis` | suggestion | "It's not X, it's Y" constructions. |
| `Aphorisms` | suggestion | Formulaic aphorisms in place of a concrete claim. |
| `CadenceFragment` | warning | Emphasis fragments that restate the sentence before them ("That's the whole point.", "That's it. That's the…"). |
| `ChatbotArtifacts` | error | Chatbot leftovers ("I hope this helps", "Certainly!"). |
| `ClippedNegation` | suggestion | Clipped "not X" tails (", no guessing.") and "No setup required." fragments. |
| `ConfidenceOpeners` | warning | Sentences that open by announcing they matter ("Notably,", "Importantly,", "The truth is"). |
| `ConsequenceClause` | suggestion | ", so" clauses that draw the conclusion for the reader ("…, so the version pins itself"). |
| `DisguiseMetaphors` | warning | One thing "dressed up as" or "in a trench coat" as another. |
| `DodgingIs` | warning | Fancy stand-ins for "is" or "has" ("serves as", "stands as", "boasts"). |
| `EmDash` | warning | Em dashes. En dashes for ranges are fine. |
| `EmDashDensity` | suggestion | Three or more em dashes in one paragraph, for consumers that turn `EmDash` off. |
| `EmphaticItalics` | suggestion | Italicized common words (*is*, *and*, *actually*) doing the sentence's work. |
| `FalseExclusivity` | warning | Insider-knowledge claims ("what nobody tells you", "the hidden cost"). |
| `FalseConcession` | suggestion | Concessions that only set up a vague problem ("While X is impressive, Y remains a challenge"). |
| `Fingerprints` | error | Generation fingerprints ("as an AI language model", leaked citation markup). |
| `Flourishes` | warning | Dramatic flourishes ("Buckle up", "Let that sink in"). |
| `HeadingEmoji` | suggestion | Emoji decorating a heading. |
| `LabelAndExplain` | warning | "The catch: ..." label-and-colon reveals. |
| `LabelRun` | suggestion | Three or more "Label: detail" setups in one paragraph, the colon pileup from swapping out em dashes. |
| `MetaCommentary` | error | "Let's dive into", "Let's explore". |
| `MicDrop` | suggestion | Stock closers ("Full stop.", "And it shows."). |
| `NegationList` | suggestion | Three negations in a row ("Not a framework. Not a library. Not a platform."). |
| `NeverTag` | warning | Clipped "never X" tails (", never the whole channel"). |
| `PerformativeEnthusiasm` | error | "Great question!", "Excellent point!". |
| `PlainWords` | warning | Inflated words with plain substitutes. |
| `Puffery` | warning | Importance puffery ("a pivotal moment", "plays a crucial role"). |
| `Quietly` | suggestion | "Quietly" as a hush ("the format quietly decides who participates"). |
| `RhetoricalQuestions` | suggestion | Self-answered setups ("So why does this matter?"). |
| `SetupPhrases` | warning | "When it comes to", "In today's world". |
| `ShadowBoxing` | suggestion | Defenses and rejected options nobody raised ("A tempting approach would be", "This is not to say"). |
| `Signposts` | error | Signposts that announce a twist instead of delivering one. |
| `SoChain` | suggestion | A document that leans on ", so" clauses: four or more, at least four per 1,000 words. |
| `ThePart` | suggestion | "The hard part is", "the part that matters": staging a point instead of naming it. |
| `ThisConstructions` | error | "This ensures", "This allows" constructions. |
| `TrailingAnalysis` | warning | Fake analysis in a trailing clause (", highlighting the team's commitment"). |
| `Transitions` | warning | "Furthermore", "Moreover", "Additionally". |
| `VagueAttribution` | warning | Claims that cite nobody ("studies show", "experts agree"). |
| `VagueIntensifiers` | suggestion | "highly effective", "incredibly valuable". |
| `Vocabulary` | warning | Words AI overuses ("delve", "tapestry", "robust"). |
| `WeakOpenings` | suggestion | Weak sentence openers. |
| `WordCluster` | suggestion | Three or more words that are fine alone but not together (empower, foster, crucial, showcase) in one paragraph. |

## Development

```sh
script/lint          # yamllint the rule files, gofmt the test harness
script/test          # golden-file tests for every rule (needs Go and Vale)
script/test -update  # regenerate the expected output after an intended change
```

Each rule has a fixture in `fixtures/<Style>.<Rule>/` that enables only that
rule, with prose it should flag, prose it should leave alone, and any known
false positives. `testdata/<Style>.<Rule>.ct` holds the exact Vale output
expected for it, so a change to what a rule matches, where, or what it says
shows up as a diff. `fixtures/clean` runs every rule against plain prose and
must trip nothing. The harness is
[go-cmdtest](https://github.com/google/go-cmdtest), the same one
[errata-ai/Google](https://github.com/errata-ai/Google) uses.

CI runs both on every push and pull request.

## Releasing

Push a tag. The [release workflow](.github/workflows/release.yml) runs CI, then
builds `BenBalter.zip`, `AIPatterns.zip`, and `BenBalterConfig.zip` and
attaches them to the release:

```sh
git tag -m v0.0.4 v0.0.4
git push origin v0.0.4
```

Consumers pick up the new rules on their next `vale sync` after bumping the
version in their `Packages` URL.
