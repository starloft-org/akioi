<template>
  <div ref="editorRef" class="code-editor"></div>
</template>

<script setup>
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { basicSetup } from 'codemirror'
import { indentWithTab } from '@codemirror/commands'
import { cpp } from '@codemirror/lang-cpp'
import { go } from '@codemirror/lang-go'
import { java } from '@codemirror/lang-java'
import { php } from '@codemirror/lang-php'
import { python } from '@codemirror/lang-python'
import { Compartment, EditorState } from '@codemirror/state'
import { EditorView, keymap } from '@codemirror/view'

const props = defineProps({
  modelValue: { type: String, default: '' },
  language: { type: String, default: 'cpp' },
  readonly: { type: Boolean, default: false }
})

const emit = defineEmits(['update:modelValue', 'submit'])

const editorRef = ref(null)
const readonlyCompartment = new Compartment()
const languageCompartment = new Compartment()
let view = null

// Tab 缩进、Shift-Tab 反缩进。basicSetup 的 defaultKeymap 只绑定了 Shift-Tab，
// Tab 默认会把焦点移出编辑器，必须显式加回 indentWithTab。
// 放在 basicSetup 之后，让它覆盖默认的空绑定。
const tabKeymap = keymap.of([indentWithTab])

// Ctrl+Enter 触发提交事件
const submitKeymap = keymap.of([
  {
    key: 'Ctrl-Enter',
    run: () => {
      emit('submit')
      return true
    }
  }
])

const readonlyExtensions = (readonly) => [
  EditorView.editable.of(!readonly),
  EditorState.readOnly.of(readonly)
]

// 按提交语言切换语法高亮；未登记的语言退化为纯文本，不做错误高亮
const languageExtension = (language) => {
  switch (language) {
    case 'c':
    case 'cpp':
      return cpp()
    case 'python':
      return python()
    case 'java':
      return java()
    case 'go':
      return go()
    case 'php':
      return php()
    default:
      return []
  }
}

onMounted(() => {
  view = new EditorView({
    state: EditorState.create({
      doc: props.modelValue || '',
      extensions: [
        basicSetup,
        tabKeymap,
        languageCompartment.of(languageExtension(props.language)),
        submitKeymap,
        readonlyCompartment.of(readonlyExtensions(props.readonly)),
        EditorView.updateListener.of((update) => {
          if (update.docChanged) {
            emit('update:modelValue', update.state.doc.toString())
          }
        })
      ]
    }),
    parent: editorRef.value
  })
})

onBeforeUnmount(() => {
  view?.destroy()
  view = null
})

// 外部改动时同步回编辑器，避免覆盖用户正在编辑的内容
watch(
  () => props.modelValue,
  (value) => {
    if (!view) {
      return
    }
    const current = view.state.doc.toString()
    if ((value || '') !== current) {
      view.dispatch({ changes: { from: 0, to: current.length, insert: value || '' } })
    }
  }
)

watch(
  () => props.readonly,
  (value) => {
    view?.dispatch({ effects: readonlyCompartment.reconfigure(readonlyExtensions(value)) })
  }
)

// 切换语言时重建高亮，不必重新挂载编辑器
watch(
  () => props.language,
  (value) => {
    view?.dispatch({ effects: languageCompartment.reconfigure(languageExtension(value)) })
  }
)
</script>
