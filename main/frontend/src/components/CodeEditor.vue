<template>
  <div class="code-editor" :class="{ 'is-resizing': resizing }">
    <div ref="editorRef" class="code-editor__body" :style="{ height: `${height}px` }"></div>
    <div v-if="!readonly" class="code-editor__resize" title="拖动调整编辑器高度" @mousedown.prevent="startResize"></div>
    <div class="code-editor__foot">
      <span class="code-editor__lang">{{ languageLabel }}</span>
      <span v-if="!readonly" class="code-editor__hint">Ctrl+Enter 提交 · Tab 缩进 · Ctrl+Space 补全</span>
    </div>
  </div>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { basicSetup } from 'codemirror'
import { indentWithTab } from '@codemirror/commands'
import { autocompletion, completeFromList, snippetCompletion } from '@codemirror/autocomplete'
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
  readonly: { type: Boolean, default: false },
  minHeight: { type: Number, default: 160 },
  maxHeight: { type: Number, default: 800 }
})

const emit = defineEmits(['update:modelValue', 'submit'])

const editorRef = ref(null)
const height = ref(380)
const resizing = ref(false)
const readonlyCompartment = new Compartment()
const languageCompartment = new Compartment()
const completionCompartment = new Compartment()
let view = null

// 语言显示名，与 format.js 的 LANGUAGES 保持一致
const LANGUAGE_LABELS = { cpp: 'C++', c: 'C', python: 'Python 3', java: 'Java', go: 'Go', php: 'PHP' }
const languageLabel = computed(() => LANGUAGE_LABELS[props.language] || props.language)

// ---- 主题：等宽字体 + 品牌色跟随（选中、光标、匹配括号、激活行）----
const akioiTheme = EditorView.theme({
  '&': { backgroundColor: '#fff', color: 'var(--akioi-text)' },
  '.cm-content': {
    fontFamily: 'ui-monospace, "SF Mono", "Cascadia Code", "JetBrains Mono", Consolas, "Courier New", monospace',
    caretColor: 'var(--akioi-primary)'
  },
  '.cm-cursor, .cm-dropCursor': { borderLeftColor: 'var(--akioi-primary)' },
  '.cm-selectionBackground, .cm-content ::selection': {
    backgroundColor: 'color-mix(in srgb, var(--akioi-primary) 22%, white)'
  },
  '.cm-activeLine': { backgroundColor: 'color-mix(in srgb, var(--akioi-primary) 5%, white)' },
  '.cm-activeLineGutter': { backgroundColor: 'color-mix(in srgb, var(--akioi-primary) 8%, white)' },
  '.cm-gutters': {
    backgroundColor: '#fafbfc',
    color: 'var(--akioi-text-weak)',
    border: 'none'
  },
  '.cm-matchingBracket': {
    backgroundColor: 'color-mix(in srgb, var(--akioi-primary) 16%, white)',
    outline: '1px solid color-mix(in srgb, var(--akioi-primary) 45%, white)'
  },
  '.cm-nonmatchingBracket': { backgroundColor: '#ff6b6b30' },
  '&.cm-focused': { outline: 'none' }
})

// ---- 快捷键：Tab 缩进 / Shift-Tab 反缩进 ----
// basicSetup 的 defaultKeymap 只绑定了 Shift-Tab，Tab 默认会把焦点移出编辑器。
const tabKeymap = keymap.of([indentWithTab])

// ---- Ctrl+Enter 提交 ----
const submitKeymap = keymap.of([
  {
    key: 'Ctrl-Enter',
    run: () => {
      emit('submit')
      return true
    }
  }
])

