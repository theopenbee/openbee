# Engine plugin protocol (v1)

An engine plugin lets openbee run tasks with an AI coding CLI (Claude Code, Codex, pi, OpenCode, ...). openbee ships no engines: install the CLI and log in to it yourself, then install the plugin that drives it. Plugins can be written in any language.

Unlike a [channel plugin](channel-plugin-protocol.md), an engine plugin does not stay running. Every time openbee needs the engine it starts the plugin command, writes one JSON request to its stdin, reads one JSON response from its stdout, and the process exits. The CLI runs as a child of that plugin process.

## Package layout

An engine plugin uses the same `openbee.plugin.json` manifest as a channel plugin, with `"type": "engine"`:

```json
{
  "protocol_version": 1,
  "type": "engine",
  "id": "claude",
  "name": { "en": "Claude Code", "zh": "Claude Code" },
  "description": { "en": "Runs tasks with Claude Code", "zh": "用 Claude Code 执行任务" },
  "command": ["node", "dist/index.js"],
  "version": "0.1.0",
  "icon": "icon.svg",
  "config": [
    { "key": "path", "type": "string", "label": { "en": "Claude Code path" }, "help": { "en": "Leave empty to use claude on PATH" } }
  ]
}
```

| Field | Rules |
|---|---|
| `protocol_version` | Must be `1`. The engine protocol is versioned separately from the channel protocol. |
| `type` | Must be `engine`. Without `type` the manifest describes a channel plugin; any other value is rejected. |
| `id` | Engine id, used by workers and by the default engine setting. Matches `^[a-z][a-z0-9_-]{1,31}$`. Cannot be `local`. Channel and engine plugins share one id space. |
| `name`, `description` | As for channel plugins. `name` is shown wherever engines are listed. |
| `command` | As for channel plugins, including the [runtime](channel-plugin-protocol.md#runtime) openbee picks for `node`. Run with the plugin directory as working directory. |
| `version` | Optional. `package.json` `version` wins when present. |
| `icon` | Optional. Path of an SVG file inside the plugin, shown next to the engine name and in plugin lists; without it openbee shows a generic icon, or the initials of `name` in plugin lists. See [Icon](#icon). |
| `config[]` | As for channel plugins: `type` is `string`, `secret`, `bool`, `int` or `list`; `required`, `default`, `random_default`, `label` and `help` are optional. `enabled` and `bot_name` are reserved keys. |
| `setup` | Not allowed; a manifest that declares it is rejected. Logging in to the CLI is up to the user. |

One plugin provides exactly one engine.

### Icon

openbee paints the icon in the colour of the text around it, so draw it in one colour with `currentColor`; only its shape and opacity are kept. A manifest whose icon breaks these rules is rejected:

| Rule | |
|---|---|
| Location | A relative path inside the plugin directory, ending in `.svg`; not a symlink. Include the file in the npm package. |
| Size | At most 32 KB. |
| Root | One `<svg xmlns="http://www.w3.org/2000/svg">` element. A square `viewBox` fits best. |
| Not allowed | `<script>`, `<foreignObject>`, `on*` attributes, `href` values other than `#id`, DOCTYPE or ENTITY declarations, processing instructions other than `<?xml ...?>`. |

## Installation

Engine plugins are installed, upgraded and removed like channel plugins (see [Installation](channel-plugin-protocol.md#installation) and [Runtime](channel-plugin-protocol.md#runtime)):

```sh
openbee plugin install claude          # catalog id; npm:<name>, an npm spec or a directory also work
openbee plugin configure claude --set path=/opt/bin/claude
openbee plugin list
openbee plugin enable|disable|restart <id>
openbee plugin update [id...]
openbee plugin remove <id> [--yes]
```

`openbee plugin configure` never asks an engine for a bot name. Engines can also be installed and managed from the web console's plugin page, which uses the HTTP API described in the channel protocol's [Configuration](channel-plugin-protocol.md#configuration).

## Lifecycle

### States

`GET /api/plugins` and `GET /api/plugins/<id>` report a `type` (`channel` or `engine`) for every plugin. An engine plugin is in one of these states:

| State | Meaning |
|---|---|
| `not_configured` | No settings are saved yet, or a required setting is missing. |
| `disabled` | Configured but turned off. Workers cannot use it. |
| `starting` | Enabled; the first `check` is running. |
| `ready` | The latest `check` passed. |
| `failed` | The latest `check` failed (the error is in `error`), or the plugin could not be loaded. |

An enabled engine is usable as soon as it is registered, including while it is `starting` or `failed`. The state only tells the user whether the CLI looked usable; the CLI may be installed later. openbee does not retry a failed `check` on a timer.

openbee runs `check` for every enabled engine when it starts, and again whenever an engine is installed, upgraded, enabled, restarted or reconfigured.

### Install, upgrade, remove

- **First install enables the engine.** When no settings are saved for the id (a first install, or a reinstall after a removal), openbee saves the manifest defaults as the plugin's settings, enables it and starts the first `check`. If a required setting has no default, the plugin stays `not_configured` until the user configures it. Upgrading or reinstalling over an existing install keeps the saved settings and the enabled or disabled choice.
- **Upgrade and settings changes take effect on the next call.** There is no process to restart. A call that is already running keeps the process it started with; disabling, upgrading or removing the plugin does not interrupt it.
- **Remove** stops the engine and removes the plugin, its settings and `data_dir`. It never deletes `state_dir`. Workers that name the removed engine keep their setting and fail on their next run (see [Using an engine](#using-an-engine)).
- `PUT /api/plugins/<id>/settings` rejects a non-empty `bot_name` for an engine with HTTP 400 and code `plugin_bot_name_not_supported`.

### `data_dir` and `state_dir`

| Directory | Location | Use | Removed on uninstall |
|---|---|---|---|
| `data_dir` | `~/.openbee/plugins/data/<id>/` | The plugin's own caches and files. | Yes |
| `state_dir` | `~/.openbee/.<id>/` | Session state: session id mappings, session files. | No |

openbee creates both directories if they are missing before it starts the plugin. Keep session state in `state_dir`, so sessions continue after the plugin is reinstalled or installed from another source. Several calls can run at the same time, one process each; write files atomically.

### Using an engine

The engine for a run is the worker's own engine if it has one, otherwise the default engine. The default is decided on every run, from the engines that are enabled at that moment:

1. The default engine stored in the database (set in the web console), if that engine is enabled.
2. Otherwise `bee.engine.default` from `config.yaml`, if that engine is enabled.
3. Otherwise the enabled engine with the lowest id.

The stored value is never rewritten, so a user with only one engine installed does not have to change it. `bee.engines` in `config.yaml` is no longer used: a leftover section is ignored and logged as a warning. openbee starts with no engine installed; install one with `openbee plugin install` or from the web console.

A run fails with the usual failure notice when no engine can be used:

| Error | When |
|---|---|
| `engine "<id>" is not installed or enabled` | The worker's own engine is not installed or is disabled. Other workers keep running. |
| `no engine is installed or enabled` | The run needs the default engine and no engine is enabled. |
| `<cli> not found on PATH` | By convention, the message a plugin reports when its CLI cannot be found, for example `claude not found on PATH`. It shows up as the `failed` error and as the run error. |

`GET /api/config` lists the enabled engines on every request: `enabled_engines` as an array of ids, and `engines` as `[{"id": "...", "name": {"en": "..."}, "icon": "<svg ...>"}]`, where `icon` is the SVG markup and is left out when the plugin has none. An empty list means no engine is enabled.

## Process rules

- **One request on stdin, one response on stdout.** openbee writes the request as a single line (UTF-8 JSON, ending in `\n`) and closes stdin. A plugin may read until the first newline or until EOF.
- **stdout carries the response only.** Every stdout line that is not a JSON object with a `result` or `error` member is logged as a warning (component `engine:<id>`) and ignored, so stray output from the plugin or its dependencies does not break the call. If several lines are valid responses, the last one wins. Keep the CLI's own stdout out of it: pipe it or write it to `log_path`.
- **stderr is for logs.** Each non-empty stderr line is copied to the openbee log (clipped to 4 KiB) with component `engine:<id>`. If the plugin exits without a response, the last stderr line becomes the error message.
- **Lines are limited to 16 MiB** on stdout and stderr; longer lines are dropped and logged. A response must therefore fit in 16 MiB.
- **The exit code does not discard a response.** A valid response counts even when the plugin then exits with a non-zero code. A plugin killed by a signal fails the call even if it had already written its response. A plugin that exits without a response fails the call with `engine plugin exited without a response: <last stderr line>`, or with the exit status when stderr was empty; a plugin killed by a signal reports the signal.
- **Child processes that keep stdout or stderr open** after the plugin exits delay the call by at most 3 seconds; openbee then continues with the response it has.
- **Keep the CLI in the plugin's process group.** On Linux and macOS openbee starts the plugin as the leader of a new process group. Spawn the CLI the default way: do not detach it, start a new session or double fork, or it escapes the signals below. openbee sends `SIGTERM` to the whole group when the user stops a task, when a task times out or is cancelled, when any other call (`check`, `usage`, `models` or `transcript`) times out or is cancelled, for example because the request that needed it went away, and after any failed call, to clear leftovers. Whatever is still in the group 3 seconds later gets `SIGKILL`, and openbee waits for that before it exits. A CLI that starts its tool commands outside the group must clean them up on `SIGTERM`. On Windows openbee ends the plugin's whole process tree with `taskkill /F /T` in the same cases, so the CLI dies with the plugin, but it does not sweep leftovers after a failed call.
- **Working directory.** The plugin runs in its own directory; it sets the CLI's working directory from `work_dir`.
- **Environment.** For `run`, the environment is openbee's own (with its executable directory prepended to `PATH`), the user's Env settings, `OPENBEE_API_KEY`, and `NO_PROXY` and `no_proxy` extended with the host of the MCP URL when there is one. `check`, `usage` and `transcript` get openbee's environment without the user's Env settings and without `OPENBEE_API_KEY`. `models` gets openbee's environment and the user's Env settings (global, or the worker's when the request is for a worker), without `OPENBEE_API_KEY`. Pass the environment on to the CLI unchanged. `OPENBEE_API_KEY` is only ever in `run`'s environment; it is not in the request or in any argument.
- **Timeouts.** `check` 30 seconds, `usage` 60 seconds, `models` 30 seconds, `transcript` 30 seconds. `run` has no timeout of its own: it ends when the plugin does or when the task is stopped or times out (`bee.engine.timeout.bee` for Bee, `bee.engine.timeout.worker` for workers).

## Messages

Both sides ignore unknown fields, so new optional fields can be added within version 1.

### Request

```json
{
  "protocol_version": 1,
  "method": "run",
  "openbee_version": "0.0.47",
  "engine_id": "claude",
  "language": "zh",
  "config": { "path": "" },
  "data_dir": "/home/u/.openbee/plugins/data/claude",
  "state_dir": "/home/u/.openbee/.claude",
  "params": {}
}
```

| Field | Rules |
|---|---|
| `protocol_version` | `1`. |
| `method` | `run`, `check`, `usage`, `models` or `transcript`. |
| `openbee_version` | The openbee version. |
| `engine_id` | The plugin's `id`. |
| `language` | The user's language, `en` or `zh`. |
| `config` | The plugin's settings with manifest defaults applied and validated, under the same rules as a channel plugin's `initialize.config`. Always an object; `secret` values arrive in plain text. |
| `data_dir`, `state_dir` | See [`data_dir` and `state_dir`](#data_dir-and-state_dir). |
| `params` | Depends on `method`; `{}` for `check` and `models`. |

### Response

A single line, either of:

```json
{ "result": { } }
{ "error": { "message": "claude not found on PATH" } }
```

`error.message` is shown to the user. The shape of `result` depends on the method.

### `run`

Runs one task. The call lasts as long as the task.

```json
"params": {
  "role": "bee",
  "work_dir": "/home/u/.openbee/bee",
  "prompt": "...",
  "session_id": "6f1c5a52-0000-4000-8000-000000000000",
  "resume": true,
  "extra_args": ["--verbose"],
  "model": "opus",
  "effort": "high",
  "log_path": "/home/u/.openbee/logs/2026-10-29/exec-123.log",
  "mcp": { "name": "openbee", "url": "http://127.0.0.1:12350/mcp", "api_key_env": "OPENBEE_API_KEY" }
}
```

| Field | Rules |
|---|---|
| `role` | `bee` or `worker`. |
| `work_dir` | The directory the CLI must run in. |
| `prompt` | The full prompt, passed through byte for byte. It can be several MB and contain newlines, quotes and emoji. |
| `session_id` | openbee's session id. The plugin keeps the mapping to its CLI's own session (for example a thread id) in `state_dir`. |
| `resume` | `true` when the session has run before and the plugin should continue the CLI conversation instead of starting one. |
| `extra_args` | The worker's own engine arguments for this engine (for Bee, the Bee's); always an array, possibly empty. Append them after the plugin's own arguments. |
| `model` | The model for this engine: for a worker its own setting, for Bee the Bee setting. Omitted when empty. Pass it to the CLI's model option before `extra_args`; when `extra_args` already choose a model, keep theirs. Older plugins ignore it. |
| `effort` | The thinking level for this engine: for a worker its own setting, for Bee the Bee setting. Omitted when empty. Pass it to the CLI's own effort option; when `extra_args` already set one, keep theirs. Older plugins ignore it. |
| `log_path` | A file in an existing directory. The plugin writes the CLI's output to it; the format is up to the plugin. |
| `mcp` | Omitted when openbee has no external address. Otherwise the plugin registers an MCP server called `name` at `url` with the CLI, in whatever way that CLI supports. `api_key_env` is the name of the environment variable that holds the API key; refer to the key by that name and never write its value into arguments or files. |

Result:

```json
{ "result": { "text": "final reply", "error": "" } }
```

| Response | openbee records |
|---|---|
| `text` set, `error` empty | The task succeeded and `text` is the final reply. |
| `error` non-empty | The task failed with that message. `text` may still carry the reply produced so far, and is kept. Use it for a non-zero CLI exit, `is_error` results, `stopReason=error` and the like. |
| `{"error": {"message": "..."}}` | The task failed with that message. |
| No response | The task failed (see [Process rules](#process-rules)). |

When a task is stopped or times out, openbee sends `SIGTERM` to the process group and `SIGKILL` 3 seconds later to whatever is left (see [Process rules](#process-rules)). The plugin does not need to answer.

### `check`

Reports whether the CLI can be used. `params` is `{}`.

```json
{ "result": { "version": "2.1.314", "path": "/usr/local/bin/claude" } }
```

or `{"error": {"message": "claude not found on PATH"}}`. A plugin finds its CLI from the `path` setting when it has one, otherwise on `PATH`. The call times out after 30 seconds.

### `usage`

Reads token usage for a batch of sessions. openbee starts one `usage` process per engine in each token statistics round, and does not call it with an empty list.

```json
"params": { "session_ids": ["6f1c...", "a2b9..."] }
```

```json
{
  "result": {
    "usage": {
      "6f1c...": [
        { "model": "claude-opus", "input_tokens": 1, "output_tokens": 2, "cache_creation_tokens": 0, "cache_read_tokens": 0 }
      ]
    }
  }
}
```

`input_tokens` counts only input that was not read from or written to the cache; those go in `cache_read_tokens` and `cache_creation_tokens`. Count each model message once. Sessions that cannot be found are left out of `usage`. The call times out after 60 seconds.

### `models`

Lists the models and thinking levels a worker or Bee can use with this engine. openbee calls it when the user opens a Model or thinking level field, and when Bee calls `list_models`. `params` is `{}`.

```json
{
  "result": {
    "models": [
      { "id": "opus", "name": "Opus", "efforts": ["low", "medium", "high", "max"], "default_effort": "high" },
      { "id": "deepseek/deepseek-flash", "name": "DeepSeek Flash" }
    ],
    "efforts": ["low", "medium", "high"]
  }
}
```

`id` is the value openbee sends back as `run`'s `model`; `name` is optional display text. An empty list is valid. The user can always type a model that is not listed, so list what the CLI reports and do not guess. A plugin without `models` (for example one built on engine SDK 0.1) answers with an error; openbee then shows the field without suggestions. The call times out after 30 seconds.

| Field | Rules |
|---|---|
| `efforts` | Optional. The levels openbee may send as `run`'s `effort`, in the CLI's own ids, weakest first. Present, even as `[]`, means the plugin passes `effort` on to the CLI; absent means it does not. `[]` means the CLI takes a level but the plugin cannot list them, so the user types one. |
| `models[].efforts` | Optional. This model's levels; they replace the top-level `efforts` for it. |
| `models[].default_effort` | Optional. The level the CLI uses for this model when `run` has no `effort`. |

List the levels the CLI reports, and do not guess. openbee drops levels that contain whitespace, start with `-` or are longer than 64 characters.

### `transcript`

Optional. Reads the log `run` wrote and returns what the task did, step by step, for openbee's execution process view. openbee calls it when the user opens that view, for a finished or a running task. While a run is live and its view is open, openbee calls it about every 2 seconds, so it should be fast and free of side effects.

```json
"params": { "log_path": "/home/u/.openbee/logs/2026-11-23/exec-123.log" }
```

```json
{
  "result": {
    "steps": [
      { "type": "thinking", "text": "Check the failing test first." },
      { "type": "tool", "kind": "command", "name": "Bash", "summary": "go test ./...", "output": "ok  \tgithub.com/...", "status": "done", "duration_ms": 4200 },
      { "type": "tool", "kind": "edit", "name": "Edit", "summary": "main.go", "diff": "-\treturn nil\n+\treturn err", "status": "done" },
      { "type": "text", "text": "All tests pass." }
    ],
    "usage": [
      { "model": "claude-opus", "input_tokens": 10, "output_tokens": 1612, "cache_creation_tokens": 13765, "cache_read_tokens": 481475 }
    ]
  }
}
```

`steps` is ordered oldest first; an empty list is valid. Each step has a `type`:

| `type` | Fields |
|---|---|
| `text` | `text`: assistant reply text. Consecutive text merges into one step, separated by a blank line. |
| `thinking` | `text`: the reasoning. Leave out empty reasoning. |
| `tool` | `kind`: `command`, `read`, `edit`, `search`, `web`, `message` or `other`. `name`: the tool name, without an `mcp__<server>__` prefix. `summary`: one line, at most 300 characters. `output`: at most 4000 characters; when longer, the first 1000, `\n…\n`, then the last 2997. `diff`: optional, the change an edit tool made, one line per changed or context line, each starting with `+`, `-` or a space; clipped like `output`, on line boundaries: the first lines, a single `…` gap line, then the last lines. `status`: `running`, `done` or `error`; a tool with no result yet is `running`. `duration_ms`: only when both timestamps are known. |
| `error` | `text`: an error the run reported. |

- **Limits.** `text` is at most 20000 characters in every step.
- **What to skip.** Lines of the log that are not JSON (it also holds stderr), a truncated last line, and events of nested sub-agents (Claude's `parent_tool_use_id` set, pi's `parentToolCallId`).
- **`message`.** The `kind` of openbee's own `send_message` tool; its `summary` is the message content.
- **`usage`.** Optional: the tokens this run has used so far, per model, in the same shape as the `usage` method (use `""` as the model when the log doesn't name it). Count only this run, not the whole session. `[]` means nothing used yet. Leave `usage` out when the log can't tell; openbee then shows no token count.
- **Same environment and timeout as `check`.** No user Env settings and no `OPENBEE_API_KEY`; the call times out after 30 seconds.

A plugin without `transcript` answers `{"error": {"message": "unknown method \"transcript\""}}`. openbee then tells the user to update the engine plugin instead of showing a failure. Plugins built on `@theopenbee/engine-sdk` 0.4.0 or later get this from `Engine.transcript` (0.6.0 or later to return `usage`), and the SDK's `TranscriptBuilder` applies every limit above, so the plugin only translates its own log format.
