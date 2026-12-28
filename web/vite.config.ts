import { fileURLToPath } from 'node:url';
import { buildRevision } from '@autumnsgrove/shell/node';
import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vitest/config';

const webRoot = fileURLToPath(new URL('.', import.meta.url));

export default defineConfig(async () => ({
  plugins: [
    await sveltekit({
      adapter: adapter({ fallback: 'index.html' }),
      version: { name: buildRevision(webRoot) },
      csp: {
        mode: 'hash',
        directives: {
          'default-src': ['self'],
          'script-src': ['self'],
          'style-src': ['self', 'unsafe-inline'],
          'img-src': ['self', 'data:'],
          'font-src': ['self'],
          'connect-src': ['self'],
          'manifest-src': ['self'],
          // Who may frame the app is the server's header: a meta tag cannot say it.
          'frame-src': ['none'],
          'base-uri': ['self'],
          'form-action': ['self'],
          'object-src': ['none'],
        },
      },
    }),
  ],
  test: { include: ['src/**/*.test.ts'], environment: 'node' },
}));
