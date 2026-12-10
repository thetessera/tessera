// The shape of schema JSON, the same as in core/schema.go.

export interface Schema {
  tessera: 1
  name: string
  version: number
  limits?: { maxBlocks?: number; maxDepth?: number }
  root: { slots: Record<string, SlotDef> }
  blocks: Record<string, BlockDef>
}

/** One block type: what the editor calls it, its props and its slots for child blocks. */
export interface BlockDef {
  label?: string
  description?: string
  props?: Record<string, PropDef>
  slots?: Record<string, SlotDef>
}

/** A place for child blocks and which block types may go there. */
export interface SlotDef {
  min?: number
  max?: number
  allow: Record<string, AllowRule>
}

export interface AllowRule {
  min?: number
  max?: number
  position?: 'first'
}

/** One field of a block. Which constraints apply depends on type. */
export interface PropDef {
  type: 'string' | 'richtext' | 'url' | 'enum' | 'object' | 'list'
  label?: string
  required?: boolean
  maxLength?: number
  protocols?: string[]
  hosts?: string[]
  options?: string[]
  default?: string
  fields?: Record<string, PropDef>
  of?: PropDef
  minItems?: number
  maxItems?: number
  nodes?: string[]
  marks?: string[]
  links?: { protocols: string[] }
}
