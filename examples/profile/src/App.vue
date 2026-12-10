<script setup>
import { createValidator } from '@tessera/core'
import { TesseraBlocks, TesseraFields, TesseraOutline, useEditor } from '@tessera/vue'
import { computed, ref, shallowRef, watch } from 'vue'

import schema from '../schema.json'
import validPage from '../page.json'
import ProfileColumns from './blocks/ProfileColumns.vue'
import ProfileHeader from './blocks/ProfileHeader.vue'
import ProfileLinks from './blocks/ProfileLinks.vue'
import ProfileText from './blocks/ProfileText.vue'

// Which of our components draws each block type of the schema.
const components = { header: ProfileHeader, text: ProfileText, links: ProfileLinks, columns: ProfileColumns }

const broken = import.meta.glob('../invalid/*.json', { eager: true, import: 'default' })
const pageFile = (name) => broken[`../invalid/${name}.json`]

// The pages to try, in words a visitor understands.
const examples = [
  { id: 'edit', title: 'Edit a profile', edit: true },
  { id: 'valid', title: 'A valid profile', page: validPage },
  ...[
    ['javascript-url', 'A link that runs code'],
    ['image-host-not-allowed', 'An avatar from another site'],
    ['string-too-long', 'A name that is too long'],
    ['missing-required-prop', 'A header without a name'],
    ['header-not-first', 'A header that is not first'],
    ['duplicate-header', 'Two headers'],
    ['duplicate-id', 'Two blocks with the same id'],
    ['nested-columns', 'Columns inside columns'],
    ['unknown-block', 'A block the schema does not know'],
    ['unknown-prop', 'A field the schema does not know'],
  ].map(([id, title]) => ({ id, title, page: pageFile(id) })),
]

// The address keeps the chosen page: /#javascript-url opens that example.
const fromHash = () => examples.find((example) => `#${example.id}` === location.hash) ?? examples[1]
// shallowRef: the page is only read, so Vue does not need to watch inside it.
const selected = shallowRef(fromHash())
watch(selected, (example) => history.replaceState(null, '', `#${example.id}`))
const validator = shallowRef()
const loadError = ref('')

createValidator()
  .then((loaded) => (validator.value = loaded))
  .catch((error) => (loadError.value = error.message))

// Every page is checked before it is drawn, the way a server checks it before saving.
const issues = computed(() =>
  selected.value.edit ? [] : (validator.value?.validate(schema, selected.value.page) ?? []),
)

// One editing session shared by the outline, the fields and the preview.
// The preview shows editor.lastValid: a page with problems is never drawn,
// even while you are still fixing it.
const editor = useEditor({ schema, page: validPage })
const savedAt = ref('')
const save = () => (savedAt.value = new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' }))
const status = computed(() => {
  if (editor.loadError.value) return `The validator did not load: ${editor.loadError.value}`
  const count = editor.issues.value.length
  return count === 0 ? 'No problems' : count === 1 ? '1 problem' : `${count} problems`
})
</script>

<template>
  <div class="layout">
    <aside class="panel">
      <img class="wordmark" src="/tessera-wordmark.svg" alt="Tessera" width="132" />
      <p class="intro">
        Pick a page. Tessera checks it against the profile schema and draws it only if nothing is wrong.
      </p>
      <ul class="examples">
        <li v-for="example in examples" :key="example.id">
          <button
            type="button"
            :aria-pressed="example === selected"
            :class="{ selected: example === selected }"
            @click="selected = example"
          >
            {{ example.title }}
          </button>
        </li>
      </ul>
    </aside>

    <main class="stage">
      <p v-if="loadError" class="status">The validator did not load: {{ loadError }}</p>
      <p v-else-if="!validator" class="status">Loading the validator…</p>

      <div v-else-if="selected.edit" class="editing">
        <div class="toolbar">
          <button type="button" class="tool" :disabled="!editor.canUndo.value" @click="editor.undo()">Undo</button>
          <span class="toolbar-status" role="status">{{ status }}</span>
          <span v-if="savedAt" class="saved">Saved at {{ savedAt }}</span>
          <button type="button" class="tool primary" :disabled="!editor.valid.value" @click="save">Save</button>
        </div>
        <TesseraOutline class="pane" :editor="editor" />
        <article class="sheet">
          <TesseraBlocks
            v-if="editor.lastValid.value"
            :blocks="editor.lastValid.value.root.slots.content"
            :components="components"
          />
        </article>
        <TesseraFields class="pane" :editor="editor" />
      </div>

      <article v-else-if="issues.length === 0" class="sheet">
        <TesseraBlocks :blocks="selected.page.root.slots.content" :components="components" />
      </article>

      <section v-else class="rejected" aria-live="polite">
        <h2>This page was not drawn</h2>
        <p>
          {{ issues.length === 1 ? 'One problem' : `${issues.length} problems` }} found. A server
          would refuse to save it, so nobody would ever see it.
        </p>
        <ol>
          <li v-for="issue in issues" :key="issue.path + issue.code">
            <p class="message">{{ issue.message }}</p>
            <code>{{ issue.path }}</code>
          </li>
        </ol>
      </section>
    </main>
  </div>
</template>
