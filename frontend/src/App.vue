<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'

import ChatRuntimeBanner from '@/components/ChatRuntimeBanner.vue'
import DebugExportButton from '@/components/DebugExportButton.vue'
import SettingsMenu from '@/components/SettingsMenu.vue'
import ThemeToggle from '@/components/ThemeToggle.vue'
import Toast from '@/components/ui/toast/Toast.vue'
import SignInView from '@/components/SignInView.vue'
import logoUrl from '@/assets/tributary.svg'
import { authGate } from '@/lib/auth-gate'
import { getRuntime, type ChatRuntime, type DebugRuntime } from '@/lib/api'
import { noticeFor } from '@/lib/errors'
import { session } from '@/lib/session'
import type { Auth } from '@/lib/session'

const chatRuntime = ref<ChatRuntime | null>(null)
const debugRuntime = ref<DebugRuntime | null>(null)
const runtimeError = ref('')
const auth = ref<Auth | null>(null)
const configured = ref(false)
const ready = ref(false)

const route = useRoute()

// The bundle is per conversation, so the button appears only on a thread.
const conversationId = computed(() =>
  typeof route.query.conversation_id === 'string' ? route.query.conversation_id : '',
)
const debugExportOn = computed(() => debugRuntime.value?.research_export === true)

// Sign-in completes on the API, not here: the callback path belongs to the Go
// service, so the shell has no route to special-case and no code to exchange.
const view = computed(() => {
  if (!ready.value) {
    return 'loading'
  }
  return authGate({ configured: configured.value, state: auth.value?.state.kind ?? 'signed-out' })
})

const state = computed(() => auth.value?.state)

onMounted(() => {
  void (async () => {
    auth.value = await session()
    configured.value = auth.value !== null
    ready.value = true
  })()
})

// Load the runtime whenever the app becomes visible, not only at mount: signing
// in happens away from this page and returns to it.
let loadedRuntime = false
watch(
  view,
  (v) => {
    if (v === 'app' && !loadedRuntime) {
      loadedRuntime = true
      void loadRuntime()
    }
  },
  { immediate: true },
)

async function loadRuntime() {
  try {
    const body = await getRuntime()
    chatRuntime.value = body.chat ?? null
    debugRuntime.value = body.debug ?? null
    runtimeError.value = ''
  } catch (err) {
    runtimeError.value = noticeFor(err, 'The API could not be reached, so chat is unavailable.').message
    mapAPIError()
  }
}

// mapAPIError moves the session into the state the API reported.
function mapAPIError() {
  if (!auth.value) {
    return
  }
  auth.value.refresh().catch(() => {})
}

async function signIn() {
  await auth.value?.beginSignIn()
}

async function signOut() {
  await auth.value?.signOut()
}
</script>

<template>
  <div class="flex h-dvh flex-col">
    <!-- Above the research setup's blur overlay (z-30) and below dialogs and toasts
         (z-50): opening the panel dims the page, not the chrome the reader needs to
         leave it. A solid background, or the dim would show through the band. -->
    <header
      class="bg-background relative z-40 flex items-center justify-between gap-3 border-b px-3 py-2"
      data-testid="app-header"
    >
      <div class="flex items-center gap-4">
        <router-link to="/" class="inline-flex items-center" aria-label="Tributary">
          <img :src="logoUrl" alt="" class="h-7 w-auto dark:invert" />
        </router-link>
        <nav v-if="view === 'app'" class="flex items-center gap-3 text-sm" aria-label="Main">
          <router-link to="/search" class="text-muted-foreground hover:text-foreground">Search</router-link>
          <router-link to="/research" class="text-muted-foreground hover:text-foreground">Research</router-link>
        </nav>
      </div>
      <div class="flex items-center gap-1">
        <DebugExportButton v-if="view === 'app' && debugExportOn" :conversation-id="conversationId" />
        <ThemeToggle />
        <SettingsMenu
          v-if="view === 'app' && state && 'subject' in state"
          :subject="state.subject"
          :on-sign-out="signOut"
        />
      </div>
    </header>

    <p v-if="view === 'loading'" class="text-muted-foreground px-3 py-6 text-sm" role="status">Loading…</p>

    <main v-else-if="view === 'unconfigured'" class="mx-auto max-w-md px-4 py-16 text-sm" role="status">
      <p class="font-medium">Sign-in is not configured.</p>
      <p class="text-muted-foreground mt-2 leading-relaxed">
        Set the <code>web_auth</code> issuer, client id, client secret and callback URLs, then restart the API. See the
        local auth setup page.
      </p>
    </main>

    <div v-else-if="view === 'sign-in'">
      <SignInView :on-sign-in="signIn" :busy="state?.kind === 'signing-in'" />
      <p
        v-if="state && 'message' in state && state.message"
        class="text-destructive mx-auto max-w-md px-4 pb-8 text-sm"
        role="alert"
      >
        {{ state.message }} Check that the auth server is running and that your browser trusts its
        certificate, then try again.
      </p>
    </div>

    <main v-else-if="view === 'forbidden'" class="mx-auto max-w-md px-4 py-16 text-sm" role="alert">
      <p class="font-medium">No access.</p>
      <p class="text-muted-foreground mt-2">This account does not have permission to use chat.</p>
    </main>

    <main v-else-if="view === 'limit'" class="mx-auto max-w-md px-4 py-16 text-sm" role="alert">
      <p class="font-medium">The usage limit has been reached.</p>
      <p class="text-muted-foreground mt-2">
        You can keep searching and reading. Answers return
        <template v-if="state && 'resetsAt' in state">after {{ state.resetsAt }}</template>
        <template v-else>when the limit resets</template>.
      </p>
    </main>

    <template v-else>
      <ChatRuntimeBanner :runtime="chatRuntime" :load-error="runtimeError" />
      <router-view class="min-h-0 flex-1" />
    </template>
    <!-- Mounted at the root rather than per view: a failure while signing in or
         loading the runtime has nowhere of its own to appear, and one mount point
         keeps the toast from stacking when a view remounts. -->
    <Toast />
  </div>
</template>
