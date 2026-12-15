// Browsers download tessera.wasm and compile it while it arrives.
// package.json "imports" picks this file everywhere except Node.

export async function instantiate(url: URL, imports: WebAssembly.Imports): Promise<WebAssembly.Instance> {
  return (await WebAssembly.instantiateStreaming(fetch(url), imports)).instance
}
