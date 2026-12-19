<script setup lang="ts">
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import { useFavourites } from '@/composables/useFavourites'

const { pendingRemove, confirmRemove, cancelRemove } = useFavourites()
</script>

<template>
  <ConfirmDialog
    :open="pendingRemove !== null"
    title="Remove from favourites?"
    :description="`“${pendingRemove?.title || 'this document'}” will be removed from your saved list.`"
    confirm-label="Remove"
    cancel-label="Cancel"
    destructive
    testid="favourite-remove-prompt"
    confirm-testid="favourite-remove-confirm"
    cancel-testid="favourite-remove-cancel"
    @update:open="(open) => !open && cancelRemove()"
    @confirm="confirmRemove"
  />
</template>
