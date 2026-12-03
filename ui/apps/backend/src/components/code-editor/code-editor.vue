<script lang="ts" setup>
import { nextTick, onMounted, onUnmounted, ref, watch } from 'vue';

import { usePreferences } from '@vben/preferences';

import { defaultKeymap } from '@codemirror/commands';
import { json } from '@codemirror/lang-json';
import { Compartment, EditorState } from '@codemirror/state';
import { oneDark } from '@codemirror/theme-one-dark';
import {
  EditorView,
  keymap,
  lineNumbers,
  placeholder as placeholderExt,
} from '@codemirror/view';

const props = defineProps<{
  modelValue?: string;
  placeholder?: string;
}>();

const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void;
}>();

const { isDark } = usePreferences();
const editorRef = ref<HTMLDivElement>();
const themeCompartment = new Compartment();
let view: EditorView | null = null;

const lightTheme = EditorView.theme(
  {
    '&': {
      backgroundColor: '#ffffff',
      color: '#1d2129',
    },
    '.cm-gutters': {
      backgroundColor: '#f7f8fa',
      color: '#5c6878',
      borderRight: '1px solid #e5e7eb',
    },
    '.cm-activeLineGutter': {
      backgroundColor: '#f2f3f5',
      color: '#1d2129',
    },
    '.cm-activeLine': {
      backgroundColor: 'rgba(22, 93, 255, 0.04)',
    },
    '.cm-cursor': {
      borderLeftColor: '#165dff',
    },
  },
  { dark: false },
);

function getThemeExtension() {
  return isDark.value ? oneDark : lightTheme;
}

function createEditor() {
  if (!editorRef.value) return;

  const extensions = [
    lineNumbers(),
    json(),
    themeCompartment.of(getThemeExtension()),
    // Deliberately omit indentWithTab so Tab moves keyboard focus cleanly (no focus trap).
    keymap.of([...defaultKeymap]),
    EditorView.updateListener.of((update) => {
      if (update.docChanged) {
        emit('update:modelValue', update.state.doc.toString());
      }
    }),
    EditorView.theme({
      '&': {
        fontSize: '13px',
        height: '180px',
      },
      '.cm-content': {
        fontFamily: 'var(--font-mono)',
      },
    }),
  ];

  if (props.placeholder) {
    extensions.push(placeholderExt(props.placeholder));
  }

  const startState = EditorState.create({
    doc: props.modelValue || '',
    extensions,
  });

  view = new EditorView({
    state: startState,
    parent: editorRef.value,
  });
}

watch(isDark, () => {
  if (view) {
    view.dispatch({
      effects: themeCompartment.reconfigure(getThemeExtension()),
    });
  }
});

watch(
  () => props.modelValue,
  (newValue) => {
    if (view && newValue !== view.state.doc.toString()) {
      view.dispatch({
        changes: { from: 0, to: view.state.doc.length, insert: newValue || '' },
      });
    }
  },
);

onMounted(() => {
  void nextTick(() => {
    createEditor();
  });
});

onUnmounted(() => {
  view?.destroy();
  view = null;
});
</script>

<template>
  <div ref="editorRef" class="code-editor-wrapper"></div>
</template>

<style scoped>
.code-editor-wrapper {
  display: flex;
  flex-direction: column;
  width: 100%;
  height: 180px;
  min-height: 180px;
  overflow: hidden;
  border: 1px solid hsl(var(--border));
  border-radius: 6px;
  transition: border-color 0.2s, box-shadow 0.2s;
}

.code-editor-wrapper:focus-within {
  border-color: hsl(var(--primary));
  box-shadow: 0 0 0 2px hsl(var(--primary) / 0.25);
}

.code-editor-wrapper :deep(.cm-editor) {
  width: 100% !important;
  height: 100% !important;
  border-radius: 6px;
}

.code-editor-wrapper :deep(.cm-focused) {
  outline: none;
}

.code-editor-wrapper :deep(.cm-scroller) {
  min-height: 180px;
}
</style>
