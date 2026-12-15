# @thetessera/vue

Draw and edit [Tessera](https://github.com/thetessera/tessera) pages with your own Vue components. Every change in the editor passes the same checks as your server, and a page with problems is never drawn.

Tessera gives you the parts, not a finished screen: you lay them out and style them the way your app looks.

> [!WARNING]
> Early stage: the API may change before 1.0.

```sh
npm install @thetessera/vue @thetessera/core
```

## Draw a page

Tell Tessera which of your components draws each block type of the schema:

```vue
<script setup>
import { TesseraBlocks } from '@thetessera/vue'
import ProfileHeader from './ProfileHeader.vue'
import ProfileText from './ProfileText.vue'

defineProps({ page: Object })
const components = { header: ProfileHeader, text: ProfileText }
</script>

<template>
  <TesseraBlocks :blocks="page.root.slots.content" :components="components" />
</template>
```

Each component gets the block's props as its own props. Blocks inside a block arrive as Vue slots with the same names, so a `columns` block draws its children with `<slot name="left" />`.

`TesseraBlocks` does not check the page: draw only pages that were checked when they were saved.

Draw rich text props with `TesseraRichText`. It never uses `v-html`, so text from the page always stays text:

```vue
<TesseraRichText :value="body" />
```

## Edit a page

`useEditor` holds one editing session: the page, the selected block, undo and the live check. The other parts share it:

```vue
<script setup>
import { TesseraFields, TesseraOutline, TesseraPreview, useEditor } from '@thetessera/vue'

const editor = useEditor({ schema, page })
</script>

<template>
  <TesseraOutline :editor="editor" />          <!-- the blocks: select, move, add, remove -->
  <TesseraPreview :editor="editor" :components="components" />  <!-- click a block to select it -->
  <TesseraFields :editor="editor" />           <!-- a form for the selected block -->

  <button :disabled="!editor.canUndo.value" @click="editor.undo()">Undo</button>
  <button :disabled="!editor.valid.value" @click="save(editor.page.value)">Save</button>
</template>
```

The preview shows the last version of the page without problems, so a half-typed link never reaches the screen. `editor.issues` lists the problems of the current page.

Check the page again on your server before you store it: anyone can send your server a page without the editor. See [Check pages on your server](https://github.com/thetessera/tessera#check-pages-on-your-server).

## License

[MIT](https://github.com/thetessera/tessera/blob/main/LICENSE)
