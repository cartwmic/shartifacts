# HTTP API

The UI and MCP share the same store. JSON requests must use `Content-Type: application/json`.

With [sign-in](security.md#sign-in) on, every request below needs a token, `-H "Authorization: Bearer shx_…"`, or a browser's session cookie; without one the API answers `401` with `{"code":"unauthenticated"}`. Share links, app pages and `/healthz` stay open.

```sh
curl -H 'Content-Type: application/json' http://localhost:8080/api/artifacts \
  -d '{"title":"Hello","kind":"html","content":"<h1>Hello, local network.</h1>"}'

curl http://localhost:8080/api/artifacts                   # the library; ?archived=only|include for the archive
curl http://localhost:8080/api/artifacts/ARTIFACT_ID

curl -X PUT -H 'Content-Type: application/json' \
  http://localhost:8080/api/artifacts/ARTIFACT_ID \
  -d '{"title":"Hello again","kind":"html","content":"<h1>Version two</h1>","base_version":1}'

# Small change: edits instead of content; omitted title/kind/description are kept
curl -X PUT -H 'Content-Type: application/json' \
  http://localhost:8080/api/artifacts/ARTIFACT_ID \
  -d '{"edits":[{"old_str":"Version two","new_str":"Version three"}],"base_version":2}'

curl -OJ 'http://localhost:8080/api/artifacts/ARTIFACT_ID/download?version=1'
curl -X DELETE 'http://localhost:8080/api/artifacts/ARTIFACT_ID?base_version=3'

# Archive several, then empty the archive (delete takes only archived artifacts)
curl -H 'Content-Type: application/json' http://localhost:8080/api/artifacts/bulk \
  -d '{"op":"archive","ids":["ARTIFACT_ID","OTHER_ID"]}'
curl -H 'Content-Type: application/json' http://localhost:8080/api/artifacts/bulk \
  -d '{"op":"delete","ids":["ARTIFACT_ID","OTHER_ID"]}'
```

| Endpoint | Body | Purpose |
| --- | --- | --- |
| `POST /api/artifacts/{id}/storage` | `{op, key, value, shared, prefix}` | `window.storage` operations; results match Claude's (`get` of a missing key returns `null`) |
| `GET/POST /api/artifacts/{id}/comments` | `{body, parent, quote, anchor, element, version, to_claude, author, stroke}` | List or add comments. `anchor` (a CSS path), `quote` and `element` (an opening tag) say what a comment points at; `version` is the one it was made on (the latest when left out). `stroke` is a drawing on a thread's first comment (`points`, `anchor`, `box`, `viewport`, `elements`, `color`, `width`; refused over 3000 points, 20 elements or 96 KiB). Listed threads carry `status` (`current`, `ok`, `lost` or `unchecked`) and `match` |
| `POST /api/artifacts/{id}/comments/matches` | `{version, results: [{id, found}]}` | Report whether each thread's target was found in an artifact version (at most the latest). Unknown ids and reports older than the stored one are ignored; replies `{updated}` |
| `PUT /api/artifacts/{id}/comments/{comment}` | `{resolved}` | Resolve or reopen a thread |
| `PUT /api/artifacts/{id}/pin` | `{pinned}` | Pin to the top of the library (no new revision) |
| `GET /api/artifacts?archived=&origin=&no_source=` | | Summaries, most recently updated first: the library by default, `only` the archive, `include` both (archived ones carry `archived_at`); another value is `400`. Each carries `source`: `{origin, thread}`, or `null`. `origin=NAME` keeps pages whose source origin is NAME, and `no_source=1` keeps pages with no source |
| `POST /api/artifacts/bulk` | `{op, ids}` | `archive`, `restore` or `delete` up to 200 artifacts (no new revision). `delete` permanently deletes archived artifacts only. Returns `{op, done, failed: [{id, error}]}`: one missing, or not archived for `delete`, fails without stopping the rest |
| `GET /api/search?q=&kind=&tag=&has=&updated=&archived=&sort=&limit=` | | Ranked search with excerpts (`q` takes the filters in **Finding things**; the other parameters add them, and `tag` repeats). The archive is left out unless `archived` is `include` or `only`; `sort=oldest` lists the least recently updated first |
| `GET /api/artifacts/{id}/related` | | Artifacts sharing its vocabulary, and suggested tags |
| `POST /api/artifacts/{id}/errors` | `{version, message}` | Record a runtime error seen in a saved version |
| `POST /api/complete` | `{prompt}` or `{messages}` | `window.claude.complete`; `503` unless `ANTHROPIC_API_KEY` is set |
| `POST /api/media?name=FILE` | raw bytes | Upload media or a data file, keeping its name |
| `POST /api/media/{grant}?name=FILE` | raw bytes | The same, with the signed upload URL that MCP hands an agent's shell when sign-in is on (valid for an hour, and only while the token or session it was made for exists) |
| `GET /api/media?usage=1` | | The media library; `usage` adds `used_by` to each file: the artifacts (source in any revision, or saved data) and apps (kept versions) that name it |
| `DELETE /api/media/{id}` | | Delete a file from the media library (`404` if there is none). Pages that embed it show it as missing |
| `GET /api/auth` | | `{enabled, signed_in, via}`: whether sign-in is on, and whether this request is signed in by `session` or `token`. Open to all |
| `POST /api/auth/login`, `POST /api/auth/logout` | `{password}`; `{everywhere}` | Sign a browser in (sets the session cookie; `403` `wrong_password`, `429` `rate_limited` with `Retry-After` after 10 tries in 15 minutes, `503` `busy` while too many checks run) or out (`everywhere` ends every session) |
| `PUT /api/auth/password`, `DELETE /api/auth/password` | `{current, password, revoke_tokens}`; `{current}` | Set or change the owner password, or turn sign-in off. The first password needs no `current`, and gets `409` if one was set meanwhile. `revoke_tokens` also revokes every agent token |
| `GET/POST /api/auth/tokens`, `DELETE /api/auth/tokens/{id}` | `{name}` | List, make (returns `token`, once) or revoke agent tokens |
| `GET/POST /api/people` | `{name}` | People; requests act as the one named in `X-Shartifacts-Viewer` |
| `POST /api/artifacts/{id}/db` | `{op, path, data, query, holder, ttlMs}` | `db` operations (`get`, `query`, `set`, `update`, `delete`, `acquire`) |
| `GET /api/artifacts/{id}/live?peer=&viewer=` | | Server-sent events: data, version, comment and room events |
| `POST /api/artifacts/{id}/room` | `{peer, room, op, topic, data, patch}` | `room` joins, presence and messages |
| `POST/GET /api/artifacts/{id}/assets`, `DELETE …/assets/{asset}`, `GET /_blob/{asset}` | raw bytes | Artifact assets |
| `POST /api/artifacts/{id}/publish` | `{base_version, html}` or `{base_version, files}` | The `artifact` capability's compare-and-set publish |
| `POST /api/sample`, `GET /api/sample/limits` | Messages-API turns and tools | The `sample` capability, one round at a time |
| `GET /api/connectors`, `POST /api/connectors/call`, `POST /api/connectors/describe` | `{server, tool, input}` | The `mcp` capability's connectors |
| `GET/POST /api/artifacts/{id}/shares`, `DELETE /api/shares/{token}`, `GET /api/config` | `{version}` (0 follows the latest) | Read-only share links; `share_origin` says whether sharing is on |
| `GET /s/{token}` (and `/meta`, `/preview…`, `/api/me`, `POST /api/db` and `/api/storage` reads, `/api/live`) | | The share page and its read-only runtime, on the share origin |
| `GET/POST /api/apps` | `{name, description, icon, files, binary_files, template}` or a zip/tar.gz body with `?name=` | List apps (with the runtime) or create one with its first version |
| `GET/PATCH/DELETE /api/apps/{id}` | `{name, description, icon, pinned}` | Read (`?logs` adds build logs), change or delete an app |
| `POST /api/apps/{id}/deployments` | `{base_version, files, binary_files, merge, remove, edits, note, promote}` or a zip/tar.gz body with `?note=&merge=&promote=&base_version=` | Deploy a version (`201`; `202` while it is still building) |
| `GET /api/apps/{id}/deployments/{n}/files[/{path}]`, `GET /api/apps/{id}/download?version=` | | A version's file list, one file, or its source as a zip |
| `PUT /api/apps/{id}/live` | `{version}` | Promote or roll back |
| `GET /api/apps/{id}/logs?version=&tail=`, `POST /api/apps/{id}/restart` | | Logs; stop the backends (the next request starts them) |
| `GET /api/apps/{id}/usage` | | Disk use: `versions` that keep files and their `versions_bytes` (shared files counted once), `data_bytes` and `data_files` of the backend data, `keep_versions`, and `data_quota` (0: none) |
| `PUT /api/apps/{id}/env` | `{vars: {NAME: "value" or null}}` | Backend variables and secrets |
| `POST /api/apps/{id}/shares`, `DELETE /api/app-shares/{token}` | `{version, read_only}` (0 follows live) | Public app links |
| `GET /api/apps/guide` | | The build contract as text |
| `GET /apps/{id}/manifest.webmanifest`, `GET /apps/{id}/icon.png`, `GET /apps/{id}/icon-maskable.png` | | The manifest and icons that install one app on its own ([apps.md](apps.md)) |
| `GET /apps/{id}/open?next=` | | With `SHARTIFACTS_PRIVATE_APP_ORIGIN`: redirects to the app's private address (`private_url` in the app), at the path `next`, signed in there when sign-in is on ([apps.md](apps.md#a-private-address-for-each-app)) |
| `PUT /api/apps/{id}/launcher-icon?for=` | a square PNG, 192–2048 px, up to 1 MiB | The launcher tile the hub draws; `for` names what it was drawn from (`launcher_icon` in the app) |
| `GET /api/ports?host=` | | The port registry: `claims` (by host, port and protocol) and `hosts`, every machine name in use ([ports.md](ports.md)) |
| `POST /api/ports` | `{host, port, from, protocol, service, owner, note}` | Claim a port (`201`), or update the claim the same service holds (`200`). Without `port`, the lowest free one at or above `from`. A port another service holds is `409` with `code: "port_taken"`, `holder` and `next_free`. `owner` defaults to the agent token's name |
| `DELETE /api/ports/{host}/{port}?protocol=` | | Release a claim (`protocol` defaults to `tcp`); `{released}` says whether there was one |
| `/run/{id}/{live or n}/…`, `/p/{token}/…` | | An app version's pages, and its backend under `api/` |

`POST` and `PUT /api/artifacts` accept `files` (`{"path": "content"}`, with `null` removing a file on update) and edits with `file`. `GET /preview/{id}?version=N` renders a saved version in a sandbox; a version with files redirects to `/preview/{id}/{N}/`, which serves the page with its files beneath it. `GET /view/{id}` is the full-page view. `GET /healthz` is a process health check. With sign-in on, the password and token endpoints need a signed-in browser: a token is refused with `403`, so a leaked token cannot make more or lock you out. `GET /login` is the login page. Browser live previews use `POST /api/previews` with `title`, `kind`, `content` and optional `files`, returning a one-use `url` that expires after two minutes (with files, a directory URL readable until it expires). Preview drafts are ephemeral and do not enter artifact history.

## Page source

Both `create_artifact` and `POST /api/artifacts` take `X-Origin` (machine) and `X-Thread` (conversation) at creation. A tool client without a per-call header can supply `writer_thread` on `create_artifact`. Conflicting values fail. The page returns `"source":{"origin":"personal","thread":"t-1"}`. Edits, archive and restore preserve it. The API rejects a `source` in the request body. A manual page with no source returns `"source":null`. An empty thread means the machine alone is known. Neither is proof of a writer. These values describe provenance and grant no access.

`GET /api/artifacts` and `GET /api/artifacts/{id}` return `source`; the MCP `list_artifacts` and `search_artifacts` tools include it for each page. Filter the list with `?origin=NAME` or `?no_source=1`.

With `SHARTIFACTS_REQUIRE_SOURCE=true` (`-require-source`, off by default), both creation routes require a machine and a conversation. A script missing either gets a 400 even without an agent token. Install updated publishers first. A fixed placeholder will fail. In T3, send `-H 'X-Origin: personal' -H "X-Thread: ${T3CODE_THREAD_ID:?Run in the writing conversation}"` with the appropriate machine label.

Two HTTP callers have no writing conversation. The library always sends `X-Shartifacts-Viewer`, even when empty. A publisher running outside a conversation, such as a scheduled report, explicitly sends `X-Writer-Status: none`. These exceptions apply only without agent tokens or source values. The response has `X-Writer-Status: unknown` and a null source. Each create attempt logs its route, request ID, duration and result, including the page ID and writer status on success. A public share never includes the writer.

For older pages, put verified creation receipts in `writer-receipts.jsonl` in the private data directory before starting the server. Each line looks like `{"id":"0123456789ab","origin":"personal","thread":"t-1"}`. Use only successful creation results with the exact page ID and originating conversation. A shared link alone is insufficient. The server ignores conflicting receipts, keeps any recorded writer and never changes a recorded machine. A malformed file stops startup. Moving the file aside and restarting removes the recovered associations without changing page files or revisions.
