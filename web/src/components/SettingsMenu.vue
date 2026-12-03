<script setup lang="ts">
import { MenuIcon } from '@lucide/vue'

import TokenField from '@/components/TokenField.vue'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
</script>

<template>
  <DropdownMenu :modal="false">
    <DropdownMenuTrigger as-child>
      <Button type="button" variant="ghost" size="icon" aria-label="Settings" title="Settings">
        <MenuIcon />
      </Button>
    </DropdownMenuTrigger>
    <DropdownMenuContent align="end" class="w-64" @keydown.stop>
      <DropdownMenuLabel>Settings</DropdownMenuLabel>
      <DropdownMenuSeparator />
      <TokenField />
    </DropdownMenuContent>
  </DropdownMenu>
</template>
