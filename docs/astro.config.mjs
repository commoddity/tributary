import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';
import mermaid from 'astro-mermaid';

export default defineConfig({
  site: 'https://commoddity.github.io',
  base: '/tributary',
  integrations: [
    // Mermaid must run before Starlight so fenced ```mermaid blocks become
    // client-rendered diagrams instead of plain code. Bundled locally — no CDN.
    // Pin mermaid to 10.x in package.json: 11+ pulls langium → vscode-jsonrpc
    // deep imports that Vite 8's exports check rejects at build time.
    mermaid({
      autoTheme: true,
      enableLog: false,
    }),
    starlight({
      title: 'Tributary',
      sidebar: [
        { label: 'Overview', link: '/' },
        { label: 'Getting started', slug: 'getting-started' },
        { label: 'Architecture', slug: 'architecture' },
        {
          label: 'Self-hosting',
          items: ['self-hosting', 'self-hosting/auth', 'self-hosting/releases', 'self-hosting/split-deployment'],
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
            'concepts/tuning-retrieval',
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
            'reference/debug-export',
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
