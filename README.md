# GetSetServer

A key-value store for text. Each account keeps its own values under keys, and
any of the account's API keys can get and set them with plain curl.

## Get a key

Sign in (the owner's first login link is printed by `scripts/login.sh`), open
**Account -> API keys**, and make a key. A key with the `viewer` role can read
values but not change them.

## Use it

```bash
KEY=...                      # the API key
URL=http://127.0.0.1:37535   # server.public_url in production

# Set a value: the raw body is the value
curl -H "Authorization: Bearer $KEY" --data-binary 'hello' $URL/api/kv/greeting

# Set it from a file (PUT works too: curl -T notes.txt ...)
curl -H "Authorization: Bearer $KEY" --data-binary @notes.txt $URL/api/kv/notes

# Get it back, byte for byte, as text/plain
curl -H "Authorization: Bearer $KEY" $URL/api/kv/greeting

# Add to the end of it, creating it if it is not there
echo 'one more line' | curl -H "Authorization: Bearer $KEY" --data-binary @- "$URL/api/kv/notes?append=true"

# Read only the end: the last 20 lines, or the last 2000 bytes
curl -H "Authorization: Bearer $KEY" "$URL/api/kv/notes?tail_lines=20"
curl -H "Authorization: Bearer $KEY" "$URL/api/kv/notes?tail_bytes=2000"

# Keep a list: add an item to the top (or push=end), keeping the newest 100,
# then read the newest (index=-1 is the last item)
curl -H "Authorization: Bearer $KEY" --data-binary 'milk' "$URL/api/kv/mylist?push=top&max=100"
curl -H "Authorization: Bearer $KEY" "$URL/api/kv/mylist?index=0"

# Save only if nobody changed it since you read it: the GET's X-Revision
# header goes back as if_revision (409 if it moved on; 0 means "only if new")
curl -i -H "Authorization: Bearer $KEY" $URL/api/kv/greeting
curl -H "Authorization: Bearer $KEY" --data-binary 'hi' "$URL/api/kv/greeting?if_revision=12"

# Find and replace inside it ("all": true for every match)
curl -H "Authorization: Bearer $KEY" -H 'Content-Type: application/json' \
  -d '{"find": "hello", "replace": "hi"}' $URL/api/store/greeting/replace

# Its earlier versions, one of them, and putting that one back
curl -H "Authorization: Bearer $KEY" $URL/api/store/greeting/history
curl -H "Authorization: Bearer $KEY" $URL/api/store/greeting/history/12
curl -H "Authorization: Bearer $KEY" -X POST $URL/api/store/greeting/history/12/restore

# Delete it (restorable for ten minutes: POST /api/store/greeting/restore)
curl -H "Authorization: Bearer $KEY" -X DELETE $URL/api/kv/greeting

# List your keys, as JSON (?prefix=, ?q=, ?sort=, ?limit=, ?offset=)
curl -H "Authorization: Bearer $KEY" $URL/api/store
```

Use `--data-binary`, not `-d`: `-d` drops newlines.

From an iPhone, a shortcut with **Text** and **Get Contents of URL** does the
same POST: Method POST, an `Authorization` header of `Bearer <key>`, and Request
Body set to File with the Text. The "Use" screen has the steps and a picture,
and the addresses that add to a list.

An instance admin can give these a short address on the "Use" screen (or
`POST /api/admin/kv-url`): a slug they type or generate, so values are also at
`$URL/<slug>/greeting`, or no slug, so they are at `$URL/greeting`. Only
requests with an API key use it, and `/api/kv/<key>` keeps working.

- A key is 1-200 characters of letters, digits and `. _ ~ : @ -`.
- A value is UTF-8 text up to `kv.max_value_bytes` (256 KiB by default).
- A list is a value that is a JSON array. The first push makes it; a push to a
  key that holds other text answers 409 and changes nothing. Without `max` it
  grows until the value reaches `kv.max_value_bytes`, then pushes answer 413.
- Each key keeps its last `kv.max_versions_per_key` earlier values. A run of
  appends keeps one, the value before the run, and so does a run of pushes,
  plus one for each push that drops an item. They go when a deleted key's
  ten minutes are up, and do not travel with a copied or moved account.
- A missing key answers 404, and every refusal is JSON `{"error", "code"}`.

The same store has a JSON API under `/api/store`, used by the **Store** screen,
and MCP tools at `/mcp` (`kv_get`, `kv_set`, `kv_list`, `kv_delete`,
`kv_restore`, `kv_append`, `kv_push`, `kv_replace`, `kv_history`,
`kv_version`, `kv_restore_version`). The full references are `config/api.md` and `config/mcp.md`.

## Alerts

The **Alerts** screen sends a Pushover or iPB notification when a stored value
changes. A watch names a key (or every key with a prefix), may have conditions
on the value or on a field of a JSON value, and says when to alert:

| `on` | |
|---|---|
| `start`, `stop` | the value begins to match the conditions, or no longer does |
| `create`, `change`, `write` | a new key, a different value, or any write, if the conditions hold |
| `delete` | the key was deleted |
| `quiet` | nothing was written for `quiet_minutes` |

```bash
# Tell me when temp goes over 80, and when it is back
curl -H "Authorization: Bearer $KEY" -H 'Content-Type: application/json' \
  -d '{"name": "Too hot", "key": "temp", "on": ["start", "stop"],
       "conditions": [{"op": "gt", "value": "80"}]}' $URL/api/watches

# Tell me when the backup has not checked in for a day
curl -H "Authorization: Bearer $KEY" -H 'Content-Type: application/json' \
  -d '{"name": "Backup is late", "key": "backup.last", "on": ["quiet"], "quiet_minutes": 1440}' $URL/api/watches

# What was sent, and whether it arrived
curl -H "Authorization: Bearer $KEY" $URL/api/alerts
```

The owner sets the Pushover app token and the iPB server for everyone, and each
account adds its own user keys, on the Alerts screen. An account may use app
tokens of its own instead. API keys can manage watches but cannot see or change
where alerts go. The value is part of the alert unless the watch has
`hide_value`. An iPB server on a private address needs
`webhooks.allow_private_targets`. Alerts link to the Store screen when
`server.public_url` is set.

## Settings

The `kv:` and `alerts:` sections of `config/config.yaml`, also editable on the Settings
screen:

| Key | Default | |
|---|---|---|
| `kv.enabled` | `true` | false makes every store route answer 404 |
| `kv.max_value_bytes` | `262144` | the largest value |
| `kv.max_keys_per_account` | `10000` | how many keys one account may keep |
| `kv.max_versions_per_key` | `20` | how many earlier values each key keeps; 0 keeps none |
| `alerts.enabled` | `true` | false hides the Alerts screen and sends nothing |
| `alerts.max_watches_per_account` | `100` | how many watches one account may keep |
| `alerts.max_per_account_per_hour` | `60` | the most alerts one account may send in an hour |
| `alerts.pushover_url` | `https://api.pushover.net` | where Pushover takes messages; empty switches it off |

## Run it

```bash
scripts/run.sh       # build and run locally
scripts/login.sh     # a login link for the owner
docker/run.sh        # the hardened container
scripts/build.sh     # single-file binaries in dist/
```

Built from the go-webserver template: login links, roles, API keys,
encryption at rest, logs, backups and Docker all come from there.
