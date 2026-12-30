# GetSetServer MCP tools

This file is generated: do not edit it. Change the tools next to their handlers and run `scripts/api_docs.sh`. Every route is in [api.md](api.md).

Every tool POST /mcp offers. Written by scripts/api_docs.sh from the registered tools; do not edit by hand. A key sees the tools its role allows (adminOnly ones need an admin key), and a tool whose feature is switched off answers like one that does not exist. route is the HTTP route the tool stands for, with the same rules; http_only are the routes a key may call that have no tool, and why.

|  |  |
|---|---|
| Endpoint | `POST /mcp` |
| Transport | Streamable HTTP, stateless: one JSON-RPC message per POST, a JSON reply |
| Auth | Authorization: Bearer <API key> |

| Tool | Route | Who | What |
|---|---|---|---|
| [`admin_cancel_login_link`](#admin_cancel_login_link) | [`POST /api/admin/users/{user_id}/cancel-login-link`](api.md#post-apiadminusersuser_idcancel-login-link) | admin keys | Stop an account's login link working (admin) |
| [`admin_cancel_login_link_bulk`](#admin_cancel_login_link_bulk) | [`POST /api/bulk/admin/users/cancel-login-link`](api.md#post-apibulkadminuserscancel-login-link) | admin keys | Stop an account's login link working, for many at once (admin) |
| [`admin_copy_user_data`](#admin_copy_user_data) | [`POST /api/admin/users/{user_id}/copy-from`](api.md#post-apiadminusersuser_idcopy-from) | admin keys | Copy another account's data into this one (admin) |
| [`admin_create_invite_link`](#admin_create_invite_link) | [`POST /api/admin/invite-links`](api.md#post-apiadmininvite-links) | admin keys | Create an invite link (admin) |
| [`admin_create_mirror`](#admin_create_mirror) | [`POST /api/admin/mirrors`](api.md#post-apiadminmirrors) | admin keys | Mirror one account's data into another (admin) |
| [`admin_create_user`](#admin_create_user) | [`POST /api/admin/users`](api.md#post-apiadminusers) | admin keys | Create an account (admin) |
| [`admin_create_view_link`](#admin_create_view_link) | [`POST /api/admin/users/{user_id}/view-links`](api.md#post-apiadminusersuser_idview-links) | admin keys | Make a view link to an account (admin) |
| [`admin_delete_invite_link`](#admin_delete_invite_link) | [`POST /api/admin/invite-links/{link_id}/delete`](api.md#post-apiadmininvite-linkslink_iddelete) | admin keys | Delete an invite link (admin) |
| [`admin_delete_invite_link_bulk`](#admin_delete_invite_link_bulk) | [`POST /api/bulk/admin/invite-links/delete`](api.md#post-apibulkadmininvite-linksdelete) | admin keys | Delete an invite link, for many at once (admin) |
| [`admin_delete_mirror`](#admin_delete_mirror) | [`POST /api/admin/mirrors/{mirror_id}/delete`](api.md#post-apiadminmirrorsmirror_iddelete) | admin keys | End a mirror (admin) |
| [`admin_delete_user`](#admin_delete_user) | [`POST /api/admin/users/{user_id}/delete`](api.md#post-apiadminusersuser_iddelete) | admin keys | Delete an account (admin) |
| [`admin_delete_user_bulk`](#admin_delete_user_bulk) | [`POST /api/bulk/admin/users/delete`](api.md#post-apibulkadminusersdelete) | admin keys | Delete an account, for many at once (admin) |
| [`admin_get_theme_defaults`](#admin_get_theme_defaults) | [`GET /api/admin/theme-defaults`](api.md#get-apiadmintheme-defaults) | admin keys | Default themes (admin) |
| [`admin_list_files`](#admin_list_files) | [`GET /api/admin/files`](api.md#get-apiadminfiles) | admin keys | List everyone's files (admin) |
| [`admin_list_invite_links`](#admin_list_invite_links) | [`GET /api/admin/invite-links`](api.md#get-apiadmininvite-links) | admin keys | List invite links (admin) |
| [`admin_list_mirrors`](#admin_list_mirrors) | [`GET /api/admin/mirrors`](api.md#get-apiadminmirrors) | admin keys | Mirrors between accounts (admin) |
| [`admin_list_user_sessions`](#admin_list_user_sessions) | [`GET /api/admin/users/{user_id}/sessions`](api.md#get-apiadminusersuser_idsessions) | admin keys | An account's signed-in devices (admin) |
| [`admin_list_users`](#admin_list_users) | [`GET /api/admin/users`](api.md#get-apiadminusers) | admin keys | List users (admin) |
| [`admin_list_view_links`](#admin_list_view_links) | [`GET /api/admin/users/{user_id}/view-links`](api.md#get-apiadminusersuser_idview-links) | admin keys | An account's view links (admin) |
| [`admin_reissue_login`](#admin_reissue_login) | [`POST /api/admin/users/{user_id}/reissue-login`](api.md#post-apiadminusersuser_idreissue-login) | admin keys | A new login link for an account (admin) |
| [`admin_rename_invite_link`](#admin_rename_invite_link) | [`POST /api/admin/invite-links/{link_id}/rename`](api.md#post-apiadmininvite-linkslink_idrename) | admin keys | Rename an invite link (admin) |
| [`admin_rename_user`](#admin_rename_user) | [`POST /api/admin/users/{user_id}/rename`](api.md#post-apiadminusersuser_idrename) | admin keys | Rename someone (admin) |
| [`admin_reset_two_factor`](#admin_reset_two_factor) | [`POST /api/admin/users/{user_id}/reset-two-factor`](api.md#post-apiadminusersuser_idreset-two-factor) | admin keys | Turn off an account's two-factor (admin) |
| [`admin_reset_two_factor_bulk`](#admin_reset_two_factor_bulk) | [`POST /api/bulk/admin/users/reset-two-factor`](api.md#post-apibulkadminusersreset-two-factor) | admin keys | Turn off an account's two-factor, for many at once (admin) |
| [`admin_restore_invite_link`](#admin_restore_invite_link) | [`POST /api/admin/invite-links/{link_id}/restore`](api.md#post-apiadmininvite-linkslink_idrestore) | admin keys | Undo deleting an invite link (admin) |
| [`admin_restore_invite_link_bulk`](#admin_restore_invite_link_bulk) | [`POST /api/bulk/admin/invite-links/restore`](api.md#post-apibulkadmininvite-linksrestore) | admin keys | Undo deleting an invite link, for many at once (admin) |
| [`admin_revoke_access`](#admin_revoke_access) | [`POST /api/admin/users/{user_id}/revoke-access`](api.md#post-apiadminusersuser_idrevoke-access) | admin keys | Revoke a user's access (admin) |
| [`admin_revoke_access_bulk`](#admin_revoke_access_bulk) | [`POST /api/bulk/admin/users/revoke-access`](api.md#post-apibulkadminusersrevoke-access) | admin keys | Revoke a user's access, for many at once (admin) |
| [`admin_revoke_invite_link`](#admin_revoke_invite_link) | [`POST /api/admin/invite-links/{link_id}/revoke`](api.md#post-apiadmininvite-linkslink_idrevoke) | admin keys | Switch off an invite link (admin) |
| [`admin_revoke_invite_link_bulk`](#admin_revoke_invite_link_bulk) | [`POST /api/bulk/admin/invite-links/revoke`](api.md#post-apibulkadmininvite-linksrevoke) | admin keys | Switch off an invite link, for many at once (admin) |
| [`admin_revoke_user_session`](#admin_revoke_user_session) | [`POST /api/admin/users/{user_id}/sessions/{session_id}/revoke`](api.md#post-apiadminusersuser_idsessionssession_idrevoke) | admin keys | Sign out one of an account's devices (admin) |
| [`admin_revoke_user_session_bulk`](#admin_revoke_user_session_bulk) | [`POST /api/bulk/admin/users/sessions/revoke`](api.md#post-apibulkadminuserssessionsrevoke) | admin keys | Sign out one of an account's devices, for many at once (admin) |
| [`admin_revoke_view_link`](#admin_revoke_view_link) | [`POST /api/admin/users/{user_id}/view-links/{link_id}/revoke`](api.md#post-apiadminusersuser_idview-linkslink_idrevoke) | admin keys | Stop an account's view link (admin) |
| [`admin_set_invite_link_limits`](#admin_set_invite_link_limits) | [`POST /api/admin/invite-links/{link_id}/limits`](api.md#post-apiadmininvite-linkslink_idlimits) | admin keys | Change an invite link's places and expiry (admin) |
| [`admin_set_kv_address`](#admin_set_kv_address) | [`POST /api/admin/kv-url`](api.md#post-apiadminkv-url) | admin keys | Set the store's short address (admin) |
| [`admin_set_theme_defaults`](#admin_set_theme_defaults) | [`POST /api/admin/theme-defaults`](api.md#post-apiadmintheme-defaults) | admin keys | Replace the default themes (admin) |
| [`admin_set_user_disabled`](#admin_set_user_disabled) | [`POST /api/admin/users/{user_id}/disabled`](api.md#post-apiadminusersuser_iddisabled) | admin keys | Disable or enable a user (admin) |
| [`admin_set_user_disabled_bulk`](#admin_set_user_disabled_bulk) | [`POST /api/bulk/admin/users/disabled`](api.md#post-apibulkadminusersdisabled) | admin keys | Disable or enable a user, for many at once (admin) |
| [`admin_set_user_expiry`](#admin_set_user_expiry) | [`POST /api/admin/users/{user_id}/expiry`](api.md#post-apiadminusersuser_idexpiry) | admin keys | Set when an account expires (admin) |
| [`admin_set_user_role`](#admin_set_user_role) | [`POST /api/admin/users/{user_id}/role`](api.md#post-apiadminusersuser_idrole) | admin keys | Change an account's role (admin) |
| [`admin_set_user_role_bulk`](#admin_set_user_role_bulk) | [`POST /api/bulk/admin/users/role`](api.md#post-apibulkadminusersrole) | admin keys | Change an account's role, for many at once (admin) |
| [`admin_set_user_theme`](#admin_set_user_theme) | [`POST /api/admin/users/{user_id}/theme`](api.md#post-apiadminusersuser_idtheme) | admin keys | Give an account a theme (admin) |
| [`admin_storage`](#admin_storage) | [`GET /api/admin/storage`](api.md#get-apiadminstorage) | admin keys | Storage for everyone (admin) |
| [`admin_switch_on_invite_link`](#admin_switch_on_invite_link) | [`POST /api/admin/invite-links/{link_id}/switch-on`](api.md#post-apiadmininvite-linkslink_idswitch-on) | admin keys | Switch an invite link back on (admin) |
| [`admin_switch_on_invite_link_bulk`](#admin_switch_on_invite_link_bulk) | [`POST /api/bulk/admin/invite-links/switch-on`](api.md#post-apibulkadmininvite-linksswitch-on) | admin keys | Switch an invite link back on, for many at once (admin) |
| [`admin_sync_mirror`](#admin_sync_mirror) | [`POST /api/admin/mirrors/{mirror_id}/sync`](api.md#post-apiadminmirrorsmirror_idsync) | admin keys | Bring a mirror up to date now (admin) |
| [`alert_list`](#alert_list) | [`GET /api/alerts`](api.md#get-apialerts) | any key | Recent alerts |
| [`cancel_my_login_link`](#cancel_my_login_link) | [`POST /api/account/login-link/cancel`](api.md#post-apiaccountlogin-linkcancel) | any key | Stop your own login link working |
| [`create_my_login_link`](#create_my_login_link) | [`POST /api/account/login-link`](api.md#post-apiaccountlogin-link) | any key | A login link for yourself |
| [`files_delete`](#files_delete) | [`POST /api/files/{file_id}/delete`](api.md#post-apifilesfile_iddelete) | any key | Delete a file |
| [`files_delete_bulk`](#files_delete_bulk) | [`POST /api/bulk/files/delete`](api.md#post-apibulkfilesdelete) | any key | Delete a file, for many at once |
| [`files_download_url`](#files_download_url) | [`GET /api/files/{file_id}/download`](api.md#get-apifilesfile_iddownload) | any key | Where to download a file |
| [`files_finish_upload`](#files_finish_upload) | [`POST /api/files/{file_id}/finish`](api.md#post-apifilesfile_idfinish) | any key | Finish an upload |
| [`files_get`](#files_get) | [`GET /api/files/{file_id}`](api.md#get-apifilesfile_id) | any key | One of your files |
| [`files_list`](#files_list) | [`GET /api/files`](api.md#get-apifiles) | any key | List your files |
| [`files_rename`](#files_rename) | [`POST /api/files/{file_id}/rename`](api.md#post-apifilesfile_idrename) | any key | Rename a file |
| [`files_restore`](#files_restore) | [`POST /api/files/{file_id}/restore`](api.md#post-apifilesfile_idrestore) | any key | Restore a deleted file |
| [`files_restore_bulk`](#files_restore_bulk) | [`POST /api/bulk/files/restore`](api.md#post-apibulkfilesrestore) | any key | Restore a deleted file, for many at once |
| [`files_start_upload`](#files_start_upload) | [`POST /api/files`](api.md#post-apifiles) | any key | Start uploading a file |
| [`kv_address`](#kv_address) | [`GET /api/kv-url`](api.md#get-apikv-url) | any key | The store's address |
| [`kv_append`](#kv_append) | [`POST /api/store/{key}/append`](api.md#post-apistorekeyappend) | any key | Append to a value |
| [`kv_delete`](#kv_delete) | [`POST /api/store/{key}/delete`](api.md#post-apistorekeydelete) | any key | Delete a value |
| [`kv_delete_bulk`](#kv_delete_bulk) | [`POST /api/bulk/store/delete`](api.md#post-apibulkstoredelete) | any key | Delete a value, for many at once |
| [`kv_get`](#kv_get) | [`GET /api/store/{key}`](api.md#get-apistorekey) | any key | Get a value |
| [`kv_history`](#kv_history) | [`GET /api/store/{key}/history`](api.md#get-apistorekeyhistory) | any key | List a value's versions |
| [`kv_list`](#kv_list) | [`GET /api/store`](api.md#get-apistore) | any key | List your keys |
| [`kv_push`](#kv_push) | [`POST /api/store/{key}/push`](api.md#post-apistorekeypush) | any key | Push to a list |
| [`kv_replace`](#kv_replace) | [`POST /api/store/{key}/replace`](api.md#post-apistorekeyreplace) | any key | Find and replace in a value |
| [`kv_restore`](#kv_restore) | [`POST /api/store/{key}/restore`](api.md#post-apistorekeyrestore) | any key | Restore a deleted value |
| [`kv_restore_bulk`](#kv_restore_bulk) | [`POST /api/bulk/store/restore`](api.md#post-apibulkstorerestore) | any key | Restore a deleted value, for many at once |
| [`kv_restore_version`](#kv_restore_version) | [`POST /api/store/{key}/history/{revision}/restore`](api.md#post-apistorekeyhistoryrevisionrestore) | any key | Restore a version of a value |
| [`kv_set`](#kv_set) | [`POST /api/store/{key}`](api.md#post-apistorekey) | any key | Set a value |
| [`kv_version`](#kv_version) | [`GET /api/store/{key}/history/{revision}`](api.md#get-apistorekeyhistoryrevision) | any key | Get a version of a value |
| [`label_my_session`](#label_my_session) | [`POST /api/account/sessions/{session_id}/label`](api.md#post-apiaccountsessionssession_idlabel) | any key | Name one of your devices |
| [`list_my_sessions`](#list_my_sessions) | [`GET /api/account/sessions`](api.md#get-apiaccountsessions) | any key | Your signed-in devices |
| [`list_team`](#list_team) | [`GET /api/team`](api.md#get-apiteam) | any key | List team |
| [`mint_api_key`](#mint_api_key) | [`POST /api/keys/self/mint`](api.md#post-apikeysselfmint) | any key | Make a short-lived key for an agent |
| [`my_storage`](#my_storage) | [`GET /api/account/storage`](api.md#get-apiaccountstorage) | any key | Your storage |
| [`rename_account`](#rename_account) | [`POST /api/account/rename`](api.md#post-apiaccountrename) | any key | Rename your account |
| [`revoke_my_other_sessions`](#revoke_my_other_sessions) | [`POST /api/account/sessions/revoke-others`](api.md#post-apiaccountsessionsrevoke-others) | any key | Sign out all your devices |
| [`revoke_my_session`](#revoke_my_session) | [`POST /api/account/sessions/{session_id}/revoke`](api.md#post-apiaccountsessionssession_idrevoke) | any key | Sign out one of your devices |
| [`revoke_my_session_bulk`](#revoke_my_session_bulk) | [`POST /api/bulk/account/sessions/revoke`](api.md#post-apibulkaccountsessionsrevoke) | any key | Sign out one of your devices, for many at once |
| [`set_shortcuts`](#set_shortcuts) | [`POST /api/account/shortcuts`](api.md#post-apiaccountshortcuts) | any key | Change your keyboard shortcuts |
| [`set_theme`](#set_theme) | [`POST /api/account/theme`](api.md#post-apiaccounttheme) | any key | Pick your theme |
| [`set_themes`](#set_themes) | [`POST /api/account/themes`](api.md#post-apiaccountthemes) | any key | Replace your own themes |
| [`watch_create`](#watch_create) | [`POST /api/watches`](api.md#post-apiwatches) | any key | Watch a key |
| [`watch_delete`](#watch_delete) | [`POST /api/watches/{watch_id}/delete`](api.md#post-apiwatcheswatch_iddelete) | any key | Delete a watch |
| [`watch_list`](#watch_list) | [`GET /api/watches`](api.md#get-apiwatches) | any key | List your watches |
| [`watch_restore`](#watch_restore) | [`POST /api/watches/{watch_id}/restore`](api.md#post-apiwatcheswatch_idrestore) | any key | Restore a deleted watch |
| [`watch_set_enabled`](#watch_set_enabled) | [`POST /api/watches/{watch_id}/enabled`](api.md#post-apiwatcheswatch_idenabled) | any key | Switch a watch on or off |
| [`watch_test`](#watch_test) | [`POST /api/watches/{watch_id}/test`](api.md#post-apiwatcheswatch_idtest) | any key | Send a watch's test alert |
| [`watch_update`](#watch_update) | [`POST /api/watches/{watch_id}`](api.md#post-apiwatcheswatch_id) | any key | Change a watch |
| [`whoami`](#whoami) | [`GET /api/me`](api.md#get-apime) | any key | Who am I |

## admin_cancel_login_link

Void an account's live login link without making a new one: a link that went somewhere it should not have. Devices it already signed in stay signed in; admin_revoke_access ends those too. Answers with removed: 0 or 1.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/cancel-login-link`](api.md#post-apiadminusersuser_idcancel-login-link) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_cancel_login_link_bulk

Runs admin_cancel_login_link once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/users/cancel-login-link`](api.md#post-apibulkadminuserscancel-login-link) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## admin_copy_user_data

Copies what from_user_id made in the app (its themes and shortcuts, its files, and the app's own records) to user_id, as new records, in one step: all of it or none. Sessions, API keys, login and invite links, webhooks, the password, the PIN and two-factor are never copied. Themes and shortcuts are copied only to an account with none of its own. 409 when either account is the owner, an owner seat or a service account; the owner rule applies to both accounts. dry_run says what would be copied and writes nothing.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/copy-from`](api.md#post-apiadminusersuser_idcopy-from) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `dry_run` | boolean | no |  | Say what would be copied, and write nothing. |
| `from_user_id` | integer | yes | at least 1 | The account whose data is copied. user_id, in the path, receives the copy. |
| `on_name_clash` | string | no | one of `suffix`, `merge`, `skip` | A record whose name the target already has: suffix (the default) copies it with " (from <source's name>)" added; merge puts its items into the target's record of that name where the part supports it, and is suffix elsewhere; skip leaves it out. |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_create_invite_link

One link for a group: each person who opens it joins as a new account with role (user, the default, or viewer), up to max_uses people, for days days. Answers with join_url (shown only now) and the link's details. Revoking or deleting this API key switches the link off.

|  |  |
|---|---|
| Route | [`POST /api/admin/invite-links`](api.md#post-apiadmininvite-links) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `days` | integer | yes | 1 to 365 |  |
| `label` | string | yes | 1 to 80 characters |  |
| `max_uses` | integer | yes | 1 to 1000 |  |
| `role` | string | no | one of `user`, `viewer`; default `user` | The role each person who joins gets: user, or viewer (reads only). |

## admin_create_mirror

Copies what from_user_id makes in the app to to_user_id, and keeps the copies current: new records, changes and deletes follow within about a minute. two_way mirrors to_user_id's back as well; when a record changed on both sides, the later change wins. Records that arrived through a mirror are never mirrored onward. The parts are copy-from's (themes and shortcuts are not mirrored); the refusals are copy-from's, plus 409 when the two accounts already have a mirror. The first sync runs now, and the reply carries its report.

|  |  |
|---|---|
| Route | [`POST /api/admin/mirrors`](api.md#post-apiadminmirrors) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `from_user_id` | integer | yes | at least 1 | The account whose data is mirrored. |
| `on_name_clash` | string | no | one of `suffix`, `merge`, `skip` | A record whose name the other account already has: suffix (the default) copies it with " (from <name>)" added; skip leaves it out. merge is suffix here. |
| `to_user_id` | integer | yes | at least 1 | The account that receives the copies. |
| `two_way` | boolean | no |  | Mirror to_user_id's data back to from_user_id too. When a record changed on both sides, the later change wins. |

## admin_create_user

Make a new account and its first login link, to hand to the person. role is admin, user or viewer (reads only). account_expires_at, when given, is when the account stops working. Answers with user_id and the link. Answers with login_url (open it to sign in; it works once unless max_uses says otherwise), expires_at and max_uses. Any older link the account could still use stops working; its signed-in devices stay signed in. Revoking or deleting this API key voids the link while it is unused, and signs out every device it signed in.

|  |  |
|---|---|
| Route | [`POST /api/admin/users`](api.md#post-apiadminusers) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `account_expires_at` | string (date-time) or null | no |  | When the account stops working (RFC 3339). Left out: never. expires_in_minutes is the login link's expiry, not this. |
| `display_name` | string | yes | 1 to 80 characters |  |
| `expires_in_minutes` | integer or null | no | 0 to 525600 | 0 never expires. Default auth.login_token_ttl_seconds for a link that works once, auth.multi_use_login_token_ttl_seconds otherwise. |
| `kind` | string | no | one of `person`, `service`; default `person` | person, the default. service is refused (403 service_account): a service account is made by Connect on the owner's API keys screen. |
| `max_uses` | integer or null | no | 0 to 1000 | Sign-ins the link allows: 1-1000, or 0 for unlimited. Default 1. |
| `role` | string | yes | one of `admin`, `user`, `viewer` |  |

## admin_create_view_link

A link that shows the account to whoever opens it, read-only, with no sign-in: what the person sees, minus their sign-in settings. It lasts 7 days and any number of visits unless you say otherwise. The owner rule applies; an owner seat and a service account have none. The path is shown only now.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/view-links`](api.md#post-apiadminusersuser_idview-links) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `auto_open` | boolean | no |  | Open the view as soon as the link is visited, without the visitor pressing Open view. Needs max_uses 0 (unlimited). Default false. |
| `expires_in_minutes` | integer or null | no | 0 to 525600 | 0 never expires. Default 10080 (7 days). |
| `label` | string | no | at most 80 characters | What the link is for, shown in the list of links. At most 80 characters. |
| `max_uses` | integer or null | no | 0 to 1000 | Visits the link allows: 1-1000, or 0 (the default) for unlimited. |
| `show_banner` | boolean | no |  | Show the visitor a banner saying whose account this is, read-only, with a Stop viewing button. Default false: the view is read-only either way, with nothing saying so. |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_delete_invite_link

Take an invite link off the list and stop it working. The accounts it made stay. admin_restore_invite_link undoes it for a few minutes.

|  |  |
|---|---|
| Route | [`POST /api/admin/invite-links/{link_id}/delete`](api.md#post-apiadmininvite-linkslink_iddelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |

## admin_delete_invite_link_bulk

Runs admin_delete_invite_link once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/invite-links/delete`](api.md#post-apibulkadmininvite-linksdelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## admin_delete_mirror

The mirror stops. Its copies stay, as ordinary records of the account they are in, unless remove_copies is true.

|  |  |
|---|---|
| Route | [`POST /api/admin/mirrors/{mirror_id}/delete`](api.md#post-apiadminmirrorsmirror_iddelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `mirror_id` | integer | yes | at least 1 | The mirror's id, from GET /api/admin/mirrors (admin_list_mirrors over MCP). |
| `remove_copies` | boolean | no |  | Delete the copies the mirror made too. Without it they stay, as ordinary records of the account they are in. |

## admin_delete_user

Remove an account for good, with its sessions, login link and API keys. Cannot be undone: admin_set_user_disabled is the reversible version. Only the owner deletes an admin; nobody deletes the owner or themselves.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/delete`](api.md#post-apiadminusersuser_iddelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `moved` | boolean | no |  | true once the account moved to another instance and the import there answered: each kind of record then removes here what the move took along (AUTH-89). |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_delete_user_bulk

Runs admin_delete_user once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/users/delete`](api.md#post-apibulkadminusersdelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].moved` | boolean | no |  | true once the account moved to another instance and the import there answered: each kind of record then removes here what the move took along (AUTH-89). |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |
| `shared.moved` | boolean | no |  | true once the account moved to another instance and the import there answered: each kind of record then removes here what the move took along (AUTH-89). |

## admin_get_theme_defaults

The theme list everyone without their own list sees. themes is null while the built-in ones apply.

|  |  |
|---|---|
| Route | [`GET /api/admin/theme-defaults`](api.md#get-apiadmintheme-defaults) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## admin_list_files

Every account's files, a page at a time, with whose each one is (user_id, user_name). next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Route | [`GET /api/admin/files`](api.md#get-apiadminfiles) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `dir` | string | no | one of `asc`, `desc` | Default asc. |
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `q` | string | no |  | Keep files whose name or owner contains this, in any case. |
| `sort` | string | no | one of `name`, `user_name`, `size`, `created_at` | Field to sort the whole list by. Rows without it go last. |

## admin_list_invite_links

Group invite links, a page at a time: label, places used and left, expiry, and whether each still works. The links themselves are never shown again after creation. next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Route | [`GET /api/admin/invite-links`](api.md#get-apiadmininvite-links) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `dir` | string | no | one of `asc`, `desc` | Default asc. |
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `q` | string | no |  | Keep links whose label or maker contains this, in any case. |
| `sort` | string | no | one of `label`, `used`, `expires_at` | Field to sort the whole list by. Rows without it go last. |

## admin_list_mirrors

Every mirror, or with user_id only those that account is on, with each one's last sync, its report and any error.

|  |  |
|---|---|
| Route | [`GET /api/admin/mirrors`](api.md#get-apiadminmirrors) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `user_id` | integer | no | at least 0 | Only the mirrors this account is on, either side. |

## admin_list_user_sessions

Where an account is signed in: every session, with when it started and was last seen. Addresses are shown to the owner and service accounts only. Nobody sees the owner's, and only the owner sees another admin's.

|  |  |
|---|---|
| Route | [`GET /api/admin/users/{user_id}/sessions`](api.md#get-apiadminusersuser_idsessions) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_list_users

Accounts, a page at a time, including disabled ones, with each one's role and which is the owner. next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Route | [`GET /api/admin/users`](api.md#get-apiadminusers) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `dir` | string | no | one of `asc`, `desc` | Default asc. |
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `q` | string | no |  | Keep accounts whose name or username contains this, in any case. |
| `sort` | string | no | one of `display_name`, `role`, `disabled`, `created_at` | Field to sort the whole list by. Rows without it go last. |

## admin_list_view_links

The account's view links, newest first, with what each allows and whether it still opens the account. Revoked and expired ones stay listed for 30 days.

|  |  |
|---|---|
| Route | [`GET /api/admin/users/{user_id}/view-links`](api.md#get-apiadminusersuser_idview-links) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_reissue_login

For someone who lost their device or their link: a fresh login link for their account. Answers with login_url (open it to sign in; it works once unless max_uses says otherwise), expires_at and max_uses. Any older link the account could still use stops working; its signed-in devices stay signed in. Revoking or deleting this API key voids the link while it is unused, and signs out every device it signed in.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/reissue-login`](api.md#post-apiadminusersuser_idreissue-login) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expires_in_minutes` | integer or null | no | 0 to 525600 | 0 never expires. Default auth.login_token_ttl_seconds for a link that works once, auth.multi_use_login_token_ttl_seconds otherwise. |
| `max_uses` | integer or null | no | 0 to 1000 | Sign-ins the link allows: 1-1000, or 0 for unlimited. Default 1. |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_rename_invite_link

Change the label people see on an invite link's join page (1-80 characters). expect, when given, is the label you think it has now.

|  |  |
|---|---|
| Route | [`POST /api/admin/invite-links/{link_id}/rename`](api.md#post-apiadmininvite-linkslink_idrename) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expect` | string or null | no |  | The label you think it has. Answers 409 if it has another. |
| `label` | string | yes | 1 to 80 characters | 1-80 characters. |
| `link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |

## admin_rename_user

Change another account's display name (1-80 characters). Only the owner, or an instance admin, renames an admin. expect, when given, is the name you think it has now; if it changed meanwhile the rename is refused with the current name.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/rename`](api.md#post-apiadminusersuser_idrename) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `display_name` | string | yes | 1 to 80 characters | 1-80 characters. |
| `expect` | string or null | no |  | The name you think they have. Answers 409 if it is another. |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_reset_two_factor

For someone who lost both their phone and their recovery codes: switches their two-factor sign-in off so a login link lets them in again. Only the owner resets an admin's; the owner's is reset from a shell.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/reset-two-factor`](api.md#post-apiadminusersuser_idreset-two-factor) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_reset_two_factor_bulk

Runs admin_reset_two_factor once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/users/reset-two-factor`](api.md#post-apibulkadminusersreset-two-factor) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## admin_restore_invite_link

Bring back an invite link deleted in the last few minutes, working as before. The link then counts as this key's: revoking the key switches it off.

|  |  |
|---|---|
| Route | [`POST /api/admin/invite-links/{link_id}/restore`](api.md#post-apiadmininvite-linkslink_idrestore) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |

## admin_restore_invite_link_bulk

Runs admin_restore_invite_link once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/invite-links/restore`](api.md#post-apibulkadmininvite-linksrestore) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## admin_revoke_access

For an account that may be compromised: ends every session and voids its live login link and every API key it holds, at once. The account stays enabled; admin_reissue_login lets its owner back in. The owner and your own account cannot be revoked.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/revoke-access`](api.md#post-apiadminusersuser_idrevoke-access) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_revoke_access_bulk

Runs admin_revoke_access once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/users/revoke-access`](api.md#post-apibulkadminusersrevoke-access) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## admin_revoke_invite_link

Stop an invite link from letting anyone else join or sign in through it. Accounts it already made keep working. Cannot be switched back on.

|  |  |
|---|---|
| Route | [`POST /api/admin/invite-links/{link_id}/revoke`](api.md#post-apiadmininvite-linkslink_idrevoke) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |

## admin_revoke_invite_link_bulk

Runs admin_revoke_invite_link once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/invite-links/revoke`](api.md#post-apibulkadmininvite-linksrevoke) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## admin_revoke_user_session

End one of an account's sessions, rather than all of them with admin_revoke_access.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/sessions/{session_id}/revoke`](api.md#post-apiadminusersuser_idsessionssession_idrevoke) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `session_id` | string | yes |  | The device's id, from GET /api/account/sessions or GET /api/admin/users/{user_id}/sessions (list_my_sessions or admin_list_user_sessions over MCP). |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_revoke_user_session_bulk

Runs admin_revoke_user_session once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/users/sessions/revoke`](api.md#post-apibulkadminuserssessionsrevoke) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].session_id` | string | yes |  | The device's id, from GET /api/account/sessions or GET /api/admin/users/{user_id}/sessions (list_my_sessions or admin_list_user_sessions over MCP). |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## admin_revoke_view_link

The link stops working, and every view it has open ends. The owner rule applies.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/view-links/{link_id}/revoke`](api.md#post-apiadminusersuser_idview-linkslink_idrevoke) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `link_id` | string | yes | 1 to 64 characters | The link's id, from the list of the account's view links. |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_set_invite_link_limits

Set how many people the link may take in (never fewer than have joined) and, when days is given, a new expiry counted from now. The link then counts as this key's: revoking the key switches it off.

|  |  |
|---|---|
| Route | [`POST /api/admin/invite-links/{link_id}/limits`](api.md#post-apiadmininvite-linkslink_idlimits) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `days` | integer or null | no | 1 to 365 | Counted from now. Leave out to keep the expiry. |
| `link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |
| `max_uses` | integer | yes | 1 to 1000 | Not fewer than have joined. |

## admin_set_kv_address

Turn the short address on or off and set its slug: API keys of this instance then reach /api/kv/<key> also at /<slug>/<key>, or at /<key> with an empty slug. generate makes a random a-z0-9 slug of that length. Some slugs are refused because the server already answers them (api, docs, admin, ...). /api/kv/<key> keeps working.

|  |  |
|---|---|
| Route | [`POST /api/admin/kv-url`](api.md#post-apiadminkv-url) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `enabled` | boolean | yes |  | Let API keys use the short address. |
| `generate` | integer | no | 0 to 32 | Make a random slug of this many characters of a-z0-9 (4 to 32) instead of using slug. |
| `slug` | string | no | at most 64 characters | 1-64 characters of a-z, 0-9, - and _. Empty or left out: values sit at the site root. Ignored when generate is given. |

## admin_set_theme_defaults

Replace the theme list everyone without their own list sees, 1 to 40 themes in the Theme schema of the API reference. null puts the built-in themes back.

|  |  |
|---|---|
| Route | [`POST /api/admin/theme-defaults`](api.md#post-apiadmintheme-defaults) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `builtins` | integer | no |  | Which built-in themes this list has seen: the highest since in Theme.builtIn (static/js/theme.js) when it was saved. Built-in themes added after that join the list the browser shows. Left out: 0, the first ones. |
| `themes` | array of object or null | no |  | 1 to 40 themes. null goes back to the built-in ones. |
| `themes[].accent` | string | yes |  | The main color: what you can press. |
| `themes[].background` | string | no |  | The page. Left out: the mode's own. |
| `themes[].button` | object or null | no |  | How the theme's buttons look. A choice left out is the default (rounded, normal, raised, normal). |
| `themes[].button.case` | string | no | one of `normal`, `upper` |  |
| `themes[].button.depth` | string | no | one of `flat`, `raised`, `glossy` |  |
| `themes[].button.shape` | string | no | one of `square`, `soft`, `rounded`, `pill` |  |
| `themes[].button.weight` | string | no | one of `normal`, `medium`, `bold` |  |
| `themes[].dark` | object or null | no |  | A light theme's colors for dark mode, kept while it is light. Switching the theme to dark swaps them in. A light theme's light (or a dark theme's dark) is dropped. |
| `themes[].dark.accent` | string | yes |  | The main color: what you can press. |
| `themes[].dark.background` | string | no |  | The page. Left out: the mode's own. |
| `themes[].dark.overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `themes[].dark.second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `themes[].dark.surface` | string | no |  | Cards. Left out: the mode's own. |
| `themes[].id` | string | yes |  | Lower-case letters, digits, - and _, up to 32. |
| `themes[].light` | object or null | no |  | A dark theme's colors for light mode, kept while it is dark. Switching the theme to light swaps them in. |
| `themes[].light.accent` | string | yes |  | The main color: what you can press. |
| `themes[].light.background` | string | no |  | The page. Left out: the mode's own. |
| `themes[].light.overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `themes[].light.second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `themes[].light.surface` | string | no |  | Cards. Left out: the mode's own. |
| `themes[].mode` | string | yes | one of `light`, `dark` |  |
| `themes[].name` | string | yes |  | 1 to 60 characters. |
| `themes[].overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `themes[].second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `themes[].surface` | string | no |  | Cards. Left out: the mode's own. |

## admin_set_user_disabled

Switch an account off (disabled: true) or back on (false). Disabling signs it out everywhere and voids its live login link; its API keys stop working while it is off. Reversible. The owner and your own account cannot be disabled.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/disabled`](api.md#post-apiadminusersuser_iddisabled) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `disabled` | boolean | yes |  |  |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_set_user_disabled_bulk

Runs admin_set_user_disabled once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/users/disabled`](api.md#post-apibulkadminusersdisabled) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].disabled` | boolean | no |  |  |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |
| `shared.disabled` | boolean | no |  |  |

## admin_set_user_expiry

expires_at is when the account stops working (RFC 3339), or null for never. Once it passes the account counts as disabled: sign-in, its sessions and its keys stop, and housekeeping disables it and revokes its access. A later expiry does not re-enable an account housekeeping already disabled. It must be in the future. The owner's account never expires, nobody sets their own, and only the owner sets an admin's.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/expiry`](api.md#post-apiadminusersuser_idexpiry) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expires_at` | string (date-time) or null | yes |  | When the account stops working (RFC 3339), or null for never. |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_set_user_role

Make an account an admin, an ordinary user, or a viewer, who may read but change nothing. Only the owner takes an admin's rights away; the owner is always an admin, and nobody changes their own role. Becoming an admin ends the account's sessions and live login link. Inside an instance, only the owner makes or unmakes an instance_admin, and an instance_admin may take an admin's rights away.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/role`](api.md#post-apiadminusersuser_idrole) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `role` | string | yes | one of `instance_admin`, `admin`, `user`, `viewer` |  |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_set_user_role_bulk

Runs admin_set_user_role once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/users/role`](api.md#post-apibulkadminusersrole) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].role` | string | no | one of `instance_admin`, `admin`, `user`, `viewer` |  |
| `items[].user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |
| `shared.role` | string | no | one of `instance_admin`, `admin`, `user`, `viewer` |  |

## admin_set_user_theme

Put one theme (the Theme schema) on another account and make it the one it uses. It starts from the list the account sees now (its own, else the defaults, else the built-in ones), replaces the theme with the same id or adds it at the end (at most 40), and saves that as the account's own list. Only the owner does this to an admin, and nobody to the owner.

|  |  |
|---|---|
| Route | [`POST /api/admin/users/{user_id}/theme`](api.md#post-apiadminusersuser_idtheme) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `theme` | object | yes |  | The theme to put on the account and make its pick, in the Theme schema. One with the same id replaces it. |
| `theme.accent` | string | yes |  | The main color: what you can press. |
| `theme.background` | string | no |  | The page. Left out: the mode's own. |
| `theme.button` | object or null | no |  | How the theme's buttons look. A choice left out is the default (rounded, normal, raised, normal). |
| `theme.button.case` | string | no | one of `normal`, `upper` |  |
| `theme.button.depth` | string | no | one of `flat`, `raised`, `glossy` |  |
| `theme.button.shape` | string | no | one of `square`, `soft`, `rounded`, `pill` |  |
| `theme.button.weight` | string | no | one of `normal`, `medium`, `bold` |  |
| `theme.dark` | object or null | no |  | A light theme's colors for dark mode, kept while it is light. Switching the theme to dark swaps them in. A light theme's light (or a dark theme's dark) is dropped. |
| `theme.dark.accent` | string | yes |  | The main color: what you can press. |
| `theme.dark.background` | string | no |  | The page. Left out: the mode's own. |
| `theme.dark.overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `theme.dark.second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `theme.dark.surface` | string | no |  | Cards. Left out: the mode's own. |
| `theme.id` | string | yes |  | Lower-case letters, digits, - and _, up to 32. |
| `theme.light` | object or null | no |  | A dark theme's colors for light mode, kept while it is dark. Switching the theme to light swaps them in. |
| `theme.light.accent` | string | yes |  | The main color: what you can press. |
| `theme.light.background` | string | no |  | The page. Left out: the mode's own. |
| `theme.light.overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `theme.light.second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `theme.light.surface` | string | no |  | Cards. Left out: the mode's own. |
| `theme.mode` | string | yes | one of `light`, `dark` |  |
| `theme.name` | string | yes |  | 1 to 60 characters. |
| `theme.overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `theme.second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `theme.surface` | string | no |  | Cards. Left out: the mode's own. |
| `user_id` | integer | yes | at least 1 | The account's id, from GET /api/admin/users (admin_list_users over MCP). |

## admin_storage

How many bytes everyone's files use together, and this instance's storage limit (0 for none).

|  |  |
|---|---|
| Route | [`GET /api/admin/storage`](api.md#get-apiadminstorage) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## admin_switch_on_invite_link

Undo admin_revoke_invite_link: anyone still holding the link can use it again. The link then counts as this key's: revoking the key switches it off.

|  |  |
|---|---|
| Route | [`POST /api/admin/invite-links/{link_id}/switch-on`](api.md#post-apiadmininvite-linkslink_idswitch-on) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |

## admin_switch_on_invite_link_bulk

Runs admin_switch_on_invite_link once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/admin/invite-links/switch-on`](api.md#post-apibulkadmininvite-linksswitch-on) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].link_id` | string | yes |  | The link's id, from GET /api/admin/invite-links (admin_list_invite_links over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## admin_sync_mirror

Runs the mirror's sync now and answers with it; the sync also runs on its own every 30 seconds or so.

|  |  |
|---|---|
| Route | [`POST /api/admin/mirrors/{mirror_id}/sync`](api.md#post-apiadminmirrorsmirror_idsync) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `mirror_id` | integer | yes | at least 1 | The mirror's id, from GET /api/admin/mirrors (admin_list_mirrors over MCP). |

## alert_list

Your alerts of the last seven days, newest first, one row for each channel, and whether each arrived.

|  |  |
|---|---|
| Route | [`GET /api/alerts`](api.md#get-apialerts) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |

## cancel_my_login_link

Void your account's live login link without making a new one. Devices it already signed in stay signed in. Answers with removed: 0 or 1.

|  |  |
|---|---|
| Route | [`POST /api/account/login-link/cancel`](api.md#post-apiaccountlogin-linkcancel) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## create_my_login_link

A link that signs your own account in on a browser or another device. An API key may ask only if your account let it, from a browser session (POST /api/keys/{key_id}/sign-in); its link works once, for at most 15 minutes. Only works if this key was allowed to make sign-in links, on the API keys card. Answers with login_url (open it to sign in; it works once, for at most 15 minutes), expires_at and max_uses. Any older link the account could still use stops working; its signed-in devices stay signed in. Revoking or deleting this API key voids the link while it is unused, and signs out every device it signed in.

|  |  |
|---|---|
| Route | [`POST /api/account/login-link`](api.md#post-apiaccountlogin-link) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expires_in_minutes` | integer or null | no | 0 to 525600 | 0 never expires. Default auth.login_token_ttl_seconds for a link that works once, auth.multi_use_login_token_ttl_seconds otherwise. |
| `max_uses` | integer or null | no | 0 to 1000 | Sign-ins the link allows: 1-1000, or 0 for unlimited. Default 1. |

## files_delete

Move one of your files to the bin. It can be restored for ten minutes; after that it is gone. files_restore brings it back.

|  |  |
|---|---|
| Route | [`POST /api/files/{file_id}/delete`](api.md#post-apifilesfile_iddelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `file_id` | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |

## files_delete_bulk

Runs files_delete once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/files/delete`](api.md#post-apibulkfilesdelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].file_id` | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## files_download_url

The address of one of your files. GET it over HTTP with the same Authorization: Bearer header this MCP connection uses; the bytes do not come through MCP.

|  |  |
|---|---|
| Route | [`GET /api/files/{file_id}/download`](api.md#get-apifilesfile_iddownload) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `file_id` | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |

## files_finish_upload

Seal an upload once every piece has arrived; the file is then ready to download. Asked again, it answers the same. If pieces are missing it says how many arrived (received).

|  |  |
|---|---|
| Route | [`POST /api/files/{file_id}/finish`](api.md#post-apifilesfile_idfinish) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `file_id` | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |

## files_get

One file: its details, and for an unfinished upload how many pieces have arrived (received), which is where to resume.

|  |  |
|---|---|
| Route | [`GET /api/files/{file_id}`](api.md#get-apifilesfile_id) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `file_id` | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |

## files_list

Your uploaded files, a page at a time: id, name, type, size, state (always ready: a file still uploading is not listed) and when. next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Route | [`GET /api/files`](api.md#get-apifiles) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `dir` | string | no | one of `asc`, `desc` | Default asc. |
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `q` | string | no |  | Keep files whose name contains this, in any case. |
| `sort` | string | no | one of `name`, `size`, `created_at` | Field to sort the whole list by. Rows without it go last. |

## files_rename

Give one of your files a new name. expect, when given, is the name you think it has now; a rename made meanwhile is refused with the current name.

|  |  |
|---|---|
| Route | [`POST /api/files/{file_id}/rename`](api.md#post-apifilesfile_idrename) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expect` | string or null | no |  | The name you think it has. Answers 409 if it has another. |
| `file_id` | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |
| `name` | string | yes |  | Cleaned like an upload's name. 1-255 bytes. |

## files_restore

Bring back a file you deleted, while it is still in the bin and your storage quota has room.

|  |  |
|---|---|
| Route | [`POST /api/files/{file_id}/restore`](api.md#post-apifilesfile_idrestore) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `file_id` | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |

## files_restore_bulk

Runs files_restore once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/files/restore`](api.md#post-apibulkfilesrestore) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].file_id` | string | yes |  | The file's id, from GET /api/files (files_list over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## files_start_upload

Reserve room for a file and get where to send it. The bytes do not go through MCP: POST each piece of chunk_bytes bytes (the last may be shorter), in order from index 0, as the raw body (Content-Type: application/octet-stream) to chunk_url with {index} filled in and the same Authorization: Bearer header this MCP connection uses. curl is a shell recipe that does all of it. Then call files_finish_upload.

|  |  |
|---|---|
| Route | [`POST /api/files`](api.md#post-apifiles) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `name` | string | yes |  |  |
| `size` | integer | yes | at least 0 |  |
| `type` | string | no |  | Shown in the list. Downloads are always application/octet-stream. |

## kv_address

Where an API key reaches the plain-text store: /api/kv/<key>, and, when this instance's admin turned it on, the short address base + <key>.

|  |  |
|---|---|
| Route | [`GET /api/kv-url`](api.md#get-apikv-url) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## kv_append

Add text to the end of the value stored under key, creating it when it is not there. Two appends at once both land. 413 when the whole value would be over kv.max_value_bytes. A run of appends keeps one version, the value before the first.

|  |  |
|---|---|
| Route | [`POST /api/store/{key}/append`](api.md#post-apistorekeyappend) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `if_revision` | integer or null | no | at least 0 | Write only if the value is still at this revision, the one you read; 409 if it is not. 0: only if there is no such key. |
| `key` | string | yes | 1 to 200 characters | The key: 1-200 letters, digits and . _ ~ : @ - |
| `value` | string | yes |  | The text to add, exactly as given: start or end it with a newline if it is a line. |

## kv_delete

Delete the value stored under key. It can be put back for ten minutes. kv_restore brings it back.

|  |  |
|---|---|
| Route | [`POST /api/store/{key}/delete`](api.md#post-apistorekeydelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `key` | string | yes | 1 to 200 characters | The key: 1-200 letters, digits and . _ ~ : @ - |

## kv_delete_bulk

Runs kv_delete once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/store/delete`](api.md#post-apibulkstoredelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].key` | string | yes | 1 to 200 characters | The key: 1-200 letters, digits and . _ ~ : @ - |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## kv_get

The value stored under key, with its size, its revision and when it was made and last set. tail_lines or tail_bytes reads only the end of it. When it is a list, index reads one item: 0 is the first, -1 the last; 404 when there is no such item, 409 when the value is not a list.

|  |  |
|---|---|
| Route | [`GET /api/store/{key}`](api.md#get-apistorekey) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `index` | integer or null | no |  | Only this item, when the value is a list (a JSON array, as pushes make): 0 is the first, -1 the last. Not together with tail_lines or tail_bytes. |
| `key` | string | yes | 1 to 200 characters | The key: 1-200 letters, digits and . _ ~ : @ - |
| `tail_bytes` | integer | no | at least 1 | Only the last this many bytes, less any part of a character at the cut. Not together with tail_lines. |
| `tail_lines` | integer | no | at least 1 | Only the last this many lines. |

## kv_history

The earlier values of key, newest first, without their text. The value as it is now is not among them. The last kv.max_versions_per_key are kept, and go when the key is deleted for good.

|  |  |
|---|---|
| Route | [`GET /api/store/{key}/history`](api.md#get-apistorekeyhistory) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `key` | string | yes | 1 to 200 characters | The key: 1-200 letters, digits and . _ ~ : @ - |
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |

## kv_list

Your keys, a page at a time, without their values: key, size in bytes, and when each was made and last set. next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Route | [`GET /api/store`](api.md#get-apistore) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `dir` | string | no | one of `asc`, `desc` | Default asc. |
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `prefix` | string | no | at most 200 characters | Keep keys that start with this. |
| `q` | string | no | at most 200 characters | Keep keys that contain this, in any case. |
| `sort` | string | no | one of `key`, `size`, `updated_at`, `created_at` | Field to sort the whole list by. Default key. |

## kv_push

Add one item to the list stored under key, making the list when the key is not there. A list is a value that is a JSON array; kv_get with index reads one item of it. Two pushes at once both land. 409 when the value is not a list, 413 when it would be over kv.max_value_bytes. A run of pushes keeps one version, the value before the first, and one more for each push that drops an item.

|  |  |
|---|---|
| Route | [`POST /api/store/{key}/push`](api.md#post-apistorekeypush) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `if_revision` | integer or null | no | at least 0 | Write only if the value is still at this revision, the one you read; 409 if it is not. 0: only if there is no such key. |
| `key` | string | yes | 1 to 200 characters | The key: 1-200 letters, digits and . _ ~ : @ - |
| `max` | integer | no | at least 1 | Keep only this many items, dropping them from the other end. |
| `to` | string | no | one of `top`, `end` | Where the item goes. Default top, where index 0 is the newest; at the end, index -1 is. |
| `value` | string | yes |  | The text of the new item, exactly as given. It may have several lines. |

## kv_replace

Replace find with replace inside the value stored under key, without sending the rest of it. 409 when the text is not there, or is there more than once (the reply's matches says how often) and all is not set. The value before is kept as a version.

|  |  |
|---|---|
| Route | [`POST /api/store/{key}/replace`](api.md#post-apistorekeyreplace) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `all` | boolean | no |  | Replace every match. Left out, more than one match is refused. |
| `find` | string | yes | at least 1 characters | The exact text to look for, case and spaces included. Not a pattern. |
| `if_revision` | integer or null | no | at least 0 | Write only if the value is still at this revision, the one you read; 409 if it is not. 0: only if there is no such key. |
| `key` | string | yes | 1 to 200 characters | The key: 1-200 letters, digits and . _ ~ : @ - |
| `replace` | string | yes |  | What to put in its place. Empty removes it. |

## kv_restore

Put back a value deleted in the last ten minutes. 404 when there is nothing deleted under key (or it was set again since); 409 when it was deleted too long ago.

|  |  |
|---|---|
| Route | [`POST /api/store/{key}/restore`](api.md#post-apistorekeyrestore) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `key` | string | yes | 1 to 200 characters | The key: 1-200 letters, digits and . _ ~ : @ - |

## kv_restore_bulk

Runs kv_restore once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/store/restore`](api.md#post-apibulkstorerestore) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].key` | string | yes | 1 to 200 characters | The key: 1-200 letters, digits and . _ ~ : @ - |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## kv_restore_version

Set key back to an earlier value. The value it replaces is kept as a version, so this can be undone the same way.

|  |  |
|---|---|
| Route | [`POST /api/store/{key}/history/{revision}/restore`](api.md#post-apistorekeyhistoryrevisionrestore) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `if_revision` | integer or null | no | at least 0 | Write only if the value is still at this revision, the one you read; 409 if it is not. 0: only if there is no such key. |
| `key` | string | yes | 1 to 200 characters | The key: 1-200 letters, digits and . _ ~ : @ - |
| `revision` | integer | yes | at least 1 | The version's revision, from the key's history. |

## kv_set

Store value under key, creating it or replacing what is there. 409 once the account keeps kv.max_keys_per_account keys, or when if_revision is not the value's revision any more (the reply's revision is the one it is at); 413 for a value over kv.max_value_bytes. The value replaced is kept as a version.

|  |  |
|---|---|
| Route | [`POST /api/store/{key}`](api.md#post-apistorekey) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `if_revision` | integer or null | no | at least 0 | Write only if the value is still at this revision, the one you read; 409 if it is not. 0: only if there is no such key. |
| `key` | string | yes | 1 to 200 characters | The key: 1-200 letters, digits and . _ ~ : @ - |
| `value` | string | yes |  | The text to store, up to kv.max_value_bytes bytes. May be empty. |

## kv_version

One earlier value of key, with its text.

|  |  |
|---|---|
| Route | [`GET /api/store/{key}/history/{revision}`](api.md#get-apistorekeyhistoryrevision) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `key` | string | yes | 1 to 200 characters | The key: 1-200 letters, digits and . _ ~ : @ - |
| `revision` | integer | yes | at least 1 | The version's revision, from the key's history. |

## label_my_session

Give one of your devices a name (at most 80 characters; empty clears it). expect, when given, is the name you think it has now.

|  |  |
|---|---|
| Route | [`POST /api/account/sessions/{session_id}/label`](api.md#post-apiaccountsessionssession_idlabel) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expect` | string or null | no |  | The name you think it has. Answers 409 if it has another. |
| `label` | string | yes | at most 80 characters | At most 80 characters. |
| `session_id` | string | yes |  | The device's id, from GET /api/account/sessions or GET /api/admin/users/{user_id}/sessions (list_my_sessions or admin_list_user_sessions over MCP). |

## list_my_sessions

Where your account is signed in, a page at a time: id, when it started and was last seen, the browser, and the name you gave it. Through an API key no device is current. next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Route | [`GET /api/account/sessions`](api.md#get-apiaccountsessions) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |

## list_team

People with an active account, a page at a time: id and display name. Use the id wherever another tool asks for a user. next is the offset of the following page, or null on the last one.

|  |  |
|---|---|
| Route | [`GET /api/team`](api.md#get-apiteam) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |

## mint_api_key

Makes an agent key: acts as the same account as the calling key, an hour by default (expires_in_minutes, 1-1440, never past the calling key's expiry), with the calling key's role or a lower one. Use it to call this HTTP API directly, with Authorization: Bearer <credential>, for bulk work, large data or a route that has no MCP tool. It is revoked with the calling key, cannot make agent keys itself, and a key holds at most 5 live ones. Answers the key and its credential (shown only now), the server's base_url, the API reference's address and the address that revokes it.

|  |  |
|---|---|
| Route | [`POST /api/keys/self/mint`](api.md#post-apikeysselfmint) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `expires_in_minutes` | integer or null | no | 1 to 1440 | 1-1440 (24 hours). Default 60. Never later than the calling key's own expiry. |
| `name` | string | no | at most 80 characters | A label for the key list. Default: Agent key. |
| `role` | string | no | one of `admin`, `user`, `viewer` | Default: the calling key's role. May be lower, never higher. |

## my_storage

How many bytes your files use, and your quota (files.quota_bytes_per_user, always above 0).

|  |  |
|---|---|
| Route | [`GET /api/account/storage`](api.md#get-apiaccountstorage) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## rename_account

Change your own display name (1-80 characters). expect, when given, is the name you think it has now; if someone changed it meanwhile the rename is refused with the current name, so nothing is overwritten unseen.

|  |  |
|---|---|
| Route | [`POST /api/account/rename`](api.md#post-apiaccountrename) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `display_name` | string | yes | 1 to 80 characters |  |
| `expect` | string or null | no |  |  |

## revoke_my_other_sessions

End every session your account has: through an API key there is no current device to keep, so every browser signs in again. API keys keep working. Answers with how many were removed.

|  |  |
|---|---|
| Route | [`POST /api/account/sessions/revoke-others`](api.md#post-apiaccountsessionsrevoke-others) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## revoke_my_session

End one of your signed-in sessions; that browser has to sign in again.

|  |  |
|---|---|
| Route | [`POST /api/account/sessions/{session_id}/revoke`](api.md#post-apiaccountsessionssession_idrevoke) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `session_id` | string | yes |  | The device's id, from GET /api/account/sessions or GET /api/admin/users/{user_id}/sessions (list_my_sessions or admin_list_user_sessions over MCP). |

## revoke_my_session_bulk

Runs revoke_my_session once per item: items holds each call's arguments, shared the arguments they have in common (an item's own win). In order; one failing does not stop the rest, and the reply says how each went. At most 100 items.

|  |  |
|---|---|
| Route | [`POST /api/bulk/account/sessions/revoke`](api.md#post-apibulkaccountsessionsrevoke) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `items` | array of object | yes |  | One entry per thing to change: its id, and any field that differs from shared. |
| `items[].session_id` | string | yes |  | The device's id, from GET /api/account/sessions or GET /api/admin/users/{user_id}/sessions (list_my_sessions or admin_list_user_sessions over MCP). |
| `shared` | object | no |  | Fields every item gets, unless the item sets its own. |

## set_shortcuts

Replace your changed keyboard shortcuts: action name to binding, such as "search": "Mod+K" (Mod is Cmd on a Mac, Ctrl elsewhere). Send the whole set; an empty binding switches a key off, and {} puts every key back to its default. whoami shows the current set.

|  |  |
|---|---|
| Route | [`POST /api/account/shortcuts`](api.md#post-apiaccountshortcuts) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `shortcuts` | map of string | yes |  | Action name to binding, such as "search": "Mod+K". Mod is Cmd on a Mac and Ctrl elsewhere. Only changed shortcuts are listed; an empty binding switches that key off. Replaces the whole set; {} puts every key back to its default. |

## set_theme

Switch to another theme from your list (or the defaults), by its id.

|  |  |
|---|---|
| Route | [`POST /api/account/theme`](api.md#post-apiaccounttheme) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `theme_id` | string | yes |  | A theme's id. Empty for the first in the list. |

## set_themes

Replace your whole list of color themes (1 to 40) and pick the one you use. themes: null goes back to following the app's defaults. A theme is the Theme schema in the API reference (config/api.json): id, name, mode light|dark, accent, second, and optional colors as #rrggbb. whoami shows the current list.

|  |  |
|---|---|
| Route | [`POST /api/account/themes`](api.md#post-apiaccountthemes) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `builtins` | integer | no |  | Which built-in themes this list has seen: the highest since in Theme.builtIn (static/js/theme.js) when it was saved. Built-in themes added after that join the list the browser shows. Left out: 0, the first ones. |
| `theme_id` | string | no |  | The theme you use. |
| `themes` | array of object or null | no |  | Your whole list, 1 to 40 themes. null goes back to following the app's defaults. |
| `themes[].accent` | string | yes |  | The main color: what you can press. |
| `themes[].background` | string | no |  | The page. Left out: the mode's own. |
| `themes[].button` | object or null | no |  | How the theme's buttons look. A choice left out is the default (rounded, normal, raised, normal). |
| `themes[].button.case` | string | no | one of `normal`, `upper` |  |
| `themes[].button.depth` | string | no | one of `flat`, `raised`, `glossy` |  |
| `themes[].button.shape` | string | no | one of `square`, `soft`, `rounded`, `pill` |  |
| `themes[].button.weight` | string | no | one of `normal`, `medium`, `bold` |  |
| `themes[].dark` | object or null | no |  | A light theme's colors for dark mode, kept while it is light. Switching the theme to dark swaps them in. A light theme's light (or a dark theme's dark) is dropped. |
| `themes[].dark.accent` | string | yes |  | The main color: what you can press. |
| `themes[].dark.background` | string | no |  | The page. Left out: the mode's own. |
| `themes[].dark.overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `themes[].dark.second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `themes[].dark.surface` | string | no |  | Cards. Left out: the mode's own. |
| `themes[].id` | string | yes |  | Lower-case letters, digits, - and _, up to 32. |
| `themes[].light` | object or null | no |  | A dark theme's colors for light mode, kept while it is dark. Switching the theme to light swaps them in. |
| `themes[].light.accent` | string | yes |  | The main color: what you can press. |
| `themes[].light.background` | string | no |  | The page. Left out: the mode's own. |
| `themes[].light.overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `themes[].light.second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `themes[].light.surface` | string | no |  | Cards. Left out: the mode's own. |
| `themes[].mode` | string | yes | one of `light`, `dark` |  |
| `themes[].name` | string | yes |  | 1 to 60 characters. |
| `themes[].overrides` | map of string | no |  | Worked-out colors replaced by name: text, accent, accentFg, accentText, second, secondFg, secondText, link, navLink, background, surface, nested, chrome, bar (the bar across the top), barText, info, infoBorder, border, rowOdd and rowEven (alternating table rows), and for each button variant V (Secondary, Success, Danger, Warning, Info, Light, Dark) btnV, btnVFg and btnVText. Leaving one out puts the readable color back. |
| `themes[].second` | string | yes |  | Says where you are: active nav item, headings, info. |
| `themes[].surface` | string | no |  | Cards. Left out: the mode's own. |

## watch_create

Send an alert to the account's phone through Pushover or iPB when a value changes. on says when: start and stop go by the conditions (the value begins to match, or no longer does), create, change and write are writes the conditions let through, delete and quiet ignore them. One write sends at most one alert per watch. Example: key temp, conditions [{op: gt, value: 80}], on [start, stop]. The account's owner sets where alerts go on the Alerts screen; alert_list shows whether they arrive.

|  |  |
|---|---|
| Route | [`POST /api/watches`](api.md#post-apiwatches) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `added_only` | boolean | no |  | On an append or a push, test only the text that was added. Not with start or stop. |
| `any` | boolean | no |  | One condition is enough. Left out, all of them must hold. |
| `channels` | array of string | no |  | pushover, ipb or both. Left out: every one the account has set up. |
| `conditions` | array of object | no |  | Tests of the value. They filter write, change and create, and are what start and stop go by. |
| `conditions[].field` | string | no | at most 200 characters | Look at this field of a JSON value, dotted: sensors.0.temp. Left out: the whole value. |
| `conditions[].high` | string | no | at most 1000 characters | The high end, for between only. Both ends count as inside. |
| `conditions[].not` | boolean | no |  | Turn it around. A field that is not there, or text where a number is wanted, still never matches. |
| `conditions[].op` | string | yes | one of `equals`, `contains`, `starts_with`, `ends_with`, `matches`, `gt`, `gte`, `lt`, `lte`, `between`, `exists` | matches takes an RE2 pattern and reads the first 64 KiB. gt, gte, lt, lte and between compare numbers. exists asks whether field is there. |
| `conditions[].value` | string | no | at most 1000 characters | What to compare with, as text, numbers too. The low end for between. |
| `cooldown_minutes` | integer | no | 0 to 527040 | After an alert, how long to say nothing more about the same event. Default 0. |
| `hide_value` | boolean | no |  | Leave the value out of the alert. |
| `key` | string | yes | 1 to 200 characters | The key to watch, or with prefix true, the start of the keys to watch. |
| `name` | string | yes | 1 to 80 characters | The alert's title. |
| `on` | array of string | no |  | When to alert, any of: start (begins to match the conditions), stop (no longer matches), create, change (a different value), write (every write), delete, quiet (nothing written for quiet_minutes). Left out: start with conditions, change without. |
| `prefix` | boolean | no |  | Watch every key that starts with key. |
| `quiet_minutes` | integer | no | 0 to 527040 | For quiet: how many minutes without a write. One key only, not a prefix. |
| `urgency` | string | no | one of `quiet`, `normal`, `high`, `emergency` | emergency repeats until it is acknowledged, for up to an hour. Default normal. |

## watch_delete

It can be put back for ten minutes. watch_restore brings it back.

|  |  |
|---|---|
| Route | [`POST /api/watches/{watch_id}/delete`](api.md#post-apiwatcheswatch_iddelete) |
| Read only | no |
| Destructive | yes |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `watch_id` | string | yes | 1 to 64 characters | The watch's id, from GET /api/watches (watch_list over MCP). |

## watch_list

What you are alerted about: each watch's key, conditions and events.

|  |  |
|---|---|
| Route | [`GET /api/watches`](api.md#get-apiwatches) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `dir` | string | no | one of `asc`, `desc` | Default asc. |
| `limit` | integer | no | 1 to 1000; default `200` | Rows to return. Default 200. |
| `offset` | integer | no | at least 0 | Rows to skip: the next value of the previous page. |
| `q` | string | no | at most 200 characters | Keep watches whose name or key contains this, in any case. |
| `sort` | string | no | one of `name`, `key`, `enabled`, `created_at`, `last_alert_at` | Field to sort the whole list by. Default newest first. |

## watch_restore

Put back a watch deleted in the last ten minutes.

|  |  |
|---|---|
| Route | [`POST /api/watches/{watch_id}/restore`](api.md#post-apiwatcheswatch_idrestore) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `watch_id` | string | yes | 1 to 64 characters | The watch's id, from GET /api/watches (watch_list over MCP). |

## watch_set_enabled

A watch that is off sends nothing. Switched on, quiet counts from now.

|  |  |
|---|---|
| Route | [`POST /api/watches/{watch_id}/enabled`](api.md#post-apiwatcheswatch_idenabled) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `enabled` | boolean | yes |  |  |
| `watch_id` | string | yes | 1 to 64 characters | The watch's id, from GET /api/watches (watch_list over MCP). |

## watch_test

Queues a test to wherever the watch's alerts go, the value not in it. GET /api/alerts shows how it went.

|  |  |
|---|---|
| Route | [`POST /api/watches/{watch_id}/test`](api.md#post-apiwatcheswatch_idtest) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `watch_id` | string | yes | 1 to 64 characters | The watch's id, from GET /api/watches (watch_list over MCP). |

## watch_update

Replaces everything the watch was set to: send the whole of it, not only what changes. Its cooldown starts over, and quiet counts from now.

|  |  |
|---|---|
| Route | [`POST /api/watches/{watch_id}`](api.md#post-apiwatcheswatch_id) |
| Read only | no |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|
| `added_only` | boolean | no |  | On an append or a push, test only the text that was added. Not with start or stop. |
| `any` | boolean | no |  | One condition is enough. Left out, all of them must hold. |
| `channels` | array of string | no |  | pushover, ipb or both. Left out: every one the account has set up. |
| `conditions` | array of object | no |  | Tests of the value. They filter write, change and create, and are what start and stop go by. |
| `conditions[].field` | string | no | at most 200 characters | Look at this field of a JSON value, dotted: sensors.0.temp. Left out: the whole value. |
| `conditions[].high` | string | no | at most 1000 characters | The high end, for between only. Both ends count as inside. |
| `conditions[].not` | boolean | no |  | Turn it around. A field that is not there, or text where a number is wanted, still never matches. |
| `conditions[].op` | string | yes | one of `equals`, `contains`, `starts_with`, `ends_with`, `matches`, `gt`, `gte`, `lt`, `lte`, `between`, `exists` | matches takes an RE2 pattern and reads the first 64 KiB. gt, gte, lt, lte and between compare numbers. exists asks whether field is there. |
| `conditions[].value` | string | no | at most 1000 characters | What to compare with, as text, numbers too. The low end for between. |
| `cooldown_minutes` | integer | no | 0 to 527040 | After an alert, how long to say nothing more about the same event. Default 0. |
| `expect` | object or null | no |  | What you think it has now. Answers 409 if it has something else. |
| `expect.added_only` | boolean | no |  | On an append or a push, test only the text that was added. Not with start or stop. |
| `expect.any` | boolean | no |  | One condition is enough. Left out, all of them must hold. |
| `expect.channels` | array of string | no |  | pushover, ipb or both. Left out: every one the account has set up. |
| `expect.conditions` | array of object | no |  | Tests of the value. They filter write, change and create, and are what start and stop go by. |
| `expect.conditions[].field` | string | no | at most 200 characters | Look at this field of a JSON value, dotted: sensors.0.temp. Left out: the whole value. |
| `expect.conditions[].high` | string | no | at most 1000 characters | The high end, for between only. Both ends count as inside. |
| `expect.conditions[].not` | boolean | no |  | Turn it around. A field that is not there, or text where a number is wanted, still never matches. |
| `expect.conditions[].op` | string | yes | one of `equals`, `contains`, `starts_with`, `ends_with`, `matches`, `gt`, `gte`, `lt`, `lte`, `between`, `exists` | matches takes an RE2 pattern and reads the first 64 KiB. gt, gte, lt, lte and between compare numbers. exists asks whether field is there. |
| `expect.conditions[].value` | string | no | at most 1000 characters | What to compare with, as text, numbers too. The low end for between. |
| `expect.cooldown_minutes` | integer | no | 0 to 527040 | After an alert, how long to say nothing more about the same event. Default 0. |
| `expect.hide_value` | boolean | no |  | Leave the value out of the alert. |
| `expect.key` | string | yes | 1 to 200 characters | The key to watch, or with prefix true, the start of the keys to watch. |
| `expect.name` | string | yes | 1 to 80 characters | The alert's title. |
| `expect.on` | array of string | no |  | When to alert, any of: start (begins to match the conditions), stop (no longer matches), create, change (a different value), write (every write), delete, quiet (nothing written for quiet_minutes). Left out: start with conditions, change without. |
| `expect.prefix` | boolean | no |  | Watch every key that starts with key. |
| `expect.quiet_minutes` | integer | no | 0 to 527040 | For quiet: how many minutes without a write. One key only, not a prefix. |
| `expect.urgency` | string | no | one of `quiet`, `normal`, `high`, `emergency` | emergency repeats until it is acknowledged, for up to an hour. Default normal. |
| `hide_value` | boolean | no |  | Leave the value out of the alert. |
| `key` | string | yes | 1 to 200 characters | The key to watch, or with prefix true, the start of the keys to watch. |
| `name` | string | yes | 1 to 80 characters | The alert's title. |
| `on` | array of string | no |  | When to alert, any of: start (begins to match the conditions), stop (no longer matches), create, change (a different value), write (every write), delete, quiet (nothing written for quiet_minutes). Left out: start with conditions, change without. |
| `prefix` | boolean | no |  | Watch every key that starts with key. |
| `quiet_minutes` | integer | no | 0 to 527040 | For quiet: how many minutes without a write. One key only, not a prefix. |
| `urgency` | string | no | one of `quiet`, `normal`, `high`, `emergency` | emergency repeats until it is acknowledged, for up to an hour. Default normal. |
| `watch_id` | string | yes | 1 to 64 characters | The watch's id, from GET /api/watches (watch_list over MCP). |

## whoami

The account this API key belongs to, the role it acts with (role -- never higher than the key's own scope), and the account's own role.

|  |  |
|---|---|
| Route | [`GET /api/me`](api.md#get-apime) |
| Read only | yes |
| Destructive | no |

**Arguments**

| Field | Type | Required | Limits | Description |
|---|---|---|---|---|

## HTTP only

Routes an API key may call that have no tool, and why.

| Route | Why |
|---|---|
| [`DELETE /api/kv/{key}`](api.md#delete-apikvkey) | The curl door to the same delete as kv_delete, which agents use. |
| [`GET /api/admin/users/{user_id}/keys`](api.md#get-apiadminusersuser_idkeys) | Manages API keys, which no MCP tool does. |
| [`GET /api/api.json`](api.md#get-apiapijson) | The API reference itself; GET /api/mcp.json is the MCP one. |
| [`GET /api/api.md`](api.md#get-apiapimd) | The API reference itself, for people; GET /api/api.json is the same as JSON. |
| [`GET /api/kv/{key}`](api.md#get-apikvkey) | The plain-text door for curl. Agents use kv_get, which answers the same value in JSON. |
| [`GET /api/mcp.json`](api.md#get-apimcpjson) | The MCP reference itself; tools/list gives the same list. |
| [`GET /api/mcp.md`](api.md#get-apimcpmd) | The MCP reference itself, for people; tools/list gives the same list. |
| [`GET /api/owner/instances`](api.md#get-apiownerinstances) | For ProjectPortal's control key, which calls the HTTP API; an MCP connection works inside one instance. |
| [`GET /metrics`](api.md#get-metrics) | Scraped by Prometheus over HTTP. |
| [`POST /api/admin/keys/{key_id}/revoke`](api.md#post-apiadminkeyskey_idrevoke) | Manages API keys, which no MCP tool does. |
| [`POST /api/admin/users/{user_id}/export`](api.md#post-apiadminusersuser_idexport) | a transfer bundle is a binary stream |
| [`POST /api/admin/users/{user_id}/import`](api.md#post-apiadminusersuser_idimport) | a transfer bundle is a binary stream |
| [`POST /api/admin/users/{user_id}/keys`](api.md#post-apiadminusersuser_idkeys) | Makes an API key, which no MCP tool does. |
| [`POST /api/files/{file_id}/chunks/{index}`](api.md#post-apifilesfile_idchunksindex) | File bytes: MCP messages are JSON, and clients cap their size. files_start_upload says where to send each piece, with the same key. |
| [`POST /api/keys/self/revoke`](api.md#post-apikeysselfrevoke) | Revokes the calling key: over MCP it would end the connection's own key. |
| [`POST /api/keys/self/rotate`](api.md#post-apikeysselfrotate) | Makes an API key's credential, which no MCP tool does. |
| [`POST /api/kv/{key}`](api.md#post-apikvkey) | The plain-text door for curl. Agents use kv_set, which takes the value in JSON. |
| [`POST /api/logout`](api.md#post-apilogout) | Ends a browser session; a key has none to end. |
| [`POST /api/logs/events`](api.md#post-apilogsevents) | The browser's own activity reports (track.js), not an action. |
| [`POST /api/owner/instances`](api.md#post-apiownerinstances) | For ProjectPortal's control key, which calls the HTTP API; an MCP connection works inside one instance. |
| [`POST /api/owner/instances/{iid}/admins`](api.md#post-apiownerinstancesiidadmins) | For ProjectPortal's control key, which calls the HTTP API; an MCP connection works inside one instance. |
| [`POST /api/owner/instances/{iid}/rename`](api.md#post-apiownerinstancesiidrename) | For ProjectPortal's control key, which calls the HTTP API; an MCP connection works inside one instance. |
| [`POST /api/owner/instances/{iid}/users/{user_id}/move`](api.md#post-apiownerinstancesiidusersuser_idmove) | For ProjectPortal's control key, which calls the HTTP API; an MCP connection works inside one instance. |
| [`POST /api/portal/owner-login-link`](api.md#post-apiportalowner-login-link) | ProjectPortal's own call: a way in as the owner is never an agent's tool. |
| [`POST /mcp`](api.md#post-mcp) | The MCP endpoint itself. |
