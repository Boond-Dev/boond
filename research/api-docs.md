# Raindrop.io API — clean-room digest for Boond

Evidence capture, not spec prose. Source: vendored GitBook snapshot `_refs/developer-site` (23 `.md`
files; 5 PNGs ignored). Citations are `developer-site/<path>#Lx`. `[INFERRED]` marks conclusions the
docs do not state. Nothing was validated against a live server.

---

## 0. Hosts, path forms, verbs, timestamps

| Fact | Evidence |
|---|---|
| Data routes documented at `https://api.raindrop.io/rest/v1/...` | `developer-site/v1/raindrops/multiple.md#L25` |
| OAuth documented at **`https://raindrop.io`** with **no `/rest`, no `/v1`** | `developer-site/v1/authentication/token.md#L13`, `#L63`, `#L141` |
| Same authorize endpoint, CURL example: `https://api.raindrop.io/v1/oauth/authorize` | `developer-site/v1/authentication/token.md#L47` |
| Same token endpoint, CURL example: `https://raindrop.io/oauth/access_token` | `developer-site/v1/authentication/token.md#L130` |
| MCP is the only `v2` route: `https://api.raindrop.io/rest/v2/ai/mcp` | `developer-site/mcp/README.md#L16` |
| In-prose doc links use `developer.raindrop.io/v1/...` (docs host, not API host) | `developer-site/v1/export.md#L17` |

Four spellings exist for two OAuth endpoints. Boond should canonicalise on `api.raindrop.io` and accept
`/oauth/*`, `/v1/oauth/*`, `/rest/v1/oauth/*` for auth, and `/{rest/v1,v1}/<resource>` for data `[INFERRED]`.
No doc shows a `/v1/` alias for data routes — only `/rest/v1/` (`developer-site/v1/tags.md#L3`).

| Verb | Documented meaning | Src |
|---|---|---|
| GET | retrieve | `developer-site/README.md#L21` |
| POST | create | `developer-site/README.md#L22` |
| PUT | update **or arbitrary custom action** | `developer-site/README.md#L23` |
| DELETE | delete | `developer-site/README.md#L24` |

PUT-as-action is real: `/collections/clean`, `/collections/merge`, `/collections` (reorder, expand) and
all tag mutations are PUTs (`developer-site/v1/collections/methods.md#L297`, `#L339`, `#L359`;
`developer-site/v1/tags.md#L27`). A Go router must not map PUT → "patch one entity".

**Encoding.** Non-POST args url-encoded; POST bodies JSON + `Content-Type: application/json`
(`developer-site/README.md#L15`, `#L37`). Exception: uploads are `multipart/form-data` on **PUT**
(`developer-site/v1/raindrops/single.md#L140`). Second exception: bulk DELETE takes a **JSON body**
despite the non-POST rule (`developer-site/v1/raindrops/multiple.md#L127-131`).

**Timestamps.** Stated as `YYYY-MM-DDTHH:MM:SSZ` (`developer-site/README.md#L41-45`) but every real
example carries milliseconds, e.g. `2019-10-09T11:49:53.518Z`
(`developer-site/v1/collections/methods.md#L29`). Parse RFC3339Nano, emit 3 fractional digits `[INFERRED]`.

---

## 1. Endpoint table

`B` = `Authorization: Bearer <token>` required (`developer-site/v1/authentication/calls.md#L7`);
`N` = none. All data paths are prefixed `/rest/v1` unless noted. Response column shows the envelope.

