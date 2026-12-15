// Types for wasm_exec.js, the TinyGo runtime the build copies into dist/.
// Loading it defines globalThis.Go.

interface GoRuntime {
  importObject: WebAssembly.Imports
  run(instance: WebAssembly.Instance): Promise<void>
}

declare global {
  var Go: new () => GoRuntime
  // Set by core/cmd/wasm/main.go when the Go program starts.
  var tesseraValidate: ((schema: string, page: string) => string) | undefined
  var tesseraMigrate: ((schema: string, page: string) => string) | undefined
}

export {}
