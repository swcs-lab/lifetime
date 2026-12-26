<script setup lang="ts">
import { json } from '@codemirror/lang-json'
import { yaml } from '@codemirror/lang-yaml'
import { Compartment, EditorState } from '@codemirror/state'
import { oneDark } from '@codemirror/theme-one-dark'
import { EditorView, basicSetup } from 'codemirror'
import { Check, Copy } from 'lucide-vue-next'
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useThemeStore } from '@/stores/themeStore'

interface Props {
  modelValue: string
  language?: 'json' | 'yaml' | 'shell'
  readonly?: boolean
  maxHeight?: string
}

const props = withDefaults(defineProps<Props>(), {
  language: 'shell',
  readonly: true,
  maxHeight: '320px',
})

const themeStore = useThemeStore()
const host = ref<HTMLElement | null>(null)
const copied = ref(false)

let view: EditorView | null = null
const themeCompartment = new Compartment()
const langCompartment = new Compartment()

function resolveLanguageExtension() {
  if (props.language === 'json') return json()
  if (props.language === 'yaml') return yaml()
  return []
}

function resolveThemeExtension() {
  return themeStore.isDark ? oneDark : []
}

onMounted(() => {
  if (!host.value) return
  view = new EditorView({
    state: EditorState.create({
      doc: props.modelValue,
      extensions: [
        basicSetup,
        EditorState.readOnly.of(props.readonly),
        EditorView.editable.of(!props.readonly),
        EditorView.lineWrapping,
        langCompartment.of(resolveLanguageExtension()),
        themeCompartment.of(resolveThemeExtension()),
        EditorView.theme({
          '&': {
            fontSize: '12px',
            maxHeight: props.maxHeight,
          },
          '.cm-scroller': {
            overflow: 'auto',
            fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
          },
        }),
      ],
    }),
    parent: host.value,
  })
})

watch(
  () => props.modelValue,
  (nextVal) => {
    if (!view) return
    const current = view.state.doc.toString()
    if (current !== nextVal) {
      view.dispatch({
        changes: { from: 0, to: current.length, insert: nextVal },
      })
    }
  },
)

watch(
  () => themeStore.isDark,
  () => {
    if (!view) return
    view.dispatch({
      effects: themeCompartment.reconfigure(resolveThemeExtension()),
    })
  },
)

watch(
  () => props.language,
  () => {
    if (!view) return
    view.dispatch({
      effects: langCompartment.reconfigure(resolveLanguageExtension()),
    })
  },
)

onBeforeUnmount(() => {
  view?.destroy()
  view = null
})

async function copyCode() {
  try {
    await navigator.clipboard.writeText(props.modelValue)
    copied.value = true
    window.setTimeout(() => {
      copied.value = false
    }, 1800)
  } catch {
    // ignore clipboard failure
  }
}
</script>

<template>
  <div
    class="relative rounded-lg border border-[#e5e5e5] dark:border-[#243044] overflow-hidden bg-white dark:bg-[#282c34]"
  >
    <button
      type="button"
      class="absolute top-2 right-2 z-10 inline-flex items-center gap-1 px-2 py-1 rounded-md border border-[#e5e5e5] dark:border-[#334155] bg-white/90 dark:bg-[#131a26]/90 text-[11px] font-medium text-[#131a26] dark:text-white hover:bg-[#f1f4f8] dark:hover:bg-[#1e293b] cursor-pointer shadow-sm"
      @click="copyCode"
    >
      <Check v-if="copied" class="w-3 h-3 text-[#10b981]" />
      <Copy v-else class="w-3 h-3" />
      <span>{{ copied ? 'Copied' : 'Copy' }}</span>
    </button>
    <div ref="host" class="w-full" />
  </div>
</template>