| # | Method | Path | Auth | Request | Response | Codes | Src |
|---|---|---|---|---|---|---|---|
| A1 | GET | `/oauth/authorize` | N | q `client_id`, `redirect_uri` | 307 → `redirect_uri?code=` | 307 | `v1/authentication/token.md#L13-L40` |
| A2 | POST | `/oauth/access_token` | N | `grant_type=authorization_code`,`code`,`client_id`,`client_secret`,`redirect_uri` | token obj | 200,400 | `token.md#L63-L124` |
| A3 | POST | `/oauth/access_token` | N | `grant_type=refresh_token`,`refresh_token`,`client_id`,`client_secret` | token obj | 200 | `token.md#L141-L185` |
| C1 | GET | `/collections` | B | — | `{result,items[]}` | 200 | `v1/collections/methods.md#L5-L41` |
| C2 | GET | `/collections/childrens` | B | — | `{result,items[]}` | 200 | `methods.md#L48-L86` |
| C3 | GET | `/collection/{id}` | B | path id | `{result,item}` | 200 | `methods.md#L92-L133` |
| C4 | POST | `/collection` | B | `view,title,sort,public,parent.$id,cover` | `{result,item}` | 200,400 | `methods.md#L140-L175` |
| C5 | PUT | `/collection/{id}` | B | same + `expanded` | `{result,item}` | 200 | `methods.md#L180-L212` |
| C6 | PUT | `/collection/{id}/cover` | B | multipart `cover` | `{result,item}` | 200 | `methods.md#L217-L249` |
| C7 | DELETE | `/collection/{id}` | B | path id | `{result:true}` | 200 | `methods.md#L254-L272` |
| C8 | DELETE | `/collections` | B | body `ids[]` | (blank example) | 200 | `methods.md#L277-L292` |
| C9 | PUT | `/collections` | B | `sort` ∈ `title,-title,-count` | `{result:true}` | 200 | `methods.md#L297-L314` |
| C10 | PUT | `/collections` | B | **`expanded`** (listed as path param) | `{result:true}` | 200 | `methods.md#L319-L334` |
| C11 | PUT | `/collections/merge` | B | `to` number, `ids[]` | (blank example) | 200 | `methods.md#L339-L354` |
| C12 | PUT | `/collections/clean` | B | — | `{result:true,count}` | 200 | `methods.md#L359-L369` |
| C13 | DELETE | `/collection/-99` | B | — | `{result:true}` | 200 | `methods.md#L374-L383` |
| C14 | GET | `/user/stats` | B | — | `{items[],meta,result}` | 200 | `methods.md#L388-L422` |
| S1 | POST | `/collection/{id}/sharing` | B | `role` ∈ `member,viewer`; `emails[]` ≤10 | `{result,emails[]}` | 200,400,403 | `v1/collections/sharing.md#L22-L100` |
| S2 | GET | `/collection/{id}/sharing` | B | path id | `{items[],result}` | 200 | `sharing.md#L103-L128` |
| S3 | DELETE | `/collection/{id}/sharing` | B | path id | `{result:true}` | 200 | `sharing.md#L131-L164` |
| S4 | PUT | `/collection/{id}/sharing/{userId}` | B | `role` | `{result:true}` | 200 | `sharing.md#L167-L194` |
| S5 | DELETE | `/collection/{id}/sharing/{userId}` | B | path ids | `{result:true}` | 200 | `sharing.md#L197-L216` |
| S6 | POST | `/collection/{id}/join` | B | `token` | `{result,role}` | 200,403 | `sharing.md#L219-L263` |
| K1 | GET | `/collections/covers/{text}` | B | path text | `{items[],result}` | 200 | `v1/collections/covers-icons.md#L7-L41` |
| K2 | GET | `/collections/covers` | B | — | `{items[]}` (**no `result`**) | 200 | `covers-icons.md#L44-L76` |
| R1 | GET | `/raindrop/{id}` | B | path id | **blank example** | 200 | `v1/raindrops/single.md#L11-L23` |
| R2 | POST | `/raindrop` | B | 16 fields (§2.1) | `{result,item}` | 200 | `single.md#L28-L65` |
| R3 | PUT | `/raindrop/{id}` | B | same + `pleaseParse` | `{result,item}` | 200 | `single.md#L70-L111` |
| R4 | DELETE | `/raindrop/{id}` | B | path id | `{result:true}` | 200 | `single.md#L116-L133` |
| R5 | PUT | `/raindrop/file` | B | multipart `file`,`collectionId` | `{result,item}` | 200,400 | `single.md#L138-L198` |
| R6 | PUT | `/raindrop/{id}/cover` | B | multipart `cover` | `{result,item}` | 200,400 | `single.md#L203-L266` |
| R7 | GET | `/raindrop/{id}/cache` | B | path id | 307 → S3 `Location` | 307 | `single.md#L271-L286` |
| R8 | POST | `/raindrop/suggest` | B | `link` | `{result,item{collections[],tags[]}}` | 200 | `single.md#L291-L332` |
| R9 | GET | `/raindrop/{id}/suggest` | B | path id (unnamed in doc) | same | 200 | `single.md#L337-L378` |
| M1 | GET | `/raindrops/{collectionId}` | B | q `sort,perpage,page,search,nested` | **blank example** | 200 | `v1/raindrops/multiple.md#L25-L47` |
| M2 | POST | `/raindrops` | B | `items[]` **≤100** | `{result,items[]}` | 200 | `multiple.md#L52-L72` |
| M3 | PUT | `/raindrops/{collectionId}` | B | `ids,important,tags,media,cover,collection`; q `search,nested` | (blank) | 200 | `multiple.md#L77-L104` |
| M4 | DELETE | `/raindrops/{collectionId}` | B | body `ids`; q `search,nested` | `{result,modified}` | 200 | `multiple.md#L109-L141` |
| H1 | GET | `/highlights` | B | q `page`,`perpage` (≤50, def 25) | `{result,items[]}` | 200 | `v1/highlights.md#L16-L59` |
| H2 | GET | `/highlights/{collectionId}` | B | path id; `page/perpage` mislabelled path | `{result,items[]}` | 200 | `highlights.md#L62-L109` |
| H3 | PUT | `/raindrop/{id}` | B | `highlights[]{text,color,note}` — **add** | `{result,item{_id,highlights[]}}` | 200 | `highlights.md#L151-L207` |
| H4 | PUT | `/raindrop/{id}` | B | `highlights[]{_id,note,color,text}` — **update** | same | 200 | `highlights.md#L210-L268` |
| H5 | PUT | `/raindrop/{id}` | B | `highlights[]{_id,text:""}` — **remove** | same | 200 | `highlights.md#L271-L322` |
| U1 | GET | `/user` | B | — | `{result,user}` | 200,401 | `v1/user/authenticated.md#L3-L62` |
| U2 | GET | `/user/{name}` | B | path name (typed `number`) | `{result,user}` | 200,404 | `authenticated.md#L65-L97` |
| U3 | PUT | `/user` | B | `groups,config,newpassword,oldpassword,fullName,email` | `{result,user}` | 200,400 | `authenticated.md#L100-L170` |
| U4 | GET | `/user/connect/{provider}` | B | provider ∈ 6 | 307 `Location` | 307 | `authenticated.md#L173-L186` |
| U5 | GET | `/user/connect/{provider}/revoke` | B | provider | (blank) | 200 | `authenticated.md#L189-L201` |
| T1 | GET | `/tags/{collectionId}` | B | path optional | `{result,items[{_id,count}]}` | 200 | `v1/tags.md#L3-L24` |
| T2 | PUT | `/tags/{collectionId}` | B | `tags` (exactly 1),`replace` — rename | `{result:true}` | 200 | `tags.md#L27-L58` |
| T3 | PUT | `/tags/{collectionId}` | B | `tags[]`,`replace` — merge | `{result:true}` | 200 | `tags.md#L61-L92` |
| T4 | DELETE | `/tags/{collectionId}` | B | `tags[]` | `{result:true}` | 200 | `tags.md#L95-L114` |
| F1 | GET | `/filters/{collectionId}` | B | path `0`=all; q `tagsSort`,`search` | flat `{result,broken,duplicates,important,notag,tags,types}` | 200 | `v1/filters.md#L22-L87` |
| I1 | GET | `/import/url/parse` | B | q `url` | `{item,result:true}` **even on failure** | 200 | `v1/import.md#L9-L88` |
| I2 | POST | `/import/url/exists` | B | `urls[]` | `{result,ids[]}` | 200 | `import.md#L93-L121` |
| I3 | POST | `/import/file` | B | multipart `import` | `{result,items[]}` tree | 200 | `import.md#L126-L198` |
| E1 | GET | `/raindrops/{collectionId}/export.{format}` | B | `format` ∈ `csv,html,zip`; q `sort,search` | binary | 200 | `v1/export.md#L9-L17` |
| B1 | GET | `/backups` | B | — | `{result,items[{_id,created}]}` | 200 | `v1/backups.md#L3-L22` |
| B2 | GET | `/backup/{ID}.{format}` | B | `format` ∈ `html,csv` | binary | 200 | `backups.md#L25-L38` |
| B3 | GET | `/backup` | B | — (**generates**, side effect) | **plain text** | 200 | `backups.md#L41-L52` |
| X1 | POST/GET | `/rest/v2/ai/mcp` | B or OAuth2.1 | MCP JSON-RPC | MCP | — | `mcp/README.md#L10-L29` |

55 data routes + 3 auth + 1 MCP. Router hazards:

- `{format}` is an **extension on the last segment** (`export.csv`, `{ID}.csv`), not its own segment
  (`developer-site/v1/export.md#L9`, `backups.md#L25`). Naive `{id}` patterns swallow `.csv`; constrain
  `{format:csv|html|zip}` `[INFERRED]`.
- Static/param collisions: `/collection/-99`, `/collections/{covers,childrens,merge,clean}` vs
  `/collection/{id}`; `/user/stats` and `/user/connect/...` vs `/user/{name}`
  (`methods.md#L48`,`#L339`,`#L359`,`#L374`; `authenticated.md#L65`,`#L173`). Register static first.
- `/raindrop/{id}` serves GET (R1), PUT (R3) **and** three highlight mutations (H3–H5) — one path, four
  documented behaviours (`single.md#L11`, `#L70`; `highlights.md#L151`,`#L210`,`#L271`).

---

## 2. Schemas

### 2.1 Raindrop — `v1/raindrops/README.md`

| Field | Type | Req | Notes | Src |
|---|---|---|---|---|
| `_id` | Integer | resp | | `#L11` |
| `collection.$id` | Integer | resp | containing collection | `#L12-13` |
| `cover` | String | opt | URL (**string**, not array) | `#L14` |
| `created` | String | opt | | `#L15` |
| `domain` | String | resp | hostname; **files always `raindrop.io`** | `#L16` |
| `excerpt` | String | opt | **max 10000** | `#L17` |
| `note` | String | opt | **max 10000** | `#L18` |
| `lastUpdate` | String | resp | | `#L19` |
| `link` | String | **yes** | URL | `#L20`, `single.md#L49` |
| `media[]` | `[{link}]` | opt | covers list | `#L21` |
| `tags[]` | Array\<String\> | opt | | `#L22` |
| `title` | String | opt | **max 1000** | `#L23` |
| `type` | String | opt | `link,article,image,video,document,audio` | `#L24` |
| `user.$id` | Integer | resp | owner | `#L25-26` |
| `broken` | Boolean | opt | link unreachable | `#L32` |
| `cache` | Object | resp | `status` ∈ `ready,retry,failed,invalid-origin,invalid-timeout,invalid-size`; `size` bytes; `created` | `#L33-36` |
| `creatorRef` | Object | resp | `_id` int + `fullName` — original author in shared collections | `#L37-39` |
| `file` | Object | resp | `name`, `size` bytes, `type` mime — desktop uploads | `#L40-43` |
| `important` | Boolean | opt | "favorite" | `#L44` |
| `highlights[]` | Array | opt | `_id` String; `text` **required**; `color` 12-value enum default `yellow`; `note`; `created`; `lastUpdate` | `#L46-50`, `highlights.md#L133` |
| `reminder.data` | Date | opt | `YYYY-MM-DDTHH:mm:ss.sssZ` | `#L51-52` |

