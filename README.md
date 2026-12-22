# hc-crew

An opt-in "crew run" on top of `hc` (herdr-core): **Fable advises, Opus builds, Sonnet checks, Haiku swarms**, with a live dashboard. Plain `hc` is untouched — nothing here runs unless you call `hc-crew`.

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/shadowbane/hc-crew/main/install.sh | sh
```

or with wget: `wget -qO- https://raw.githubusercontent.com/shadowbane/hc-crew/main/install.sh | sh`.

It puts the binary in `~/.local/bin` (set `HC_CREW_BIN_DIR` to change that; `HC_CREW_VERSION=v0.1.0` pins a version). macOS and Linux, arm64 and amd64. `hc-crew start` and `hc-crew resume` keep it current: once a day they ask GitHub for the latest release, install it, and carry on with the new binary (`dash` and `ls` only say that one is out). Set `HC_CREW_NO_UPDATE=1` to turn that off. Update by hand with `hc-crew update` (or run the same line again).

Needs:

- [Claude Code](https://claude.com/claude-code) (`claude` on your PATH), logged in
- `hc` (herdr-core) for the crew's terminals; the Herdr app is optional (without it the dashboard runs in your terminal)
- Tools your Claude hooks and MCP servers need (`node`/`npx` and so on) on your PATH. Crew terminals start through `$SHELL -l`, which reads `~/.zprofile` or `~/.bash_profile`, and then add the PATH of the shell you ran `hc-crew` in, so tools set up only in `~/.zshrc` are found too.
- Access to the advisor model. The default is `claude-fable-5-2`; without Fable use `--advisor-model opus`, or set it in the [config file](#models)

From source: `go install github.com/shadowbane/hc-crew@latest`.

## Use

```sh
hc-crew start "Move the API to Rust. Done means: every test passes"
```

Inside Herdr this gives the main session a tab and opens the dashboard to its right. Outside Herdr the dashboard runs in the current terminal; press `a` to open main's Claude console and `ctrl+\` to come back (or run `hc attach crew-<id>-main` in another terminal).

## What runs

| Role | Where | How |
|---|---|---|
| Advisor (Fable 5.2) | hc terminal `crew-<id>-advisor` | read-only; answers at 3 checkpoints |
| Main (Opus 5.6) | hc terminal `crew-<id>-main` | does the work; crew rules appended to its system prompt |
| Checker (Sonnet 5.6) | subagent of main | runs tests, tries to break the change |
| Swarm (Haiku 5.5) | subagents of main | bulk reading in parallel |

Checkpoints: main runs `hc-crew consult plan|error|done "<question>"`, which sends the question to the advisor (`hc send`) and returns at once. The advisor answers with `hc-crew advise`, which arrives in main as a message ("Advisor: ..."). At plan and done, main waits for it with `hc wait <advisor>`, which also returns as soon as the message lands.

Slow commands (test suites, builds) run in their own hc terminals (`hc run --bg --name crew-<id>-<x> -- <cmd>`, then `hc wait` and `hc read`), so main never sits in a blocked shell. The dashboard picks up test results from the `hc read`.

When main or the advisor is blocked on a permission prompt or a question, the dashboard shows a red "needs you" banner.

The advisor's terminal is a child of main's, so it ends whenever main does: `/exit`, closing main's tab, or `hc-crew stop`. `hc-crew stop ID` ends every `crew-<id>-*` terminal (helpers, then the advisor, then main) and keeps the crew's state for `hc-crew resume`.

## Commands

```
hc-crew start [--cwd DIR] [--no-ui] [--main-model M] [--main-effort E] [--advisor-model M] ['<task>']
hc-crew dash [ID]      hc-crew ls      hc-crew stop ID      hc-crew resume ID
hc-crew start --from SESSION ['<message>']   # continue a plain Claude session as the crew's main
hc-crew update         hc-crew version
```

The task is optional: without one, main starts idle and you type the first message yourself. Quote the task with single quotes. Inside double quotes your shell runs anything in backticks, so `` "look at `routes/api.php`" `` reaches main as "look at".

## Models

To change the defaults, create `~/.config/hc-crew/config.json` (or `$XDG_CONFIG_HOME/hc-crew/config.json`). These are the built-in values; leave out whatever you don't want to change:

```json
{
  "main":    { "model": "claude-opus-5-6", "effort": "high" },
  "advisor": { "model": "claude-fable-5-2" },
  "checker": { "model": "claude-sonnet-5-6" },
  "swarm":   { "model": "claude-haiku-5-5" }
}
```

- `--main-model`, `--main-effort` and `--advisor-model` win over the file for one run.
- The checker must be a Sonnet model and the swarm a Haiku model. Main starts them by the names `sonnet` and `haiku`, and hc-crew sets which version each name means, for main's session only.
- A crew keeps the models it was started with, also after `hc-crew resume`.
- A mistake in the file (a misspelled key, a bad effort) stops `hc-crew start` with an error.

## How the dashboard knows things

- Main/advisor status: `hc get <name> --json` every 1.5s (Claude Code reports status as `{app, state, msg}`; `msg` is shown in the main box).
- Subagents, test runs, edits: Claude Code hooks in a settings file passed only to the crew's main session (`--settings`), written to `~/.local/state/hc-crew/<id>/events.jsonl`.

`stop` keeps the crew's state; `resume` restarts both terminals with `claude --resume <saved session id>` and the same hooks/rules (no task re-sent).

## Releases

Versions follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html), and changes are recorded in [CHANGELOG.md](CHANGELOG.md) ([Keep a Changelog](https://keepachangelog.com/en/1.1.0/)). To release, move the `[Unreleased]` entries under a new `## [X.Y.Z] - YYYY-MM-DD` heading, update the links at the bottom, commit, and push a tag (`git tag vX.Y.Z && git push origin vX.Y.Z`). The `release` workflow fails if CHANGELOG.md has no section for the tag. Otherwise it runs the tests, builds the four binaries and attaches them, with `checksums.txt`, to a GitHub release. The installer always takes the latest release.

## Tests

```sh
go test ./...                                   # unit + render tests
HC_CREW_RENDER=1 go test -run TestRender -v .   # look at the dashboard
```

Integration tests must use their own hc core: `HC_SESSION=<short>` plus XDG dirs under a short path (macOS socket paths max 103 bytes), and `HC_CREW_CLAUDE=<fake claude script>` to avoid spending tokens.
