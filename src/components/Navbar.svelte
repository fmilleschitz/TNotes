<script lang="ts">
  import { onMount } from 'svelte';
  import { PROJECT } from '../data/content';
  import Icons from './Icons.svelte';

  interface Props {
    onOpenPalette: () => void;
  }

  let { onOpenPalette }: Props = $props();

  let scrolled = $state(false);
  let scrollProgress = $state(0);
  let mobileMenuOpen = $state(false);

  const navLinks = [
    { href: '#features', label: 'Capabilities' },
    { href: '#workflows', label: 'Git and teams' },
    { href: '#themes', label: 'Themes' },
    { href: '#architecture', label: 'Architecture' },
    { href: '#get-started', label: 'Build' },
  ];

  onMount(() => {
    const updateScroll = () => {
      const y = window.scrollY;
      scrolled = y > 10;
      const docHeight = document.documentElement.scrollHeight - window.innerHeight;
      scrollProgress = docHeight > 0 ? Math.min(1, Math.max(0, y / docHeight)) : 0;
    };
    updateScroll();
    window.addEventListener('scroll', updateScroll, { passive: true });
    return () => window.removeEventListener('scroll', updateScroll);
  });

  function closeMobile() {
    mobileMenuOpen = false;
  }
</script>

<header class="site-nav" class:scrolled>
  <div class="read-progress" style={`transform: scaleX(${scrollProgress})`}></div>

  <div class="wrap nav-row">
    <a href="#top" class="brand" aria-label="TNotes home">
      <svg width="26" height="26" viewBox="0 0 64 64" fill="none" aria-hidden="true">
        <rect x="4" y="4" width="56" height="56" rx="14" fill="#151c2c" stroke="#2d3b55" stroke-width="2" />
        <path d="M18 21H46M32 21V45" stroke="#f8fafc" stroke-width="4.5" stroke-linecap="round" />
        <circle cx="45" cy="43" r="4" fill="#38bdf8" />
      </svg>
      <span class="brand-word">{PROJECT.name}</span>
      <span class="version-note">{PROJECT.version}</span>
    </a>

    <nav class="nav-links" aria-label="Primary">
      {#each navLinks as link}
        <a href={link.href} class="nav-link">{link.label}</a>
      {/each}
    </nav>

    <div class="nav-controls">
      <button
        type="button"
        class="cmd-btn"
        onclick={onOpenPalette}
        title="Open command palette (Ctrl+K)"
      >
        <Icons name="search" size={14} />
        <span class="cmd-text">Commands</span>
        <span class="keycap">Ctrl K</span>
      </button>

      <a
        href={PROJECT.repoUrl}
        target="_blank"
        rel="noopener noreferrer"
        class="repo-link"
      >
        <Icons name="github" size={15} />
        <span>GitHub</span>
      </a>

      <button
        type="button"
        class="menu-btn"
        aria-label={mobileMenuOpen ? 'Close menu' : 'Open menu'}
        aria-expanded={mobileMenuOpen}
        onclick={() => (mobileMenuOpen = !mobileMenuOpen)}
      >
        <Icons name={mobileMenuOpen ? 'x' : 'menu'} size={19} />
      </button>
    </div>
  </div>

  {#if mobileMenuOpen}
    <div class="mobile-sheet">
      <div class="wrap mobile-list">
        {#each navLinks as link}
          <a href={link.href} class="mobile-item" onclick={closeMobile}>{link.label}</a>
        {/each}
        <button
          type="button"
          class="mobile-item"
          onclick={() => {
            closeMobile();
            onOpenPalette();
          }}
        >
          Open command palette
        </button>
        <a
          href={PROJECT.repoUrl}
          target="_blank"
          rel="noopener noreferrer"
          class="action-primary mobile-cta"
          onclick={closeMobile}
        >
          <Icons name="github" size={16} />
          <span>View repository on GitHub</span>
        </a>
      </div>
    </div>
  {/if}
</header>

<style>
  .site-nav {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    z-index: 60;
    height: 64px;
    display: flex;
    align-items: center;
    background: rgba(11, 14, 20, 0.82);
    backdrop-filter: blur(12px);
    -webkit-backdrop-filter: blur(12px);
    border-bottom: 1px solid transparent;
    transition: border-color 0.2s ease, background-color 0.2s ease;
  }

  .site-nav.scrolled {
    background: rgba(11, 14, 20, 0.94);
    border-bottom-color: var(--rule);
  }

  .read-progress {
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    height: 2px;
    background: var(--cobalt);
    transform-origin: 0 50%;
    pointer-events: none;
  }

  .nav-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 20px;
  }

  .brand {
    display: inline-flex;
    align-items: center;
    gap: 9px;
    color: var(--ink);
  }

  .brand-word {
    font-size: 16.5px;
    font-weight: 600;
    letter-spacing: -0.02em;
  }

  .version-note {
    font-size: 12.5px;
    color: var(--slate-muted);
    padding: 1px 7px;
    border-radius: 5px;
    background: var(--sheet-muted);
  }

  .nav-links {
    display: flex;
    align-items: center;
    gap: 4px;
  }

  .nav-link {
    font-size: 14px;
    font-weight: 500;
    color: var(--graphite);
    padding: 6px 11px;
    border-radius: 7px;
    transition: color 0.15s ease, background-color 0.15s ease;
  }

  .nav-link:hover {
    color: var(--ink);
    background: rgba(255, 255, 255, 0.06);
  }

  .nav-controls {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .cmd-btn {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    height: 36px;
    padding: 0 7px 0 11px;
    border-radius: 8px;
    border: 1px solid var(--rule-strong);
    background: var(--sheet);
    color: var(--graphite);
    font-size: 13px;
    cursor: pointer;
    transition: border-color 0.16s ease, color 0.16s ease;
  }

  .cmd-btn:hover {
    border-color: #425270;
    color: var(--ink);
  }

  .repo-link {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    height: 36px;
    padding: 0 13px;
    border-radius: 8px;
    font-size: 13.5px;
    font-weight: 500;
    background: var(--sheet-muted);
    border: 1px solid var(--rule-strong);
    color: var(--ink);
    transition: background-color 0.16s ease, border-color 0.16s ease;
  }

  .repo-link:hover {
    background: #222c42;
    border-color: #475978;
  }

  .menu-btn {
    display: none;
    align-items: center;
    justify-content: center;
    width: 36px;
    height: 36px;
    border-radius: 8px;
    border: 1px solid var(--rule-strong);
    background: var(--sheet);
    color: var(--ink);
    cursor: pointer;
  }

  .mobile-sheet {
    position: fixed;
    top: 64px;
    left: 0;
    right: 0;
    background: var(--sheet);
    border-bottom: 1px solid var(--rule);
    padding: 14px 0 20px 0;
    box-shadow: 0 20px 44px -12px rgba(0, 0, 0, 0.65);
  }

  .mobile-list {
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  .mobile-item {
    display: block;
    width: 100%;
    text-align: left;
    padding: 10px 8px;
    border: none;
    background: transparent;
    color: var(--ink);
    font-size: 15px;
    font-weight: 500;
    cursor: pointer;
  }

  .mobile-cta {
    margin-top: 10px;
    width: 100%;
  }

  @media (max-width: 960px) {
    .nav-links,
    .cmd-text {
      display: none;
    }
    .menu-btn {
      display: inline-flex;
    }
  }

  @media (max-width: 520px) {
    .cmd-btn {
      display: none;
    }
  }
</style>
