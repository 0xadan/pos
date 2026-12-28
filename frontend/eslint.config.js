// eslint plano: JS + TypeScript + Svelte (T-PC1-08).
import js from '@eslint/js'
import ts from 'typescript-eslint'
import svelte from 'eslint-plugin-svelte'
import globals from 'globals'
import svelteConfig from './svelte.config.js'

export default ts.config(
  { ignores: ['dist/', 'node_modules/', 'test-results/', 'playwright-report/', 'src-tauri/'] },
  js.configs.recommended,
  ...ts.configs.recommended,
  ...svelte.configs.recommended,
  {
    languageOptions: { globals: { ...globals.browser, ...globals.node } },
  },
  {
    files: ['**/*.svelte', '**/*.svelte.ts'],
    languageOptions: {
      parserOptions: { parser: ts.parser, extraFileExtensions: ['.svelte'], svelteConfig },
    },
  },
  // F-104: la lógica no depende de la capa visual (ADR 0028), y las dependencias van en un solo sentido:
  // componentes -> (stores y teclado) -> lib; stores y teclado se pueden importar entre sí. Los import() dinámicos no se revisan. Las pruebas quedan afuera: comparan contra lo que se ve.
  {
    files: ['src/lib/**', 'src/stores/**', 'src/teclado/**'],
    ignores: ['**/*.test.ts', 'src/lib/testdata/**'],
    rules: {
      'no-restricted-imports': ['error', { patterns: [{ group: ['**/components/**', '**/views/**'], message: 'La lógica no importa de la capa visual: mové lo compartido a lib/.' }] }],
    },
  },
  {
    files: ['src/lib/**'],
    ignores: ['**/*.test.ts', 'src/lib/testdata/**'],
    rules: {
      'no-restricted-imports': ['error', { patterns: [{ group: ['**/components/**', '**/views/**', '**/teclado/**', '**/stores/**'], message: 'lib/ no importa de teclado/, stores/ ni de la capa visual.' }] }],
    },
  },
  {
    rules: {
      '@typescript-eslint/no-unused-vars': ['error', { argsIgnorePattern: '^_', varsIgnorePattern: '^_' }],
    },
  },
)
