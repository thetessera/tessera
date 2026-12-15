// The validator from core/ (Go, built for WebAssembly), wrapped for JavaScript.
//
//   const validator = await createValidator()
//   const issues = validator.validate(schema, page) // [] means the page is valid
//   const { page: current } = validator.migrate(schema, oldPage)

// Defines globalThis.Go: the runtime that starts a Go program built for WebAssembly.
// The build copies it from TinyGo next to this file.
import './wasm_exec.js'

import type { Page } from './page.js'

export { blockAt, pathOf, type Block, type Page, type Paragraph, type RichText, type TextRun } from './page.js'
export type { AllowRule, BlockDef, Migration, MigrationStep, PropDef, Schema, SlotDef } from './schema.js'
export { OperationError, apply, newId, type Operation, type SlotRef } from './operations.js'

/** One problem the validator found in a page. */
export interface Issue {
  /** Where the problem is: "root.slots.content[1].props.href". */
  path: string
  /** What the problem is, for programs: "url_protocol_not_allowed". */
  code: string
  /** What the problem is, for people. */
  message: string
}

export interface Validator {
  /**
   * Checks a page against a schema and returns every problem found.
   * An empty list means the page is valid. Both arguments may be JSON text or parsed JSON.
   * Throws SchemaError if the schema itself is broken.
   */
  validate(schema: string | object, page: string | object): Issue[]

  /**
   * Brings a page made for an older version of the schema up to its current version,
   * then checks it. A page already at the current version comes back as it is.
   * When the page cannot be migrated, page is null and issues say why
   * ("schema_mismatch", "no_migration"). Throws SchemaError if the schema is broken.
   */
  migrate(schema: string | object, page: string | object): Migrated
}

export interface Migrated {
  page: Page | null
  /** Problems of the migrated page; empty means it is valid. */
  issues: Issue[]
}

/** The schema is broken: a mistake of the developer who wrote it, not of the page. */
export class SchemaError extends Error {
  override name = 'SchemaError'
}

let ready: Promise<Validator> | undefined

/**
 * Loads the validator. The first call downloads and starts tessera.wasm;
 * later calls return the same validator.
 */
export function createValidator(): Promise<Validator> {
  ready ??= start().catch((error: unknown) => {
    ready = undefined // let the next call try again
    throw error
  })
  return ready
}

async function start(): Promise<Validator> {
  const go = new Go()
  const instance = await instantiate(new URL('./tessera.wasm', import.meta.url), go.importObject)
  void go.run(instance) // not awaited: the Go program keeps running to answer calls

  const call = globalThis.tesseraValidate
  const callMigrate = globalThis.tesseraMigrate
  if (!call || !callMigrate) throw new Error('tessera.wasm started but did not register its functions')
  delete globalThis.tesseraValidate // keep them private to this module
  delete globalThis.tesseraMigrate

  return {
    validate(schema, page) {
      const result = JSON.parse(call(toJSON(schema), toJSON(page))) as { error?: string; issues: Issue[] }
      if (result.error) throw new SchemaError(result.error)
      return result.issues
    },
    migrate(schema, page) {
      const result = JSON.parse(callMigrate(toJSON(schema), toJSON(page))) as Migrated & { error?: string }
      if (result.error) throw new SchemaError(result.error)
      return { page: result.page, issues: result.issues }
    },
  }
}

function toJSON(value: string | object): string {
  return typeof value === 'string' ? value : JSON.stringify(value)
}

// Browsers download the file; Node reads it from disk.
async function instantiate(url: URL, imports: WebAssembly.Imports): Promise<WebAssembly.Instance> {
  if (url.protocol === 'file:') {
    const { readFile } = await import('node:fs/promises')
    return (await WebAssembly.instantiate(await readFile(url), imports)).instance
  }
  return (await WebAssembly.instantiateStreaming(fetch(url), imports)).instance
}
