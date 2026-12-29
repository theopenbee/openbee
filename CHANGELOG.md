# Changelog

## [1.0.26] - 2026-12-28

### Changed
- Bee variables move into the Bee panel.
- Global variables removed and copied into the Bee and workers.
- Unpreviewable attachments open a dialog instead of downloading.

## [1.0.25] - 2026-12-25

### Fixed
- Desktop downloads keep their original file names.
- Desktop toasts sit top right, clear of the composer.

## [1.0.24] - 2026-12-24

### Added
- Pick each engine's thinking level for workers and Bee.
- Bee panel edits the Bee's engine, model and thinking.
- Chat previews render HTML attachments.

### Changed
- Settings drop the global model and engine args.
- Worker constraints open from an icon button.

### Fixed
- Desktop shows a message sent with Enter.

## [1.0.23] - 2026-12-24

### Added
- Animated avatars show Bee and worker activity.
- Worker panel lists scheduled tasks with next and last runs.
- Worker avatars show whether they are thinking or working.

### Changed
- Desktop redesigned with compact corners and calmer colors.
- Web app restyled to match the desktop.

### Fixed
- Desktop chart axis labels wrap instead of overlapping.

## [1.0.22] - 2026-12-23

### Added
- Settings show storage usage and clean up old data.

### Fixed
- Chat reply copy button now sits on the right.

## [1.0.21] - 2026-12-23

### Added
- Workers can digest observed group chats and report what matters.

## [1.0.20] - 2026-12-22

### Added
- Channel plugins can show chat components natively.

## [1.0.19] - 2026-12-22

### Added
- Chat replies can show charts, checklists, forms and more.

## [1.0.18] - 2026-12-22

### Fixed
- Desktop chat stays put when expanding a long message.

## [1.0.17] - 2026-12-21

### Added
- Process panel shows each run's token usage.

### Changed
- Desktop downloads put the file ID after the name.

### Fixed
- Desktop account menu toggle icons centered again.

## [1.0.16] - 2026-12-21

### Changed
- Desktop now runs on MyGo 1.0 beta.

## [1.0.15] - 2026-12-01

### Added
- Play audio and video attachments in web and desktop.

### Fixed
- Desktop pop-out chat window buttons centered in the header.
- Narrow composer buttons align with the text, web and desktop.

## [1.0.14] - 2026-11-26

### Added
- Copy previewed images on desktop.
- Open a conversation in its own desktop window.

### Changed
- Simpler plugin lists: fewer columns, no marketplace tags.
- Unknown slash commands reply with an error instead of chatting.

## [1.0.13] - 2026-11-26

### Added
- Avatar plugins: random worker avatars, pickable on web and desktop.

## [1.0.12] - 2026-11-23

### Added
- Chat buttons under replies on web and desktop.
- First-run guide to install an engine and channels.
- View the Bee's execution process, web and desktop.
- Plugin logos in plugin lists, web and desktop.

## [1.0.11] - 2026-11-23

### Added
- Engine plugins can ship their own icon.
- Bee can list engines, their models and default models.
- Default and Bee models in settings, web and desktop.
- View a worker task's execution process, web and desktop.

### Changed
- Engine icons come from plugins, not built into OpenBee.
- Chat header shows the worker's model after the engine.
- Upgrade moves `--model` from engine args into model fields.

## [1.0.10] - 2026-11-22

### Added
- OpenCode engine plugin with its icon on web and desktop.
- Per-worker model field with suggestions on web and desktop.

### Changed
- Account menu no longer shows the Administrator role.
- Chat message avatars no longer show worker status.
- Web chat header shows worker engine and description, not status.

### Fixed
- Even inner padding for account menu control rows.
- Bee handles worker management even when a worker is named.
- Deleting a worker cancels its tasks in every chat.
- Direct @mentions keep messages sent just before them.
- Direct @mentions pass attachments to workers as file paths.
- Web link prompt, table fullscreen and image buttons follow Arc.

## [1.0.9] - 2026-11-18

### Changed
- Removed redundant hints from settings pages.
- Compact plugin marketplace cards.

### Fixed
- Even side margins for the desktop account menu.

## [1.0.8] - 2026-11-18

