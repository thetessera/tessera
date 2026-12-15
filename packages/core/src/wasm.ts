// Starts tessera.wasm and hands over the functions it registers.
// createValidator loads this module with import(), so an app that never checks
// pages bundles neither the Go runtime nor tessera.wasm.

// Defines globalThis.Go: the runtime that starts a Go program built for WebAssembly.
// The build copies it from TinyGo next to this file.
import './wasm_exec.js'
import { instantiate } from '#instantiate'

/** The functions core/cmd/wasm/main.go registers: JSON text in, JSON text out. */
export interface WasmFunctions {
  validate(schema: string, page: string): string
  migrate(schema: string, page: string): string
}

export async function startWasm(): Promise<WasmFunctions> {
  const go = new Go()
  const instance = await instantiate(new URL('./tessera.wasm', import.meta.url), go.importObject)
  void go.run(instance) // not awaited: the Go program keeps running to answer calls

  const validate = globalThis.tesseraValidate
  const migrate = globalThis.tesseraMigrate
  if (!validate || !migrate) throw new Error('tessera.wasm started but did not register its functions')
  delete globalThis.tesseraValidate // keep them private to this module
  delete globalThis.tesseraMigrate
  return { validate, migrate }
}
