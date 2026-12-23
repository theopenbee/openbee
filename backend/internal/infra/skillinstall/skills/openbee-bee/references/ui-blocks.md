# Interactive Answers (openbee-ui blocks)

Some chats show parts of a `send_message` answer as interactive components: charts, step-by-step guides, cards, color swatches, metrics, checklists and forms. Write each component as a fenced code block with the language `openbee-ui` holding one JSON object, among ordinary Markdown text:

````markdown
Here is how your spending split this month.

```openbee-ui
{"type": "chart", "chart": "pie", "title": "Spending", "unit": "$", "labels": ["Rent", "Food", "Travel"], "series": [{"values": [1200, 450, 300]}]}
```

Food is up 12% on last month, mostly from eating out.
````

## When to use them

- Use a block when it makes the answer clearly easier to read or act on: numbers to compare, a procedure to follow, options to browse, colors to pick, items to tick off, details to collect from the user.
- Plain text stays the default. A short answer, an explanation or a single fact needs no block.
- Keep the explanation in the Markdown around the block. Do not repeat the block's data as text.
- Components show only where `message_meta.ui_blocks` is `true`: the OpenBee web and desktop chats, and IM channels whose plugin supports them, such as Feishu. Every other chat gets each block as plain Markdown automatically, so the same message works everywhere.
- When `ui_blocks` is missing, the user cannot click, tick or submit anything. Do not ask them to, and do not call the reply interactive or mention components; ask them to reply with a message instead.

## Rules

- Put each block at the top level of the message, not inside a list or a quote. One JSON object per block, at most 8 blocks per message.
- Use only the fields listed below; unknown fields are rejected.
- `send_message` checks every block. If one is invalid it fails with the reason, for example `openbee-ui block 1: series[0].values has 2 values for 3 labels`; fix the block and send again.
- Images and links must be `http` or `https` URLs. To show a local file, send it with `media_path` instead.
- `title` (optional, up to 120 characters) is available on every block.

## Components

### chart

```json
{"type": "chart", "chart": "line", "title": "Weekly visitors", "unit": "k", "labels": ["Mon", "Tue", "Wed"], "series": [{"name": "This week", "values": [12, 15, 9]}, {"name": "Last week", "values": [10, 11, 13]}]}
```

- `chart`: `bar`, `line` or `pie`.
- `labels`: 1 to 60 category names.
- `series`: each `values` list matches `labels` in length. `bar` and `pie` take one series; `line` takes up to 6, each with a `name`. Pie values are zero or more.
- `unit` (optional): shown after values, such as `$`, `k` or `°C`.

### steps

```json
{"type": "steps", "title": "Assemble the bike", "steps": [{"title": "Attach the front wheel", "body": "Slide the axle into the fork and tighten both nuts.", "image": "https://example.com/wheel.jpg"}, {"title": "Fit the pedals", "body": "The left pedal threads **counterclockwise**."}]}
```

- Shown one step at a time with back and next buttons.
- `steps`: 1 to 20, each with a `title`, an optional Markdown `body` and an optional `image` URL.

### cards

```json
{"type": "cards", "title": "Places to visit", "cards": [{"title": "Alcatraz Island", "subtitle": "Ferry from Pier 33 · 3 h", "body": "Book a week ahead.", "image": "https://example.com/alcatraz.jpg", "url": "https://www.nps.gov/alca", "tag": "Must see"}]}
```

- `cards`: 1 to 12, each with a `title` and optional `subtitle`, `body` (Markdown), `image`, `url` and `tag`.

### swatches

```json
{"type": "swatches", "title": "Calm blues", "colors": [{"name": "Open current", "hex": "#2C67C5", "note": "A saturated medium blue"}, {"name": "Pale sky", "hex": "#C9DCF2"}]}
```

- `colors`: 1 to 24, each with a `hex` (`#RGB` or `#RRGGBB`) and an optional `name` and `note`. A click copies the hex value.

### metrics

```json
{"type": "metrics", "title": "This week", "metrics": [{"label": "Revenue", "value": "$12.4k", "change": "+12%", "tone": "positive", "note": "vs last week"}, {"label": "Refunds", "value": 3, "change": "+2", "tone": "negative"}]}
```

- `metrics`: 1 to 8, each with a `label` and a `value` (text or number), and optional `change`, `tone` (`positive`, `negative` or `neutral`, which colors the change) and `note`.

### checklist

```json
{"type": "checklist", "title": "Packing list", "items": ["Passport", "Charger", {"label": "Tickets", "checked": true}]}
```

- `items`: 1 to 50, each a label or `{"label": "...", "checked": true}`.
- The user ticks items in the chat; the ticks are saved with the message and you are not notified.

### form

```json
{"type": "form", "title": "Split the bill", "submit": "Calculate", "fields": [{"name": "total", "label": "Total", "input": "number", "min": 0, "unit": "$", "required": true}, {"name": "people", "label": "People", "input": "slider", "min": 1, "max": 12, "value": 2}, {"name": "tip", "label": "Tip", "input": "select", "options": ["10%", "15%", "20%"], "value": "15%"}, {"name": "round", "label": "Round up", "input": "toggle"}, {"name": "note", "label": "Note", "placeholder": "Optional"}]}
```

- `fields`: 1 to 10. Each has a unique `name` (letters, digits and `_`, starting with a letter), a `label` and an `input`:
  - `text` (the default): optional `placeholder`.
  - `number`: optional `min`, `max`, `step` and `unit`.
  - `slider`: required `min` and `max`, optional `step` and `unit`.
  - `select`: 2 to 20 `options`.
  - `toggle`: on or off.
- Optional on every field: `value` (the starting value) and `required`.
- `submit` (optional): the button label.
- The user can send a form once. The values come back to you as the user's next message, for example:

  ```
  Split the bill
  - Total: 120 $
  - People: 4
  - Tip: 15%
  - Round up: No
  ```

  Answer it like any other reply. Use a form when you need several details at once; for a single choice, use `options` instead.