Create body (`single.md#L36-L51`) = above plus `pleaseParse` (send `{}` to parse metadata in background),
`order` (number, **ascending**, `0` = first), `highlights`, `reminder`. Update body (`#L82-L99`) is the same
and `pleaseParse` **re-parses** (`#L86`). `order` is documented only on single create/update — not on batch
PUT (`multiple.md#L91-98`).

Emitted but out-of-schema in highlight responses: `title`, `tags`, `link`, `raindropRef`
(`highlights.md#L8-14`, `#L41-43`). Treat as optional read-only.

Docs explicitly bless unknown fields — "could contain **other fields** … **unsafe to use**"
(`raindrops/README.md#L54-56`, `collections/README.md#L157-159`, `user/README.md#L117-119`).
⇒ Never `DisallowUnknownFields` `[INFERRED]`.

### 2.2 Collection — `v1/collections/README.md`

| Field | Type | Notes | Src |
|---|---|---|---|
| `_id` | Integer | | `#L15-18` |
| `access.level` | Integer | **1** read-only (≡`public=true`), **2** collaborator read-only, **3** collaborator "write only", **4** owner | `#L27-37` |
| `access.draggable` | Boolean | may parent change | `#L41-44` |
| `access.for` / `access.root` | Integer / Boolean | **not in field table**, only in response | `methods.md#L108-111` |
| `author` | Boolean | **not in field table**, only in response | `methods.md#L113` |
| `collaborators` | Object | presence ⇒ shared; `{$id: String}`; contents "private and not very useful" | `#L47-53`, `methods.md#L21-23` |
| `color` | String | HEX | `#L56-60` |
| `count` | Integer | raindrops in collection | `#L63-66` |
| `cover` | Array\<String\> | **always exactly one item** (legacy) | `#L69-73` |
| `created` / `lastUpdate` | String | ISO | `#L76-91` |
| `expanded` | Boolean | sub-collections expanded | `#L82-85` |
| `parent.$id` | Integer | absent for root | `#L94-103` |
| `public` | Boolean | anonymous access by link | `#L106-110` |
| `sort` | Integer | position among siblings with same `parent.$id` | `#L113-118` |
| `title` | String | **no max documented** | `#L121-124` |
| `user.$id` | Integer | owner | `#L127-136` |
| `view` | String | `list` (**default**), `simple`, `grid`, `masonry` | `#L139-152` |

Create: `view,title,sort,public,parent.$id,cover` (`methods.md#L146-153`). Update: `expanded` + all of those
(`#L192-200`). Note `cover` on create/update is an **array** of URLs while C6 uploads binary
(`methods.md#L153` vs `#L237`). `collaborators.$id` is a **String** while `user.$id`/`parent.$id` are
**Integer** (`methods.md#L21-23` vs `#L36-37`).

### 2.3 User — `v1/user/README.md`

| Field | Public | Type | Notes | Src |
|---|---|---|---|---|
| `_id` | yes | Integer | | `#L7` |
| `config` | no | Object | §2.3.1 | `#L8` |
| `email` | no | String | own account only | `#L9` |
| `email_MD5` | yes | String | Gravatar | `#L10` |
| `files` | no | Object | `used` bytes, `size` quota (example 10 000 000 000), `lastCheckPoint` | `#L11-13`, `authenticated.md#L28-32` |
| `fullName` | yes | String | **max 1000 chars** | `#L14` |
| `groups` | no | Array\<Object\> | §2.3.2 | `#L15` |
| `password` | no | Boolean | has password | `#L16` |
| `pro` | yes | Boolean | PRO | `#L17` |
| `proExpire` / `registered` | no | String | ISO | `#L18-19` |
| `facebook/twitter/vkontakte/google/dropbox/gdrive.enabled` | no | Boolean | linked/backup | `#L110-115` |

Public projection from `GET /user/{name}`: `_id`,`email_MD5`,`fullName`,`pro`,`registered`
(`authenticated.md#L78-84`).

`config` (`user/README.md#L34-93`):

| Key | Type | Allowed | Src |
|---|---|---|---|
| `broken_level` | String | `basic`,`default`,`strict`,`off` | `#L40` |
| `font_color` | String | `sunset`,`night`, or `""` | `#L49` |
| `font_size` | Integer | 0–9 | `#L56` |
| `lang` | String | "2 char code" — **example is `"ru_RU"`** | `#L63`, `authenticated.md#L18` |
| `last_collection` | Integer | last viewed collection | `#L70` |
| `raindrops_sort` | String | `title`,`-title`,`-sort`,`domain`,`-domain`,`+lastUpdate`,`-lastUpdate` | `#L79` |
| `raindrops_view` | String | `grid`,`list`,`simple`,`masonry` | `#L90` |

`config` is enum-validated; a bad value returns 400 whose `error` is the **dot-path**
(`authenticated.md#L163-168`).

`groups[]` = `title` String, `hidden` Boolean (collapsed), `sort` Integer (ascending), `collections`
Array\<Integer\> ordered (`user/README.md#L99-104`). `groups` is the **only** persistence of root order;
a root collection's own `sort` is not authoritative (`collections/nested-structure.md#L9`).

### 2.4 Collaborator — `v1/collections/sharing.md`

`_id` Integer (`#L16`), `email` String — **empty string when caller has read-only access** (`#L17`),
`email_MD5` String (`#L18`), `fullName` String (`#L19`), `role` ∈ `member` (write + may invite) |
`viewer` (read-only) (`#L20`), `registered` String — **emitted but undocumented in the table** (`#L121`).
`member`↔`access.level` 3, `viewer`↔2 `[INFERRED]` from `collections/README.md#L34-35`.

### 2.5 Highlight — `v1/highlights.md`

`_id` String 24-hex (`#L6`), `text` String **required** (`#L7`), `title` String — *the bookmark's title,
not the highlight's* (`#L8`), `color` String ∈ `blue,brown,cyan,gray,green,indigo,orange,pink,purple,red,teal,yellow`,
default `yellow` (`#L10`), `note` (`#L11`), `created` (`#L12`), `tags` Array (inherited) (`#L13`), `link`
String (page URL) (`#L14`), `raindropRef` Integer (owner id) (`#L41`), `lastUpdate` (per-raindrop view only,
`#L133`).

### 2.6 Filters — `v1/filters.md`

Flat top level, **not** `{item}`/`{items}`: `broken.count`, `duplicates.count`, `important.count`,
`notag.count` (Integers, `#L11-18`); `tags[]` `{_id:string,count:int}` (`#L19`); `types[]`
`{_id:type,count:int}` (`#L20`); `result:true` (`#L44`). `tagsSort` ∈ `-count` (**default**) | `_id` (by name)
(`#L31-35`). `types` example omits `link`/`audio` (`#L67-83`) — sparse data, not contract.

