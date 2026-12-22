# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.3.0] - 2026-12-22

### Added

- Config file. `~/.config/hc-crew/config.json` sets the model of every role (main, advisor, checker, swarm) and main's effort. Whatever it leaves out keeps the built-in default, and the `start` flags win over it. The checker and swarm versions couldn't be chosen before.

### Changed

- The defaults are now exact versions: Opus 5.6 for main, Sonnet 5.6 for the checker and Haiku 5.5 for the swarm. Before, they were `opus`, `sonnet` and `haiku`, and Claude Code picked the version. The advisor is still Fable 5.2. Crews started before this version keep their old models.

## [0.2.1] - 2026-12-19

### Added

- In the dashboard, `a` opens main's Claude console in the same terminal and `ctrl+\` comes back. The dashboard pane next to main in Herdr doesn't have it. Outside Herdr, on a remote host for example, only the dashboard was shown and Claude had to be opened by hand with `hc attach`.

### Fixed

- The crew starts on machines that add `~/.local/bin` to PATH only in `~/.zshrc` or `~/.bashrc`. Crew terminals run through a login shell, which doesn't read those files, so `claude` wasn't found and main ended at once. Crew terminals now also get the PATH of the shell `hc-crew` was run in, after the login shell's own.
- `hc-crew start` and `hc-crew resume` no longer report a crew as started when Claude ended right away. They stop, print what Claude's terminal said, leave no dead crew in `hc-crew ls` after a failed start, and check that `hc` and `claude` can be found before starting anything.

## [0.2.0] - 2026-12-08

### Added

- Auto-update. Once a day, `hc-crew start` and `hc-crew resume` check GitHub for a newer release, install it the way `hc-crew update` does, and run the same command again on the new binary. `hc-crew dash` and `hc-crew ls` only print a one-line notice. The check waits at most 2 seconds, and a failed check waits a day before it tries again. Set `HC_CREW_NO_UPDATE=1` to turn it off. Builds that aren't a plain `vX.Y.Z` release never update. Auto-update starts from this version: on 0.1.x, run `hc-crew update` once by hand.

### Fixed

- The advisor no longer outlives its crew. It used to run on its own, so leaving main with `/exit` or closing main's Herdr tab left the advisor (and its MCP servers) running for days. The advisor now starts after main, as main's child, and hc ends it when main ends. Crews started before this version keep their old advisor until they are stopped or resumed.
- `hc-crew stop` ends every terminal of the crew: helpers main started as `crew-<id>-<x>`, then the advisor, then main. It used to end only main and the advisor, and it hid errors; now it prints them as warnings.
- `hc-crew consult` waits up to 15 seconds for an advisor that is still starting, instead of failing.

## [0.1.10] - 2026-11-26

### Fixed

- `hc-crew resume` keeps the name you gave main with `/rename`. It used to start main with `-n crew-<id>-main` again, which replaced your name in Claude until you renamed it once more. A crew whose name was already replaced this way gets it back on its next resume.
- `hc-crew resume` gives main's Herdr tab its title back. The dashboard and `hc-crew stop` save the tab's title in the crew's folder (`tab`), and resume renames the new tab to it. A crew with no saved title gets the name from your `/rename`. The tab still opens in the space that is active, because Herdr can't place it in another one.

## [0.1.9] - 2026-11-26

### Changed

- `hc-crew ls` shows two lines per crew. The first line is unchanged: id, start time, main and advisor state, and the crew's name. The second line is indented and shows the folder the crew works in (with your home folder as `~`), then Claude's own title for main's session, or its first prompt you typed. The title is left out when it only repeats the name. Scripts that read `ls` can keep the old format with `hc-crew ls | grep -v '^ '`.
- Claude Code's own notes and messages pasted in from other terminals no longer count as a session's first prompt, so they don't end up as a crew's title.

## [0.1.8] - 2026-11-18

### Fixed

- Crew terminals start through your login shell (`$SHELL -l`), so they get the PATH from `~/.zprofile` or `~/.bash_profile`. hc ran them with the environment its server inherited from the Herdr app, which could miss tools like `npx`; then Claude hooks and MCP servers that need them failed ("SessionStart:startup hook failed"), and restarting the hc server did not help. Tools set up only in `~/.zshrc` are still not seen; put their PATH in a login file.

## [0.1.7] - 2026-11-18

### Added

- `hc-crew start --main-effort LEVEL` sets main's effort (low, medium, high, xhigh or max). An unknown level is rejected before anything starts.

### Changed

- Main always runs at high effort unless you pass `--main-effort`, instead of following the effort level in your own Claude settings. If you set xhigh or max globally, pass it here. Existing crews switch to high the next time they are resumed. The advisor is unchanged.

## [0.1.6] - 2026-11-17

### Changed

