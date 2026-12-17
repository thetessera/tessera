# AI assistant: design

Status: draft, 2026-12-17.

## Intent

People who edit their own page (the first case: a profile page at the
maintainer's company, backend in Laravel) can ask AI to do the work:

- **Generate**: on an empty page, describe yourself, get a whole page.
- **Block action**: select a block, ask for a change ("make it shorter",
  "add a link to my GitHub"), get that block changed.

Tessera's promise is that one set of rules guards every page, whoever
wrote it. AI is one more writer: whatever it answers goes through the same
validator as a person's edits, an import or a forged request. The AI
feature must not weaken that promise, and must not cost the host money
it did not agree to spend.

## Goals

- AI answers in the language the editor and undo already speak: the
  operations `insert`, `remove`, `move`, `update` (today in
  `packages/core/src/operations.ts`). The person sees what will change and
  accepts it as one undo step.
- **The host's key.** The request to the model goes from the host's
  server with the host's key. The browser never sees a key.
- **One logic everywhere.** Building the prompt from the schema, reading
  the model's answer, applying it and checking it are written once in Go
  (`core/`) and reach every server the way validation already does: Node
  through WebAssembly, Laravel and any other language through the
  `tessera` command.
- **No provider lock-in.** Tessera never calls a model. The host passes a
  function that sends a prompt and returns text; the demo uses Claude.
- Tests and the demo work without a key, on recorded answers.

## Non-goals

- A chat panel; streaming answers; images.
- The person's own key (BYOK). Possible later: the same Go core, only the
  request leaves from the browser.
- Built-in clients for providers.
- Rate limiting and billing inside Tessera: the host decides, through
  callbacks.

## Anti-goals (a failure even if it works)

- The host's endpoint can be used as a free general-purpose AI: anyone
  sending their own prompt through it on the host's key.
- Any AI result reaching the page without the validator, or reaching the
  saved page without the server's check on save.
- A block action that quietly changes other blocks.
- A provider SDK or a key becoming a dependency of `@thetessera/core`.

## Approaches considered

1. **TypeScript first.** A new `@thetessera/ai` package builds the prompt
   and reads the answer; Laravel later gets a PHP copy. Fastest to a demo,
   but two copies of the logic drift apart, and the company's Laravel
   backend waits for the copy.
2. **Go core, thin wrappers (chosen).** Prompt, answer reading, operations
   and checks in Go; wrappers in Node and Laravel only authorize, call the
   model with the key and pass text in and out. More Go work now
   (operations must be ported to Go), but one logic for every backend, the
   same way as validation. Chosen by the maintainer: "we are not in a
   hurry", and Laravel is the first real backend.
3. **A plain proxy.** The browser builds the prompt, the server only adds
   the key. Rejected: this is exactly the free-AI anti-goal.

## How it works

```
browser (Vue)                  host server (Node or Laravel)                 model
-------------                  -----------------------------                 -----
request ------------------->   authorize(person)
{kind, instruction,            prompt = core.Prompt(schema, page, request)
 page, selected?}              text   = callModel(prompt)      ------------>  (host's key)
                               result = core.Answer(schema, page, request, text)
                               issues? one more try, with the issues in the prompt
                               onUsage(person, usage)
<--------------------------   {operations, issues}
preview what changes
accept -> one undo step
save ---------------------->   validate on save (exists today)
```

### The request (browser to server)

```
{ "kind": "generate" | "block",
  "instruction": "text the person typed",
  "page": { ...the page as it is in the editor... },
  "block": "id of the selected block"        // only for kind "block"
}
```

The schema is **never** sent by the browser: the server uses its own
schema, so a request cannot widen what is allowed. The server limits the
instruction length (default 1000 characters) and the page size (the same
16 MiB cap the command already has, or the host's own).

### Scope: what the AI may touch

Checked in Go after reading the answer, before validation. An operation
out of scope fails the attempt with code `out_of_scope`.

- `generate`: the page must have no blocks in any root slot, or the
  request is refused (`page_not_empty`). Only `insert` is allowed.
- `block`: every operation must target the selected block or a block
  inside it: `update` of it or a descendant; `insert`, `remove`, `move`
  only within its slots. Its own removal or move is out of scope.

### The prompt

`core.Prompt(schema, page, request)` returns `{system, user}` text:

- **system**: what Tessera is in one paragraph; the schema written out as
  a compact description (every block: label, description, props with type,
  required, limits; every slot: what it allows, min/max/position; page
  limits); the answer format; the scope rules for this kind of request.
- **user**: the current page as JSON (for `block`, also which block is
  selected) and the instruction, clearly marked as the person's words.

The instruction and the page are untrusted text. They can only steer the
model within the answer format, the scope and the schema, which are
enforced in code, not by the prompt.

### The answer

The model answers JSON only:

```
{ "operations": [ { "op": "insert", "to": {"slot": "content"}, "index": 0,
                    "block": {"id": "new1", "type": "header", "props": {...}} } ],
  "note": "optional short sentence for the person" }
```

`core.Answer(schema, page, request, text)`:

1. Finds the JSON object in the text (tolerates a code fence around it).
2. Reads it with the strict reader (`jsonread.go`).
3. **New ids**: the model may name new blocks anything; every id it
   introduces is replaced with a fresh random id (same alphabet and length
   as `newId` in TS), consistently in every operation that refers to it.
4. Checks scope.
5. Applies the operations in order with the Go port of `apply`.
6. Validates the result against the schema and keeps only the issues the
   operations **introduced**: an issue counts when the starting page did
   not have it (same path and code). An unfinished page, say an empty
   required field in another block, does not make every request fail.
   *(Builder's call; the save on the server still needs the whole page valid.)*

It returns `{operations, issues, note}`, where `operations` carry the real
ids. Empty `issues` means the change adds no problems. When the answer is
not JSON, an operation does not fit the page, or the result has issues,
the wrapper tries again once (configurable, default 2 attempts in all),
adding the issues to the prompt. After the last attempt the issues go to
the browser and nothing is applied.

### The browser

The editor applies the operations with the existing TS `apply` to the page
as it is **now**. If the person changed the page while waiting and an
operation no longer fits (`OperationError`), the editor says so and offers
to ask again. Otherwise it shows a preview: the page with the change, and
a list of what changes (added, removed, moved, changed fields). Accept
puts all operations into one undo step; dismiss changes nothing.

## The parts

### Go (`core/`)

- `apply.go`: operations in Go, the same behaviour and errors as
  `operations.ts`. **Removing a prop in JSON**: JSON has no `undefined`,
  so in `update` a prop set to `null` is removed. TS `apply` learns the
  same (keeping `undefined` working), so `null` is never a stored prop
  value. *(Builder's call: matches the strict reader, where null already
  means "no value".)* A shared set of test cases (JSON files) is run by both
  the Go and the TS tests, so the two cannot drift.
- `assist.go`: `Prompt`, `Answer`, scope, id replacement.
- `cmd/wasm`: two more globals, `tesseraPrompt` and `tesseraAnswer`, in
  the same `tessera.wasm` the browser loads (decided by the maintainer:
  simpler, and a later BYOK mode needs them in the browser anyway).
  Measure the size after step 2; if it grows noticeably, split a
  server-only build behind `#instantiate`, invisible to package users.
- `cmd/tessera`: `tessera ai prompt --schema s.json` and
  `tessera ai answer --schema s.json`, reading the request (and the model's
  text) as JSON on standard input, answering JSON. Same exit codes as today.

### `@thetessera/core` (JS)

`validator.prompt(schema, request)` and `validator.answer(schema, request, text)`
through the wasm, next to `validate` and `migrate`. Nothing about
providers or keys.

### `@thetessera/ai` (new package, Node and any JS server)

```ts
const assistant = createPageAssistant({
  schema,
  callModel: async ({ system, user }) => ({ text, usage }), // the host's key lives here
  authorize: async (context) => boolean,                    // who may use AI, how often
  onUsage: async (context, usage) => {},                    // the host's accounting
  maxAttempts: 2,
  maxInstructionLength: 1000,
})
const response = await assistant.handle(requestBody, context) // plain object in, plain object out
```

Framework-agnostic: no HTTP server inside. The host mounts `handle` on its
own route (Express, a Nuxt handler, a Vite middleware).

`handle` never throws for a person's mistake. It answers one of two shapes,
the same in Node and Laravel *(builder's call)*:

```
{ "ok": true,  "operations": [...], "issues": [...], "note": "..." }   // AI answered; issues = it could not make a clean change
{ "ok": false, "error": { "code": "...", "message": "..." } }          // refused before or around the model
```

Codes: `not_allowed` (authorize said no), `instruction_too_long`,
`page_not_empty`, `no_block` (selected block not on the page),
`bad_request`, `model_failed` (callModel threw; the cause goes to the
host's logs, not to the browser). The host picks the HTTP status; the
README suggests 403 / 400 / 502.

### `@thetessera/vue`

- The editor gains a way to apply a list of operations as one undo step.
- `TesseraAssistant`: a text field and a button. On an empty page it
  generates; with a block selected it acts on that block. Shows the
  preview and accept/dismiss. It takes `send(request) => Promise<response>`
  from the host, so Tessera knows no URLs. No styles, like every other part.

### Laravel (`laravel/`, last phase)

`Tessera::assistant()->handle($request, callModel: fn (...) => ...)`, using
`tessera ai prompt` and `tessera ai answer`. Same request and response
shape as Node. Who may use AI is left to Laravel's own tools (middleware,
gates, rate limiter), not an `authorize` option; `onUsage`, `maxAttempts`
and the instruction limit mirror Node. *(Builder's call.)*

### Demo (`examples/profile/`)

A Vite middleware (dev server only, no separate server) at `/api/assist`
using `createPageAssistant`. With `ANTHROPIC_API_KEY` set it calls Claude;
without it, it answers from recorded answers in the example folder, so
the demo and CI cost nothing.

## Order

1. Operations in Go + shared test cases with TS.
2. `Prompt` and `Answer` in Go, with tests on recorded model answers.
3. wasm globals and `@thetessera/core` methods; `tessera ai` commands.
4. `@thetessera/ai` with `createPageAssistant`.
5. Vue: one-step apply, `TesseraAssistant`, demo with the middleware.
6. Laravel wrapper.

Each step is its own pull request.

## Left to the builder

- The exact wording of the prompt and how the schema is written out in it.
- How the JSON object is found in the model's text.
- The preview's layout in the demo.
- Which Claude model the demo uses (a current one; see the Claude docs).
- Names of the new error codes beyond `out_of_scope` and `page_not_empty`.
