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

// 全角括号自动闭合：中文输入法在「中文标点」模式下输入的 （【｛“‘ 不会被
// closeBrackets 处理（它只认半角 ()[]{}''""），这里补一套。
// closeBrackets 对全角字符会返回 false，因此本处理紧随其后生效。
const fullWidthBrackets = EditorView.inputHandler.of((view, from, to, insert) => {
  if (view.state.readOnly || insert.length !== 1) {
    return false
  }
  const pairs = { '（': '）', '【': '】', '｛': '｝', '“': '”', '‘': '’' }
  const close = pairs[insert]
  if (!close) {
    return false
  }
  const sel = view.state.selection.main
  if (from !== sel.from || to !== sel.to) {
    return false
  }
  if (!sel.empty) {
    // 有选中内容：用括号把选中内容包起来
    view.dispatch({
      changes: { from: sel.from, to: sel.to, insert: insert + view.state.doc.sliceString(sel.from, sel.to) + close },
      selection: { anchor: sel.from + 1, head: sel.to + 1 },
      userEvent: 'input.type'
    })
    return true
  }
  const next = view.state.doc.sliceString(from, from + 1)
  // 光标后是行尾、空白或已有闭合括号时才补全，避免插到文本中间
  if (next !== '' && !/\s/.test(next) && !'）】｝”’'.includes(next)) {
    return false
  }
  view.dispatch({
    changes: { from, to, insert: insert + close },
    selection: { anchor: from + 1 },
    userEvent: 'input.type'
  })
  return true
})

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
        fullWidthBrackets,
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
