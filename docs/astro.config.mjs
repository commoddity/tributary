import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';

export default defineConfig({
  site: 'https://commoddity.github.io',
  base: '/tributary',
  integrations: [
    starlight({
      title: 'Tributary',
      sidebar: [
        { label: 'Overview', link: '/' },
        { label: 'Getting started', slug: 'getting-started' },
        { label: 'Architecture', slug: 'architecture' },
        {
          label: 'Self-hosting',
          items: ['self-hosting', 'self-hosting/auth'],
        },
        {
          label: 'Concepts',
          items: [
            'concepts/chunking',
            'concepts/retrieval',
            'concepts/display-policy',
            'concepts/citations',
            'concepts/web-app',
            'concepts/research',
          ],
        },
        {
          label: 'Reference',
          items: [
            'reference/document-contract',
            'reference/ingest-api',
            'reference/search-api',
            'reference/mcp',
            'reference/sse',
            'reference/configuration',
            'reference/cli',
            'reference/schema',
            'reference/method-documents',
            'reference/admin',
          ],
        },
        { label: 'Evaluation', slug: 'evaluation' },
        {
          label: 'Decisions',
          items: [{ autogenerate: { directory: 'decisions' } }],
        },
        { label: 'Roadmap', slug: 'roadmap' },
      ],
    }),
  ],
});
