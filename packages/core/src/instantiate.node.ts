// Node reads tessera.wasm from disk: its fetch cannot open file: URLs.
// package.json "imports" picks this file in Node, so browser bundles never see node:fs.

import { readFile } from 'node:fs/promises'

export async function instantiate(url: URL, imports: WebAssembly.Imports): Promise<WebAssembly.Instance> {
  return (await WebAssembly.instantiate(await readFile(url), imports)).instance
}