### 2.7 Tags — `v1/tags.md`

Item `{_id: String (tag name), count: Integer}` (`#L16-22`). No max length documented. Rename (T2) takes
`tags` as an array of **exactly one** string + `replace` (`#L36-50`); merge (T3) takes many (`#L78-84`).
Same path + method, disambiguated only by array length — never stated as a rule `[INFERRED]`.

### 2.8 Import item — `v1/import.md`

Recursive tree; node = `title`, `folders[]`, `bookmarks[]`; bookmark = `{link,title,lastUpdate,tags[],excerpt}`
(`#L148-196`). No ids returned — it is a *parse* result, not persisted state.
`/import/url/parse` item = `{title,excerpt,media[{type,link}],type,parser?,meta{possibleArticle,canonical?,site?,tags[]}}`
(`#L23-40`); `parser` only on degraded results (`#L57`).

### 2.9 OAuth token — `v1/authentication/token.md`

`access_token` String (`#L111`), `refresh_token` String (`#L112`), `expires` Integer — "in miliseconds,
**deprecated**" (`#L113`), `expires_in` Integer seconds `1209599` ≈ 14 d — "use this instead!!!" (`#L114`),
`token_type` `"Bearer"` (`#L115`). `expires` is numerically ≈ `expires_in`×1000−1000, i.e. behaves like
seconds despite the comment; **never** compute a deadline from it `[INFERRED]`.

### 2.10 Backup — `v1/backups.md`

`{_id: String 24-hex, created: String}`, list newest-first (`#L12-21`, `#L7`). No `size`/`status`/`format` —
a client must probe `.html` and `.csv` `[INFERRED]`.

---

## 3. OAuth

```
1. Browser → GET  {host}/oauth/authorize?client_id=…&redirect_uri=…
             307 → redirect_uri?code=…        (or ?error=access_denied)
2. Server  → POST {host}/oauth/access_token  {grant_type:"authorization_code", code, client_id,
                                              client_secret, redirect_uri}
             ← {access_token, refresh_token, expires, expires_in, token_type:"Bearer"}
3. Server  → POST {host}/oauth/access_token  {grant_type:"refresh_token", refresh_token,
                                              client_id, client_secret}
```

- Authorize takes **only** `redirect_uri` and `client_id` — no `response_type`, `scope`, or `state`
  (`token.md#L28-34`). Accept-and-ignore the missing three `[INFERRED]`.
- Success is a **307** (`token.md#L36`) — same idiom as cache (`single.md#L282-285`) and social connect
  (`authenticated.md#L182-185`).
- Redirect error enum: `access_denied`, `invalid_application_status` (token limit exceeded / app suspended
  for abuse) — delivered as a **query param**, not a body (`token.md#L58-61`).
- Exchange failure: **400** `{"error":"bad_authorization_code"}` — the *only* documented exchange error
  (`token.md#L120-123`). No refresh error body exists at all (`#L174-184`).
- Tokens expire "**after two weeks**" **except test tokens** (`token.md#L143-145`). Test token is copied
  from the App Management Console and skips the whole flow (`token.md#L8-11`); no expiry documented.
- Refresh **rotates** `refresh_token` — the example's value differs (`token.md#L178` vs `#L112`). Persist
  the new one before replying `[INFERRED]`.
- Bearer usage: `Authorization: Bearer <token>` (`calls.md#L7-11`).
- Rate limit is "per authenticated user", i.e. keyed by token not IP (`README.md#L49`).
- MCP also accepts OAuth 2.1 with browser consent, or the same REST bearer (`mcp/README.md#L23-29`).

### 3.1 Host contradictions

| Context | Shown as | Src |
|---|---|---|
| Swagger, authorize | `https://raindrop.io` + `/oauth/authorize` | `token.md#L13` |
| CURL, authorize | `https://api.raindrop.io/v1/oauth/authorize` | `token.md#L47` |
| Swagger, token | `https://raindrop.io` + `/oauth/access_token` | `token.md#L63` |
| CURL, token | `https://raindrop.io/oauth/access_token` | `token.md#L130` |
| Everything else | `https://api.raindrop.io/rest/v1/...` | `v1/tags.md#L3` |

Boond: canonicalise on `api.raindrop.io`, serve all spellings, 308-redirect the rest `[INFERRED]`.

### 3.2 Token model `[INFERRED]`

Opaque bearer → user; refresh token → family; both rotating; 14-day `expires_in`; test tokens
non-expiring and flagged. **No scopes are documented anywhere** — an empty scope set is faithful.

---

## 4. Rate limiting and CORS

