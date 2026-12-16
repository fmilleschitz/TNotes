<script lang="ts">
  import { PROJECT } from '../data/content';
  import Icons from './Icons.svelte';
</script>

<footer class="site-footer">
  <div class="wrap footer-row">
    <div class="footer-left">
      <a href="#top" class="footer-brand">
        <svg width="22" height="22" viewBox="0 0 64 64" fill="none" aria-hidden="true">
          <rect x="4" y="4" width="56" height="56" rx="14" fill="#151c2c" stroke="#2d3b55" stroke-width="2" />
          <path d="M18 21H46M32 21V45" stroke="#f8fafc" stroke-width="4.5" stroke-linecap="round" />
          <circle cx="45" cy="43" r="4" fill="#38bdf8" />
        </svg>
        <strong>{PROJECT.name}</strong>
      </a>
      <span class="footer-copy">© 2026 {PROJECT.author}. Licensed under FSL-1.1-ALv2.</span>
    </div>

    <div class="footer-links">
      <a href={PROJECT.repoUrl} target="_blank" rel="noopener noreferrer" class="gh-foot">
        <Icons name="github" size={14} />
        <span>github.com/fmilleschitz/TNotes</span>
      </a>
      <a href={PROJECT.readmeUrl} target="_blank" rel="noopener noreferrer">Documentation</a>
      <a href={PROJECT.issuesUrl} target="_blank" rel="noopener noreferrer">Issues</a>
      <a href={PROJECT.licenseUrl} target="_blank" rel="noopener noreferrer">License</a>
    </div>
  </div>
</footer>

<style>
  .site-footer {
    border-top: 1px solid var(--rule);
    background: #080a0f;
    padding: 28px 0;
  }

  .footer-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 20px;
    flex-wrap: wrap;
  }

  .footer-left {
    display: flex;
    align-items: center;
    gap: 16px;
    flex-wrap: wrap;
  }

  .footer-brand {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    font-size: 15px;
    color: var(--ink);
  }

  .footer-copy {
    font-size: 13.5px;
    color: var(--slate-muted);
  }

  .footer-links {
    display: flex;
    align-items: center;
    gap: 20px;
    flex-wrap: wrap;
    font-size: 13.5px;
    color: var(--graphite);
  }

  .footer-links a:hover {
    color: var(--cobalt);
  }

  .gh-foot {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    font-family: var(--font-mono);
    font-size: 12.5px;
    color: var(--ink);
  }
</style>