// ---- 全角括号自动闭合（中文标点模式）----
const fullWidthBrackets = EditorView.inputHandler.of((view, from, to, insert) => {
  if (view.state.readOnly || insert.length !== 1) {
    return false
  }
  const openPairs = { '（': '）', '【': '】', '｛': '｝', '“': '”', '‘': '’' }
  const closePairs = { '）': true, '】': true, '｝': true, '”': true, '’': true }
  const sel = view.state.selection.main
  if (from !== sel.from || to !== sel.to) {
    return false
  }
  // 输入闭合括号且后面正好是同一个闭合括号：跳过（type-over）
  if (closePairs[insert] && sel.empty) {
    if (view.state.doc.sliceString(from, from + 1) === insert) {
      view.dispatch({ selection: { anchor: from + 1 }, scrollIntoView: true })
      return true
    }
    return false
  }
  const close = openPairs[insert]
  if (!close) {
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

// ---- 代码补全：关键字 + 常见函数（函数补全后自动带上 ()）----
const kw = (word) => ({ label: word, type: 'keyword' })
const fn = (word) => snippetCompletion(word + '(${})', { label: word, type: 'function', detail: 'function' })

const CPP_KEYWORDS = ['auto', 'break', 'case', 'char', 'const', 'continue', 'default', 'do', 'double', 'else', 'enum', 'extern', 'float', 'for', 'goto', 'if', 'inline', 'int', 'long', 'register', 'return', 'short', 'signed', 'sizeof', 'static', 'struct', 'switch', 'typedef', 'union', 'unsigned', 'void', 'volatile', 'while', 'class', 'namespace', 'template', 'public', 'private', 'protected', 'virtual', 'new', 'delete', 'bool', 'true', 'false', 'nullptr', 'using', 'try', 'catch', 'throw', 'this']
const CPP_FUNCTIONS = ['printf', 'scanf', 'cin', 'cout', 'endl', 'getline', 'sort', 'min', 'max', 'abs', 'sqrt', 'pow', 'memset', 'memcpy', 'strlen', 'strcmp', 'main']

const PYTHON_KEYWORDS = ['and', 'as', 'assert', 'break', 'class', 'continue', 'def', 'del', 'elif', 'else', 'except', 'finally', 'for', 'from', 'global', 'if', 'import', 'in', 'is', 'lambda', 'nonlocal', 'not', 'or', 'pass', 'raise', 'return', 'try', 'while', 'with', 'yield', 'None', 'True', 'False']
const PYTHON_FUNCTIONS = ['print', 'input', 'len', 'range', 'int', 'str', 'float', 'list', 'dict', 'set', 'tuple', 'map', 'filter', 'sorted', 'min', 'max', 'sum', 'abs', 'enumerate', 'zip', 'open']

const JAVA_KEYWORDS = ['abstract', 'assert', 'boolean', 'break', 'byte', 'case', 'catch', 'char', 'class', 'const', 'continue', 'default', 'do', 'double', 'else', 'enum', 'extends', 'final', 'finally', 'float', 'for', 'goto', 'if', 'implements', 'import', 'instanceof', 'int', 'interface', 'long', 'native', 'new', 'package', 'private', 'protected', 'public', 'return', 'short', 'static', 'strictfp', 'super', 'switch', 'synchronized', 'this', 'throw', 'throws', 'transient', 'try', 'void', 'volatile', 'while', 'true', 'false', 'null']
const JAVA_FUNCTIONS = ['main', 'println', 'print', 'nextInt', 'nextLong', 'nextLine', 'Scanner', 'length', 'charAt', 'substring', 'split']

const GO_KEYWORDS = ['break', 'case', 'chan', 'const', 'continue', 'default', 'defer', 'else', 'fallthrough', 'for', 'func', 'go', 'goto', 'if', 'import', 'interface', 'map', 'package', 'range', 'return', 'select', 'struct', 'switch', 'type', 'var']
const GO_FUNCTIONS = ['main', 'Println', 'Printf', 'Scan', 'Scanf', 'len', 'cap', 'make', 'append', 'copy', 'new']

const PHP_KEYWORDS = ['abstract', 'and', 'array', 'as', 'break', 'callable', 'case', 'catch', 'class', 'clone', 'const', 'continue', 'declare', 'default', 'do', 'echo', 'else', 'elseif', 'empty', 'endfor', 'endforeach', 'endif', 'endswitch', 'endwhile', 'extends', 'final', 'finally', 'fn', 'for', 'foreach', 'function', 'global', 'goto', 'if', 'implements', 'include', 'include_once', 'instanceof', 'insteadof', 'interface', 'isset', 'list', 'namespace', 'new', 'or', 'print', 'private', 'protected', 'public', 'require', 'require_once', 'return', 'static', 'switch', 'throw', 'trait', 'try', 'unset', 'use', 'var', 'while', 'xor', 'yield']
const PHP_FUNCTIONS = ['echo', 'print', 'strlen', 'count', 'in_array', 'array_map', 'implode', 'explode', 'trim', 'fgets']

function completionSourceFor(language) {
  let keywords, functions
  switch (language) {
    case 'c':
    case 'cpp':
      keywords = CPP_KEYWORDS
      functions = CPP_FUNCTIONS
      break
    case 'python':
      keywords = PYTHON_KEYWORDS
      functions = PYTHON_FUNCTIONS
      break
    case 'java':
      keywords = JAVA_KEYWORDS
      functions = JAVA_FUNCTIONS
      break
    case 'go':
      keywords = GO_KEYWORDS
      functions = GO_FUNCTIONS
      break
    case 'php':
      keywords = PHP_KEYWORDS
      functions = PHP_FUNCTIONS
      break
    default:
      return autocompletion()
  }
  return autocompletion({
    override: [completeFromList([...keywords.map(kw), ...functions.map(fn)])]
  })
}

const readonlyExtensions = (readonly) => [
  EditorView.editable.of(!readonly),
  EditorState.readOnly.of(readonly)
]

// 按提交语言切换语法高亮；未登记的语言退化为纯文本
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

// ---- 拖拽调整高度 ----
const startResize = (event) => {
  resizing.value = true
  const startY = event.clientY
  const startH = height.value
  const onMove = (ev) => {
    height.value = Math.min(props.maxHeight, Math.max(props.minHeight, startH + (ev.clientY - startY)))
  }
  const onUp = () => {
    resizing.value = false
    document.removeEventListener('mousemove', onMove)
    document.removeEventListener('mouseup', onUp)
    document.body.style.cursor = ''
    document.body.style.userSelect = ''
  }
  document.addEventListener('mousemove', onMove)
  document.addEventListener('mouseup', onUp)
  document.body.style.cursor = 'ns-resize'
  document.body.style.userSelect = 'none'
}

onMounted(() => {
  view = new EditorView({
    state: EditorState.create({
      doc: props.modelValue || '',
      extensions: [
        basicSetup,
        akioiTheme,
        tabKeymap,
        fullWidthBrackets,
        languageCompartment.of(languageExtension(props.language)),
        completionCompartment.of(completionSourceFor(props.language)),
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

// 切换语言时重建高亮与补全，不必重新挂载编辑器
watch(
  () => props.language,
  (value) => {
    view?.dispatch({ effects: languageCompartment.reconfigure(languageExtension(value)) })
    view?.dispatch({ effects: completionCompartment.reconfigure(completionSourceFor(value)) })
  }
)
</script>
