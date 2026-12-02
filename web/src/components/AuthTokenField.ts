import { getToken, setToken } from '../lib/api';

let wired = false;

const LOCAL_DEV_TOKEN = 'dev';

function isLocalDevHost(): boolean {
  const h = window.location.hostname;
  return h === 'localhost' || h === '127.0.0.1';
}

function wireInput(input: HTMLInputElement): void {
  const stored = getToken();
  if (stored) {
    input.value = stored;
  } else if (input.value.trim()) {
    setToken(input.value.trim());
  } else if (isLocalDevHost()) {
    input.value = LOCAL_DEV_TOKEN;
    setToken(LOCAL_DEV_TOKEN);
  }
  const save = (): void => {
    setToken(input.value.trim());
  };
  input.addEventListener('input', save);
  input.addEventListener('change', save);
}

/** Binds the layout token field or creates one under root when missing. */
export function ensureAuthTokenField(root?: HTMLElement): void {
  if (wired) {
    return;
  }
  const existing = document.getElementById('auth-token-input');
  if (existing instanceof HTMLInputElement) {
    wireInput(existing);
    wired = true;
    return;
  }
  if (root) {
    mountAuthTokenField(root);
    wired = true;
  }
}

export function mountAuthTokenField(root: HTMLElement): void {
  const label = document.createElement('label');
  label.textContent = 'Access token';
  const input = document.createElement('input');
  input.type = 'text';
  input.id = 'auth-token-input';
  input.name = 'auth_token';
  input.autocomplete = 'off';
  input.spellcheck = false;
  input.setAttribute('aria-label', 'Access token');
  input.placeholder = 'dev';
  wireInput(input);
  label.append(input);
  root.replaceChildren(label);
  wired = true;
}

export function focusAuthTokenField(root?: HTMLElement): void {
  const input =
    document.getElementById('auth-token-input') ??
    root?.querySelector('#auth-token-input, input[name="auth_token"]');
  if (input instanceof HTMLInputElement) {
    input.focus();
  }
}