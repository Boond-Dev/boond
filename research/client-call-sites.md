# Client call-site inventory

Evidence for every server route the official clients call. The web app and Android app
share the same data layer; Android adds native/FCM calls. Desktop embeds the web app,
so its server calls are the web app's plus the JWT handoff. Extension-only calls are
listed separately.

`app:` = `raindropio/app`; `android:` = `raindropio/android`. Line numbers are from the
shallow reference checkouts used for this analysis.

## 1. Web app (and Android data layer)

### 1.1 User/auth

| Call | Method/path | Site |
| --- | --- | --- |
| current user | GET `user` | `app:src/data/sagas/user.js#L70` |
| update user | PUT `user` | `#L83` |
| upload avatar | PUT `user/avatar` (multipart) | `#L95` |
| login | POST `auth/email/login` | `#L105` |
| signup | POST `auth/email/signup` | `#L129` |
| login after signup | POST `auth/email/login` | `#L130` |
| native provider | GET `auth/{provider}/native{query}` | `#L140` |
| JWT exchange | POST `auth/jwt` | `#L158` |
| TFA login | POST `auth/tfa/{token}` | `#L170` |
| lost password | POST `auth/email/lost` | `#L182` |
| recover password | POST `auth/email/recover` | `#L192` |
| logout | GET `auth/logout?no_redirect&[all]` | `#L209` |
| generate backup | GET `backup` | `#L222` |
| TFA configure | GET `user/tfa` | `#L237` |
| TFA enable | POST `user/tfa` | `#L249` |
| TFA revoke challenge | DELETE `auth/tfa/{token}` | `#L263` |
| TFA disable | DELETE `user/tfa` | `#L266` |
| subscription | GET `user/subscription` | `#L280` |
| resend email confirm | POST `user/send_email_confirm` | `#L293` |
| confirm email | POST `auth/email/confirm` | `#L302` |
| form login | POST `{API}/auth/email/login` | `app:src/routes/account/login/index.js#L28` |
| form TFA | POST `{API}/auth/tfa/{token}` | `app:src/routes/account/tfa/login.js#L37` |
| social start | GET `{API}/auth/{google,apple}?redirect=` | `app:src/routes/account/social/index.js#L23` |
| desktop login link | GET `{API}/auth/jwt?done_uri=rnio://account/jwt` | `app:src/routes/account/electron/index.js#L30` |
| account delete | GET `{API}/user/remove` | `app:src/routes/settings/account/remove.js#L14` |
| connect provider | GET `{API}/user/connect/{key}[/revoke]` | `app:src/routes/settings/account/connect.js#L60`; `settings/backups/cloud.js#L39` |

### 1.2 Collections/groups/sharing

| Call | Method/path | Site |
| --- | --- | --- |
| all collections | GET `collections/all` | `app:src/data/sagas/collections/items.js#L48` |
| stats | GET `user/stats` | `#L49`; `collections/single.js#L83` |
| user | GET `user` | `#L50` |
| toggle all expanded | PUT `collections` `{expanded}` | `#L90` |
| reorder all | PUT `collections` `{sort}` | `#L97` |
| change all views | PUT `collections` `{view}` | `#L103` |
| clean empty | PUT `collections/clean` | `#L133` |
| create | POST `collection` | `collections/single.js#L118` |
| get one | GET `collection/{id}` | `#L72`; `collections/drafts.js#L30` |
| update | PUT `collection/{id}` | `#L169` |
| delete | DELETE `collection/{id}` | `#L196` |
| upload cover | PUT `collection/{id}/cover` | `#L332` |
| sharing list | GET `collection/{id}/sharing` | `collections/sharing.js#L30` |
| create invite link | POST `collection/{id}/sharing` `{role}` | `#L55` |
| change role | PUT `collection/{id}/sharing/{userId}` | `#L82` |
| remove collaborator | DELETE `collection/{id}/sharing/{userId}` | `#L107` |
| unshare/leave | DELETE `collection/{id}/sharing` | `#L133` |
| join invite | GET `collaborators/join?token=` | `#L153` |
| save groups | PUT `user` `{groups}` | `collections/groups.js#L34` |
| batch delete | DELETE `collections` `{ids}` | `collections/selectMode.js#L37` (chunks of 20) |
| merge | PUT `collections/merge` `{ids,to}` | `#L80` |

### 1.3 Raindrops

