<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { CornerDownLeftIcon } from '@lucide/vue'

import AnswerWaiting from '@/components/AnswerWaiting.vue'
import ChatChrome from '@/components/ChatChrome.vue'
import CitedAnswer from '@/components/CitedAnswer.vue'
import ComposerGrip from '@/components/ComposerGrip.vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import PinnedQuestion from '@/components/PinnedQuestion.vue'
import SourcesModal from '@/components/SourcesModal.vue'
import { Button } from '@/components/ui/button'

import {
  Conversation,
  ConversationContent,
} from '@/components/ai-elements/conversation'
import {
  Message,
  MessageContent,
} from '@/components/ai-elements/message'
import {
  PromptInput,
  PromptInputFooter,
  PromptInputSubmit,
  PromptInputTextarea,
} from '@/components/ai-elements/prompt-input'
import NewResearchSession from '@/components/NewResearchSession.vue'
import FollowUpPanel from '@/components/FollowUpPanel.vue'
import ResearchScopePanel from '@/components/ResearchScopePanel.vue'
import ResearchModifyPlan from '@/components/ResearchModifyPlan.vue'
import ResearchCoveragePanel from '@/components/ResearchCoveragePanel.vue'
import TranscriptEdges from '@/components/TranscriptEdges.vue'
import ResearchPlanCard from '@/components/ResearchPlanCard.vue'
import ResearchReportMessage from '@/components/ResearchReportMessage.vue'
import ResearchStatus from '@/components/ResearchStatus.vue'
import PhaseSection from '@/components/PhaseSection.vue'
import TurnsNavigator from '@/components/TurnsNavigator.vue'
import ExportRail from '@/components/ExportRail.vue'
import ResearchFlowArea from '@/components/ResearchFlowArea.vue'
import ContinuePrompt from '@/components/ContinuePrompt.vue'
import PromptLockOverlay from '@/components/PromptLockOverlay.vue'
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'
import { CAPSULE_INSET } from '@/composables/usePanelLayout'
import { methodShowsPlan } from '@/lib/method-label'
import { turnStartJobByMessageId } from '@/lib/navigator-turns'
import { researchFlowSlot } from '@/lib/research-flow-slot'
import { useChatView } from '@/views/useChatView'

const props = withDefaults(defineProps<{
  subject?: string
  email?: string
  signedInAt?: string
  permissions?: string[]
  onSignOut?: () => void | Promise<void>
}>(), {
  subject: undefined,
  email: undefined,
  signedInAt: undefined,
  permissions: () => [],
  onSignOut: undefined,
})

const {
  actionClass,
  actionPill,
  activePlan,
  addPlanWorkFromCard,
  addTarget,
  addWorkFromSidebar,
  addedTitles,
  isAdmin,
  aims,
  answerError,
  applyPlanChange,
  cancelRunningResearch,
  chooseConversation,
  chooseExampleMethod,
  clarifyTooltip,
  clarifying,
  clearStaged,
  composerDraft,
  composerHint,
  composerLocked,
  confirmCancelResearch,
  confirmSwitchMethod,
  continueDockDisabled,
  continueSidebarOpen,
  editedQuestions,
  dismissedQuestions,
  editOpenQuestion,
  conversationId,
  conversationSources,
  conversations,
  corpusCounts,
  dockContext,
  dockOpen,
  dockPromptHeight,
  excludedTitles,
  firstTurnRequirement,
  flowFinished,
  flowPassages,
  flowQuestions,
  flowRevision,
  flowStackVisible,
  flowSubQuestionTotal,
  focusOnly,
  focusWorks,
  followUpAction,
  followUpReport,
  isActivePlan,
  isSimpleRetrievalReport,
  journalismCount,
  latestReportJobId,
  latestReportMethod,
  leftCollapsed,
  leftWidth,
  listError,
  listLoading,
  loadError,
  location,
  messages,
  methodBlurbs,
  narration,
  narrationDetailRaw,
  narrationFlavour,
  newestTurnHead,
  onComposerInput,
  onFlowCollapseStart,
  onFlowPlanToggle,
  onFlowPhaseSettled,
  onRevealDone,
  onRevealProgress,
  onRevealTick,
  onSubmit,
  onTranscriptEdge,
  onTranscriptPosition,
  onTranscriptUnlock,
  openBrowsedDocument,
  openContinueFromReport,
  continueTarget,
  openPlanDockFor,
  openRightBrowseFor,
  openSource,
  openSourceFullscreen,
  phaseWord,
  pinnedQuestion,
  pinnedQuestionMessage,
  pinnedQuestionMethod,
  raise,
  planFinishing,
  planLocked,
  planSpent,
  planStagedExcluded,
  planStagedFocusOnly,
  planStagedKinds,
  planStagedMethod,
  planStagedPendingAdded,
  planStagedPendingRemoved,
  planStagedRemoved,
  planStagedSources,
  planStopped,
  questionCollapsed,
  removeChat,
  removeFocusWork,
  removePlanWorkFromCard,
  removeWorkFromSidebar,
  reportCitations,
  reportFinishing,
  reportGaps,
  researchCurrent,
  researchCheckpoint,
  researchCoverage,
  researchFacts,
  researchFinished,
  researchJobId,
  researchMethods,
  researchNarrationLive,
  researchQuestion,
  researchRunning,
  researchStartedAt,
  researchState,
  researchStatus,
  researchStatusError,
  researchTotal,
  resolveExampleMethod,
  resolveResumeChoice,
  resumeChoiceDescription,
  resumeChoiceOpen,
  resumeStoppedResearch,
  revealBarVisible,
  revealProgress,
  rightWidth,
  routeConversationId,
  runningPlan,
  runningQuestions,
  runningRevision,
  saveAndCloseContinue,
  saveScope,
  scopeAllTime,
  scopeDraftWorks,
  scopeDraftWorkKinds,
  scopeFocusOnly,
  scopeFrom,
  scopeKinds,
  scopeKindsOn,
  scopeMethod,
  scopeNewsMode,
  scopeTo,
  scopeWorkKinds,
  scopeWorks,
  shouldRevealTurn,
  showResearchStatus,
  sideWidth,
  sidebarRelevanceQuery,
  sourceOpen,
  sourcesOpen,
  stageExample,
  stagePlanExclusion,
  stagePlanFocusOnly,
  stageThreadMethod,
  stagedPulse,
  stagedText,
  composerText,
  startNew,
  startPlaceholder,
  startPromptHeight,
  startReady,
  startScopeLine,
  stillOpen,
  streaming,
  submitLabel,
  submitPlanResearch,
  stopPostHarvest,
  submitTone,
  submitting,
  suggestions,
  threadMethod,
  threadNewsMode,
  threadScope,
  threadScopeKinds,
  threadWorks,
  toggleArchive,
  toggleSourcePanel,
  transcriptAtBottom,
  transcriptAtHead,
  transcriptAtTop,
  transcriptRef,
  turns,
  scrollToTurn,
  panelOpen,
  visibleMessages,
} = useChatView(props)

