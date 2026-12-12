import js from '@eslint/js'
import tseslint from 'typescript-eslint'
import pluginVue from 'eslint-plugin-vue'
import globals from 'globals'

// Scope: the TypeScript and Vue this repo owns. Vendored registries
// (components/ui, ai-elements) and build output are excluded, because their
// style is the registry's and a diff there is not ours to write.
//
// The comment rules mirror .cursor/rules/comments.mdc where ESLint can express
// them. scripts/lint-comments.py reads the text, so the two never disagree about
// a marker or a trailing comment.
export default tseslint.config(
  {
    ignores: [
      'dist/**',
      'node_modules/**',
      'public/**',
      'server/*.mjs',
      'src/components/ui/**',
      'src/components/ai-elements/**',
      'test-results/**',
      'playwright-report/**',
    ],
  },
  js.configs.recommended,
  ...tseslint.configs.recommended,
  ...pluginVue.configs['flat/recommended'],
  {
    files: ['src/**/*.{ts,vue}', 'e2e/**/*.ts', 'server/**/*.test.ts'],
    languageOptions: {
      globals: { ...globals.browser, ...globals.node },
      parserOptions: {
        parser: tseslint.parser,
        extraFileExtensions: ['.vue'],
      },
    },
    rules: {
      'no-warning-comments': ['error', { terms: ['todo', 'fixme', 'hack', 'xxx'] }],
      'no-inline-comments': 'error',
      'spaced-comment': ['error', 'always', { markers: ['/'] }],
      'no-useless-assignment': 'error',
      // Markup layout belongs to the formatter; these only fight the existing
      // component style, and the repo keeps attributes on one line.
      'vue/multi-word-component-names': 'off',
      'vue/max-attributes-per-line': 'off',
      'vue/singleline-html-element-content-newline': 'off',
      'vue/multiline-html-element-content-newline': 'off',
      'vue/html-self-closing': 'off',
      'vue/html-indent': 'off',
      'vue/html-closing-bracket-newline': 'off',
      'vue/first-attribute-linebreak': 'off',
      '@typescript-eslint/no-explicit-any': 'error',
      '@typescript-eslint/no-unused-vars': [
        'error',
        { argsIgnorePattern: '^_', varsIgnorePattern: '^_' },
      ],
    },
  },
  {
    files: ['src/**/*.test.ts', 'e2e/**/*.ts', 'server/**/*.test.ts'],
    rules: {
      '@typescript-eslint/no-non-null-assertion': 'off',
    },
  },
)
