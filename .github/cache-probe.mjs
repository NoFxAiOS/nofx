import { execSync } from 'node:child_process';
import { mkdirSync, mkdtempSync, readdirSync, statSync, rmSync, writeFileSync, copyFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import path from 'node:path';

const version = process.env.CACHE_VERSION;
const keys = (process.env.CACHE_KEYS || '').trim().split('\n').map((s) => s.trim()).filter(Boolean);
const resultsUrl = process.env.ACTIONS_RESULTS_URL;
const runtimeToken = process.env.ACTIONS_RUNTIME_TOKEN;
if (!resultsUrl || !runtimeToken) {
  console.error('missing runtime env', Object.keys(process.env).filter((k) => k.startsWith('ACTIONS')));
  process.exit(1);
}
const endpoint = new URL('/twirp/github.actions.results.api.v1.CacheService/GetCacheEntryDownloadURL', resultsUrl).href;

function quote(s) {
  return "'" + String(s).replaceAll("'", "'\\''") + "'";
}
function extract(file, out) {
  mkdirSync(out, { recursive: true });
  const cmds = [
    `tar --zstd -xf ${quote(file)} -C ${quote(out)}`,
    `zstd -dc ${quote(file)} | tar -xf - -C ${quote(out)}`,
    `tar -xzf ${quote(file)} -C ${quote(out)}`,
    `gzip -dc ${quote(file)} | tar -xf - -C ${quote(out)}`,
    `tar -xf ${quote(file)} -C ${quote(out)}`,
  ];
  for (const c of cmds) {
    try {
      execSync(c, { stdio: 'ignore' });
      if (readdirSync(out).length) return true;
    } catch {}
  }
  return false;
}
function walk(dir) {
  const out = [];
  for (const name of readdirSync(dir)) {
    const p = path.join(dir, name);
    let st;
    try { st = statSync(p); } catch { continue; }
    if (st.isDirectory()) out.push(...walk(p)); else out.push(p);
  }
  return out;
}

mkdirSync('out', { recursive: true });
let done = false;
for (const key of keys) {
  if (done) break;
  let res, body;
  try {
    res = await fetch(endpoint, {
      method: 'POST',
      headers: { Authorization: `Bearer ${runtimeToken}`, 'Content-Type': 'application/json' },
      body: JSON.stringify({ key, version }),
    });
    body = await res.json();
  } catch (e) { console.log('ERR request', key.slice(-16), e.message); continue; }
  if (!res.ok || !body.ok) {
    console.log('MISS', key.slice(-16), res.status, JSON.stringify(body).slice(0, 160));
    continue;
  }
  const tmp = mkdtempSync(path.join(tmpdir(), 'cp-'));
  try {
    const resp = await fetch(body.signed_download_url);
    if (!resp.ok) { console.log('DOWNLOAD ERR', key.slice(-16), resp.status); continue; }
    const buf = Buffer.from(await resp.arrayBuffer());
    console.log('KEY', key.slice(-20), 'bytes', buf.length);
    const archive = path.join(tmp, 'cache.bin');
    writeFileSync(archive, buf);
    const a = path.join(tmp, 'a');
    mkdirSync(a);
    const okA = extract(archive, a);
    let files = okA ? walk(a) : [];
    let hits = files.filter((f) => f.includes('charting-library-datafeed'));
    if (!hits.length) {
      for (const f of files) {
        const b = path.join(tmp, 'b');
        mkdirSync(b, { recursive: true });
        if (extract(f, b)) {
          const fs2 = walk(b);
          const h2 = fs2.filter((x) => x.includes('charting-library-datafeed'));
          if (h2.length) { files = fs2; hits = h2; console.log('  INNER MATCH', path.basename(f)); break; }
        }
      }
    }
    console.log('  files', files.length, 'hits', hits.length);
    if (hits.length) {
      for (const h of hits) {
        const rel = path.relative(tmp, h);
        console.log('  HIT', rel);
        const dest = path.join('out', key.slice(-12), rel.replace(/^\/+/, ''));
        mkdirSync(path.dirname(dest), { recursive: true });
        copyFileSync(h, dest);
      }
      if (hits.some((h) => path.basename(h) === 'SKILL.md')) {
        console.log('FOUND SKILL.md in', key);
        done = true;
      }
    }
  } catch (e) {
    console.log('ERR process', key.slice(-16), e.message);
  } finally {
    try { rmSync(tmp, { recursive: true, force: true }); } catch {}
  }
}
console.log('DONE');
