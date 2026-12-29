// Serves the built app the way the Go server does: files from build/, and index.html for any other
// path, so the client router can answer /recipes/1 on a reload.
import { createServer } from 'node:http';
import { readFile } from 'node:fs/promises';
import { extname, join, normalize } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = fileURLToPath(new URL('../build/', import.meta.url));
const port = Number(process.argv[2] ?? 4173);

const types = {
  '.html': 'text/html; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.json': 'application/json',
  '.woff2': 'font/woff2',
  '.svg': 'image/svg+xml',
  '.png': 'image/png',
  '.ico': 'image/x-icon',
  '.webmanifest': 'application/manifest+json',
  '.txt': 'text/plain; charset=utf-8',
};

createServer(async (req, res) => {
  const url = new URL(req.url ?? '/', 'http://127.0.0.1');
  let path = normalize(decodeURIComponent(url.pathname)).replace(/^\/+/, '');
  if (path === '') path = 'index.html';
  if (path.startsWith('..')) {
    res.writeHead(404).end();
    return;
  }
  let body;
  let served = path;
  try {
    body = await readFile(join(root, path));
  } catch {
    served = 'index.html';
    body = await readFile(join(root, 'index.html'));
  }
  res.writeHead(200, { 'Content-Type': types[extname(served)] ?? 'application/octet-stream' });
  res.end(body);
}).listen(port, '127.0.0.1', () => {
  console.log(`serving ${root} on http://127.0.0.1:${port}`);
});
