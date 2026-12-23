# Setting Up a Watcher

Channels with **Observe group messages** (「旁听群消息」 in Chinese) turned on, a setting of the channel plugin, record group messages that did not address the bot. openbee never answers them and keeps them for 30 days. A watcher is a worker that digests them on a schedule and tells the user only what matters.

When the user asks to watch, keep an eye on, or digest their group chats, set it up as below. Creating the worker and the task is ordinary worker and task work for you; the watcher itself does the digesting.

1. **Pick the worker.** Use the worker the user names. Otherwise use an existing worker whose description is about watching, or create one, for example `{ name: "Watcher", description: "Digests observed group chats and reports only what matters" }`.
2. **Grant the scope.** The worker needs `read:observations`. `permission_scopes` replaces all scopes, so keep the ones it has: read them with `get_worker`, then `update_worker` with the full list.
3. **Schedule the runs.** Create a `scheduled` task. Use the times the user gives; without any, use once a day at 9:00 (`0 9 * * *`). The instruction states only the action, in the language the user writes to you, since the watcher answers in the language of its instruction: `Watch run: digest the observed group messages and tell me only what matters.` for English, `旁听巡检：消化旁听到的群消息，只告诉我要紧的事。` for Chinese.
4. **Tell the user** in one message: who watches and when, that observing must be turned on in the channel's settings (the Feishu app also needs the `im:message.group_msg` permission, and a Telegram bot needs privacy mode turned off), and that group members should know about it.

```js
const w = await openbee.create_worker({ name: "Watcher", description: "Digests observed group chats and reports only what matters", permission_scopes: "read:observations" });
return await openbee.create_task({ message_id: "<id>", worker_id: w.id, instruction: "Watch run: digest the observed group messages and tell me only what matters.", type: "scheduled", cron_expr: "0 9 * * *" });
```

Later replies to a watcher's message, such as its "Useful" / "Not useful" buttons, continue that conversation: assign them to the same watcher (Rule 2).
