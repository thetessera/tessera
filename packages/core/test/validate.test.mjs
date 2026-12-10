// Runs against the build in dist/: run `npm run build` first (`npm test` does it).

import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { test } from 'node:test'

import { SchemaError, createValidator } from '../dist/index.js'

const example = new URL('../../../examples/profile/', import.meta.url)
const read = (name) => readFile(new URL(name, example), 'utf8')

const validator = await createValidator()
const schema = await read('schema.json')

test('the example page is valid', async () => {
  assert.deepEqual(validator.validate(schema, await read('page.json')), [])
})

test('a javascript: link is rejected', async () => {
  const issues = validator.validate(schema, await read('invalid/javascript-url.json'))
  assert.deepEqual(issues.map((issue) => issue.code), ['url_protocol_not_allowed'])
  assert.equal(issues[0].path, 'root.slots.content[1].props.items[0].href')
})

test('parsed JSON works the same as JSON text', async () => {
  const page = JSON.parse(await read('invalid/javascript-url.json'))
  assert.deepEqual(validator.validate(JSON.parse(schema), page)[0].code, 'url_protocol_not_allowed')
})

test('a broken schema throws SchemaError', () => {
  assert.throws(() => validator.validate('{"tessera":1}', '{}'), SchemaError)
})

test('the validator is loaded once', async () => {
  assert.equal(await createValidator(), validator)
})
