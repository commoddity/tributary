import { readFileSync } from 'node:fs';

import { describe, expect, it } from 'vitest';

describe('production image', () => {
  it('serves dist through the static server and points the proxy at the API', () => {
    const docker = readFileSync(new URL('../../docker/frontend.Dockerfile', import.meta.url), 'utf8');
    const prodAt = docker.lastIndexOf('AS prod');
    expect(prodAt).toBeGreaterThan(0);
    const prod = docker.slice(prodAt);
    expect(prod).toContain('ENV TRIBUTARY_API_ORIGIN=http://tributary:8080');
    expect(prod).toContain('COPY --from=build --chown=node:node /app/dist ./dist');
    expect(prod).toContain('COPY --from=build --chown=node:node /app/server ./server');
    expect(prod).toContain('CMD ["node", "server/static.mjs"]');
  });
});
