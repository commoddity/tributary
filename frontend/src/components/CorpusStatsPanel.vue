<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'

import { getCorpusStats, type CorpusStatsResponse } from '@/lib/api'
import { kindLabel } from '@/lib/kind-label'

const stats = ref<CorpusStatsResponse | null>(null)
const loading = ref(false)
const error = ref('')

async function load() {
  loading.value = true
  error.value = ''
  try {
    stats.value = await getCorpusStats()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Corpus statistics could not be loaded.'
  } finally {
    loading.value = false
  }
}

onMounted(load)

const kinds = computed(() => stats.value?.kinds ?? [])

function formatNumber(value: number | undefined): string {
  return value == null ? '—' : value.toLocaleString()
}

function formatBytes(bytes: number | undefined): string {
  if (bytes == null) return '—'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let value = bytes
  let unit = 0
  while (value >= 1024 && unit < units.length - 1) {
    value /= 1024
    unit++
  }
  const digits = unit === 0 ? 0 : 1
  return `${value.toFixed(digits)} ${units[unit]}`
}

function embeddedShare(value: CorpusStatsResponse | null): string {
  if (!value || value.chunks === 0) return '0%'
  return `${Math.round((value.embedded_chunks / value.chunks) * 100)}%`
}
</script>

<template>
  <div class="flex min-h-0 flex-col gap-4" data-testid="corpus-stats-panel">
    <p v-if="loading" class="text-muted-foreground text-sm" role="status" data-testid="corpus-stats-loading">
      Loading corpus stats…
    </p>
    <p v-else-if="error" class="text-destructive text-sm" role="alert" data-testid="corpus-stats-error">
      {{ error }}
    </p>
    <div v-else-if="stats" class="flex min-h-0 flex-col gap-4" data-testid="corpus-stats-body">
      <dl class="grid grid-cols-2 gap-3 text-sm">
        <div class="bg-muted/50 rounded-lg p-3">
          <dt class="text-muted-foreground text-xs">Documents</dt>
          <dd class="mt-1 text-lg font-medium tabular-nums" data-testid="corpus-stats-documents">
            {{ formatNumber(stats.documents) }}
          </dd>
        </div>
        <div class="bg-muted/50 rounded-lg p-3">
          <dt class="text-muted-foreground text-xs">Chunks</dt>
          <dd class="mt-1 text-lg font-medium tabular-nums" data-testid="corpus-stats-chunks">
            {{ formatNumber(stats.chunks) }}
          </dd>
        </div>
        <div class="bg-muted/50 rounded-lg p-3">
          <dt class="text-muted-foreground text-xs">Embedded chunks</dt>
          <dd class="mt-1 text-lg font-medium tabular-nums" data-testid="corpus-stats-embedded">
            {{ formatNumber(stats.embedded_chunks) }}
            <span class="text-muted-foreground text-xs font-normal">({{ embeddedShare(stats) }})</span>
          </dd>
        </div>
        <div class="bg-muted/50 rounded-lg p-3">
          <dt class="text-muted-foreground text-xs">Pending embedding</dt>
          <dd class="mt-1 text-lg font-medium tabular-nums" data-testid="corpus-stats-pending">
            {{ formatNumber(stats.pending_embedding) }}
          </dd>
        </div>
        <div class="bg-muted/50 col-span-2 rounded-lg p-3">
          <dt class="text-muted-foreground text-xs">Database size</dt>
          <dd class="mt-1 text-lg font-medium tabular-nums" data-testid="corpus-stats-size">
            {{ formatBytes(stats.database_size_bytes) }}
          </dd>
        </div>
      </dl>

      <div>
        <h3 class="text-sm font-medium">By kind</h3>
        <ul v-if="kinds.length" class="mt-2 space-y-1 text-sm" data-testid="corpus-stats-kinds">
          <li v-for="item in kinds" :key="item.kind" class="flex items-center justify-between gap-3">
            <span>{{ kindLabel(item.kind) }}</span>
            <span class="tabular-nums">{{ formatNumber(item.count) }}</span>
          </li>
        </ul>
        <p v-else class="text-muted-foreground mt-2 text-sm">No documents yet.</p>
      </div>

      <div v-if="stats.active_embedding" data-testid="corpus-stats-embedding">
        <h3 class="text-sm font-medium">Active embedding set</h3>
        <p class="text-muted-foreground mt-1 text-sm">
          {{ stats.active_embedding.model_id }} ·
          {{ stats.active_embedding.dimensions }} dims ·
          {{ stats.active_embedding.endpoint_label }}
        </p>
      </div>
      <p v-else class="text-muted-foreground text-sm" data-testid="corpus-stats-no-embedding">
        No active embedding set.
      </p>
    </div>
  </div>
</template>
