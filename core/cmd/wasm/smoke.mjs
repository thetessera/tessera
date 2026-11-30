// Checks the WebAssembly build from Node: the example page must be valid and
// every page in examples/profile/invalid must be rejected for its own reason.
// Run it with `make smoke` from the core directory.

import { readFile, readdir } from 'node:fs/promises'

const dist = new URL('../../dist/', import.meta.url)
const example = new URL('../../../examples/profile/', import.meta.url)

// What each invalid page must be rejected for.
const expected = {
  'duplicate-header': ['block_not_first', 'too_many_blocks'],
  'duplicate-id': ['duplicate_id'],
  'header-not-first': ['block_not_first'],
  'image-host-not-allowed': ['url_host_not_allowed'],
  'javascript-url': ['url_protocol_not_allowed'],
  'missing-required-prop': ['missing_prop'],
  'nested-columns': ['block_not_allowed'],
  'string-too-long': ['string_too_long'],
  'unknown-block': ['unknown_block'],
  'unknown-prop': ['unknown_prop'],
}

await import(new URL('wasm_exec.js', dist))
const go = new Go()
const bytes = await readFile(new URL('tessera.wasm', dist))
const { instance } = await WebAssembly.instantiate(bytes, go.importObject)
go.run(instance) // not awaited: the Go program keeps running to serve calls

const read = (name) => readFile(new URL(name, example), 'utf8')
const schema = await read('schema.json')
const codes = (page) => {
  const result = JSON.parse(tesseraValidate(schema, page))
  if (result.error) throw new Error(result.error)
  return result.issues.map((issue) => issue.code)
}

let failed = 0
const check = (name, got, want) => {
  const ok = JSON.stringify(got) === JSON.stringify(want)
  if (!ok) failed++
  console.log(`${ok ? 'ok  ' : 'FAIL'} ${name}${ok ? '' : `: got [${got}], want [${want}]`}`)
}

check('page.json', codes(await read('page.json')), [])

const files = (await readdir(new URL('invalid/', example))).sort()
for (const file of files) {
  const name = file.replace(/\.json$/, '')
  check(`invalid/${file}`, codes(await read(`invalid/${file}`)), expected[name] ?? ['<not listed in smoke.mjs>'])
}

const broken = JSON.parse(tesseraValidate('{"tessera":1}', '{}'))
check('broken schema', [typeof broken.error, broken.issues.length], ['string', 0])

console.log(`${(bytes.length / 1024).toFixed(0)} KB`)
process.exit(failed ? 1 : 0)
