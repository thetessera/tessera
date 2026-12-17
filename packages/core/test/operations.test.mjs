// Runs against the build in dist/: run `npm run build` first (`npm test` does it).

import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { test } from 'node:test'

import { OperationError, apply, createValidator, newId } from '../dist/index.js'

const example = new URL('../../../examples/profile/', import.meta.url)
const page = JSON.parse(await readFile(new URL('page.json', example), 'utf8'))
const schema = await readFile(new URL('schema.json', example), 'utf8')
const validator = await createValidator()
// The same cases run in Go (core/apply_test.go), so both languages change pages alike.
const cases = JSON.parse(await readFile(new URL('../../../core/testdata/operations.json', import.meta.url), 'utf8'))

const ids = (list) => list.map((block) => block.id)
const content = (page) => page.root.slots.content
const columns = (page) => content(page)[2]

test('insert puts a block at the position', () => {
  const block = { id: 'n3w0b10c', type: 'text', props: { body: [] } }
  const next = apply(page, { op: 'insert', to: { slot: 'content' }, index: 1, block })
  assert.deepEqual(ids(content(next)), ['k7f3m2q9', 'n3w0b10c', 'p2x8v5n1', 'c4d9t6w3'])
})

test('insert into a block slot', () => {
  const block = { id: 'n3w0b10c', type: 'links', props: { items: [] } }
  const next = apply(page, { op: 'insert', to: { parent: 'c4d9t6w3', slot: 'left' }, index: 1, block })
  assert.deepEqual(ids(columns(next).slots.left), ['h8j1r4z7', 'n3w0b10c'])
})

test('remove takes the block out with its children', () => {
  const next = apply(page, { op: 'remove', id: 'c4d9t6w3' })
  assert.deepEqual(ids(content(next)), ['k7f3m2q9', 'p2x8v5n1'])
})

test('move between slots', () => {
  const next = apply(page, { op: 'move', id: 's5g2y9b6', to: { parent: 'c4d9t6w3', slot: 'left' }, index: 0 })
  assert.deepEqual(ids(columns(next).slots.left), ['s5g2y9b6', 'h8j1r4z7'])
  assert.deepEqual(columns(next).slots.right, [])
})

test('move inside the same list counts after taking the block out', () => {
  const next = apply(page, { op: 'move', id: 'k7f3m2q9', to: { slot: 'content' }, index: 2 })
  assert.deepEqual(ids(content(next)), ['p2x8v5n1', 'c4d9t6w3', 'k7f3m2q9'])
})

test('update changes some props and removes undefined ones', () => {
  const next = apply(page, { op: 'update', id: 'k7f3m2q9', props: { name: 'Aruzhan B.', tagline: undefined } })
  assert.equal(content(next)[0].props.name, 'Aruzhan B.')
  assert.equal('tagline' in content(next)[0].props, false)
  assert.ok(content(next)[0].props.avatar)
})

test('the original page is not changed', () => {
  const before = structuredClone(page)
  apply(page, { op: 'remove', id: 'k7f3m2q9' })
  apply(page, { op: 'update', id: 'h8j1r4z7', props: { heading: 'Later' } })
  assert.deepEqual(page, before)
})

test('operations that do not fit the page throw OperationError', () => {
  const bad = [
    { op: 'remove', id: 'nope' },
    { op: 'insert', to: { slot: 'content' }, index: 9, block: { id: 'x', type: 'text' } },
    { op: 'insert', to: { slot: 'content' }, index: 0, block: { id: 'k7f3m2q9', type: 'text' } },
    { op: 'move', id: 'c4d9t6w3', to: { parent: 'c4d9t6w3', slot: 'left' }, index: 0 },
    { op: 'move', id: 'c4d9t6w3', to: { parent: 'h8j1r4z7', slot: 'left' }, index: 0 },
  ]
  for (const operation of bad) assert.throws(() => apply(page, operation), OperationError, JSON.stringify(operation))
})

test('the validator still decides what is allowed', () => {
  // A valid operation can make an invalid page: the header must stay first.
  const next = apply(page, { op: 'move', id: 'k7f3m2q9', to: { slot: 'content' }, index: 1 })
  assert.deepEqual(validator.validate(schema, next).map((issue) => issue.code), ['block_not_first'])
})

test('newId makes ids the validator accepts', () => {
  const block = { id: newId(), type: 'links', props: { items: [{ label: 'Site', href: 'https://example.com' }] } }
  assert.match(block.id, /^[a-z0-9]{8}$/)
  const next = apply(page, { op: 'insert', to: { slot: 'content' }, index: 1, block })
  assert.deepEqual(validator.validate(schema, next), [])
})

test('blockAt finds the block an issue points into', async () => {
  const { blockAt } = await import('../dist/index.js')
  assert.equal(blockAt(page, 'root.slots.content[2].slots.left[0].props.heading')?.id, 'h8j1r4z7')
  assert.equal(blockAt(page, 'root.slots.content[1].props.body[0]')?.id, 'p2x8v5n1')
  assert.equal(blockAt(page, 'root.slots.content'), undefined)
  assert.equal(blockAt(page, 'root.slots.content[9]'), undefined)
})

test('pathOf gives the path issues use for a block', async () => {
  const { pathOf } = await import('../dist/index.js')
  assert.equal(pathOf(page, 'h8j1r4z7'), 'root.slots.content[2].slots.left[0]')
  assert.equal(pathOf(page, 'k7f3m2q9'), 'root.slots.content[0]')
  assert.equal(pathOf(page, 'nope'), undefined)
})

for (const c of cases) {
  test(`shared: ${c.name}`, () => {
    if (c.expect.error) assert.throws(() => apply(c.page, c.operation), { name: 'OperationError', message: c.expect.error })
    else assert.deepEqual(apply(c.page, c.operation), c.expect.page)
  })
}