### Added
- Quick search with ⌘K on web and desktop.
- Keyboard shortcuts for chats, settings, plus a shortcut list.

### Changed
- Simpler desktop account menu; role badge beside the name.

## [1.0.7] - 2026-11-15

### Added
- Confirm or cancel `/clear` with buttons in chat.
- Workers and Bee can offer one-click answer buttons.
- Stop buttons in `/status`, engine buttons in `/engine`.
- Scheduled task confirmations with a cancel button, plus `/cancel`.

## [1.0.6] - 2026-11-10

### Added
- About settings with versions and a check for updates.

## [1.0.5] - 2026-11-09

### Added
- Zoom, pan and download images in the preview.

### Changed
- Hide the stored file ID in attachment names.

## [1.0.4] - 2026-11-09

### Added
- Preview text, Markdown and code attachments in the app.

## [1.0.3] - 2026-11-09

### Changed
- Replace the mascot logo with an abstract hive mark.
- Open settings as a full page on web and desktop.

## [1.0.2] - 2026-11-08

### Added
- Desktop app updates itself from GitHub Releases.

### Changed
- Change the default server port from 8080 to 19876.
- Use port 19876 when config.yaml sets no port.
- Group release notes by type and list downloads by platform.

## [1.0.1] - 2026-11-07

### Added
- Add `openbee reset-password` to reset the admin password.
- Chat directly with each worker in the web console.
- Warn in the web chat when the server connection drops.
- Switch the web console language from the account menu.
- Show desktop notifications and tab unread counts for web chats.
- Mark where a web chat started a new conversation.
- Add a native desktop app for macOS, Windows and Linux.
- Desktop: show unread counts in menu bar and tray.
- Agents reach openbee through an MCP server with codemode.
- Desktop app bundles the OpenBee server.
- Release client-only desktop builds and desktop Homebrew/Scoop packages.

### Changed
- Redesign the web console on the Arc UI library.
- Manage variables, settings and plugins in a settings dialog.
- Show sender and time on every worker and Bee message.
- Double the collapsed height of long chat messages.
- Open worker details from the chat header name.
- Simplify worker profile labels and drop duplicate status.
- Rename system settings to Settings; shorten env nav label.
- Show worker and Bee replies in chat bubbles.
- Shrink conversation list previews to 12px.
- Fold optional new worker fields under Advanced settings.
- Split the repo into backend, web, docs and npm.
- Desktop sidebar: drop logo, put search beside new worker.
- Desktop: keep sign-in tokens in a file, not keychain.
- Show reconnect progress and failure in the offline banner.
- Windows desktop: closing the window hides it to the tray.
- Workers can only send messages and read; writes are refused.
- Engines are now plugins installed with openbee plugin install.
- Desktop chat header shows worker engine and description, not status.
- Relicense OpenBee from MIT to AGPL-3.0.
- Desktop saves opened attachments to the Downloads folder.
- First server start creates `~/.openbee/config.yaml` with defaults.
- Install built-in agent skills on every server start.
- Raise default timeouts: Bee 10 minutes, workers 24 hours.
- Generated config omits `server.debug` and `bee.engine.default`.

### Removed
- Remove user and role management; keep one admin account.
- Remove overview, sessions and scheduled pages and their APIs.
- Remove session and task tabs from worker details.
- Remove the GitHub link and sidebar collapse from the console.
- Remove unused web username and password from config.
- Remove CLI translations; the CLI is English only.
- Remove departments and department-level environment variables.
- Remove the overview tab from the worker profile.
- Remove the copy worker action from the web console.
- Drop unused legacy local chat tables from the database.
- Drop unused accordion and popover web dependencies.
- Remove `openbee ctl` and the `/rpc/bee/call` endpoint.
- Remove `bee.rpc.token_ttl`; run timeouts now bound agent tokens.
- Remove the `openbee config` setup wizard.

