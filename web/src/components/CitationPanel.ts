import type { CitationPayload } from '../lib/api';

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

  if (citation.deep_link) {
    const link = document.createElement('a');
    link.href = citation.deep_link;
    link.textContent = 'Open passage';
    card.append(link);
  }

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