**Limit:** 120 requests/minute/**authenticated user** (`developer-site/README.md#L49`). Reset reported as
"UTC epoch seconds" (`#L57`).

Headers per the *table* (`README.md#L53-57`): `X-RateLimit-Limit` (max/min), `RateLimit-Remaining`
(remaining), `X-RateLimit-Reset` (epoch s).

Headers per the *429 example* (`README.md#L62-67`):

```
HTTP/1.1 429 Too Many Requests
Status: 429 Too Many Requests
X-RateLimit-Limit: 120
X-RateLimit-Remaining: 0
X-RateLimit-Reset: 1392321600
```

**Naming inconsistency (real):** table says `RateLimit-Remaining`, example says `X-RateLimit-Remaining`
(`README.md#L56` vs `#L65`); the CORS expose list also uses `X-RateLimit-Remaining` (`#L78`). 2-of-3 sources
favour `X-`. Emit **both** spellings with identical values `[INFERRED]`. Also: a non-standard `Status:`
header appears in the 429 example only (`#L63`); **no `Retry-After`** and **no 429 body** is documented
(so clients cannot expect `{result,error}` on 429).

Terms reserve the right to throttle/block at will and forbid circumventing limits by sharding apps or
fabricating accounts (`terms.md#L25`).

**CORS** — documented response headers for a browser request from `http://example.com` (`README.md#L75-80`):

```
Access-Control-Allow-Origin: http://example.com
Access-Control-Expose-Headers: ETag, Content-Type, Accept, X-RateLimit-Limit, X-RateLimit-Remaining, X-RateLimit-Reset
Access-Control-Allow-Credentials: true
```

`Allow-Origin` **echoes** the Origin (never `*`) because credentials are allowed (`#L77-79`) `[INFERRED]`.
**Not documented:** `Access-Control-Allow-Headers`, `Allow-Methods`, `Max-Age`, `Vary: Origin`, OPTIONS
preflight behaviour, or any per-route CORS difference. `ETag` is exposed yet conditional requests appear
nowhere — dead hint `[INFERRED]`. Missing `Vary: Origin` would poison caches `[INFERRED]`.

---

## 5. Pagination, sort, system collections, nesting, search, trash

### 5.1 Pagination

| Param | Bounds | Default | Src |
|---|---|---|---|
| `page` | "**0, 1, 2, 3 …**" | unstated | `v1/raindrops/multiple.md#L18` |
| `perpage` | **50 max** | unstated | `multiple.md#L19` |
| `page`/`perpage` (highlights) | perpage ≤50 | **25** | `v1/highlights.md#L21-27` |

`page` is documented as **0-based** but no example shows which page is returned first (`multiple.md#L18`).
There is **no total, no `meta`, no `hasMore`, no `Link` header** for the raindrop list — M1's 200 example is
blank (`multiple.md#L44-48`). A client can only infer the end from a short/empty page; Boond should keep
`{result,items}` verbatim and rely on `len(items) < perpage` `[INFERRED]`. `page`/`perpage` are **not**
documented on collections, tags, filters, or backups (those return full lists, `backups.md#L10-22`).
`/user/stats` is the only route returning `meta` (`collections/methods.md#L408-418`).

### 5.2 Sort values

`/raindrops/{collectionId}` (`multiple.md#L17`): `-created` (**default**, date desc), `created` (asc),
`score` (relevancy, **only with `search`**), `-sort` (manual order), `title`, `-title`, `domain`, `-domain`.

Outside that enum: `+lastUpdate`/`-lastUpdate` in `config.raindrops_sort` (`user/README.md#L79`).
`/collections` reorder uses a different enum: `title`, `-title`, `-count` (`collections/methods.md#L305`).
`/filters` uses `tagsSort`: `-count` (default), `_id` (`filters.md#L33-35`). `/export.{format}` reuses the
raindrop `sort` (`export.md#L17`). ⇒ three independent vocabularies sharing the key name; validate per route.

### 5.3 System collections

| `_id` | Meaning | Src |
|---|---|---|
| `0` | all raindrops **except Trash** | `multiple.md#L15`, `#L31` |
| `-1` | "Unsorted" | `collections/README.md#L166-167` |
| `-99` | "Trash" | `collections/README.md#L168-169` |

Contradictions: (a) `collections/README.md#L161-163` lists only `-1`/`-99` and claims system collections
are "**not contained in any API responses**", yet `/user/stats` returns `0`, `-1`, `-99`
(`collections/methods.md#L394-407`); (b) `0` is a valid `collectionId` (`multiple.md#L25`, `filters.md#L28`,
`export.md#L13`) but absent from that table; (c) batch update/delete **do not support `0`** — "Will be fixed
in future" (`multiple.md#L15`), so `PUT/DELETE /raindrops/0` must not fan out.

### 5.4 Nested collections

- `GET /collections` = roots only; `GET /collections/childrens` = **all** collections with positive
  `parent.$id` (every descendant, not one level) — `collections/methods.md#L50`.
- Rebuilding the sidebar needs **3 calls** (user `groups`, roots, children) — `nested-structure.md#L11`,
  which apologises: "sorry, will be improved in future API updates".
- Root order lives in `user.groups[].collections`; child order lives in each collection's own `sort`
  (`nested-structure.md#L50-54`). `groups` holds **first-level ids only** (`#L43`).
- Delete single = cascades to descendants, raindrops → Trash (`methods.md#L256-257`). Bulk
  `DELETE /collections` **ignores nested** children unless their ids are listed (`methods.md#L280`).
- `nested=true` includes bookmarks from descendant collections; **no default stated** (`multiple.md#L21`).
  On PUT/DELETE `/raindrops/{collectionId}`, `nested` is listed under "**Path** Parameters"
  (`multiple.md#L84-88`, `#L116-119`) although it is a query param elsewhere (`#L41`).

### 5.5 Search

`search` takes the app's search language; docs punt to an external help page and suggest pasting the UI
search string verbatim (`multiple.md#L16`). Available on: raindrop list (`#L40`), batch delete query
(`#L125`), filters (`filters.md#L37-39`), export (`export.md#L17`). Not on tags/highlights. `score` sort is
only meaningful with `search` (`multiple.md#L17`). The operator grammar is **entirely absent** from this
snapshot — the single largest gap (§8).

### 5.6 Trash / restore / permanent delete

| Operation | Route | Behaviour | Src |
|---|---|---|---|
| Soft delete | `DELETE /raindrop/{id}` | → Trash | `single.md#L118` |
| Permanent delete | `DELETE /raindrop/{id}` **when already in Trash** | same route, destructive effect | `single.md#L118` |
| Batch soft delete | `DELETE /raindrops/{collectionId}` | → Trash | `multiple.md#L111` |
| Batch permanent | `DELETE /raindrops/-99` | "permanently removed" | `multiple.md#L112` |
| Empty Trash | `DELETE /collection/-99` (**singular**) | `{result:true}` | `collections/methods.md#L374-383` |

**Restore is not documented at all.** The only plausible mechanism is `PUT /raindrop/{id}` with
`collection:{"$id":N}` (`single.md#L92`) or `PUT /raindrops/-99` with `collection.$id` (`multiple.md#L98`)
— but `-99` batch update is undocumented and `0` is unsupported (`multiple.md#L15`). Note also that
`DELETE /raindrop/{id}` is **not idempotent in the destructive direction**: a retry on an already-trashed
id destroys data (`single.md#L118`).

---

## 6. Import / export / backup, uploads, cache, covers

### 6.1 Formats

| Surface | Formats | Field / param | Src |
|---|---|---|---|
| Export | `csv`, `html`, `zip` | path extension `export.{format}` | `v1/export.md#L13` |
| Backup download | `html`, `csv` — **no zip** | path extension `{ID}.{format}` | `v1/backups.md#L37` |
| Import parse | Netscape (spelled "**Nestcape**"), Pocket, Instapaper HTML | multipart field **`import`** | `v1/import.md#L126-141` |
| Raindrop file upload | "supported file formats" (external link) | multipart **`file`** + `collectionId` | `v1/raindrops/single.md#L138-153` |
| Cover upload (raindrop) | PNG, GIF, JPEG | multipart **`cover`** | `single.md#L205-223` |
| Cover upload (collection) | PNG, GIF, JPEG | multipart **`cover`** | `collections/methods.md#L219-237` |

`export.zip` vs backup `html|csv` is an undocumented asymmetry — a backup is *not* a zip
(`export.md#L13` vs `backups.md#L37`) `[INFERRED]`.

### 6.2 Upload constraints and error codes

All three uploads are **PUT + multipart/form-data** (`single.md#L138`, `#L203`; `methods.md#L217`).
Shared 400 triple, printed identically at `single.md#L175-197` and `#L243-266`:

```json
{"result": false, "error": -1,              "errorMessage": "no file"}
{"result": false, "error": "file_invalid",  "errorMessage": "File is invalid"}
{"result": false, "error": "file_size_limit","errorMessage": "File size limit"}
```

`error` is the **integer `-1`** for "no file" but a **string** for the other two — the field is genuinely
polymorphic (§7.2). The actual byte limit is **never stated**; the only number nearby is a 10 000 000 000-byte
*storage quota* example (`user/authenticated.md#L30`), not a per-file cap `[INFERRED]`. `collectionId` is typed
**String** here (`single.md#L153`) — accept both.

Success returns a synthesized raindrop: `domain:"raindrop.io"`, `type:"image"`, `link` under
`https://up.raindrop.io/raindrop/...`, `file{name,size}` (`single.md#L156-171`). Cover upload mirrors the
value into a one-element `media[]` (`single.md#L229-239`), matching "media is a covers list"
(`raindrops/README.md#L21`).

### 6.3 Cache redirects

`GET /rest/v1/raindrop/{id}/cache` → **307** with `Location: https://s3.aws...` (`single.md#L282-285`),
**PRO-only** (`#L273`). 307 (not 302) preserves method/body across the hop `[INFERRED]`. `cache.status`
enumerates what a client must expect on the raindrop itself — only `ready` should be linked
(`raindrops/README.md#L34`). No status is documented for "not PRO" or "no copy".

### 6.4 Covers / icons

`GET /collections/covers/{text}` → provider-grouped icons: `items[].title` ("Icons8", "Iconfinder", …) +
`items[].icons[]{png, svg?}`; `svg` is optional and provider-dependent (`covers-icons.md#L16-41`).
`GET /collections/covers` → featured/template covers, same shape but **no `result:true`** (`#L53-75`).
"more than 10 000 icons" (`#L3`). Other cover values: collection `cover` = always-one-element array
(`collections/README.md#L70-73`); raindrop `cover` = string (`raindrops/README.md#L14`); batch update accepts
the magic `cover:"<screenshot>"` (`multiple.md#L97`), and `<screenshot>` also appears as a parser
`media[].link` placeholder (`import.md#L53`).

### 6.5 Import specifics

- `/import/url/exists` returns `{result:true, ids:[…]}` when some exist and `{result:false, ids:[]}` when none
  (`import.md#L106-119`) — here `result` means "found anything", not "call succeeded".
- `/import/url/parse` returns **`result:true` together with an `error` key** on scrape failure
  (`import.md#L44-86`) — the clearest envelope violation in the docs. `errorMessage` values: `invalid_url`,
  `url_status_404`; `error:"not_found"` (`#L46-47`, `#L68-69`).
- `meta.possibleArticle` is the only boolean parser hint; `canonical`/`site`/`tags` optional (`#L34-39`).
- File parse produces a **folder tree**, not raindrops — the client must then POST collections and
  `/raindrops` batches (≤100/req) itself. No "import and persist" endpoint exists `[INFERRED]`.

### 6.6 Backup specifics

`GET /backups` → `[{_id:"659d42a35ffbb2eb5ae1cb86", created:"…"}]`, newest first (`backups.md#L10-21`).
`GET /backup/{ID}.{format}` downloads (`#L25-38`, example `#L29`). `GET /backup` **generates** — and returns
human prose, not JSON: *"We will send you email with html export file when it be ready!…"* (`#L49-51`). A
mutating GET that emails and returns no id: non-idempotent, uncacheable, and un-pollable `[INFERRED]`.
Backup ids are **strings** (ObjectID), unlike numeric collection/raindrop ids (`#L16`).

---

## 7. Error envelope and status-code rules

### 7.1 Envelopes actually observed

| Shape | Route kind | Src |
|---|---|---|
| `{result:true, items:[…]}` | lists | `raindrops/multiple.md#L63-71` |
| `{result:true, item:{…}}` | single entity | `collections/methods.md#L157-164` |
| `{result:true}` | actions/deletes | `collections/methods.md#L310-312` |
| `{result:true, count:N}` | `/collections/clean` | `collections/methods.md#L364-367` |
| `{result:true, modified:N}` | batch delete | `raindrops/multiple.md#L135-139` |
| `{result:true, ids:[…]}` | `/import/url/exists` | `import.md#L108-113` |
| `{result:true, emails:[…]}` | share | `collections/sharing.md#L60-67` |
| `{result:true, role}` | join | `collections/sharing.md#L234-237` |
| `{items:[…], meta:{…}, result:true}` | `/user/stats` — **key order differs, `result` last** | `collections/methods.md#L393-420` |
| flat `{result,broken,duplicates,important,notag,tags,types}` | `/filters` — no `items`/`item` | `filters.md#L43-85` |
| `{items:[…]}` (**no `result`**) | featured covers | `covers-icons.md#L54-74` |
| `{result:false, error, errorMessage}` | errors | `collections/methods.md#L168-174` |
| `{result:false, errorMessage}` (**no `error`**) | sharing 400/403 | `collections/sharing.md#L73-99` |
| `{error, errorMessage, result:true}` | `/import/url/parse` failure | `import.md#L45-64` |
| `{error:-1, errorMessage:"not found", result:false}` | user 404 | `user/authenticated.md#L91-96` |
| `{"error":"bad_authorization_code"}` (**bare**) | OAuth 400 | `authentication/token.md#L122` |
| plain text | `/backup` generate | `backups.md#L50` |

### 7.2 `error` is polymorphic

| Value | Type | Route | Src |
|---|---|---|---|
| `"view"` | String (field name) | POST /collection 400 | `collections/methods.md#L171` |
| `"config.raindrops_sort"` | String (dot-path) | PUT /user 400 | `user/authenticated.md#L166` |
| `1` / `2` / `3` | Integer | PUT /user 400 (email / fullName / oldpassword) | `authenticated.md#L145`,`#L152`,`#L159` |
| `-1` | Integer | upload 400 "no file"; user 404 | `single.md#L180`; `authenticated.md#L92` |
| `"file_invalid"` / `"file_size_limit"` | String | upload 400 | `single.md#L187`,`#L194` |
| `"bad_authorization_code"` | String | OAuth 400 | `token.md#L122` |
| `"not_found"` | String | import parse (with `result:true`) | `import.md#L46` |
| `"CollaboratorsIncorrectToken"` / `CollaboratorsNoCollection` / `CollaboratorsAlready` | String, **PascalCase** | join 403 | `sharing.md#L246-260` |

Go: `Error any` / `json.RawMessage`, never `string`. Two naming conventions coexist (`snake_case`,
`PascalCase`) and integer codes `-1,1,2,3` cover validation failures. `errorMessage` is free-form prose that
sometimes leaks a validator string with backticks — ``"Collection validation failed: view: `bla` is not a
valid enum value for path `view`."`` (`collections/methods.md#L172`) — implying a Node/Mongoose origin
`[INFERRED]`. Never pattern-match it.

### 7.3 Status-code rules

| Rule | Src |
|---|---|
| 200 = success; object responses always `Content-Type: application/json` | `README.md#L30`, `#L35` |
| 204 = success, no body | `README.md#L31` |
| 4xx = "should not be retried unmodified" | `README.md#L32` |
| 5xx = safe to retry | `README.md#L33` |
| 307 = redirect (authorize, cache, connect) | `token.md#L36`, `single.md#L282`, `authenticated.md#L182` |
| 400 = validation / bad code / bad upload | `collections/methods.md#L167`, `token.md#L120`, `single.md#L175` |
| 401 = unauthenticated — **only** documented on `GET /user` | `user/authenticated.md#L58-61` |
| 403 = permissions / invite limits / bad invite token | `sharing.md#L86`, `#L241` |
| 404 = not found — **only** documented on `GET /user/{name}` | `authenticated.md#L89` |
| 429 = rate limited (headers only, no body) | `README.md#L62-67` |

No 401/403/404 is documented for **any** raindrop or collection route — only U1, U2, S1, S6 show non-200
codes. Also absent everywhere: 409, 422, 405, 500 bodies, and whether a 401 carries the standard envelope.

---

## 8. Deprecated routes, gaps, ambiguities in the snapshot

### 8.1 Deprecated / removed

| Item | Change | Src |
|---|---|---|
| `/raindrops/:collectionId/filters` | use **`/filters/:collectionId`** | `more/changelog.md#L5` |
| `GET /user/:id` | **removed** | `more/changelog.md#L6` |
| `GET /tags/suggest` | **removed** | `more/changelog.md#L7` |
| 1.0.3 | merge + remove-multiple collection endpoints added | `#L11` |
| 1.0.2 | filters support sorting (`tagsSort`) | `#L15` |
| 1.0.1 | raindrop `created` added; `lastUpdate` maintained on update | `#L19-20` |

**Live contradiction:** `GET /user/:id` is declared removed (`changelog.md#L6`) yet
`v1/user/authenticated.md#L65-L97` still documents `GET /rest/v1/user/{name}` (with `name` mistyped as
`number`). `/filters` exists only at `/filters/{collectionId}` — no collection-less `/filters` is documented,
despite "`0` for all" (`filters.md#L28`).

### 8.2 Gaps and internal inconsistencies

1. **Search grammar entirely external** ("check all examples here", `multiple.md#L16`); no operator syntax
   in the snapshot.
2. `GET /raindrop/{id}` 200 example is **blank** (`single.md#L20-23`).
3. `GET /raindrops/{collectionId}` 200 example is **blank** (`multiple.md#L44-48`) — no list sample for the
   most-used endpoint.
4. No pagination metadata anywhere (§5.1); defaults unstated.
5. No auth-error contract per route (§7.3).
6. `PUT /collection/{id}/cover` 200 body elided as `"item": {…}` (`collections/methods.md#L240-248`).
7. `DELETE /collections` and `PUT /collections/merge` 200 examples are **empty code fences**
   (`methods.md#L288-293`, `#L350-355`) — no confirmation shape known.
8. `PUT /collections` (expand) documents `expanded` in a table titled "**Path** Parameters"
   (`methods.md#L321-325`) — it is a body field `[INFERRED]`.
9. Highlights-in-collection declares `page`/`perpage` as `in="path"` (`highlights.md#L71-77`) — they are
   query params `[INFERRED]`.
10. Highlight **update** documents `highlights[].text` as optional with "**Should be empty string**"
    (`highlights.md#L231-233`) — that describes *remove*; a copy-paste error. Update must accept non-empty
    text (see the add example, `#L157`).
11. No first-class highlight routes at all: add/update/remove are one `PUT /raindrop/{id}` batching a
    `highlights` array (H3–H5). No `POST /highlights`, no `DELETE /highlights/{id}`.
12. `GET /highlights/{collectionId}` sample titles disagree with `GET /highlights` (`#L43` "Orion Browser" vs
    `#L53` "Apple") — cosmetic.
13. `collectionId` type drifts: number in `tags.md#L8`, string in `tags.md#L74`, `filters.md#L27`,
    `single.md#L153`.
14. `GET /raindrop/{id}/suggest` path param has **no name** — the row is literally the `*` mark,
    `String`, "Bookmark id" (`single.md#L341-343`).
15. `user/README.md#L11-13` lists `files.used/size/lastCheckPoint` as flat rows but they are nested
    (`authenticated.md#L28-32`).
16. `lang` documented as "2 char code", example is `"ru_RU"` (`user/README.md#L63` vs `authenticated.md#L18`).
17. `config.raindrops_sort` accepts `+lastUpdate`, a value absent from the raindrop sort enum
    (`user/README.md#L79` vs `multiple.md#L17`).
18. `access.level` 3 is described as "collaborator with write **only** access" (`collections/README.md#L35`) —
    self-contradictory wording.
19. `access.for`, `access.root`, `author` appear in a response but not in the field table
    (`methods.md#L108-113` vs `collections/README.md#L21-45`).
20. No collection-title max length, while raindrop title/excerpt/note and user `fullName` all have caps
    (`collections/README.md#L121-124`).
21. `0` missing from the system-collection table (§5.3).
22. `README.md#L26-33` claims **204** is used, but no endpoint example shows 204 — whether DELETE returns
    200-with-body or 204 is unresolved.
23. `README.md#L15` says non-POST args are url-encoded, yet bulk DELETE requires a **JSON body**
    (`multiple.md#L127-131`, `collections/methods.md#L282-286`).
24. Sharing 400/403 bodies omit `error` (`sharing.md#L73-99`) while other 400s include it.
25. S6 join returns `role` but no collection, so the client cannot confirm *which* collection it joined
    (`sharing.md#L232-238`).
26. MCP declares `rest/v2` (`mcp/README.md#L16`) with no v2 documentation for anything else, and the
    changelog stops at 1.0.4 — MCP is unversioned in `more/changelog.md#L3-7`.
27. `showcase.md#L8` states the mobile apps use a **private API** "almost equal" to the public one — the
    public docs are known-incomplete relative to real behaviour.
28. No idempotency keys, no ETag/`If-Match`/`If-None-Match` documented, despite `ETag` being in the CORS
    expose list (`README.md#L78`).
29. `GET /backup` is a **state-changing GET** (`backups.md#L41-52`), violating the verb table
    (`README.md#L21-24`).

---

## 9. Client-critical ambiguities → recommendations

`Must` = Boond cannot be compatible without deciding this.

| # | Ambiguity | Impact | Recommendation |
|---|---|---|---|
| 1 | `DELETE /raindrop/{id}` = "trash" **or** "destroy" depending on current location (`single.md#L118`) | a retry/queue replay destroys data | Implement as documented; make clients treat DELETE as non-retryable; guard replays server-side `[INFERRED]` |
| 2 | **No restore endpoint**; `PUT /raindrops/-99` and `/0` mutations undocumented/unsupported (`multiple.md#L15`) | Trash is write-only; no client can restore | Support `PUT /raindrop/{id}` with `collection:{"$id":N}` **and** `PUT /raindrops/-99` with `collection.$id`; keep `0` rejected for mutations |
| 3 | `page` base 0 per docs, never demonstrated (`multiple.md#L18`) | off-by-one skips/dupes in every list | Adopt 0-based `page`, `perpage` default 50; `page` absent ≡ `page=0` `[INFERRED]` |
| 4 | No total/`hasMore` in list envelope (`multiple.md#L44-48`) | infinite-scroll clients guess the end | Keep `{result,items}` exactly; guarantee `len(items) < perpage ⇒ end`; add no fields ("unsafe", `raindrops/README.md#L54-56`) |
| 5 | `error` is `string \| int \| absent` (§7.2) | typed decoding drops errors / panics | `Error any`; always `result:false` **except** `/import/url/parse`, which must mirror `result:true`+`error` |
| 6 | Rate-limit header renamed mid-doc (`README.md#L56` vs `#L65`); no 429 body, no `Retry-After` | clients silently lose quota info | Emit **both** `X-RateLimit-Remaining` and `RateLimit-Remaining`, plus `X-RateLimit-Limit`/`-Reset`; add a `{result:false,error:"rate_limit"}` body (additive) |
| 7 | OAuth host/path has 4 spellings (§3.1) | token exchange fails on the wrong host | Canonical `api.raindrop.io`; serve all 6 combos; 308 the rest |
| 8 | `expires` claims ms but is numerically seconds (`token.md#L113-114`) | refreshing 1000× late → 401 storm | Ignore `expires`; deadline from `expires_in` (1209599 s); still emit `expires` |
| 9 | Refresh **rotates** `refresh_token` (`token.md#L178`); no refresh-error body | lost refresh token ⇒ forced re-consent | Rotate and persist atomically; return `{"error":"invalid_grant"}` on failure `[INFERRED]` |
| 10 | Authorize has no `state`/`scope`/`response_type` (`token.md#L28-34`) | CSRF protection impossible per docs | Accept and echo `state`; treat `scope` as opaque |
| 11 | Two `PUT /collections` handlers distinguishable only by body key (`methods.md#L297` vs `#L319`) | router cannot dispatch | Dispatch on `sort` vs `expanded`; 400 if both/neither |
| 12 | Two `PUT /tags/{id}` handlers distinguishable only by `tags` length (`tags.md#L27` vs `#L61`) | rename vs merge ambiguity | `len(tags)==1 ⇒ rename`, `>1 ⇒ merge` |
| 13 | `nested` is a path param on PUT/DELETE (`multiple.md#L84-88`) but query on GET (`#L41`); default unstated | nested bulk delete silently no-ops | Read `nested` from query **and** body; default `false`; ignore it for `0`/`-99` |
| 14 | Mutations on `collectionId=0` unsupported (`multiple.md#L15`) | silent no-op or mass write | Return **400** (fail closed) with a clear `errorMessage` |
| 15 | `-99` means "list Trash" for GET and "permanent delete" for DELETE (`multiple.md#L15`,`#L112`) | accidental mass destruction | DELETE `/raindrops/-99` requires explicit `ids` or `search`; refuse an empty selector |
| 16 | Empty Trash at `/collection/-99` (singular) while lists use `/collections` (`methods.md#L374`) | 404 on the obvious plural | Serve both spellings |
| 17 | Featured covers omit `result` (`covers-icons.md#L54`) | strict envelope clients break | Emit `result:true` (superset) |
| 18 | `/filters` is flat, `/user/stats` puts `result` last with `meta` (`filters.md#L43-85`, `methods.md#L393-420`) | generic decoders fail | Special-case both; keep `meta` unique to `/user/stats` |
| 19 | `perpage` ≤50 globally but default 25 only for highlights (`multiple.md#L19` vs `highlights.md#L26`) | inconsistent page sizes | Clamp 50 everywhere; default 50 raindrops / 25 highlights |
| 20 | `cover` is `[]string` (collection) vs `string` (raindrop) (`collections/README.md#L70` vs `raindrops/README.md#L14`); `collaborators.$id` String vs `user.$id`/`parent.$id` Integer | type confusion in a shared model | Distinct types per entity; do not normalise id types |
| 21 | Highlight `_id` String 24-hex vs raindrop `_id` Integer (`highlights.md#L6` vs `raindrops/README.md#L11`); no highlight route of its own | mixed ids, no per-highlight delete | Separate id types; batch-array semantics only; empty `text` = delete (`highlights.md#L277`) |
| 22 | Backup list has no `format`/`status`/`size` (`backups.md#L12-21`); no zip despite export zip (`export.md#L13` vs `backups.md#L37`) | client must probe extensions | Probe `.html` then `.csv`; do not unify zip semantics |
| 23 | `GET /backup` mutates and emails (`backups.md#L50`) | proxies/prefetch fire it | Keep GET for compat; add a server-side one-shot guard `[INFERRED]` |
| 24 | Upload byte limit unstated; mime allow-list only for covers (`single.md#L192-196`, `#L205`) | cannot pre-validate or reject correctly | Pick and publish a limit; covers = png/gif/jpeg only; return `file_invalid`/`file_size_limit` verbatim |
| 25 | Cache 307 is PRO-only, no non-PRO status (`single.md#L273-285`) | unclear failure path | 307 iff `cache.status=="ready"`, else 404 `[INFERRED]` |
| 26 | No 401 documented on data routes but tokens expire in 14 days (§3) | clients miss mid-flight expiry | 401 `{result:false,error:"unauthorized"}` on every authed route `[INFERRED]` |
| 27 | `204` claimed but never used (`README.md#L31`) | clients differ on empty-body DELETE | Always 200 + `{result:true}`; never 204 |
| 28 | `GET /user/{name}` removed yet still documented (`changelog.md#L6` vs `authenticated.md#L65`) | dead route either way | Implement it (public projection); accept name **and** numeric id |
| 29 | Root collection order lives in `user.groups`, not `sort` (`nested-structure.md#L9`,`#L50-54`); `groups` writable only via `PUT /user` (`authenticated.md#L105-107`) | wrong sidebar order; reorder cannot round-trip | Serve/accept `{title,hidden,sort,collections[]}` verbatim; validate ids exist |
| 30 | `config` enums: `lang` "2 char" vs `ru_RU`, `font_color` allows `""`, `font_size` 0–9 (`user/README.md#L45-64`); bad config returns the **dot-path** as `error` (`authenticated.md#L166`) | over-strict validation rejects real profiles; unmappable errors | Accept `^[a-z]{2}(_[A-Z]{2})?$` for `lang`; emit `error:"config.<key>"` plus `errorMessage` |
| 31 | Batch DELETE takes `search` as **query** and `ids` as **body** (`multiple.md#L121-131`) | half the selector ignored → mass delete | Read both from both places; require ≥1 selector |
| 32 | `order` documented only on single create/update (`single.md#L39`,`#L87`) | reorder via batch impossible | Support `order` in batch PUT too (superset) `[INFERRED]` |
| 33 | `type` enum has 6 values; `filters.types` example shows 4 (`raindrops/README.md#L24` vs `filters.md#L67-83`) | enum mismatch on decode | 6-value enum is the contract; facets are sparse |
| 34 | Files force `domain:"raindrop.io"` (`raindrops/README.md#L16`) | host derived from `domain` breaks | Never derive the host when `file != nil` |
| 35 | CORS sample omits `Allow-Headers`/`Allow-Methods`/`Vary` (`README.md#L75-80`) | preflight fails for `Authorization` | Echo Origin, `Allow-Credentials:true`, `Allow-Headers: Authorization, Content-Type`, `Allow-Methods: GET,POST,PUT,DELETE,OPTIONS`, `Vary: Origin`, expose the documented 6 |
| 36 | `PUT /collection/{id}` accepts `parent.$id` with no cycle check (`methods.md#L199`) | collection reparented into its own subtree | Reject self/descendant reparent with 400 `error:"parent.$id"` `[INFERRED]` |
| 37 | Single delete cascades, bulk delete does not (`methods.md#L256` vs `#L280`) | two different "delete" semantics | Keep both, document the flag, never cascade silently in bulk |
| 38 | `modified` only on batch DELETE (`multiple.md#L138`); batch PUT returns blank (`#L100-105`) | no "N updated" reporting | Return `{result:true,modified:N}` for batch PUT too (superset) `[INFERRED]` |
| 39 | Error responses' `Content-Type` undocumented | proxies mangle | Always `application/json; charset=utf-8` except `/backup` generate (`text/plain`, `backups.md#L50`) |
| 40 | MCP on `rest/v2` with OAuth 2.1 and no schema docs (`mcp/README.md`) | scope creep | Out of scope for Boond v1; `/rest/v2/ai/mcp` → 501 `[INFERRED]` |

### 9.1 Go modelling notes `[INFERRED]`

- ids: raindrop/collection/user = `int64`; highlight = `string`; backup = `string`; `sharing._id` Integer vs
  `collaborators.$id` String — decode via `json.Number`.
- One envelope struct: `{Result bool; Item json.RawMessage; Items []json.RawMessage; Error any; ErrorMessage string}`
  plus per-route extensions (`count`, `modified`, `ids`, `emails`, `role`, `meta`, `user`).
- `Filters` is its own top-level struct, **not** an envelope; `/user/stats` is an envelope with `meta`.
- Never `DisallowUnknownFields` (§2.1).
- Timestamps RFC3339Nano in, 3-fractional-digit `Z` out (§0).

### 9.2 Confidence

| Claim class | Confidence | Why |
|---|---|---|
| Paths, methods, params, enums | high | directly tabulated |
| Request/response shapes | medium | many 200 examples blank (§8.2 #2,#3,#6,#7) |
| Status codes beyond 200 | low | only 5 routes document non-200 (§7.3) |
| `error` values | medium | examples only, never enumerated |
| Rate-limit header names | low | self-contradictory (§4) |
| Pagination defaults | low | undocumented |
| Search grammar | **none** | external link only (§8.2 #1) |
| Restore-from-trash | **none** | absent from snapshot |
| Upload byte limits | **none** | absent from snapshot |
| Field max lengths | partial | only raindrop `title`/`excerpt`/`note` and user `fullName` stated |