### Fixed
- Stopping a task no longer leaves pi bash commands running.
- Preselect the default engine when creating a worker.
- Keep slash commands in the web chat history.
- Fix pi failing when the Bee receives web chat images.
- Keep the web chat list scroll when chats reorder.
- Scroll the selected web chat fully into view.
- Use 24-hour time for web chat messages.
- Keep the English constraints header on one line.
- Stop the server promptly while web chats are open.
- Actually enable SQLite WAL mode and the busy timeout.
- Back up the database consistently while openbee is running.
- Refuse to restore over a database that is in use.
- Keep engine args when creating a worker through the API.
- Label image and file messages in chat list previews.
- Show your own sent messages in chat list previews immediately.
- Desktop: keep dialogs clear of the macOS window buttons.
- Keep worker tokens valid until the worker timeout ends.

## [0.0.46] - 2026-10-25

### Added
- Send messages to a session with `message send --session-key`.
- Add external channel plugins over stdio JSON-RPC.
- Add `openbee plugin` install, list and remove commands.
- Add `migrate_chat` notification to the channel plugin protocol.
- Let plugin config fields suggest a random default.
- Let channel plugins run an interactive setup step.
- Run plugins on Bun or Node.js, installing Bun locally.

### Changed
- Worker skill recommends xlsx for tabular attachments.
- Move Telegram from a built-in channel to a channel plugin.
- Move Lark, DingTalk and WeCom to channel plugins.
- Move WeChat from a built-in channel to a channel plugin.
- Move Linear from a built-in channel to a channel plugin.
- Give each Telegram forum topic its own session.

### Removed
- Remove the unused `bee.media.ffprobe_path` setting.
- Remove the `bee.media.ffmpeg_path` setting.

### Fixed
- Deliver scheduled and countdown task results proactively to the conversation.
- Reject create_task when the target worker does not exist.
- Fix DingTalk proactive sends swapping direct and group chats.
- Keep Telegram proactive messages in the originating forum topic.
- Migrate Telegram tasks when a group becomes a supergroup.

## [0.0.45] - 2026-10-12

### Changed
- Isolate web chat sessions and uploads per console user.
- Hand legacy web chat history to the first super admin.
- Serve web chat media with nosniff and CSP sandbox headers.

### Fixed
- Show agent images and files in web chat.
- Render SVG attachments inline in web chat.
- Create the first super admin atomically during setup.

## [0.0.44] - 2026-10-09

### Changed
- Make the web chat page mobile-first.
- Adapt web console pages to phone and tablet widths.

### Fixed
- Close the mobile navigation drawer after navigating.
- Stop Enter from sending local chat messages mid-IME composition.
- Render Markdown tables in local chat messages.
- Translate execution statuses on the session detail page.
- Keep chat scroll position while reading earlier messages.
- Keep chat position when messages expand or images load.
- Keep loaded chat history when messages refresh.
- Fix duplicated or missing chat messages after history refresh.
- Fix local chat history pages skipping the newest message.
- Send chat with Ctrl/⌘+Enter on touch devices.
- Copy chat messages on non-HTTPS origins.
- Show an error when earlier chat messages fail to load.
- Stop token popover dismissal from opening the session.

## [0.0.43] - 2026-10-08

### Added
- `openbee upgrade` supports `GITHUB_TOKEN` and reports rate limits.

### Changed
- `openbee upgrade` aborts when `checksums.txt` is unavailable.

### Removed
- Remove `--cn` and `--cdn-url` flags from `openbee upgrade`.
- Remove the mainland China install script `install.zh.sh`.

### Fixed
- Fix `openbee ctl` token expiry; default `bee.rpc.token_ttl` now 48h.
- Fix `openbee upgrade` on Windows; upgrade v0.0.42 and earlier manually.
- Fix `openbee upgrade` checksum, size-limit, and tag edge cases.

## [0.0.42] - 2026-07-01

### Added
- Multi-user accounts with role-based access control (RBAC).
- `/stop {workerName}` command variant that stops a worker's running and queued tasks while preserving its session context.
- Add a copy affordance to local chat messages.
- Syntax-highlight fenced code blocks in local chat messages.
- View local chat message images fullscreen on click.

### Changed
- Refine local chat message styling.

### Fixed
- Fix login rate limiting counting successful logins, locking out accounts behind a shared IP; only failed attempts now count.
- Fix code block rendering in local chat messages.

## [0.0.41] - 2026-06-25

### Added
- Support updating a worker's work directory.

### Changed
- Redesign the web UI and interactions.

## [0.0.40] - 2026-06-15