| Call | Method/path | Site |
| --- | --- | --- |
| list/search | GET `raindrops/{collectionId}?...` | `bookmarks/space.js#L59` |
| lastAction | GET `collection/{id}/lastAction` | `#L38`; `filters.js#L68` |
| get one | GET `raindrop/{id}` | `bookmarks/single.js#L55` |
| get HTML reader | GET `raindrop/{id}?html` | `bookmarks/html.js#L16` |
| create | POST `raindrop` | `bookmarks/single.js#L92` |
| create retry to Unsorted | POST `raindrop` with `collectionId:-1` | `#L97` |
| create many | POST `raindrops` `{items}` | `#L125` (chunks of 999) |
| upload file | PUT `raindrop/file` (multipart) | `#L159` |
| update | PUT `raindrop/{id}` | `#L182` |
| delete | DELETE `raindrop/{id}` | `#L204` |
| suggest existing | GET `raindrop/{id}/suggest` | `#L391` |
| suggest new | POST `raindrop/suggest` | `#L392` |
| reparse in place | GET `import/url/parse?url=` | `#L411` |
| parse URL | GET `import/url/parse?url=` | `#L84`; `bookmarks/draft.js#L150` |
| cover upload | PUT `raindrop/{id}/cover` | `bookmarks/draft.js#L129` |
| batch update/delete | PUT/DELETE `raindrops/{collectionId}?...&dangerAll=true` | `bookmarks/selectMode.js#L221-L231` |
| duplicate check by URL | GET `import/url/exists?url=` | `bookmarks/draft.js#L40` |
| recent searches | GET `raindrops/recent/search` | `bookmarks/recent.js#L43` |
| clear recent searches | DELETE `raindrops/recent/search` | `#L62` |
| highlights add/update/remove | PUT `raindrop/{id}` `{highlights}` | `bookmarks/highlights.js#L14-L53` |
| export | GET `raindrops/{id}/export.{csv,html,txt,zip}` | `app:src/co/bookmarks/export/popover.js#L45-L63` |
| file download | GET `raindrop/{id}/file?download` | `app:src/co/bookmarks/item/contextmenu.js#L48` |
| cache URL JSON | GET `raindrop/{id}/cache?json=1` | `app:src/data/modules/format/cache_url.js#L4` |
| cache page | GET `{API}/raindrop/{id}/cache` | `app:src/routes/my/item/tab/cache.js#L73` |
| preview iframe | GET `{API}/raindrop/preview/{id}` | `app:src/routes/my/item/tab/preview.js#L10` |
| highlight txt export | GET `{API}/raindrop/{id}/highlights.txt` | `app:src/co/highlights/export-button/index.js#L22` |
| highlight csv export | GET `{API}/raindrop/{id}/highlights.csv` | `#L23` |
| copy highlights text | GET `raindrop/{id}/highlights.txt` | `app:src/co/highlights/copy-button/index.js#L12` |

### 1.4 Tags/filters/covers/import/backups

| Call | Method/path | Site |
| --- | --- | --- |
| rename tag | PUT `tags/0` `{tag,replace}` | `tags/single.js#L21` |
| remove tag | DELETE `tag?tag=` | `#L46` |
| recent tags | GET `tags/recent` | `tags/recent.js#L25` |
| filters | GET `filters/{collectionId}?...&tagsSort=` | `filters.js#L96-L99` |
| covers search | GET `collections/covers/{query}` | `covers.js#L19` |
| import file | PUT `import/file` (multipart `import`) | `import.js#L17` |
| duplicates before import | POST `import/url/exists` `{urls}` | `#L145` |
| import create | POST `raindrops` | `#L159` (chunks of 500) |
| backups list | GET `backups` | `backups.js#L11` |
| backup download | GET `{API}/backup/{id}.{html,csv}` | `app:src/routes/settings/backups/files/item.js#L16-L21` |
| iframeable check | GET `import/url/iframeable?url=` | `app:src/data/modules/format/iframeable_url.js#L4` |

### 1.5 OAuth application management

| Call | Method/path | Site |
| --- | --- | --- |
| connections | GET `oauth/connections` | `oauth.js#L22` |
| my clients | GET `oauth/clients` | `#L38` |
| create client | POST `oauth/client` | `#L54` |
| update client | PUT `oauth/client/{id}` | `#L72` |
| revoke tokens | PUT `oauth/client/{id}/revoke` | `#L92` |
| delete client | DELETE `oauth/client/{id}` | `#L109` |
| upload icon | PUT `oauth/client/{id}/icon` | `#L126` |
| reset secret | PUT `oauth/client/{id}/reset_secret` | `#L146` |
| read test token | GET `oauth/client/{id}/test_token` | `#L164` |
| create/rotate test token | POST `oauth/client/{id}/test_token` | `#L182` |

## 2. Extension-only calls

| Call | Method/path | Site |
| --- | --- | --- |
| link→id cache | GET `raindrops/links` (text/plain) | `app:src/target/extension/background/links.js#L63` |
| omnibox search | GET `raindrops/0?search=...&perpage=10&sort=score` | `.../background/omnibox.js#L19` |
| current item | GET `raindrop/{id}` | `.../background/highlights/logic.js#L21` |
| update highlight | PUT `raindrop/{id}` `{highlights}` | `#L42`; `#L75`; `#L89` |
| create with highlight | POST `raindrop` `{link,title,highlights,pleaseParse}` | `#L53` |
| URL exists | GET `import/url/exists?url=` | `#L145` |
| current user | GET `user` | `#L164`; `.../background/commands.js#L19` |
| welcome auth check | GET `https://api.raindrop.io/v1/user` | `app:src/assets/target/extension/welcome/logic.js#L67` |

## 3. Android-only calls

