import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';

export default defineConfig({
  site: 'https://commoddity.github.io',
  base: '/tributary',
  integrations: [
    starlight({
      title: 'Tributary',
      sidebar: [{ label: 'Overview', link: '/' }],
    }),
  ],
});
