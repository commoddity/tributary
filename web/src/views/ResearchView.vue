<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'

import { Button } from '@/components/ui/button'
import { APIError } from '@/lib/api'
import { listResearch, type ResearchJobSummary } from '@/lib/research'

/**
 * Past research jobs, newest first.
 *
 * Research itself happens in the chat thread, where the plan and the report are
 * turns. This page is the index: it answers "what did I ask, and where is it
 * now", and opens the conversation a job belongs to. The old version of this
 * page was a plan editor; it was replaced because a checkpoint is a decision,
 * not a form, and the place to read one is the thread it belongs to.
 */
const router = useRouter()
const jobs = ref<ResearchJobSummary[]>([])
const loadError = ref('')
const loading = ref(true)

onMounted(() => {
  void load()
})

async function load() {
  loading.value = true
  try {
    jobs.value = await listResearch()
    loadError.value = ''
  } catch (err) {
    loadError.value = err instanceof APIError ? err.message : 'Could not load research jobs.'
  } finally {
    loading.value = false
  }
}

function stateLabel(state: string): string {
  switch (state) {
    case 'planning':
      return 'Writing a plan'
    case 'awaiting_review':
      return 'Waiting for you to read the plan'
    case 'harvesting':
      return 'Reading the corpus'
    case 'writing':
      return 'Writing the report'
    case 'reviewing':
      return 'Checking its own work'
    case 'done':
      return 'Finished'
    case 'failed':
      return 'Stopped with an error'
    case 'cancelled':
      return 'Cancelled'
    default:
      return state
  }
}

function open(job: ResearchJobSummary) {
  if (job.conversation_id) {
    void router.push({ path: '/', query: { conversation_id: job.conversation_id } })
    return
  }
  // A job with no thread predates research-in-chat, or was created through the
  // API. Its report is still readable through the export routes.
  void router.push({ path: '/', query: { research_job: job.id } })
}

function when(value: string): string {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) {
    return value
  }
  return date.toLocaleString()
}
</script>

<template>
  <div class="mx-auto flex w-full max-w-3xl flex-col gap-6 overflow-y-auto px-4 py-6">
    <header>
      <h1 class="font-display text-xl">Research</h1>
      <p class="text-muted-foreground mt-1 text-sm">
        Ask a research question from the chat composer, with
        <strong class="text-foreground">Research</strong> selected. You will see a plan to read before
        anything is retrieved, and the report arrives in the same thread.
      </p>
    </header>

    <section aria-labelledby="research-jobs">
      <h2 id="research-jobs" class="text-sm font-semibold">Your research</h2>
      <p v-if="loading" class="text-muted-foreground mt-2 text-sm" role="status">Loading…</p>
      <p v-else-if="loadError" class="text-destructive mt-2 text-sm" role="alert">{{ loadError }}</p>
      <p v-else-if="jobs.length === 0" class="text-muted-foreground mt-2 text-sm">
        No research yet. Open the chat and switch the composer to Research.
      </p>
      <ul v-else class="mt-2 divide-y">
        <li v-for="job in jobs" :key="job.id" class="flex items-start justify-between gap-4 py-3">
          <div class="min-w-0">
            <p class="truncate text-sm font-medium" :title="job.question">{{ job.question }}</p>
            <p class="text-muted-foreground mt-0.5 text-xs">
              {{ stateLabel(job.state) }} · {{ when(job.updated_at) }}
            </p>
          </div>
          <Button type="button" variant="outline" size="sm" @click="open(job)">Open</Button>
        </li>
      </ul>
    </section>
  </div>
</template>