- `hc-crew ls` and the dashboard header show the name you give main with `/rename`. The order is: your latest `/rename`, then the task you started the crew with, then Claude's own title for the session. A crew started with `--from` keeps the source session's name until you rename it. The dashboard picks up a rename within about 10 seconds, and it reads the transcript in the background, so a long session doesn't freeze it.

## [0.1.5] - 2026-11-17

### Changed

- The README and `hc-crew help` show the task as optional and quote it with single quotes. With double quotes, the shell runs anything in backticks before hc-crew sees it, so a task such as "look at `routes/api.php`" reached main as "look at".

## [0.1.4] - 2026-11-17

### Changed

- The advisor starts with Remote Control off, even when `remoteControlAtStartup` is on in your Claude settings, so it no longer clutters the session list on your phone. Main keeps your setting.

## [0.1.3] - 2026-11-16

### Changed

- `hc-crew resume` sends main a short first message saying the crew rules were updated and replace any it remembers. A resumed conversation kept quoting the old rules from memory.

## [0.1.2] - 2026-11-16

### Fixed

- `hc-crew resume` no longer fails for an advisor that was never consulted. Claude Code had not saved that session, so `claude --resume` exited with "No conversation found"; the advisor now starts a fresh session with the same id.

## [0.1.1] - 2026-11-16

### Added

- Main runs slow commands (test suites, builds, installs) in their own hc terminals with `hc run --bg`, then `hc wait` and `hc read`, so its shell is never blocked. The dashboard counts test runs started this way and shows their pass/fail result.
- The dashboard shows a red "needs you" banner when main or the advisor is blocked on a permission prompt or a question, or has stopped on an error.
- Main's crew settings allow `hc wait`, `hc read`, and `hc kill`/`hc rm` on the crew's own terminals without a prompt.

### Changed

- `hc-crew consult` returns at once instead of waiting up to 9 minutes for the advisor. The advisor's answer always arrives in main as an "Advisor: ..." message. At the plan and done checkpoints, main waits for it with `hc wait`, which also returns as soon as the message lands.

### Removed

- The `waiting` and `reply.txt` hand-over files in the crew's state folder.

### Fixed

- The render test no longer writes a `demo` crew into the real state folder when run inside a crew session.

## [0.1.0] - 2026-11-16

### Added

- `hc-crew start` launches a crew. It has an Opus main session and a read-only Fable advisor, each in its own hc terminal labelled `crew=<id>`, plus a live dashboard. Inside Herdr, main gets a tab with the dashboard to its right.
- `hc-crew start --from SESSION` continues an existing Claude session as the crew's main. The task name comes from that session's title, and the goal is optional.
- `hc-crew stop` and `hc-crew resume` end a crew's terminals and restart them on the saved sessions.
- `hc-crew dash` and `hc-crew ls` show one crew's dashboard and list all crews.
- Advisor checkpoints: `hc-crew consult plan|error|done` and `hc-crew advise`.
- Claude Code hooks feed the dashboard with subagents (Sonnet checker, Haiku swarm), test runs and edits. Subagent state is read from Claude Code's own subagent files.
- A nudge reminds main to hand file reading to the Haiku swarm after 4 reading calls in a row.
- Herdr steps are logged to `herdr.log` in the crew's state folder, and the dashboard split is retried.
- `hc-crew version` and `hc-crew update`.
- A one-line installer and updater (`install.sh`) for curl or wget, which verifies checksums. A tag-triggered release workflow builds macOS and Linux binaries for arm64 and amd64.

[unreleased]: https://github.com/shadowbane/hc-crew/compare/v0.2.1...HEAD
[0.3.0]: https://github.com/shadowbane/hc-crew/compare/v0.2.1...v0.3.0
[0.2.1]: https://github.com/shadowbane/hc-crew/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/shadowbane/hc-crew/compare/v0.1.10...v0.2.0
[0.1.10]: https://github.com/shadowbane/hc-crew/compare/v0.1.9...v0.1.10
[0.1.9]: https://github.com/shadowbane/hc-crew/compare/v0.1.8...v0.1.9
[0.1.8]: https://github.com/shadowbane/hc-crew/compare/v0.1.7...v0.1.8
[0.1.7]: https://github.com/shadowbane/hc-crew/compare/v0.1.6...v0.1.7
[0.1.6]: https://github.com/shadowbane/hc-crew/compare/v0.1.5...v0.1.6
[0.1.5]: https://github.com/shadowbane/hc-crew/compare/v0.1.4...v0.1.5
[0.1.4]: https://github.com/shadowbane/hc-crew/compare/v0.1.3...v0.1.4
[0.1.3]: https://github.com/shadowbane/hc-crew/compare/v0.1.2...v0.1.3
[0.1.2]: https://github.com/shadowbane/hc-crew/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/shadowbane/hc-crew/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/shadowbane/hc-crew/releases/tag/v0.1.0
