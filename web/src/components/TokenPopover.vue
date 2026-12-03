<script setup lang="ts">
import { onMounted, ref } from 'vue'

import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { getToken, setToken } from '@/lib/api'
import { shouldAutofillDevToken } from '@/lib/dev-token'

const token = ref(getToken())

onMounted(() => {
  if (shouldAutofillDevToken(location.hostname, getToken())) {
    setToken('dev')
    token.value = 'dev'
  }
})

function onInput(event: Event) {
  const value = (event.target as HTMLInputElement).value
  setToken(value)
  token.value = value
}
</script>

<template>
  <Popover>
    <PopoverTrigger aria-label="Access token" type="button">
      Token
    </PopoverTrigger>
    <PopoverContent>
      <label>
        Access token
        <input :value="token" @input="onInput">
      </label>
    </PopoverContent>
  </Popover>
</template>