### Added
- `openbee service install/uninstall/start/stop/status` subcommand group for one-click user-level autostart on macOS and Linux.

## [0.0.39] - 2026-06-02

### Removed

- Remove the `recent_executions` field from `ctl system overview` / `get_system_overview`; use the `executions` array on `ctl task list` for per-task history.
- Remove the `openbee ctl execution` subcommand, the `list_executions` tool, and the `read:executions` scope; execution records are now returned inline by `ctl task list`.
- Remove the `openbee ctl system executions` subcommand and the `list_bee_executions` tool; bee execution history is no longer exposed via CLI or MCP.
- Remove the Kimi engine and all related code, config, and references.

### Changed

- `ctl task list` / `list_tasks` now returns each task with its execution records in an `executions` array, paginated with a per-task history limit.
- Executions reference their task via `task_id` (replacing `bee_tasks.execution_id`).

### Fixed

- Fix `/clear <worker>` leaving the worker's running tasks in `running` state; the per-worker clear now stops live executions and drains the worker's queue.
- Fix `/status` reporting tasks as `running` after they finished; a periodic reconciler now syncs task state with the underlying execution and sweeps orphaned rows.
- Fix `/clear` and `clear_session` falsely reporting success when the task-cancel DB write failed; the error now surfaces to the caller and the dispatcher is not signalled.
- Fix worker name shown in confirmation prompts and inbound message tagging staying stale after `update_worker` / `delete_worker`; the display-name cache is now invalidated on those mutations.

## [0.0.38] - 2026-05-31

### Removed

- Remove `openbee claude download` and `openbee claude env` subcommands

## [0.0.37] - 2026-05-11

### Added
- Add `/list [keyword]` command

### Changed
- Enhance `/clear` command output with more detailed information

## [0.0.36] - 2026-05-10

### Changed
- Restructure the skill-loading instruction in session prompts into a multi-step prompt format to improve skill load rate

## [0.0.35] - 2026-05-06

### Breaking Changes
- Renamed the internal `mcp` concept to `rpc`

### Added
- Add Linear platform

## [0.0.34] - 2026-04-29

### Added
- Add `/status` command
- Add 404 Not Found page

### Changed
- Optimize `/engine` command: separate busy-check conditions for the scheduler (bee) and worker independently, so each can be evaluated and switched on its own criteria

### Fixed
- Fix execution records stuck in `running` state when the underlying process exits without a terminal signal (killed, crashed, or cancelled), which previously caused busy-checks to misreport workers as occupied
- Reset orphaned executions to `failed` at server startup so a crash or restart no longer leaves zombie `running` records behind

## [0.0.33] - 2026-04-28

### Added
- Add Xiaomi Mimo provider support

### Fixed
- Fix orphan processes left behind when a task is cancelled
- Fix bee working directory not being created on fresh installs, causing tasks to fail with a "chdir" error (especially on Windows)

## [0.0.32] - 2026-04-27

### Added
- Add worker name editing support
- Add agent token usage statistics
- Add engine args support at both global and worker levels, allowing different workers to be configured with different models, thinking depth, and other engine-specific options

### Fixed
- Fix a bug where cancelled tasks were still being executed

## [0.0.31] - 2026-04-22

### Added
- Add `/stop` command support
- Pass more IM platform message data to AI so that AI can leverage IM platform CLI to implement richer features
- Worker name must be globally unique and cannot conflict with any bot name

### Changed
- Messages starting with `@workerName` + space/newline or `workerName` + space/newline are now directly dispatched to the corresponding worker

### Fixed
- Fix DingTalk reaction 500 error caused by sending English emotion text ("🤔 Thinking...") instead of the required Chinese text ("🤔思考中"); also downgrade emoji failure log level from Error to Warn since it is non-blocking.

## [0.0.30] - 2026-04-21

### Added
- Add random worker name generation feature
- Stale messages are automatically skipped

### Changed
- Rename worker memory concept to worker constraints to avoid conflicts with the agent's built-in memory feature
- Rename bee coordinator memory management to constraint management to avoid conflicts with the agent's built-in memory feature
- Feishu and DingTalk reaction add/recall now retry up to 5 times with exponential backoff (500ms base delay) on network failures, improving resilience to transient connectivity issues.

