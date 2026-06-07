import {existsSync, readFileSync} from 'node:fs';
import {join} from 'node:path';
import {fileURLToPath} from 'node:url';

const root = fileURLToPath(new URL('..', import.meta.url));

function readJson(path) {
  return JSON.parse(readFileSync(path, 'utf8'));
}

function assert(condition, message) {
  if (!condition) {
    throw new Error(message);
  }
}

const appInfoPath = join(root, 'appinfo.json');
const publicAppInfoPath = join(root, 'public', 'appinfo.json');
const distIndexPath = join(root, 'dist', 'index.html');
const ilibManifestPath = join(root, 'resources', 'ilibmanifest.json');

assert(existsSync(appInfoPath), 'appinfo.json is required for webOS packaging.');
assert(existsSync(publicAppInfoPath), 'public/appinfo.json must mirror webOS metadata.');
assert(existsSync(ilibManifestPath), 'resources/ilibmanifest.json is required by the Enact webOS bundle.');
assert(existsSync(distIndexPath), 'dist/index.html is missing. Run npm run build before npm run test:webos-smoke.');

const appInfo = readJson(appInfoPath);
const publicAppInfo = readJson(publicAppInfoPath);

assert(appInfo.id === publicAppInfo.id, 'appinfo ids must match.');
assert(appInfo.main === 'index.html', 'webOS appinfo main must point to index.html.');
assert(appInfo.type === 'web', 'webOS appinfo type must be web.');
assert(appInfo.title && appInfo.title.length > 0, 'webOS appinfo title is required.');

const distIndex = readFileSync(distIndexPath, 'utf8');
assert(
  distIndex.includes('/assets/') || distIndex.includes('./assets/'),
  'dist/index.html should reference built Vite assets.'
);

console.log(`webOS smoke passed for ${appInfo.id} (${appInfo.title})`);
