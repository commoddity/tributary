import type { CitationPayload } from '../lib/api';
import { citationPresentation } from '../lib/links';
import { mountAudioPlayer, mountYouTubeEmbed } from './MediaPlayer';

function withChunkId(href: string, chunkId?: number): string {
  if (!chunkId) {
    return href;
  }
  try {
    const u = new URL(href, 'http://local');
    if (!u.searchParams.has('chunk_id')) {
      u.searchParams.set('chunk_id', String(chunkId));
    }
    return `${u.pathname}${u.search}`;
  } catch {
    return href;
  }
}

function citationActionLabel(citation: CitationPayload): string {
  const title = citation.title ?? 'Source';
  return `Citation ${citation.n}: ${title}`;
}

function appendSectionPath(card: HTMLElement, sectionPath: string[]): void {
  const p = document.createElement('p');
  p.className = 'citation-section-path';
  p.textContent = sectionPath.join(' > ');
  card.append(p);
}

function renderCitationAction(card: HTMLElement, citation: CitationPayload): void {
  const presentation = citationPresentation(citation.kind, citation.deep_link, citation.locator);
  const label = citationActionLabel(citation);

  switch (presentation.kind) {
    case 'none':
      return;
    case 'external': {
      const link = document.createElement('a');
      link.href = presentation.href;
      link.textContent = presentation.label;
      link.target = '_blank';
      link.rel = 'noopener noreferrer';
      card.append(link);
      return;
    }
    case 'reader': {
      const link = document.createElement('a');
      link.href = withChunkId(presentation.href, citation.chunk_id);
      link.textContent = 'Open in reader';
      card.append(link);
      return;
    }
    case 'youtube-embed':
      mountYouTubeEmbed(card, presentation.embedUrl, label);
      return;
    case 'audio':
      mountAudioPlayer(card, presentation.src, presentation.startSec, label);
      return;
    case 'text-only':
      appendSectionPath(card, presentation.sectionPath);
      return;
    default: {
      const _exhaustive: never = presentation;
      return _exhaustive;
    }
  }
}

export function renderCitationCard(citation: CitationPayload): HTMLElement {
  const card = document.createElement('article');
  card.className = 'citation-card';
  card.setAttribute('aria-labelledby', `citation-${citation.n}`);

  const heading = document.createElement('h3');
  heading.id = `citation-${citation.n}`;
  heading.textContent = `[${citation.n}] ${citation.title ?? 'Source'}`;
  card.append(heading);

  const quote = document.createElement('blockquote');
  quote.textContent = citation.quote;
  card.append(quote);

  const meta = document.createElement('p');
  meta.className = 'citation-meta';
  const parts: string[] = [];
  if (citation.source) {
    parts.push(citation.source);
  }
  if (citation.published_at) {
    parts.push(citation.published_at);
  }
  meta.textContent = parts.join(' · ');
  card.append(meta);

  renderCitationAction(card, citation);

  return card;
}

export function renderCitationList(
  container: HTMLElement,
  citations: Iterable<CitationPayload>,
  activeN?: number,
): void {
  container.replaceChildren();
  for (const c of citations) {
    const card = renderCitationCard(c);
    if (activeN === c.n) {
      card.classList.add('citation-card-active');
    }
    container.append(card);
  }
}