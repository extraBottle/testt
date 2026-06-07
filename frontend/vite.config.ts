import react from '@vitejs/plugin-react';
import {fileURLToPath} from 'node:url';
import {defineConfig} from 'vite';

const ilibBrowserEntry = fileURLToPath(new URL('./node_modules/ilib/lib/ilib.js', import.meta.url));
const ilibPackageEntry = fileURLToPath(new URL('./node_modules/ilib/index.js', import.meta.url));
const ilibOptionalPlatformStub = '\0ilib-optional-platform-stub';
const ilibOptionalPlatforms = new Set([
  './lib/ilib-qt.js',
  './lib/ilib-rhino.js',
  './lib/ilib-ringo.js'
]);

export default defineConfig({
  base: './',
  plugins: [
    {
      name: 'ilib-browser-platform',
      resolveId(source, importer) {
        if (importer === ilibPackageEntry && ilibOptionalPlatforms.has(source)) {
          return ilibOptionalPlatformStub;
        }

        return null;
      },
      load(id) {
        if (id === ilibOptionalPlatformStub) {
          return 'module.exports = {};';
        }

        return null;
      }
    },
    react()
  ],
  define: {
    global: 'globalThis'
  },
  resolve: {
    alias: [
      {
        find: /^ilib$/,
        replacement: ilibBrowserEntry
      },
      {
        find: ilibPackageEntry,
        replacement: ilibBrowserEntry
      }
    ]
  },
  optimizeDeps: {
    rolldownOptions: {
      plugins: [
        {
          name: 'ilib-browser-platform',
          resolveId(source, importer) {
            if (importer === ilibPackageEntry && ilibOptionalPlatforms.has(source)) {
              return ilibOptionalPlatformStub;
            }

            return null;
          },
          load(id) {
            if (id === ilibOptionalPlatformStub) {
              return 'module.exports = {};';
            }

            return null;
          }
        }
      ]
    }
  },
  build: {
    outDir: 'dist',
    sourcemap: true
  }
});