### Fixed
- Fix agent execution error message not being delivered to IM
- Fix unstable DingTalk connection caused by redundant heartbeat supervisor

## [0.0.29] - 2026-04-20

### Added
- Add platform bot name configuration that automatically strips `@BotName` mentions from incoming messages, fixing a bug where group chat commands were not recognized

## [0.0.28] - 2026-04-20

### Added
- Add confirmation dialog before cancelling a scheduled task

### Fixed
- Fix bug where resetting a session caused scheduled tasks and countdown tasks to be cancelled

## [0.0.27] - 2026-04-20

### Fixed
- Fix WeChat Work (WeCom) image decryption failure caused by unpadded base64 AES key

## [0.0.26] - 2026-04-19

### Added
- Add Kimi agent
- Add `/engine` and `/clear` commands
- Add `engine` field to workers for specifying the AI agent per worker

## [0.0.25] - 2026-04-16

### Added
- Add worker copy feature
- Add `OPENBEE_LOG_LEVEL` environment variable to control log verbosity (supported levels: `debug`, `info`, `warn`, `error`; default: `info`)

### Fixed
- Fix memory loss bug when agent switches scheduler

## [0.0.24] - 2026-04-15

### Added
- Add environment variable configuration at global, worker, department, and scheduler levels

### Fixed
- Fix agent execution result recording

### Changed
- Improve error message handling for Pi Agent

## [0.0.23] - 2026-04-14

### Added
- Dashboard adds total message count, total working hours, and working hours trend chart

### Changed
- Optimize Skills installation logic
- Optimize scheduler error parsing on GLM and Kimi

### Fixed
- Fix session clear to only check immediate tasks for pending or running status
- Fix TypeScript type error in combined-trend-chart tooltip formatter

### Removed
- Remove scheduler retry mechanism

## [0.0.22] - 2026-04-13

### Added
- Add system data query permission and grant access to workers

### Changed
- Optimize session clearing logic to improve clearing efficiency
- Improve openbee ctl command output results
- Improve openbee ctl command filter and deletion

## [0.0.21] - 2026-04-12

### Added
- Plugin-based underlying engine, added support for Codex and Pi Agent

### Changed
- Optimized advanced configuration interaction
- Optimized ctl message sending, fixed a bug where message content would be escaped and executed

## [0.0.20] - 2026-04-09

### Added
- Add direct worker dispatch via @mention syntax, bypassing the scheduler

### Changed
- Improve MCP token generation interaction
- Improve display name resolution for Feishu @mentions
- Improve message list API with pagination support

### Removed
- Remove MCP registration endpoint

## [0.0.19] - 2026-04-08

### Added

- Added support for pasting images to upload in the chat input box
- Added support for Kimi Code
- Added collapsible support for long chat messages: messages exceeding a fixed height are clipped with a fade overlay and can be expanded or collapsed on demand

### Fixed

- Fixed execution error reporting to return more specific error messages
- Fixed chat message newline rendering issue
- Fixed chat message content overflow: long text, JSON, and code blocks no longer break out of message bubbles

## [0.0.18] - 2026-04-07

### Added

- Add statistics data to dashboard page
- Add department feature

### Changed

- Refactor web UI
- Complete message lifecycle closed-loop
- Refactor backend code

## [0.0.17] - 2026-04-02

### Added

- Add installation script support for China mainland CDN
- Add Claude Code download support for China mainland CDN

### Fixed

- Fix bug where brainstorming skill does not send messages

### Changed

- Default language set to English
- Optimize Feishu WebSocket proactive disconnection

## [0.0.16] - 2026-04-01

### Added

- `ctl`: CLI control interface equivalent to MCP — exposes the same capabilities as the MCP server via command-line subcommands

## [0.0.15] - 2026-03-29

### Added

- `config`: add default model mapping for Zhipu (GLM) provider — `ANTHROPIC_DEFAULT_HAIKU_MODEL` (glm-4.5-air), `ANTHROPIC_DEFAULT_SONNET_MODEL` (glm-5-turbo), `ANTHROPIC_DEFAULT_OPUS_MODEL` (glm-5.1)

## [0.0.14] - 2026-03-28

### Added

