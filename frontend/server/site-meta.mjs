// The tags a link unfurler reads, written into the served shell.
//
// A crawler fetches the HTML and never runs the app, so `og:` tags set by a script
// are invisible to it. This module rewrites the shell the static server sends.
import { classify } from './spa-policy.mjs';

const escapeAttr = (value) =>
  String(value)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;');

const escapeText = (value) => String(value).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');

const TITLE = /<title>[\s\S]*?<\/title>/i;

const ICON_LINK = /<link\s+rel="icon"[^>]*>/i;

const FALLBACK_META = {
  name: 'Tributary',
  description: 'Search a corpus and ask questions with cited answers.',
  image_path: '/v1/branding/favicon',
  indexable: false,
};

/** robotsDirective is the meta tag a crawler reads on a page it should skip. */
export const noindexTag = '<meta name="robots" content="noindex, nofollow, noarchive, nosnippet, noimageindex" />';

/** robotsHeader is the response header, which covers a response with no head. */
export const noindexHeader = 'noindex, nofollow, noarchive, nosnippet, noimageindex';

/** absoluteImage turns the API's relative path into a URL a crawler can fetch. */
export function absoluteImage(imagePath, origin) {
  if (!imagePath) return '';
  if (/^https?:\/\//i.test(imagePath)) return imagePath;
  return origin.replace(/\/+$/, '') + (imagePath.startsWith('/') ? imagePath : `/${imagePath}`);
}

const NARROW_MARKS = ['/v1/branding/favicon'];

// A mark is taller than it is wide and a preview crops it to a wide box, so a
// small card shows it whole; an uploaded image is already the wide shape.
function cardFor(imagePath) {
  return NARROW_MARKS.includes(imagePath) ? 'summary' : 'summary_large_image';
}

/** metaTags renders the tags, escaped, in the order a crawler prefers. */
export function metaTags(meta, origin) {
  const name = meta.name || FALLBACK_META.name;
  const description = meta.description || FALLBACK_META.description;
  const image = absoluteImage(meta.image_path || FALLBACK_META.image_path, origin);
  const tags = [
    `<meta property="og:type" content="website" />`,
    `<meta property="og:site_name" content="${escapeAttr(name)}" />`,
    `<meta property="og:title" content="${escapeAttr(name)}" />`,
    `<meta property="og:description" content="${escapeAttr(description)}" />`,
    `<meta name="description" content="${escapeAttr(description)}" />`,
    `<meta name="twitter:card" content="${cardFor(meta.image_path)}" />`,
    `<meta name="twitter:title" content="${escapeAttr(name)}" />`,
    `<meta name="twitter:description" content="${escapeAttr(description)}" />`,
  ];
  if (image) {
    tags.push(`<meta property="og:image" content="${escapeAttr(image)}" />`);
    tags.push(`<meta property="og:image:alt" content="${escapeAttr(name)}" />`);
    tags.push(`<meta name="twitter:image" content="${escapeAttr(image)}" />`);
  }
  return tags.join('\n    ');
}

/**
 * renderShell writes the instance's own name and tags into the served HTML, and a
 * robots directive when the instance is not meant to be found.
 */
export function renderShell(html, meta, origin) {
  const name = meta?.name || FALLBACK_META.name;
  const resolved = meta ?? FALLBACK_META;
  const tags = resolved.indexable === false ? `${noindexTag}\n    ${metaTags(resolved, origin)}` : metaTags(resolved, origin);
  const withTitle = TITLE.test(html)
    ? html.replace(TITLE, `<title>${escapeText(name)}</title>`)
    : html.replace(/<head>/i, `<head>\n    <title>${escapeText(name)}</title>`);
  const withIcon = iconLink(withTitle, resolved);
  if (/<head>/i.test(withIcon)) {
    return withIcon.replace(/<head>/i, (head) => `${head}\n    ${tags}`);
  }
  return `${tags}\n${withIcon}`;
}

/**
 * iconLink names the tab icon with the branding's own version. The build ships one
 * unversioned `<link rel="icon">`; a branded instance replaces it, because a
 * browser that has an icon URL already cached keeps painting that icon until the
 * new bytes arrive, which is the flash of the previous mark on a rebrand.
 */
function iconLink(html, meta) {
  const version = meta?.favicon_version || '';
  const href = version ? `/v1/branding/favicon?v=${encodeURIComponent(version)}` : '/v1/branding/favicon';
  const link = `<link rel="icon" href="${escapeAttr(href)}" />`;
  if (ICON_LINK.test(html)) return html.replace(ICON_LINK, link);
  return html.replace(/<head>/i, `<head>\n    ${link}`);
}

/** originFor builds the public origin from the request the proxy forwarded. */
export function originFor(req) {
  const proto = firstHeader(req.headers['x-forwarded-proto']) || (req.socket?.encrypted ? 'https' : 'http');
  const host = firstHeader(req.headers['x-forwarded-host']) || firstHeader(req.headers.host) || 'localhost';
  return `${proto}://${host}`;
}

function firstHeader(value) {
  if (Array.isArray(value)) return value[0];
  return typeof value === 'string' ? value.split(',')[0].trim() : '';
}

export { classify };
