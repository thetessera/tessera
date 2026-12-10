// The shape of page JSON, the same as in core/page.go.
// These types describe a page that passed validation; they do not check anything themselves.

export interface Page {
  tessera: 1
  /** Name of the schema the page follows: "profile". */
  schema: string
  schemaVersion: number
  root: { slots: Record<string, Block[]> }
}

/** One block of a page. Called Node in core/page.go. */
export interface Block {
  /** Stable id: stays the same when the block moves or changes. */
  id: string
  /** Block type from the schema: "header". */
  type: string
  props?: Record<string, unknown>
  /** Named lists of child blocks, for blocks such as columns. */
  slots?: Record<string, Block[]>
}

/** Formatted text, stored as structure, never as HTML. See core/richtext.go. */
export type RichText = Paragraph[]

export interface Paragraph {
  type: 'paragraph'
  children: TextRun[]
}

/** A piece of text with optional marks ("bold", "italic") and an optional link. */
export interface TextRun {
  text: string
  marks?: string[]
  href?: string
}
