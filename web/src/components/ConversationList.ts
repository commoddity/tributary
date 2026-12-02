import { APIError, listConversations } from '../lib/api';
import { ensureAuthTokenField, focusAuthTokenField } from './AuthTokenField';

export function mountConversationList(root: HTMLElement): void {
  ensureAuthTokenField();

  const status = document.createElement('p');
  status.className = 'list-status';
  status.setAttribute('role', 'status');

  const banner = document.createElement('div');
  banner.className = 'chat-banner';
  banner.setAttribute('role', 'alert');

  const listRegion = document.createElement('section');
  listRegion.setAttribute('aria-label', 'Conversations');
  listRegion.setAttribute('aria-busy', 'false');

  root.replaceChildren(status, banner, listRegion);

  async function load() {
    listRegion.setAttribute('aria-busy', 'true');
    banner.textContent = '';
    banner.className = 'chat-banner';
    listRegion.replaceChildren();
    status.textContent = 'Loading…';
    try {
      const rows = await listConversations();
      status.textContent = '';
      if (rows.length === 0) {
        const empty = document.createElement('p');
        empty.textContent = 'No conversations yet. ';
        const link = document.createElement('a');
        link.href = '/';
        link.textContent = 'Start on Chat';
        empty.append(link);
        listRegion.append(empty);
        return;
      }
      const list = document.createElement('ul');
      list.className = 'conversation-list';
      for (const row of rows) {
        const li = document.createElement('li');
        const link = document.createElement('a');
        link.href = `/?conversation_id=${encodeURIComponent(row.id)}`;
        link.textContent = new Date(row.updated_at).toLocaleString();
        const meta = document.createElement('span');
        meta.className = 'conversation-id';
        meta.textContent = row.id;
        li.append(link, meta);
        list.append(li);
      }
      listRegion.append(list);
    } catch (err) {
      status.textContent = '';
      if (err instanceof APIError && err.status === 401) {
        banner.textContent = 'Sign in with a valid access token.';
        banner.className = 'chat-banner chat-banner-error';
        focusAuthTokenField();
        return;
      }
      const message = err instanceof Error ? err.message : 'Could not load conversations.';
      banner.textContent = message;
      banner.className = 'chat-banner chat-banner-error';
    } finally {
      listRegion.setAttribute('aria-busy', 'false');
    }
  }

  void load();
}