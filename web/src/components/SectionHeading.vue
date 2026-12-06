<script setup lang="ts">
/**
 * A section heading in the research surfaces.
 *
 * The display face is what separates a page into parts at a glance; body-weight
 * headings at the same size as the prose read as one grey block, which is what
 * made a long plan card hard to navigate. Aboreto is self-hosted (`@fontsource`
 * in `style.css`), so this stays inside the CSP's `default-src 'self'`.
 *
 * `note` is the one place instructional prose belongs: below the rule, in
 * italics, so a reader can tell a direction from the plan's own content. It is
 * deliberately not a slot — a slot invites paragraphs of body text back under a
 * heading, which is the pattern this replaces.
 */
defineProps<{
  title: string
  /** A direction to the reader, shown in italics under the heading. */
  note?: string
}>()
</script>

<template>
  <div class="border-t pt-4">
    <h3 class="font-display text-xs tracking-[0.14em] uppercase">{{ title }}</h3>
    <p v-if="note" class="text-muted-foreground mt-1 text-xs italic">{{ note }}</p>
    <slot />
  </div>
</template>