| Call | Method/path | Site |
| --- | --- | --- |
| FCM token registration | POST `user/connect/fcm_device` `{token}` | `android:src/push-notifications.js#L13-L16` |
| Google native login | GET `auth/google/native?access_token=` | `android:src/screens/auth/native/google.js#L20-L23` |
| Apple native login | GET `auth/apple/native?code=&identity_token=&display_name=` | `android:src/screens/auth/native/apple.ios.js#L17-L20` |
| reader | GET `{API}/raindrop/preview/{id}?platform=android&type=...` | `android:src/screens/browser/internal/webview.js#L19` |
| cache | GET `{API}/raindrop/{id}/cache` | `#L16` |
| app links | `https://app.raindrop.io/account/lost`, `/settings/...` | `android:src/config.js#L1-L12` |

## 4. Desktop-only calls

| Call | Method/path | Site |
| --- | --- | --- |
| login handoff | GET `https://api.raindrop.io/v1/auth/jwt?done_uri=rnio://account/jwt` | `app:src/routes/account/electron/index.js#L30` (embedded web app) |
| deep link | `rnio://...` | `desktop:src/deeplink.mjs#L4-L25` |
| update feed | electron-updater default | `desktop:src/update.mjs#L19-L27` |
| navigation allowlist | same host/protocol only | `desktop:src/navigation.mjs#L40-L45` |

Desktop embeds the web app from `webapp/dist/electron/prod/index.html`
(`desktop:src/window.mjs#L62-L66`); all data calls are the web app's. The webapp
submodule was empty in the shallow clone, so the call list is taken from `raindropio/app`.

## 5. Routes implied by call sites but absent from the public docs

| Route | Why it must exist |
| --- | --- |
| `GET /collections/all` | app startup |
| `GET /collection/{id}/lastAction` | cache invalidation |
| `GET /raindrops/recent/search`, `DELETE` | search history |
| `GET /raindrops/links` | extension saved-state cache |
| `GET /import/url/iframeable` | reader embed check |
| `GET /raindrop/{id}?html` | reader |
| `GET /raindrop/preview/{id}` | iframe reader (web/Android) |
| `GET /raindrop/{id}/file?download` | file download |
| `GET /raindrop/{id}/cache?json=1` | cache URL resolver |
| `GET /raindrop/{id}/highlights.{txt,csv}` | highlight export |
| `GET /raindrops/{id}/export.txt` | text export (UI offers it) |
| `GET /user/connect/fcm_device` (POST) | Android push |
| `GET/POST /oauth/client/{id}/test_token` | developer UI |
| `PUT /oauth/client/{id}/icon`, `/reset_secret`, `/revoke` | developer UI |
| `GET /oauth/connections`, `/oauth/clients` | developer UI |
| `POST /raindrop/suggest`, `GET /raindrop/{id}/suggest` | suggestions (Pro) |
| `PUT /collections` `{view}` | global view change |
| `POST /collection/{id}/sharing` with `{role}` only | reusable invite link |
| `GET /collaborators/join?token=` | invite acceptance |
| `DELETE /tag?tag=` | tag removal |
| `POST /auth/jwt`, `GET /auth/jwt?done_uri=` | desktop handoff |
| native provider URLs | Android login |
| `GET /user/subscription` | Pro settings (free-Pro stub) |
| `GET /user/stats` | sidebar counts + duplicate/broken meta |
| `PUT /user` `{groups}` | root ordering |
| `GET /collections/covers/{text}` (empty text) | cover picker default |
| `GET /backup` | legacy backup generation |

## 6. Response fields the clients actually read

- `user`: `_id`, `name`, `email`, `email_MD5`, `emailConfirmed`, `avatar`, `password`,
  `pro`, `proExpire`, `files`, `registered`, `lastUpdate`, `tfa`, `google`, `apple`,
  `dropbox`, `gdrive`, `onedrive`, `groups`, `config`.
- `collection`: `_id`, `title`, `description`, `slug`, `count`, `public`, `expanded`,
  `view`, `sort`, `author`, `access` (`level`, `draggable`, `for`, `root`), `created`,
  `cover`, `parent`/`parentId`, `color`, `collaborators`, `user`.
- `raindrop`: `_id`, `title`, `excerpt`, `note`, `cover`, `domain`, `collection`/
  `collectionId`, `link`, `type`, `created`, `lastUpdate`, `important`, `broken`,
  `duplicate`, `tags`, `reparse`, `cache`, `fileType`, `file`, `reminder`,
  `creatorRef`, `media`, `highlights`, `user`.
- `filters`: `tags`, `types`, `important`, `notag`, `broken`, `duplicate`/`duplicates`,
  `note`, `highlights`, `reminder`, `created`, `lang`.
- `stats`: `items[].{_id,count}`, `meta.{pro,_id,changedBookmarksDate,duplicates,broken}`.
- `lastAction`: `lastAction`, `version`.
- `backups`: `items[].{_id,created}`.
- `tags`: `items[].{_id,count}`.
- `search`: `items[].highlight.{title,excerpt,note,body,link}`.

This list is the minimum serializer contract. Any field not read by a client may still
be emitted for API consumers; adding fields is safe, removing/renaming is not.