const planModifySection = ref<'change' | 'questions' | 'ideas'>('change')

function openPlanModify(section: 'change' | 'questions' | 'ideas') {
  planModifySection.value = section
  dockOpen.value = true
  void nextTick(() => {
    document.querySelector('[data-testid="research-plan-modify-strip"]')?.scrollIntoView?.({
      behavior: 'smooth',
      block: 'start',
    })
  })
}

watch(dockOpen, (open) => {
  if (!open) planModifySection.value = 'change'
})

const chatPadStyle = {
  paddingLeft: 'var(--chat-pad-left)',
  paddingRight: 'var(--chat-pad-right)',
}
const turnsRailLeft = computed(() =>
  `${(leftCollapsed.value ? 0 : leftWidth.value) + CAPSULE_INSET}px`,
)
const turnsRailVisible = computed(() => {
  if (turns.value.length === 0 || reportFinishing.value) return false
  return latestReportJobId.value !== ''
})
const flowSlot = computed(() =>
  researchFlowSlot(visibleMessages.value, researchJobId.value, reportFinishing.value),
)
const selectedExample = computed(() => {
  const staged = (stagedText.value ?? '').trim()
  if (staged === '') return ''
  return composerText.value.trim() === staged ? staged : ''
})
function showResearchPlanTurn(message: { kind?: string; payload?: { job_id?: string; method?: string } | null }): boolean {
  const payload = message.payload
  if (message.kind !== 'research_plan' || !payload) return false
  if (!methodShowsPlan(payload.method || pinnedQuestionMethod.value)) return false
  if ((flowStackVisible.value || planFinishing.value) && payload.job_id === researchJobId.value) return false
  return true
}
const flowAreaProps = computed(() => ({
  jobId: researchJobId.value,
  state: planFinishing.value ? 'planning' : researchState.value || researchStatus.value,
  finished: flowFinished.value,
  total: flowSubQuestionTotal.value,
  questions: flowQuestions.value,
  plan: runningPlan.value,
  facts: researchFacts.value,
  revision: flowRevision.value,
  statusDetail: planFinishing.value
    ? 'Writing the plan for review'
    : reportFinishing.value
      ? 'The report is ready — bringing it into view'
      : researchNarrationLive.value
        ? narration.detail.value
        : narrationDetailRaw.value,
  statusFlavour: planFinishing.value
    ? 'Setting out the plan before it opens'
    : reportFinishing.value
      ? 'Opening the finished research report'
      : researchNarrationLive.value
        ? narration.flavour.value
        : narrationFlavour.value,
  passages: flowPassages.value,
  question: researchQuestion.value,
  reportFinishing: reportFinishing.value,
  method: pinnedQuestionMethod.value,
}))
const turnStartJobs = computed(() => turnStartJobByMessageId(visibleMessages.value))
function askedBeforeReport(index: number): string {
  for (let i = index - 1; i >= 0; i--) {
    const message = visibleMessages.value[i]
    if (message?.role === 'user') return message.content
  }
  return ''
}
function reportRound(jobId: string): number {
  let round = 0
  for (const message of visibleMessages.value) {
    if (message.kind !== 'research_report' || !message.payload?.job_id) continue
    round += 1
    if (message.payload.job_id === jobId) return round
  }
  return Math.max(round, 1)
}
const exportRailRight = computed(() =>
  `${(sourceOpen.value ? rightWidth.value : 0) + CAPSULE_INSET}px`,
)
</script>

