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

An instance admin can give these a short address on the Store screen (or
`POST /api/admin/kv-url`): a slug they type or generate, so values are also at
`$URL/<slug>/greeting`, or no slug, so they are at `$URL/greeting`. Only
requests with an API key use it, and `/api/kv/<key>` keeps working.

- A key is 1-200 characters of letters, digits and `. _ ~ : @ -`.
- A value is UTF-8 text up to `kv.max_value_bytes` (256 KiB by default).
- Each key keeps its last `kv.max_versions_per_key` earlier values. A run of
  appends keeps one, the value before the run. They go when a deleted key's
  ten minutes are up, and do not travel with a copied or moved account.
- A missing key answers 404, and every refusal is JSON `{"error", "code"}`.

The same store has a JSON API under `/api/store`, used by the **Store** screen,
and MCP tools at `/mcp` (`kv_get`, `kv_set`, `kv_list`, `kv_delete`,
`kv_restore`, `kv_append`, `kv_replace`, `kv_history`, `kv_version`,
`kv_restore_version`). The full references are `config/api.md` and `config/mcp.md`.

## Settings

The `kv:` section of `config/config.yaml`, also editable on the Settings
screen:

| Key | Default | |
|---|---|---|
| `kv.enabled` | `true` | false makes every store route answer 404 |
| `kv.max_value_bytes` | `262144` | the largest value |
| `kv.max_keys_per_account` | `10000` | how many keys one account may keep |
| `kv.max_versions_per_key` | `20` | how many earlier values each key keeps; 0 keeps none |

## Run it

```bash
scripts/run.sh       # build and run locally
scripts/login.sh     # a login link for the owner
docker/run.sh        # the hardened container
scripts/build.sh     # single-file binaries in dist/
```

Built from the go-webserver template: login links, roles, API keys,
encryption at rest, logs, backups and Docker all come from there.
