# AI, step 1: operations in Go — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The Go core can apply the operations `insert`, `remove`, `move`, `update` exactly like `packages/core/src/operations.ts`, proven by one set of test cases that both languages run.

**Architecture:** A new `core/apply.go` holds the operation types, reading an operation from JSON with the strict reader, and `Apply`. Shared cases live in `core/testdata/operations.json`; `core/apply_test.go` and `packages/core/test/operations.test.mjs` both run them. TS `apply` learns that `null` in `update` removes a prop.

**Tech Stack:** Go 1.27 (`encoding/json/jsontext` via `core/jsonread.go`), TinyGo 0.44 for `tinygo test`, TypeScript + `node --test`.

**Spec:** `docs/superpowers/specs/2026-12-17-ai-assistant-design.md` (section "The parts → Go → apply.go"; this plan is step 1 of "Order"). Steps 2–6 get their own plans.

**Who writes what** (maintainer's working mode): Task 3 (`Apply`) is written by the maintainer, step by step with explanations. Tasks 1, 2, 4 (test cases, plumbing, checks) are done by Claude.

## Global Constraints

- Go and TS give the same result and the same error text for every shared case.
- Error texts, copied from `operations.ts`: `block <id> already exists`, `no block <id>`, `block <id> cannot move inside itself`, `position <i> is outside 0..<len>`.
- `Apply` never changes the page passed in.
- A slot that does not exist yet is created by `insert`/`move` (root or block, also when the block has no `slots` at all).
- `move`'s index counts after the block is taken out.
- In `update`, a prop set to `null` (Go: `nil`) is removed. TS keeps treating `undefined` the same way.
- An operation only changes the page's shape; whether the result is allowed is the validator's job (no schema in `Apply`).
- No `regexp` in core (breaks TinyGo at start). `tinygo test ./...` must stay green.
- Commits: Conventional Commits, no Claude attribution lines.

## Review Focus

1. Changing a nested value after `Apply` (e.g. the `avatar` object of the result) must not change the original page — Go maps are shared by reference, unlike `structuredClone`. Pinned by `TestApplyDoesNotChangeTheInput` (Task 3).
2. Inserting into a block that has no `slots` field at all must create it, not panic on a nil map. Pinned by shared case `insert into a block without slots`.
3. Moving a block into its own child (not just itself) must fail. Pinned by shared case `move into own descendant`.
4. Index `-1` and index `len+1` must both fail with the position error, not panic on a slice bound. Pinned by shared cases `insert at -1`, `insert past the end`.
5. Removing every prop of a block: Go writes a page without `props`, TS keeps `props: {}`. Shared cases avoid that shape; the Go runner compares written pages, so a future case hitting it fails loudly in TS rather than silently passing. Noted, not fixed (out of scope).

---

### Task 1: Shared cases, TS runs them, `null` removes a prop in TS

**Files:**
- Create: `core/testdata/operations.json`
- Modify: `packages/core/src/operations.ts` (update: `null` removes; doc comment on the `update` variant)
- Modify: `packages/core/test/operations.test.mjs`

**Interfaces:**
- Produces: `core/testdata/operations.json` — an array of cases:

```json
{ "name": "insert at the start of a root slot",
  "page": { "tessera": 1, "schema": "t", "schemaVersion": 1, "root": { "slots": { "content": [ ... ] } } },
  "operation": { "op": "insert", "to": { "slot": "content" }, "index": 0, "block": { "id": "n1", "type": "text" } },
  "expect": { "page": { ...whole resulting page... } } }
```
  or `"expect": { "error": "no block nope" }`. Pages are small and inline (2–4 blocks, one nested slot), not the example profile.

- [ ] **Step 1: Write the cases.** At least these names (each its own case):
  `insert at the start of a root slot`, `insert at the end`, `insert into a block slot`, `insert into a new slot of a block`, `insert into a block without slots`, `insert a duplicate id` (error), `insert at -1` (error `position -1 is outside 0..N`), `insert past the end` (error), `remove a block with children`, `remove a missing block` (error), `move between slots`, `move inside the same list counts after taking out`, `move into itself` (error), `move into own descendant` (error), `move a missing block` (error), `update changes and adds props`, `update with null removes a prop`, `update a missing block` (error).

- [ ] **Step 2: Add the runner and the null test to `operations.test.mjs`**

```js
const cases = JSON.parse(await readFile(new URL('../../../core/testdata/operations.json', import.meta.url), 'utf8'))
for (const c of cases) {
  test(`shared: ${c.name}`, () => {
    if (c.expect.error) assert.throws(() => apply(c.page, c.operation), { name: 'OperationError', message: c.expect.error })
    else assert.deepEqual(apply(c.page, c.operation), c.expect.page)
  })
}
```

- [ ] **Step 3: Run, expect only `shared: update with null removes a prop` to fail**

Run: `npm test -w packages/core`
Expected: one failure, `tagline: null` still present.

- [ ] **Step 4: In `apply`'s `update` branch remove the prop when the value is `undefined` or `null`;** change the comment to "A prop set to null or undefined is removed."

- [ ] **Step 5: Run, expect all green**

Run: `npm test -w packages/core`
Expected: PASS, every `shared:` test included.

- [ ] **Step 6: Commit**

```bash
git add core/testdata/operations.json packages/core/src/operations.ts packages/core/test/operations.test.mjs
git commit -m "test(core): share the operation cases between Go and TypeScript"
```
(The `null` change rides in this commit's body: "update now also removes props set to null, since JSON has no undefined.")

### Task 2: Operation types, reading them, Go runner

**Files:**
- Create: `core/apply.go` (types, `readOperation`, `Apply` stub)
- Create: `core/apply_test.go`

**Interfaces:**
- Produces (Go, package `core`):

```go
type SlotRef struct {
	Parent string // "" means the page root
	Slot   string
}

type Operation struct {
	Op    string         // "insert", "remove", "move", "update"
	ID    string         // remove, move, update
	To    SlotRef        // insert, move
	Index int            // insert, move
	Block *Node          // insert
	Props map[string]any // update; a nil value removes the prop
}

// OperationError: the operation does not fit the page.
type OperationError struct{ Message string }
func (e *OperationError) Error() string

// Apply returns a new page with the operation applied; p is not changed.
func Apply(p *Page, op Operation) (*Page, error)

func readOperation(r *reader) (Operation, error) // unexported; step 2 (Answer) reuses it
```

- `readOperation` uses the strict reader: unknown field → error; `op` other than the four → error `unknown operation "<op>"`; fields required per op (`insert`: to, index, block; `remove`: id; `move`: id, to, index; `update`: id, props) → error `<op> needs <field>`. `to` reads `parent` (optional) and `slot` (required). `block` with `readNode`, `props` with `readMap(r, (*reader).value)` (keeps `null` as a `nil` entry).
- `Apply` stub returns `nil, &OperationError{"not implemented"}` so the runner compiles and fails.

- [ ] **Step 1: Write `apply_test.go`**
  - `TestSharedOperationCases`: reads `testdata/operations.json` (split into cases by reading the array with `reader`, each case's `page`/`operation`/`expect` with `readPage`/`readOperation`), one `t.Run(name)` each. Success case: `writePage(got)` equals `writePage(expected)`. Error case: `errors.As` to `*OperationError` and `Message` equals `expect.error`.
  - `TestReadOperationRejects`: table of JSON → wanted error substring: `{"op":"drop","id":"a"}` → `unknown operation "drop"`; `{"op":"remove"}` → `remove needs id`; `{"op":"insert","to":{"slot":"c"},"index":0}` → `insert needs block`; `{"op":"remove","id":"a","extra":1}` → unknown field error.

- [ ] **Step 2: Write types, `readOperation`, stub `Apply` in `apply.go`**

- [ ] **Step 3: Run**

Run: `go test ./ -run 'TestReadOperationRejects|TestSharedOperationCases'` (in `core/`)
Expected: `TestReadOperationRejects` PASS; every `TestSharedOperationCases/...` FAIL with `not implemented`.

- [ ] **Step 4: Commit**

```bash
git add core/apply.go core/apply_test.go
git commit -m "test(core): run the shared operation cases in Go"
```

### Task 3: `Apply` (written by the maintainer)

**Files:**
- Modify: `core/apply.go`
- Modify: `core/apply_test.go` (one more test)

**Interfaces:**
- Consumes: types and stub from Task 2; `Page`, `Node` from `page.go`.
- Produces: working `Apply(p *Page, op Operation) (*Page, error)`.

- [ ] **Step 1: Add `TestApplyDoesNotChangeTheInput`:** parse `../examples/profile/page.json`; `before := writePage(p)`; apply an `update` of `k7f3m2q9` that sets `name`, then on the **result** change `avatar`'s `alt` in its props map by hand; `writePage(p)` must still equal `before`. Also apply `remove` of `c4d9t6w3` and check `p` again.

- [ ] **Step 2: Run, expect it to fail** (stub). `go test ./ -run TestApply`

- [ ] **Step 3: Write `Apply`.** Pieces, same as TS: a deep copy of the page (`cloneNode`, `cloneValue` for `map[string]any` / `[]any`), `find(from Node, id) (list *[]Node, index int, ok bool)` searching every slot at every depth, `slotList(root *Node, ref SlotRef)` creating a missing slot (and a nil `Slots` map), `insertAt` with the bounds check, then the four cases. `move` checks "inside itself" after taking the block out: `to.Parent == block.ID` or `find(block, to.Parent)` succeeds.

- [ ] **Step 4: Run everything**

Run: `go test ./...` (in `core/`)
Expected: PASS, every `TestSharedOperationCases/...` included.

- [ ] **Step 5: Commit**

```bash
git add core/apply.go core/apply_test.go
git commit -m "feat(core): apply operations to pages in Go"
```

### Task 4: Checks the CI runs

**Files:** none new, unless a check fails.

- [ ] **Step 1:** `test -z "$(gofmt -l .)" && go vet ./...` in `core/` — no output.
- [ ] **Step 2:** `tinygo test ./...` in `core/` — PASS (no `regexp`, nothing TinyGo lacks).
- [ ] **Step 3:** `make smoke` in `core/` — PASS; note `ls -l dist/tessera.wasm` (unchanged from 552953 bytes is expected: `cmd/wasm` does not call `Apply` yet, so TinyGo drops it).
- [ ] **Step 4:** `npm test` at the repo root — PASS.
- [ ] **Step 5:** Pull request only when the maintainer asks: title `feat(core): apply operations to pages in Go`.
