<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'

import { Button } from '@/components/ui/button'
import ResearchReportView from '@/components/ResearchReportView.vue'
import { APIError } from '@/lib/api'
import {
  approveResearch,
  cancelResearch,
  createResearch,
  getReport,
  getResearch,
  listMethods,
  listResearch,
  moveSubQuestion,
  planIssues,
  savePlan,
  RELATIONS,
  type ResearchJob,
  type ResearchJobSummary,
  type ResearchPlan,
  type ResearchReport,
} from '@/lib/research'

const question = ref('')
const method = ref('')
const methods = ref<string[]>([])
const jobs = ref<ResearchJobSummary[]>([])
const job = ref<ResearchJob | null>(null)
const plan = ref<ResearchPlan | null>(null)
const version = ref('')
const report = ref<ResearchReport | null>(null)
const busy = ref(false)
const alert = ref('')
const loadError = ref('')
const pollTimer = ref<number | null>(null)

const issues = computed(() => (plan.value ? planIssues(plan.value, methods.value) : []))
const canEdit = computed(() => job.value?.state === 'awaiting_review')

onMounted(() => {
  void (async () => {
    await loadMethods()
    await loadJobs()
  })()
})

async function loadMethods() {
  try {
    methods.value = await listMethods()
  } catch {
    methods.value = []
  }
}

async function loadJobs() {
  try {
    jobs.value = await listResearch()
    loadError.value = ''
  } catch (err) {
    loadError.value = err instanceof APIError ? err.message : 'Could not load research jobs.'
  }
}

function stopPoll() {
  if (pollTimer.value !== null) {
    window.clearInterval(pollTimer.value)
    pollTimer.value = null
  }
}

// The checkpoint polls while a job is planning. Progress streams arrive in a
// later step; polling is the whole wait state here.
function poll(id: string) {
  stopPoll()
  pollTimer.value = window.setInterval(() => {
    void (async () => {
      try {
        const next = await getResearch(id)
        open(next)
        if (next.state !== 'planning') {
          stopPoll()
        }
      } catch {
        stopPoll()
      }
    })()
  }, 2000)
}

function open(next: ResearchJob) {
  job.value = next
  plan.value = structuredClone(next.plan)
  version.value = next.plan?.version ?? ''
  report.value = null
  if (next.state === 'done' || next.state === 'reviewing' || next.state === 'writing') {
    void loadReport(next.id)
  }
}

async function loadReport(id: string) {
  try {
    report.value = await getReport(id)
  } catch {
    report.value = null
  }
}

async function onAsk() {
  const q = question.value.trim()
  if (q === '') {
    alert.value = 'Enter a research question.'
    return
  }
  busy.value = true
  alert.value = ''
  stopPoll()
  try {
    const created = await createResearch(q, method.value)
    open(created)
    if (created.state === 'planning') {
      poll(created.id)
    }
    await loadJobs()
  } catch (err) {
    alert.value = err instanceof APIError ? err.message : 'Research request failed.'
  } finally {
    busy.value = false
  }
}

async function onOpen(id: string) {
  stopPoll()
  alert.value = ''
  try {
    const next = await getResearch(id)
    open(next)
    if (next.state === 'planning') {
      poll(id)
    }
  } catch (err) {
    alert.value = err instanceof APIError ? err.message : 'Could not open that job.'
  }
}

function move(index: number, delta: number) {
  if (!plan.value) {
    return
  }
  plan.value.sub_questions = moveSubQuestion(plan.value.sub_questions, index, index + delta)
}

function addSubQuestion() {
  if (!plan.value) {
    return
  }
  plan.value.sub_questions.push({
    id: `q${plan.value.sub_questions.length + 1}-${Date.now()}`,
    text: '',
    queries: [''],
  })
}

function removeSubQuestion(index: number) {
  plan.value?.sub_questions.splice(index, 1)
}

async function onSave() {
  if (!job.value || !plan.value) {
    return
  }
  busy.value = true
  alert.value = ''
  try {
    const saved = await savePlan(job.value.id, version.value, plan.value)
    open(saved)
    alert.value = 'Plan saved.'
  } catch (err) {
    alert.value = err instanceof APIError ? err.message : 'Could not save the plan.'
  } finally {
    busy.value = false
  }
}

