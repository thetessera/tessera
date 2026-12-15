// The validator from core/ (Go, built for WebAssembly), wrapped for JavaScript.
//
//   const validator = await createValidator()
//   const issues = validator.validate(schema, page) // [] means the page is valid
//   const { page: current } = validator.migrate(schema, oldPage)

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
  // Loaded only here: apps that just draw or change pages never bundle the checks.
  const { startWasm } = await import('./wasm.js')
  const wasm = await startWasm()

  return {
    validate(schema, page) {
      const result = JSON.parse(wasm.validate(toJSON(schema), toJSON(page))) as { error?: string; issues: Issue[] }
      if (result.error) throw new SchemaError(result.error)
      return result.issues
    },
    migrate(schema, page) {
      const result = JSON.parse(wasm.migrate(toJSON(schema), toJSON(page))) as Migrated & { error?: string }
      if (result.error) throw new SchemaError(result.error)
      return { page: result.page, issues: result.issues }
    },
  }
}

function toJSON(value: string | object): string {
  return typeof value === 'string' ? value : JSON.stringify(value)
}
