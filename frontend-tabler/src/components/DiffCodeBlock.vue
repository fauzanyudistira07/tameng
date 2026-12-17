<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(defineProps<{
  code?: string | null
  maxHeight?: string
  emptyText?: string
}>(), {
  code: '',
  maxHeight: '280px',
  emptyText: 'Tidak ada unified diff khusus untuk temuan ini.',
})

interface DiffLine {
  text: string
  kind: 'header-old' | 'header-new' | 'remove' | 'add' | 'context'
}

const parsedLines = computed<DiffLine[]>(() => {
  const raw = (props.code || '').replace(/\r\n/g, '\n')
  if (!raw.trim()) return []

  const out: DiffLine[] = []
  for (const line of raw.split('\n')) {
    const trimmed = line.trim()
    if (/^@@.*@@/.test(trimmed)) continue
    if (/^diff --git\s/.test(trimmed)) continue
    if (/^index\s+[0-9a-f]+\.\.[0-9a-f]+/i.test(trimmed)) continue

    if (/^---\s*/.test(trimmed)) {
      const label = trimmed.replace(/^---\s*/, '').trim()
      out.push({
        text: label && !/^a\//.test(label) ? `--- ${label}` : '--- SEBELUM (RENTAN)',
        kind: 'header-old',
      })
    } else if (/^\+\+\+\s*/.test(trimmed)) {
      const label = trimmed.replace(/^\+\+\+\s*/, '').trim()
      out.push({
        text: label && !/^b\//.test(label) ? `+++ ${label}` : '+++ SESUDAH (AMAN)',
        kind: 'header-new',
      })
    } else if (line.startsWith('-')) {
      out.push({ text: line, kind: 'remove' })
    } else if (line.startsWith('+')) {
      out.push({ text: line, kind: 'add' })
    } else {
      out.push({ text: line, kind: 'context' })
    }
  }
  return out
})

function lineStyle(kind: DiffLine['kind']) {
  switch (kind) {
    case 'header-old':
      return { color: '#fca5a5', backgroundColor: 'rgba(239, 68, 68, 0.14)', fontWeight: '600' }
    case 'header-new':
      return { color: '#6ee7b7', backgroundColor: 'rgba(16, 185, 129, 0.14)', fontWeight: '600' }
    case 'remove':
      return { color: '#fecaca', backgroundColor: 'rgba(239, 68, 68, 0.16)' }
    case 'add':
      return { color: '#a7f3d0', backgroundColor: 'rgba(16, 185, 129, 0.16)' }
    default:
      return { color: '#e2e8f0' }
  }
}
</script>

<template>
  <pre
    class="bg-dark text-light p-2 rounded font-monospace small mb-0 overflow-auto border border-secondary"
    :style="{ maxHeight, lineHeight: '1.5', whiteSpace: 'pre-wrap', wordBreak: 'break-word' }"
  ><template v-if="parsedLines.length > 0"><div
      v-for="(item, idx) in parsedLines"
      :key="idx"
      class="px-2 rounded-1"
      :style="lineStyle(item.kind)"
    >{{ item.text || ' ' }}</div></template><code v-else>{{ emptyText }}</code></pre>
</template>