async function onApprove() {
  if (!job.value) {
    return
  }
  busy.value = true
  alert.value = ''
  try {
    const next = await approveResearch(job.value.id)
    open(next)
    await loadJobs()
  } catch (err) {
    alert.value = err instanceof APIError ? err.message : 'Could not approve the plan.'
  } finally {
    busy.value = false
  }
}

async function onCancel() {
  if (!job.value) {
    return
  }
  busy.value = true
  alert.value = ''
  try {
    const next = await cancelResearch(job.value.id)
    open(next)
    await loadJobs()
  } catch (err) {
    alert.value = err instanceof APIError ? err.message : 'Could not cancel the job.'
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div class="mx-auto flex w-full max-w-5xl flex-col gap-6 overflow-y-auto px-4 py-6">
    <section aria-labelledby="research-ask">
      <h1 id="research-ask" class="font-display text-xl">Research</h1>
      <p class="text-muted-foreground mt-1 text-sm">
        Ask a substantial question. You will see a plan to review before anything is read.
      </p>
      <form class="mt-4 flex flex-col gap-2" @submit.prevent="onAsk">
        <label class="text-sm font-medium" for="research-question">Question</label>
        <textarea
          id="research-question"
          v-model="question"
          class="border-input min-h-24 rounded-md border bg-transparent px-3 py-2 text-sm"
          placeholder="How did the concept change between the early and the later formulation?"
        />
        <div class="flex flex-wrap items-center gap-3">
          <label class="text-sm" for="research-method">Method</label>
          <select id="research-method" v-model="method" class="border-input rounded-md border bg-transparent px-2 py-1 text-sm">
            <option value="">Default</option>
            <option v-for="name in methods" :key="name" :value="name">{{ name }}</option>
          </select>
          <Button type="submit" :disabled="busy">Draft a plan</Button>
        </div>
      </form>
      <p v-if="alert" class="text-destructive mt-3 text-sm" role="alert">{{ alert }}</p>
    </section>

    <section v-if="loadError" class="text-destructive text-sm" role="alert">{{ loadError }}</section>

    <section aria-labelledby="research-jobs">
      <h2 id="research-jobs" class="font-display text-lg">Your jobs</h2>
      <p v-if="jobs.length === 0" class="text-muted-foreground mt-2 text-sm">No research jobs yet.</p>
      <ul v-else class="mt-2 divide-y">
        <li v-for="item in jobs" :key="item.id" class="flex items-center justify-between gap-3 py-2">
          <div class="min-w-0">
            <p class="truncate text-sm font-medium">{{ item.question }}</p>
            <p class="text-muted-foreground text-xs">{{ item.state }} · {{ item.method }} · {{ item.updated_at }}</p>
          </div>
          <Button type="button" variant="outline" size="sm" @click="onOpen(item.id)">Open</Button>
        </li>
      </ul>
    </section>

    <section v-if="job && plan" aria-labelledby="research-plan">
      <h2 id="research-plan" class="font-display text-lg">Plan</h2>
      <p class="text-muted-foreground mt-1 text-sm" data-testid="research-state">State: {{ job.state }}</p>
      <p v-if="job.state === 'planning'" class="text-muted-foreground mt-1 text-sm" role="status">
        Drafting the plan…
      </p>
      <p v-if="job.error" class="text-destructive mt-1 text-sm" role="alert">{{ job.error }}</p>

      <div class="mt-4 flex flex-wrap items-center gap-3">
        <label class="text-sm" for="plan-method">Method</label>
        <select id="plan-method" v-model="plan.method" class="border-input rounded-md border bg-transparent px-2 py-1 text-sm" :disabled="!canEdit">
          <option v-for="name in methods" :key="name" :value="name">{{ name }}</option>
        </select>
      </div>

      <h3 class="mt-6 text-sm font-semibold">Sub-questions</h3>
      <ol class="mt-2 flex flex-col gap-3">
        <li v-for="(sub, index) in plan.sub_questions" :key="sub.id" class="rounded-md border p-3">
          <label class="text-xs font-medium" :for="`sub-${index}`">Sub-question {{ index + 1 }}</label>
          <input
            :id="`sub-${index}`"
            v-model="sub.text"
            class="border-input mt-1 w-full rounded-md border bg-transparent px-2 py-1 text-sm"
            :disabled="!canEdit"
          />
          <label class="mt-2 block text-xs font-medium" :for="`sub-q-${index}`">Search queries, one per line</label>
          <textarea
            :id="`sub-q-${index}`"
            class="border-input mt-1 w-full rounded-md border bg-transparent px-2 py-1 text-sm"
            :disabled="!canEdit"
            :value="sub.queries.join('\n')"
            @input="sub.queries = ($event.target as HTMLTextAreaElement).value.split('\n')"
          />
          <div v-if="canEdit" class="mt-2 flex gap-2">
            <Button type="button" variant="outline" size="sm" :disabled="index === 0" @click="move(index, -1)">
              Move up
            </Button>
            <Button
              type="button"
              variant="outline"
              size="sm"
              :disabled="index === plan.sub_questions.length - 1"
              @click="move(index, 1)"
            >
              Move down
            </Button>
            <Button type="button" variant="outline" size="sm" @click="removeSubQuestion(index)">Remove</Button>
          </div>
        </li>
      </ol>
      <Button v-if="canEdit" type="button" variant="outline" size="sm" class="mt-3" @click="addSubQuestion">
        Add sub-question
      </Button>

      <h3 class="mt-6 text-sm font-semibold">Concepts and relations</h3>
      <ul class="mt-2 flex flex-col gap-2 text-sm">
        <li v-for="concept in plan.concepts" :key="concept.id">
          <label class="text-xs font-medium" :for="`concept-${concept.id}`">{{ concept.id }} · {{ concept.kind }}</label>
          <input
            :id="`concept-${concept.id}`"
            v-model="concept.term"
            class="border-input mt-1 w-full rounded-md border bg-transparent px-2 py-1 text-sm"
            :disabled="!canEdit"
          />
          <div class="mt-1 flex gap-2">
            <input
              v-model="concept.period"
              class="border-input w-1/2 rounded-md border bg-transparent px-2 py-1 text-xs"
              placeholder="period"
              :disabled="!canEdit"
            />
            <input
              v-model="concept.sense"
              class="border-input w-1/2 rounded-md border bg-transparent px-2 py-1 text-xs"
              placeholder="sense"
              :disabled="!canEdit"
            />
          </div>
        </li>
      </ul>
      <ul class="mt-3 flex flex-col gap-2 text-sm">
        <li v-for="(relation, index) in plan.relations" :key="`${relation.from}-${relation.to}-${index}`">
          {{ relation.from }} →
          <select v-model="relation.relation" class="border-input rounded-md border bg-transparent px-1 py-0.5 text-xs" :disabled="!canEdit">
            <option v-for="name in RELATIONS" :key="name" :value="name">{{ name }}</option>
          </select>
          → {{ relation.to }}
        </li>
      </ul>

      <ul v-if="issues.length > 0" class="text-destructive mt-4 list-disc pl-5 text-sm" role="alert">
        <li v-for="issue in issues" :key="issue">{{ issue }}</li>
      </ul>

      <div v-if="canEdit" class="mt-6 flex flex-wrap gap-2">
        <Button type="button" :disabled="busy || issues.length > 0" @click="onSave">Save plan</Button>
        <Button type="button" :disabled="busy || issues.length > 0" @click="onApprove">Approve and read</Button>
        <Button type="button" variant="outline" :disabled="busy" @click="onCancel">Cancel job</Button>
      </div>
      <Button v-if="job.state === 'cancelled'" type="button" variant="outline" class="mt-6" :disabled="busy" @click="onCancel">
        Cancel job
      </Button>
    </section>

    <section v-if="report" aria-labelledby="research-report">
      <h2 id="research-report" class="font-display text-lg">Report</h2>
      <ResearchReportView :report="report" :job-id="job?.id" />
    </section>
  </div>
</template>