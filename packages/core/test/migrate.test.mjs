// Runs against the build in dist/: run `npm run build` first (`npm test` does it).
// The same cases as core/migrate_test.go: one set of rules, two languages.

import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { test } from 'node:test'

import { SchemaError, createValidator } from '../dist/index.js'

const validator = await createValidator()

// Version 1 had "hero" (title, subtitle) and "ad"; version 2 renamed hero to header
// and title to name, dropped subtitle and ads; version 3 added a required "size".
const schema = {
  tessera: 1, name: 't', version: 3,
  root: { slots: { content: { allow: { header: {}, box: {} } } } },
  blocks: {
    header: { props: {
      name: { type: 'string', required: true },
      size: { type: 'enum', options: ['s', 'l'], required: true },
    } },
    box: { slots: { inner: { allow: { header: {} } } } },
  },
  migrations: [
    { from: 1, steps: [
      { op: 'renameBlock', block: 'hero', to: 'header' },
      { op: 'renameProp', block: 'header', from: 'title', to: 'name' },
      { op: 'removeProp', block: 'header', prop: 'subtitle' },
      { op: 'removeBlock', block: 'ad' },
    ] },
    { from: 2, steps: [{ op: 'setDefault', block: 'header', prop: 'size', value: 's' }] },
  ],
}

const pageV1 = { tessera: 1, schema: 't', schemaVersion: 1, root: { slots: { content: [
  { id: 'a1', type: 'hero', props: { title: 'Hi', subtitle: 'old' } },
  { id: 'a2', type: 'ad', props: { text: 'buy' } },
  { id: 'a3', type: 'box', slots: { inner: [
    { id: 'a4', type: 'hero', props: { title: 'Inside' } },
    { id: 'a5', type: 'ad' },
  ] } },
] } } }

test('an old page comes up to the current version and is valid', () => {
  const { page, issues } = validator.migrate(schema, pageV1)
  assert.deepEqual(issues, [])
  assert.equal(page.schemaVersion, 3)
  const [header, box] = page.root.slots.content
  assert.deepEqual(header, { id: 'a1', type: 'header', props: { name: 'Hi', size: 's' } })
  assert.deepEqual(box.slots.inner, [{ id: 'a4', type: 'header', props: { name: 'Inside', size: 's' } }])
})

test('a current page comes back as it is', async () => {
  const example = new URL('../../../examples/profile/', import.meta.url)
  const read = (name) => readFile(new URL(name, example), 'utf8')
  const page = await read('page.json')
  const result = validator.migrate(await read('schema.json'), page)
  assert.deepEqual(result, { page: JSON.parse(page), issues: [] })
})

test('a page of another schema cannot be migrated', () => {
  const { page, issues } = validator.migrate(schema, { ...pageV1, schema: 'other' })
  assert.equal(page, null)
  assert.deepEqual(issues.map((issue) => issue.code), ['schema_mismatch'])
})

test('a missing migration is reported', () => {
  const gap = { ...schema, migrations: schema.migrations.slice(1) }
  const { page, issues } = validator.migrate(gap, pageV1)
  assert.equal(page, null)
  assert.deepEqual(issues.map((issue) => issue.code), ['no_migration'])
})

test('a broken migration in the schema throws SchemaError', () => {
  const broken = { ...schema, migrations: [{ from: 1, steps: [{ op: 'explode', block: 'hero' }] }] }
  assert.throws(() => validator.migrate(broken, pageV1), SchemaError)
})