<template>
  <ChatChrome
    v-model:left-collapsed="leftCollapsed"
    v-model:panel-open="panelOpen"
    :is-admin="isAdmin"
    :subject="subject"
    :email="email"
    :signed-in-at="signedInAt"
    :permissions="permissions"
    :on-sign-out="onSignOut"
    :left-width="leftWidth"
    :right-width="rightWidth"
    :source-open="sourceOpen"
    :conversations="conversations"
    :list-loading="listLoading"
    :list-error="listError"
    :conversation-id="conversationId"
    :route-conversation-id="routeConversationId"
    :reader-location="location"
    :add-target="addTarget"
    :added-titles="addedTitles"
    :excluded-titles="excludedTitles"
    :sidebar-relevance-query="sidebarRelevanceQuery"
    @start-new="startNew"
    @toggle-source="toggleSourcePanel"
    @choose="chooseConversation"
    @archive="toggleArchive"
    @remove="removeChat"
    @open-document="openBrowsedDocument"
    @add-work="addWorkFromSidebar"
    @exclude-work="stagePlanExclusion"
    @remove-work="removeWorkFromSidebar"
  >
    <!-- overflow-hidden is load-bearing: without it the transcript's scroll box
         can extend under the dock, and the source button then paints over the
         last line of the answer. -->

      <section
        class="flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden"
        :style="dockOpen && sourceOpen && (dockContext === 'setup' || dockContext === 'plan')
          ? { '--continue-overlay-right': `${sideWidth('right')}px` }
          : undefined"
      >
      <p v-if="loadError" role="alert" class="text-destructive px-4 pt-3 text-sm" :style="chatPadStyle">
        {{ loadError }}
      </p>
      <!-- The question the thread answers, as a header rather than a sticky turn. It is
           outside the scroll box, so it is on screen from the first pixel of the report
           instead of only once the reader scrolls to the message that asked it. -->
      <div v-if="pinnedQuestion !== ''" :style="chatPadStyle">
        <PinnedQuestion
          :question="pinnedQuestion"
          :citations="conversationSources"
          :method="pinnedQuestionMethod"
          :collapsed="questionCollapsed"
          @update:collapsed="questionCollapsed = $event"
          @show-sources="sourcesOpen = true"
        />
      </div>
      <div class="relative min-h-0 flex-1">
        <!-- A thin progress track pins to the transcript's top edge while a plan or
             report reveals, so the reader can see how much reveal is left before the
             scroll lock releases. -->
        <div
          v-if="revealBarVisible"
          role="progressbar"
          aria-label="Reveal progress"
          aria-valuemin="0"
          aria-valuemax="100"
          :aria-valuenow="Math.round(revealProgress * 100)"
          class="pointer-events-none absolute inset-x-0 top-0 z-30 mx-auto h-0.5 w-full max-w-[calc(48rem-2rem)] overflow-hidden bg-primary/15 transition-opacity duration-200"
          data-testid="reveal-progress-bar"
        >
          <div
            class="h-full origin-left bg-primary transition-[width] duration-200 ease-out"
            :style="{ width: `${Math.round(revealProgress * 100)}%` }"
          />
        </div>
        <!-- Text sliding up out of the scroll box softens into the page rather than
             being cut off by a hard line at the header's edge. Inside this box, so it
             covers the transcript only and never the question header above it. -->
        <div
          v-if="!transcriptAtTop && !transcriptAtHead"
          aria-hidden="true"
          class="plan-scroll-fade-down pointer-events-none absolute inset-x-0 top-0 z-10 h-8"
          data-testid="transcript-fade-top"
        />
        <!-- A thread opens at its newest turn, instantly-ish; the empty state does not
             scroll at all. `<StickToBottom>` sticks to the bottom when `initial` is not
             `false`, and the start screen is taller than the viewport, so sticking to the
             bottom opened the new-chat screen scrolled past its own heading and then slid
             it into place. A boolean: the component's runtime prop is `Object | Boolean`
             even though its types also allow the string `"instant"`, so the string warns
             in the console and is not worth carrying. -->
        <div class="relative flex min-h-0 h-full flex-1">
        <Conversation
          class="min-h-0 h-full min-w-0 flex-1"
          :initial="messages.length !== 0"
          resize="instant"
        >
          <TranscriptEdges
            ref="transcriptRef"
            @edge="onTranscriptEdge"
            @position="onTranscriptPosition"
            @unlock="onTranscriptUnlock"
          />
          <!-- The empty state is outside ConversationContent's reading measure: its three
               bubbles span 150% of that width (max-w-6xl is 72rem against the transcript's
               48rem), so they need their own wider container rather than max-w-3xl.

               Rendered only once its own data has arrived. It used to render first with
               the fallback pair and fill in afterwards, which grew the example row from
               80px to 103px on a wide window and to 218px on a narrow one, moving the
               composer and everything below it while the reader watched. -->
          <div
            v-if="messages.length === 0 && startReady"
            class="w-full"
            :style="chatPadStyle"
          >
          <div
            class="mx-auto flex min-h-[calc(100dvh-4rem)] w-full max-w-6xl items-center justify-center px-4 py-5"
          >
            <NewResearchSession
              :pools="suggestions"
              :counts="corpusCounts"
              :blurbs="methodBlurbs"
              :method="scopeMethod"
              :selected-question="selectedExample"
              @stage="stageExample"
              @method="chooseExampleMethod"
            >
              <template #prompt>
                <!-- The pre-question setup is the composer's own header band: the method
                     and what it may read are decisions made before typing, and the
                     thread has no other surface for them. -->
                <ResearchScopePanel
                  v-model:open="dockOpen"
                  :methods="researchMethods"
                  :kinds="scopeKinds"
                  :method="scopeMethod"
                  :selected-kinds="scopeKindsOn"
                  :news-mode="scopeNewsMode"
                  :works="scopeWorks"
                  :work-kinds="scopeWorkKinds"
                  :works-draft="scopeDraftWorks"
                  :work-kinds-draft="scopeDraftWorkKinds"
                  :focus-only="scopeFocusOnly"
                  :all-time="scopeAllTime"
                  :published-after="scopeFrom"
                  :published-before="scopeTo"
                  :line-in-footer="true"
                  :journalism-count="journalismCount"
                  :reserve-right="sourceOpen && dockOpen && dockContext === 'setup' ? sideWidth('right') : 0"
                  @save="saveScope"
                  @browse-sources="openRightBrowseFor('setup')"
                  @update:works-draft="scopeDraftWorks = $event"
                  @update:work-kinds-draft="scopeDraftWorkKinds = $event"
                />
                <!-- The same composer as the dock, so text, restore-after-failure and the
                     disabled states behave identically; only its placement and its submit
                     label differ. It is mounted only on the empty state, so the two never
                     exist at once and cannot share a draft. The group's top corners and
                     top border are dropped: the strip above it is the box's own header. -->
                <div class="relative" :class="dockOpen ? 'z-40' : ''">
                  <PromptInput
                    group-class="rounded-t-none border-t-0"
                    :draft="composerDraft"
                    @submit="onSubmit"
                    @input="onComposerInput"
                    @keydown="clearStaged"
                  >
                  <PromptInputTextarea
                    :disabled="composerLocked"
                    :placeholder="startPlaceholder"
                    class="field-sizing-fixed max-h-none flex-none resize-none px-5 pt-4 pb-0"
                    :style="{ height: `${startPromptHeight}px` }"
                  />
                  <!-- One stripe spanning the box's full width, carrying the action. It
                       is a shade off the field's colour with a top border, so the typed
                       area and the action read as two bands of one box rather than a
                       field with a floating button on it. The field's own bottom padding
                       is dropped so the stripe reaches the rounded corners. -->
                  <PromptInputFooter class="bg-muted border-border relative justify-end border-t px-3 py-2">
                    <!-- The choices the question will carry, where the action that uses them
                         is: the setup strip above names the method, and its panel holds the
                         rest. One sentence from the same function the strip uses, so the
                         two cannot describe different choices. -->
                    <p
                      v-if="startScopeLine !== '' && !dockOpen"
                      class="text-muted-foreground mr-auto min-w-0 truncate text-xs"
                      data-testid="start-scope-line"
                    >
                      {{ startScopeLine }}
                    </p>
                    <!-- The method's own requirement, where the reader is about to press the
                         button it would refuse: the server's sentence, not a rule of the
                         client's own. -->
                    <p
                      v-if="firstTurnRequirement !== ''"
                      class="text-destructive mr-auto self-center text-xs"
                      role="status"
                      data-testid="start-requirement"
                    >
                      {{ firstTurnRequirement }}
                    </p>
                    <!-- The grip sits in the field's bottom-right corner, flush with the
                         border: it is about resizing the field, so it belongs to that area
                         rather than to the action row. `bottom-full` pins the button's
                         lower edge to the stripe's top border; the negative offsets cancel
                         the button's own centring (the 16px glyph inside a 28px hit area)
                         so the drawn strokes, not just the hit box, reach the corner. -->
                    <span class="absolute bottom-full -right-2 -mb-[5px]">
                      <ComposerGrip v-model:height="startPromptHeight" />
                    </span>
                    <!-- A plain wrapper rather than a tooltip: the pulse is the whole
                         prompt to act, and a tip that opened by itself covered the button
                         it was pointing at. -->
                    <span class="inline-flex" data-testid="start-research-trigger">
                      <button
                        type="submit"
                        class="bg-start text-start-foreground hover:bg-start/90 disabled:opacity-50 inline-flex items-center gap-2 rounded-md px-5 py-1.5 text-sm"
                        :class="stagedPulse ? 'start-pulse' : ''"
                        :disabled="composerLocked"
                        data-testid="start-research"
                        @keydown.esc="clearStaged"
                      >
                        Start research
                        <CornerDownLeftIcon aria-hidden="true" class="size-4 shrink-0" />
                      </button>
                    </span>
                  </PromptInputFooter>
                  </PromptInput>
                  <PromptLockOverlay v-if="dockOpen && dockContext === 'setup'" />
                </div>
              </template>
            </NewResearchSession>
          </div>
          </div>
          <div v-else class="w-full" :style="chatPadStyle">
          <ConversationContent class="mx-auto w-full max-w-[55rem]" data-conversation-column>
            <ResearchFlowArea
              v-if="flowStackVisible && flowSlot === 'start'"
              v-bind="flowAreaProps"
              @collapse-start="onFlowCollapseStart"
              @phase-settled="onFlowPhaseSettled"
              @plan-toggle="onFlowPlanToggle"
            />
            <template v-for="(message, index) in visibleMessages" :key="message.id || message.role + message.content">
              <ResearchFlowArea
                v-if="flowStackVisible && flowSlot === index"
                v-bind="flowAreaProps"
                @collapse-start="onFlowCollapseStart"
                @phase-settled="onFlowPhaseSettled"
                @plan-toggle="onFlowPlanToggle"
              />
              <!-- The promoted question lives in the header, not here, so it is not
                   printed twice. -->
              <Message
                v-if="pinnedQuestionMessage === null || message !== pinnedQuestionMessage"
                :id="turnStartJobs.get(message.id) ? `phase-${turnStartJobs.get(message.id)}-start` : undefined"
                :from="message.role"
                :data-turn-head="index === newestTurnHead ? 'true' : undefined"
                :data-reveal-head="message.role === 'assistant' && shouldRevealTurn(message) ? 'true' : undefined"
              >
                <div v-if="message.role === 'user'" class="flex flex-col items-end gap-1">
                  <MessageContent><ContinuePrompt :content="message.content" /></MessageContent>
                </div>
                <div v-else class="flex min-w-0 flex-1 flex-col gap-2">
                  <!-- A plan turn and a report turn carry a payload the chat view
                       renders instead of prose, so the checkpoint and the report
                       read like the rest of the conversation. -->
                  <PhaseSection
                    v-if="message.payload && showResearchPlanTurn(message)"
                    :phase="'plan'"
                    :job-id="message.payload.job_id"
                    class="flex flex-col gap-2"
                  >
                  <ResearchPlanCard
                    :reveal="shouldRevealTurn(message)"
                    :sub-questions="message.payload.sub_questions ?? []"
                    :concepts="message.payload.concepts ?? []"
                    :works="message.payload.works ?? []"
                    :scoped="message.payload.scoped ?? false"
                    :focus-only="isActivePlan(message.payload) ? (planStagedFocusOnly ?? message.payload.focus_only ?? false) : (message.payload.focus_only ?? false)"
                    :expected="message.payload.expect ?? []"
                    :focus-suggestions="message.payload.focus_suggestions ?? null"
                    :relations="message.payload.relations ?? []"
                    :glossary="message.payload.glossary ?? []"
                    :spent="planSpent(message.payload)"
                    :collapsible="planSpent(message.payload)"
                    :failed="planStopped(message.payload)"
                    :locked="planLocked(message.payload)"
                    :pending-added="isActivePlan(message.payload) ? planStagedPendingAdded : []"
                    :pending-removed="isActivePlan(message.payload) ? planStagedPendingRemoved : []"
                    :pending-excluded="isActivePlan(message.payload) ? [...(message.payload.excluded_works ?? []), ...planStagedExcluded] : []"
                    :excluded-works="message.payload.excluded_works ?? []"
                    :work-kinds="isActivePlan(message.payload) ? planStagedKinds : undefined"
                    @add-work="(title) => addPlanWorkFromCard(message.payload!.job_id, title)"
                    @update:focus-only="stagePlanFocusOnly"
                    @remove-work="removePlanWorkFromCard"
                    @exclude-work="stagePlanExclusion"
                    @reveal-tick="onRevealTick(message)"
                    @reveal-done="onRevealDone(message)"
                    @reveal-progress="(value: number) => onRevealProgress(message, value)"
                    @browse-works="openRightBrowseFor('plan')"
                    @modify-section="openPlanModify"
                  />
                  </PhaseSection>
                  <template
                    v-else-if="message.kind === 'research_plan' && message.payload"
                  />
                  <PhaseSection
                    v-else-if="message.kind === 'research_report' && message.payload && !(reportFinishing && message.payload.job_id === researchJobId)"
                    :phase="'report'"
                    :job-id="message.payload.job_id"
                    class="flex flex-col gap-2"
                  >
                  <ResearchReportMessage
                    :reveal="shouldRevealTurn(message)"
                    :payload="message.payload"
                    :citations="message.citations"
                    :content="message.content"
                    :continue-disabled="followUpAction === 'clarify'"
                    :round="reportRound(message.payload.job_id)"
                    :asked="askedBeforeReport(index)"
                    :staged-aims="message.payload.job_id === latestReportJobId ? aims : []"
                    :edited-questions="message.payload.job_id === latestReportJobId ? editedQuestions : undefined"
                    :dismissed-questions="message.payload.job_id === latestReportJobId ? dismissedQuestions : undefined"
                    @open="openSource"
                    @fullscreen="openSourceFullscreen"
                    @show-sources="sourcesOpen = true"
                    @open-continue="openContinueFromReport"
                    @reveal-tick="onRevealTick(message)"
                    @reveal-done="onRevealDone(message)"
                    @reveal-progress="(value: number) => onRevealProgress(message, value)"
                  />
                  </PhaseSection>
                  <template
                    v-else-if="message.kind === 'research_report' && message.payload"
                  />
                  <!-- A progress line is what the job said while it worked: the review
                       found more to read, or it rewrote the report. A turn that opened a
                       revision round is drawn inside the report's own block, above the
                       prose it explains; a failure has no report to belong to and stays
                       here, because it is the terminal line a job wrote. -->
                  <p
                    v-else-if="
                      message.kind === 'research_progress' &&
                      (message.payload?.failed || message.payload?.stopped)
                    "
                    class="border-border text-muted-foreground border-l-2 pl-3 text-sm"
                    :class="message.payload?.failed ? 'text-destructive border-destructive/50' : ''"
                    :data-testid="
                      message.payload?.failed
                        ? 'research-progress-failed'
                        : message.payload?.stopped
                          ? 'research-progress-stopped'
                          : 'research-progress'
                    "
                  >
                    {{ message.content }}
                    <span v-if="message.payload?.stopped" class="mt-2 flex flex-wrap items-center gap-2">
                      <Button
                        type="button"
                        size="sm"
                        class="bg-start text-start-foreground hover:bg-start/90"
                        :disabled="streaming"
                        data-testid="research-resume"
                        @click="resumeStoppedResearch(message.payload.job_id)"
                      >
                        Resume research
                      </Button>
                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        :disabled="streaming"
                        data-testid="research-change-plan"
                        @click="openPlanDockFor(message.payload.job_id)"
                      >
                        Change plan first
                      </Button>
                    </span>
                  </p>
                  <template v-else>
                    <AnswerWaiting
                      v-if="message.streaming && message.content === ''"
                      data-testid="pending-answer"
                      :phase="message.phase"
                    />
                    <!-- Kept for screen readers and existing assertions: the phase
                         word is the accessible name of the animated placeholder. -->
                    <p v-if="message.streaming && message.content === ''" class="sr-only" role="status">
                      {{ phaseWord(message.phase) }}
                    </p>
                    <CitedAnswer
                      v-if="message.content !== ''"
                      :content="message.content"
                      :citations="message.citations"
                      :reveal="shouldRevealTurn(message)"
                      @open="openSource"
                      @fullscreen="openSourceFullscreen"
                      @show-sources="sourcesOpen = true"
                      @reveal-tick="onRevealTick(message)"
                      @reveal-done="onRevealDone(message)"
                    />
                  </template>
                  <p v-if="message.error !== '' && !message.streaming" role="alert" class="text-destructive text-sm">
                    {{ answerError(message.error) }}
                  </p>
                </div>
              </Message>
            </template>
            <ResearchFlowArea
              v-if="flowStackVisible && flowSlot === 'end'"
              v-bind="flowAreaProps"
              @collapse-start="onFlowCollapseStart"
              @phase-settled="onFlowPhaseSettled"
              @plan-toggle="onFlowPlanToggle"
            />
          </ConversationContent>
          </div>
        </Conversation>
        <TurnsNavigator
          v-if="turnsRailVisible"
          :turns="turns"
          :left="turnsRailLeft"
          @scroll-to="scrollToTurn"
        />
        <ExportRail
          :job-id="latestReportJobId"
          :right="exportRailRight"
          @failed="(message) => raise(new Error(message), message)"
        />
        </div>
        <!-- Softens the last lines as they leave the scroll box. Stays inside
             the transcript, so the composer card is never under the fade. -->
        <div
          v-if="!transcriptAtBottom"
          aria-hidden="true"
          class="plan-scroll-fade-up pointer-events-none absolute inset-x-0 bottom-0 z-10 h-8"
          data-testid="transcript-fade-bottom"
        />
      </div>
      <!-- The dock is for a thread that exists. On the empty state the composer sits under
           the examples instead, and two live prompt boxes would be two places to type.
           It stays under the research setup's blur: only the app header is excluded. The
           continuation strip is the exception, because the reader types the turn into the
           composer while it is open, so that dock rises above the blur with the header. -->
      <div
        v-if="messages.length > 0"
        class="w-full shrink-0"
        :style="chatPadStyle"
      >
      <div
        class="relative mx-auto w-full max-w-[55rem] px-4 pt-1 pb-4"
        :class="dockOpen ? 'z-40' : 'z-20'"
        :style="dockOpen && sourceOpen && (dockContext === 'continue' || dockContext === 'setup')
          ? { '--continue-overlay-right': `${sideWidth('right')}px` }
          : undefined"
        data-testid="composer-dock"
      >
        <!-- One strip, in whatever context the thread is in: the setup before a
             question, the plan's editor while one awaits review, the continuation
             after a report. Only one is ever mounted, so the reader never faces two
             bands of chrome over one prompt. It is hidden while a turn runs, where
             the status line is the only band worth reading. -->
        <ResearchScopePanel
          v-if="dockContext === 'setup'"
          v-model:open="dockOpen"
          mode="thread"
          :methods="researchMethods"
          :kinds="scopeKinds"
          :method="threadMethod"
          :selected-kinds="threadScopeKinds"
          :news-mode="threadNewsMode"
          :works="threadWorks"
          :thread-scope="threadScope"
          :all-time="!threadScope?.published_after && !threadScope?.published_before"
          :published-after="threadScope?.published_after ?? ''"
          :published-before="threadScope?.published_before ?? ''"
          :journalism-count="journalismCount"
          :busy="streaming"
          :reserve-right="sourceOpen && dockOpen && dockContext === 'setup' ? sideWidth('right') : 0"
          @update:method="stageThreadMethod"
        />
        <!-- The state of the job this thread is following. Without it a job
             that is reading looked identical to one that had died: the plan
             card is static and nothing else on the page moves. It disappears
             once the report is in the thread, because a finished job needs no
             running commentary. -->
        <ResearchStatus
          v-if="showResearchStatus"
          :state="researchStatus !== '' ? researchStatus : researchState"
          :finished="researchFinished"
          :total="researchTotal"
          :current="researchCurrent"
          :questions="runningQuestions"
          :revision="runningRevision"
          :error="researchStatusError"
          :plan="runningPlan"
          :facts="researchFacts"
          :started-at="researchStartedAt"
          :question="researchQuestion"
          :method="pinnedQuestionMethod"
          class="mb-2"
        />
        <!-- The plan checkpoint replaces the composer while a plan awaits review.
             The prompt input is disabled then, so it was a control that accepted
             text and did nothing; this puts the actual next action where the
             reader already looks, and it stays on screen while a long plan or
             report above it is scrolled. -->
        <ResearchCoveragePanel
          v-if="dockContext === 'plan' && activePlan && researchCheckpoint === 'post_harvest'"
          :coverage="researchCoverage"
          :busy="streaming"
          @approve="submitPlanResearch(activePlan!.payload!.job_id, (activePlan!.payload?.sub_questions ?? []).length)"
          @stop="stopPostHarvest(activePlan!.payload!.job_id)"
        />
        <ResearchModifyPlan
          v-else-if="dockContext === 'plan' && activePlan"
          v-model:open="dockOpen"
          :method="activePlan.payload?.method ?? ''"
          :staged-method="planStagedMethod"
          :concepts="activePlan.payload?.concepts ?? []"
          :relations="activePlan.payload?.relations ?? []"
          :sub-questions="activePlan.payload?.sub_questions ?? []"
          :works="activePlan.payload?.works ?? []"
          :focus-only="activePlan.payload?.focus_only ?? false"
          :suggestions="activePlan.payload?.expect ?? []"
          :focus-suggestions="activePlan.payload?.focus_suggestions ?? null"
          :staged-sources="planStagedSources"
          :staged-removals="planStagedRemoved"
          :staged-exclusions="planStagedExcluded"
          :staged-focus-only="planStagedFocusOnly"
          :busy="streaming"
          :focus-section="planModifySection"
          :reserve-right="sourceOpen && dockOpen && dockContext === 'plan' ? sideWidth('right') : 0"
          @start="(focus) => submitPlanResearch(activePlan!.payload!.job_id, (activePlan!.payload?.sub_questions ?? []).length, focus)"
          @modify="(change) => applyPlanChange(activePlan!.payload!.job_id, change)"
          @browse-works="openRightBrowseFor('plan')"
          @update:staged-sources="planStagedSources = $event"
          @update:staged-removals="planStagedRemoved = $event"
          @update:staged-exclusions="planStagedExcluded = $event"
          @update:staged-focus-only="planStagedFocusOnly = $event"
          @update:staged-method="planStagedMethod = $event"
        />
        <!-- The continue panel takes the row the plan editor uses, above the prompt, so
             the composer area has the same shape in both modes: the decision the reader
             makes before typing, then the text box. The source list is reached from the
             pinned question alone. -->
        <template v-else>
          <!-- The follow-up panel. It continues a finished report, so what it holds is
               what the next turn inherits and what it aims at — not an edit of the plan
               that produced the report. -->
          <FollowUpPanel
            v-if="dockContext === 'continue'"
            v-model:open="dockOpen"
            :method="latestReportMethod"
            :sections="followUpReport?.sections ?? []"
            :contradictions="reportGaps"
            :open-questions="stillOpen"
            :edited-questions="editedQuestions"
            :dismissed-questions="dismissedQuestions"
            :aims="aims"
            :citations="reportCitations"
            :focus-works="focusWorks"
            :focus-only="focusOnly"
            :busy="clarifying || streaming"
            :disabled="continueDockDisabled"
            disabled-tip="Clarify only asks a question about the report; switch to Research more to choose aims or focus works"
            :reserve-right="sourceOpen && dockOpen && dockContext === 'continue' && continueSidebarOpen ? sideWidth('right') : 0"
            :continue-target="continueTarget"
            @edit-question="editOpenQuestion"
            @update:aims="aims = $event"
            @remove-work="removeFocusWork"
            @browse-works="openRightBrowseFor('continue')"
            @save-close="saveAndCloseContinue"
            @update:focus-only="focusOnly = $event"
            @open-citation="openSource"
          />
          <div class="relative" :class="dockOpen ? 'z-40' : ''" data-testid="composer-prompt-wrap">
          <PromptInput
            :draft="composerDraft"
            :group-class="dockContext === 'none' ? '' : 'rounded-t-none border-t-0'"
            @submit="onSubmit"
          >
            <PromptInputTextarea
              :disabled="composerLocked"
              :placeholder="composerHint"
              class="field-sizing-fixed max-h-none flex-none resize-none"
              :style="{ height: `${dockPromptHeight}px` }"
            />
            <!-- justify-between until there is an action row to sit opposite the button; with
                 one child it would leave the submit at the composer's left edge. -->
            <PromptInputFooter :class="['relative', latestReportJobId === '' ? 'justify-end' : '']">
              <span v-if="!researchNarrationLive" class="absolute bottom-full -right-2 -mb-[5px]">
                <ComposerGrip v-model:height="dockPromptHeight" />
              </span>
              <!-- After a report, the action is chosen before typing: a clarification
                   is one model call, research further is a job with a budget. Showing
                   the choice here is what makes the cost difference visible at the
                   moment the reader decides. Compile sits in this row because it is the
                   same kind of thing: an action on the thread, not a new question. -->
              <div v-if="latestReportJobId !== ''" class="flex min-w-0 flex-1 flex-wrap items-center gap-2">
                <!-- One provider for the row, so the three tooltips share a delay and
                     only one is ever open. -->
                <TooltipProvider :ignore-non-keyboard-focus="true">
                  <div v-if="!isSimpleRetrievalReport" class="divide-border border-border bg-background grid h-7 w-[25rem] shrink-0 grid-cols-2 divide-x overflow-hidden rounded-full border" role="radiogroup" aria-label="Follow-up action">
                    <!-- One segmented control, not two buttons: the pair chooses what the
                         next submit does, so the selected side is filled and the other is
                         the field's own colour. Two white pills read as two actions that
                         had already run, which is what made a click look like nothing
                         happened. -->
                    <Tooltip>
                      <TooltipTrigger as-child>
                        <span class="inline-flex h-full" data-testid="follow-up-action-further-trigger">
                          <button
                            type="button"
                            role="radio"
                            :aria-checked="followUpAction === 'further'"
                            :class="[
                              actionPill,
                              'h-full w-full justify-center disabled:pointer-events-none disabled:opacity-50',
                              actionClass(followUpAction === 'further'),
                            ]"
                            :disabled="clarifying || streaming"
                            data-testid="follow-up-action-further"
                            @click="followUpAction = 'further'"
                          >
                            <span :key="followUpAction === 'further' ? 'on' : 'off'" :class="followUpAction === 'further' ? 'action-select-pop' : ''">
                              Research more
                            </span>
                          </button>
                        </span>
                      </TooltipTrigger>
                      <TooltipContent class="max-w-64" data-testid="follow-up-action-further-tip">
                        Plans and reads a new turn in this thread, with no plan review. Uses the turn's budget.
                      </TooltipContent>
                    </Tooltip>
                    <Tooltip>
                      <TooltipTrigger as-child>
                        <span class="inline-flex h-full" data-testid="follow-up-action-clarify-trigger">
                          <button
                            type="button"
                            role="radio"
                            :aria-checked="followUpAction === 'clarify'"
                            :class="[
                              actionPill,
                              'h-full w-full justify-center disabled:pointer-events-none disabled:opacity-50',
                              actionClass(followUpAction === 'clarify'),
                            ]"
                            :disabled="clarifying || streaming || aims.length > 0"
                            data-testid="follow-up-action-clarify"
                            @click="followUpAction = 'clarify'"
                          >
                            <!-- Keyed on the selection so becoming the chosen half remounts
                                 the label and replays the pop. On the button itself the
                                 animation would run once at mount and never again. -->
                            <span :key="followUpAction === 'clarify' ? 'on' : 'off'" :class="followUpAction === 'clarify' ? 'action-select-pop' : ''">
                              Clarify report
                            </span>
                          </button>
                        </span>
                      </TooltipTrigger>
                      <TooltipContent class="max-w-64" data-testid="follow-up-action-clarify-tip">
                        {{ clarifyTooltip }}
                      </TooltipContent>
                    </Tooltip>
                  </div>
                </TooltipProvider>
              </div>
              <PromptInputSubmit
                :status="streaming || clarifying ? 'streaming' : 'ready'"
                :label="submitLabel"
                :pin-label="!submitting"
                :size="'sm'"
                :class="[
                  submitTone,
                  researchRunning
                    ? 'bg-stop text-stop-foreground h-11 min-w-28 shrink-0 justify-center gap-2 rounded-full px-5 pr-4 text-base font-semibold shadow-md hover:bg-stop/90 disabled:opacity-50 inline-flex items-center'
                    : 'disabled:opacity-50 inline-flex h-7 shrink-0 items-center justify-center gap-2 rounded-full pl-5 pr-4 text-sm',
                ]"
                :data-testid="researchRunning ? 'research-stop-button' : 'composer-submit'"
              /></PromptInputFooter>
          </PromptInput>
          <PromptLockOverlay v-if="dockOpen" />
          </div>
        </template>
        <ConfirmDialog
          :open="confirmCancelResearch"
          title="Stop this research?"
          description="Reading and writing will stop immediately. Whatever has been read is kept, and you can pick up where you left off or change the plan."
          confirm-label="Stop research"
          cancel-label="Keep going"
          destructive
          confirm-testid="research-cancel-confirm"
          cancel-testid="research-cancel-dismiss"
          @update:open="confirmCancelResearch = $event"
          @confirm="cancelRunningResearch"
          @cancel="confirmCancelResearch = false"
        />
      </div>
      </div>
    </section>
      <ConfirmDialog
        :open="resumeChoiceOpen"
        title="Resume saved reading or start fresh?"
        :description="resumeChoiceDescription"
        confirm-label="Resume saved reading"
        cancel-label="Start fresh"
        confirm-testid="research-resume-saved"
        cancel-testid="research-resume-fresh"
        @update:open="(open) => { if (!open) resolveResumeChoice(null) }"
        @confirm="resolveResumeChoice('resume')"
        @cancel="resolveResumeChoice('fresh')"
      />
      <ConfirmDialog
        :open="confirmSwitchMethod"
      title="Switch research method?"
      description="Changing the method will reset the question you have drafted. This cannot be undone."
      confirm-label="Switch method"
      cancel-label="Cancel"
      destructive
      confirm-testid="switch-method-confirm"
      cancel-testid="switch-method-cancel"
      @update:open="resolveExampleMethod($event)"
      @confirm="resolveExampleMethod(true)"
      @cancel="resolveExampleMethod(false)"
    />
    <!-- The thread's one source list, opened by the button under the pinned question. -->
    <SourcesModal
      :citations="conversationSources"
      :question="pinnedQuestion"
      :open="sourcesOpen"
      @update:open="sourcesOpen = $event"
      @open-source="openSource"
      @open-source-fullscreen="openSourceFullscreen"
    />
  </ChatChrome>
</template>