- Added backup and restore commands
- Added internationalization (i18n) support for the command-line interface. Currently supports English and Chinese.
- Added Tasks page

### Fixed

- Session detail page: show full message content with proper line breaks and paragraph formatting

## [0.0.13] - 2026-03-27

### Added

- Support canceling running tasks (`CancelTask`) to prevent tasks from being stuck indefinitely
- `bee`: parallel session dispatch — each session now runs in its own goroutine, bounded by a semaphore (`max_concurrent_bee`, default 5)

### Changed

- Improve task execution failure notifications: include worker name, retry count, and raw error in structured messages
- Scheduler computes `next_run_at` before claiming a task, eliminating the temporary 24-hour placeholder written to the database so `next_run_at` always reflects true scheduling intent

## [0.0.12] - 2026-03-24

### Added

- `config`: add missing model env vars (`ANTHROPIC_DEFAULT_*_MODEL`, `CLAUDE_CODE_SUBAGENT_MODEL`, `ENABLE_TOOL_SEARCH`) for Kimi (Moonshot) provider

## [0.0.11] - 2026-03-24

### Added

- `claudemd`: non-interactive mode rules for bee — tool substitution patterns and `send_message`-only communication
- `web`: light/dark theme switcher (system-aware, persisted to localStorage)
- `web`: server-side pagination for executions and worker detail session lists
- `mcp`: split into Bee server (19 tools) and Worker server (5 tools) with separate API keys and routes (`/mcp/bee`, `/mcp/worker`)
- `config`: Worker API Key prompt in config wizard

### Changed

- `web`: remove on-demand badge from worker cards
- `mcp`: worker tools derived from bee tools via allowlist; legacy routes removed; constructor replaced with `ServerParams` struct

### Fixed

- `config`: clean stale provider env keys when switching providers; generate `worker_api_key` when unset
- `api`: allow clearing worker description via pointer types
- `web`: suppress browser translate prompt; sync HTML `lang` attribute on language change

## [0.0.9] - 2026-03-23

### Fixed

- `bee`: enforce `SendMessage` for all user-facing replies

## [0.0.8] - 2026-03-22

### Added

- `web`: JWT authentication — login/refresh endpoints, rate limiter, React auth guard and login page
- `config`: auth configuration in wizard (username/password/jwt_secret/ttl)

## [0.0.7] - 2026-03-22

### Added

- `telegram`: user authorization via `/auth <code>`, bot menu commands, rate-limited replies for unauthorized users

## [0.0.6] - 2026-03-22

### Added

- `weixin`: WeChat platform support — receiver/sender, QR login, media upload, voice transcoding

### Changed

- `frontend`: redesign with DM Sans/JetBrains Mono; extract reusable components; advanced config section

### Fixed

- `weixin`: skip QR login when token exists
- `bee`: include merged message content in trigger_input
- `logger`: defer `logger.With()` so component loggers work after `Init()`

## [0.0.5] - 2026-03-21

### Added

- `telegram`: Telegram platform support
- `worker`: `ActiveLogRegistry` for live log streaming in bee sessions

### Fixed

- `bee`: fix worker name misrouting on address patterns
- `frontend`: session detail loading state and empty state

## [0.0.4] - 2026-03-20

### Added

- Execution logs stored on filesystem (`~/.openbee/logs/`) instead of database

### Removed

- `get_execution_logs` MCP tool; WebSocket log streaming endpoint

### Fixed

- `bee`: explicit worker name takes priority over whitelist routing
- `upgrade`: surface errors to stderr

## [0.0.3] - 2026-03-19

### Changed

- `store`: rename `schema_migrations` to `bee_migrations`

## [0.0.2] - 2026-03-20

### Added

- `list_session_contexts` and `clear_worker_session` MCP tools
- `list_tasks` filtering by `worker_id`; `force` param for `clear_session`
- Retry limit and failure notification for message processing

### Changed

- Task and worker config format changed to YAML frontmatter
- Bee strengthened as delegation-first coordinator
- Claude binary download via GitHub Releases

## [0.0.1] - 2026-03-19

### Added

- Daemon mode (`--daemon/-d`) with `restart`/`status`/`stop` commands and PID management
- All database tables prefixed with `bee_`
- Homebrew and Scoop installation
