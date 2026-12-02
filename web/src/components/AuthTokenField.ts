import { getToken, setToken } from '../lib/api';

export function mountAuthTokenField(root: HTMLElement): void {
  const label = document.createElement('label');
  label.textContent = 'Access token';
  const input = document.createElement('input');
  input.type = 'password';
  input.name = 'auth_token';
  input.autocomplete = 'off';
  input.setAttribute('aria-label', 'Access token');
  input.value = getToken();
  input.addEventListener('change', () => {
    setToken(input.value.trim());
  });
  label.append(input);
  root.replaceChildren(label);
}

export function focusAuthTokenField(root: HTMLElement): void {
  const input = root.querySelector('input[type="password"]');
  if (input instanceof HTMLInputElement) {
    input.focus();
  }
}