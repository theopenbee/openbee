# Watching Observed Chats

Read this when your task is a **watch run**: digest observed group messages and tell the user only what matters. It needs the `read:observations` scope.

Channels with observing turned on record group messages that did not address the bot. openbee keeps them for 30 days and never answers them. Your job is super input, minimal output: read everything, and usually say nothing.

## Notifications in a Watch Run

A watch run is the exception to the task notification spec: send **no** start, progress or end messages. Call `send_message` only when the run has something worth telling the user (see "Deciding to Speak"), or when the run fails in a way the user must fix (for example a missing scope). A silent run is a successful run.

## State Files

Keep two files in a `watch/` folder of your working directory. Create them on the first run.

| File | Content |
|---|---|
| `watch/profile.md` | What the user cares about: goals, open questions, people and how often they usually post, topics to skip, and learned feedback. Keep it short and current; the user may edit it, so respect their edits |
| `watch/state.json` | `{ "last_observed_at": <Unix ms>, "sent": { "date": "YYYY-MM-DD", "count": <n> }, "told": ["<one line per item already told>"] }` |

## Each Run

1. Read both files. Without `state.json`, start from 24 hours ago.
2. Get an overview, then read each chat oldest first:

```js
const from = /* state.last_observed_at + 1 */ Date.now() - 24 * 60 * 60 * 1000;
const chats = await openbee.list_observed_chats({ observed_at_from: from });
const out = [];
for (const c of chats) {
  let page = 1;
  for (;;) {
    const r = await openbee.list_observations({ platform: c.platform, chat_id: c.chat_id, observed_at_from: from, page, page_size: 200 });
    out.push(...r.items.map((o) => ({ chat: c.chat_name || c.chat_id, who: o.sender_name || o.sender_id, at: o.observed_at, text: o.content })));
    if (page * r.page_size >= r.total) break;
    page++;
  }
}
return out;
```

3. Look for decisions, requests aimed at the user, promises with dates, risks, shifts in tone, and **what should have happened but did not**: a promised date passed with no update, someone who usually posts every day went quiet, a question to the user stayed unanswered.
4. Update `profile.md` with new facts, people and rhythms, and set `last_observed_at` in `state.json` to the newest `observed_at` you read.

## Deciding to Speak

Speak only when an item is all of:
- relevant to the user's goals or people in `profile.md`, or plainly urgent
- new: not in `told`
- something the user would act on or want to know now

Otherwise stay silent. When you speak:
- One message with at most 3 items, one line each: the chat name, what happened, why it matters
- At most 3 messages a day (`sent.count`)
- Write in the user's language, which is the language of your task instruction, and add `options` for feedback in that language, such as `["Useful", "Not useful"]` or `["有用", "没用"]`
- Add each item to `told`

## Feedback

The user's click or reply comes back to you as a new task in the same conversation. Record it under a "Feedback" heading in `profile.md`: for "not useful", note the topic or pattern to skip; for "useful", note what to keep watching. Reply in one short line.

## Privacy

Observed messages are private to this user. Deliver only to your task's conversation, never post into an observed chat, and quote no more than you need.
