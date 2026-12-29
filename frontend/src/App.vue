<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'

import ChatRuntimeBanner from '@/components/ChatRuntimeBanner.vue'
import DesktopOnlyNotice from '@/components/DesktopOnlyNotice.vue'
import StartSplash from '@/components/StartSplash.vue'
import Toast from '@/components/ui/toast/Toast.vue'
import SignInView from '@/components/SignInView.vue'
import { authGate } from '@/lib/auth-gate'
import { loadBranding } from '@/lib/branding'
import { getRuntime, type ChatRuntime } from '@/lib/api'
import { phoneNow, watchPhoneViewport } from '@/lib/desktop-only'
import { noticeFor } from '@/lib/errors'
import { session } from '@/lib/session'
import type { Auth } from '@/lib/session'

const redirectMarker = 'auth.redirected'

const chatRuntime = ref<ChatRuntime | null>(null)
const runtimeError = ref('')
const auth = ref<Auth | null>(null)
const configured = ref(false)
const ready = ref(false)
const phone = ref(phoneNow(window.matchMedia.bind(window)))
let stopPhoneWatch: (() => void) | null = null

// Sign-in completes on the API, not here: the callback path belongs to the Go
// service, so the shell has no route to special-case and no code to exchange.
const view = computed(() => {
  if (phone.value) {
    return 'desktop-only'
  }
  if (!ready.value) {
    return 'loading'
  }
  const current = auth.value?.state
  return authGate({
    configured: configured.value,
    state: current?.kind ?? 'signed-out',
    unreachable: current?.kind === 'signed-out' && Boolean(current.message),
  })
})

const state = computed(() => auth.value?.state)

const chromeProps = computed(() => ({
  subject: state.value && 'subject' in state.value ? state.value.subject : undefined,
  email: state.value && 'email' in state.value ? state.value.email : undefined,
  permissions: state.value && 'permissions' in state.value ? state.value.permissions : [],
  signedInAt: state.value && 'signedInAt' in state.value ? state.value.signedInAt : undefined,
  onSignOut: signOut,
}))

onMounted(() => {
  stopPhoneWatch = watchPhoneViewport(window.matchMedia.bind(window), (isPhone) => {
    phone.value = isPhone
  })
  if (phone.value) {
    void loadBranding()
    ready.value = true
    return
  }
  void (async () => {
    const [, who] = await Promise.all([loadBranding(), session()])
    auth.value = who
    configured.value = who !== null
    ready.value = true
  })()
})

onUnmounted(() => {
  stopPhoneWatch?.()
  stopPhoneWatch = null
})

// Load the runtime whenever the app becomes visible, not only at mount: signing
// in happens away from this page and returns to it.
let loadedRuntime = false
watch(
  view,
  (v) => {
    if (v === 'redirect') {
      redirectToAuth()
      return
    }
    if (v === 'app') {
      clearRedirectMarker()
      if (!loadedRuntime) {
        loadedRuntime = true
        void loadRuntime()
      }
      landOnConversation()
    }
  },
  { immediate: true },
)

// landOnConversation returns a signed-in browser to its last conversation, unless
// the URL already names one: a deliberate visit is never overridden.
function landOnConversation() {
  const current = auth.value?.state
  if (current?.kind !== 'signed-in' || !current.conversationID) {
    return
  }
  const params = new URLSearchParams(window.location.search)
  if (params.has('conversation_id')) {
    return
  }
  params.set('conversation_id', current.conversationID)
  window.history.replaceState(null, '', `${window.location.pathname}?${params.toString()}`)
}

// redirectToAuth sends a browser without a session to the auth server, the only
// place a password is entered. The guard lives in sessionStorage, not a module
// variable: a failed redirect returns here, and a variable would strand the reader.
function redirectToAuth() {
  if (redirectAlreadySent()) {
    return
  }
  try {
    sessionStorage.setItem(redirectMarker, '1')
  } catch {
    // Storage can be disabled; the redirect still happens once per load.
  }
  const returnTo = window.location.pathname + window.location.search
  window.location.assign(`/v1/auth/login?return_to=${encodeURIComponent(returnTo)}`)
}

function redirectAlreadySent(): boolean {
  try {
    return sessionStorage.getItem(redirectMarker) === '1'
  } catch {
    return false
  }
}

/** clearRedirectMarker lets a signed-in browser be redirected again later. */
function clearRedirectMarker() {
  try {
    sessionStorage.removeItem(redirectMarker)
  } catch {
    // Nothing to clear.
  }
}

async function loadRuntime() {
  try {
    const body = await getRuntime()
    chatRuntime.value = body.chat ?? null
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
    <DesktopOnlyNotice v-if="view === 'desktop-only'" />

    <StartSplash
      v-else-if="view === 'loading' || view === 'redirect'"
      :stage="view === 'redirect' ? 'Taking you to sign in' : 'Loading'"
    />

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

    <template v-else-if="view === 'app'">
      <ChatRuntimeBanner :runtime="chatRuntime" :load-error="runtimeError" />
      <router-view v-slot="{ Component }" class="min-h-0 flex-1">
        <component :is="Component" v-bind="chromeProps" />
      </router-view>
    </template>
    <!-- Mounted at the root rather than per view: a failure while signing in or
         loading the runtime has nowhere of its own to appear, and one mount point
         keeps the toast from stacking when a view remounts. -->
    <Toast />
  </div>
</template>
