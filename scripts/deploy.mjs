import { execFileSync } from 'node:child_process';
import { cpSync, existsSync, mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';

const TARGET_BRANCH = 'gh-pages';
const rootDir = resolve(import.meta.dirname, '..');
const distDir = join(rootDir, 'dist');
const dryRun = process.argv.includes('--dry-run');

function git(args, cwd = rootDir, options = {}) {
  return execFileSync('git', args, {
    cwd,
    encoding: 'utf8',
    stdio: ['ignore', 'pipe', 'pipe'],
    ...options,
  }).trim();
}

function gitInherit(args, cwd = rootDir) {
  execFileSync('git', args, { cwd, stdio: 'inherit' });
}

function tryGit(args, cwd = rootDir) {
  try {
    return { ok: true, stdout: git(args, cwd) };
  } catch {
    return { ok: false, stdout: '' };
  }
}

// 1. Validate built dist/ output so source files can never be deployed by mistake
const distIndexPath = join(distDir, 'index.html');
if (!existsSync(distIndexPath)) {
  console.error('Error: dist/index.html not found. Run "bun run build" first.');
  process.exit(1);
}

const distIndexHtml = readFileSync(distIndexPath, 'utf8');
if (distIndexHtml.includes('/src/main.ts')) {
  console.error('Error: dist/index.html appears to be unbuilt source HTML. Aborting deploy.');
  process.exit(1);
}

// 2. Read origin URL & source commit metadata from the main repository
const remoteUrl = git(['remote', 'get-url', 'origin']);
const userName = tryGit(['config', 'user.name']).stdout;
const userEmail = tryGit(['config', 'user.email']).stdout;

const headRes = tryGit(['rev-parse', '--short', 'HEAD']);
const dirty = tryGit(['status', '--porcelain']).stdout.length > 0;
const sourceRef = headRes.ok ? `${headRes.stdout}${dirty ? '-dirty' : ''}` : 'uncommitted';
const commitMessage = `Deploy TNotes website (${sourceRef})`;

// 3. Assemble clean gh-pages commit in an isolated temporary directory
const tmpDir = mkdtempSync(join(tmpdir(), 'tnotes-gh-pages-'));

try {
  git(['init', '-b', TARGET_BRANCH], tmpDir);
  git(['remote', 'add', 'origin', remoteUrl], tmpDir);

  if (userName) git(['config', 'user.name', userName], tmpDir);
  if (userEmail) git(['config', 'user.email', userEmail], tmpDir);

  console.log(`Fetching ${TARGET_BRANCH} from ${remoteUrl}...`);
  const fetched = tryGit(['fetch', '--depth', '1', 'origin', TARGET_BRANCH], tmpDir);
  const hasRemoteBranch = fetched.ok;

  if (hasRemoteBranch) {
    git(['checkout', '-B', TARGET_BRANCH, 'FETCH_HEAD'], tmpDir);
    for (const entry of readdirSync(tmpDir)) {
      if (entry === '.git') continue;
      rmSync(join(tmpDir, entry), { recursive: true, force: true });
    }
  }

  cpSync(distDir, tmpDir, { recursive: true });
  writeFileSync(join(tmpDir, '.nojekyll'), '');

  git(['add', '-A'], tmpDir);

  if (hasRemoteBranch) {
    const diffCheck = tryGit(['diff', '--cached', '--quiet'], tmpDir);
    if (diffCheck.ok) {
      console.log(`No changes compared to origin/${TARGET_BRANCH} — nothing to deploy.`);
      process.exit(0);
    }
  }

  const stat = git(['diff', '--cached', '--shortstat'], tmpDir);
  console.log(`Staged changes for ${TARGET_BRANCH}: ${stat || 'initial commit'}`);

  if (dryRun) {
    console.log(`[dry-run] Would commit "${commitMessage}" and push to origin/${TARGET_BRANCH}.`);
    process.exit(0);
  }

  git(['commit', '-m', commitMessage], tmpDir);
  console.log(`Pushing ${TARGET_BRANCH} to ${remoteUrl}...`);
  gitInherit(['push', 'origin', TARGET_BRANCH], tmpDir);

  tryGit(['fetch', '--quiet', 'origin', TARGET_BRANCH]);
  console.log(`Deployed successfully to ${TARGET_BRANCH}.`);
} finally {
  rmSync(tmpDir, { recursive: true, force: true });
}
