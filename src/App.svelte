<script lang="ts">
  import { onMount } from 'svelte';
  import Navbar from './components/Navbar.svelte';
  import Hero from './components/Hero.svelte';
  import FeaturesBento from './components/FeaturesBento.svelte';
  import GitWorkflowSection from './components/GitWorkflowSection.svelte';
  import ThemeShowcase from './components/ThemeShowcase.svelte';
  import ArchitectureSection from './components/ArchitectureSection.svelte';
  import GetStarted from './components/GetStarted.svelte';
  import Footer from './components/Footer.svelte';
  import CommandPaletteModal from './components/CommandPaletteModal.svelte';
  import Icons from './components/Icons.svelte';

  let activeThemeId = $state('midnight');
  let paletteOpen = $state(false);
  let toastMessage = $state('');
  let toastTimer: ReturnType<typeof setTimeout> | undefined;

  function notify(msg: string) {
    toastMessage = msg;
    if (toastTimer) clearTimeout(toastTimer);
    toastTimer = setTimeout(() => {
      toastMessage = '';
    }, 2400);
  }

  function handleKeyDown(e: KeyboardEvent) {
    const mod = e.ctrlKey || e.metaKey;
    if (mod && e.key.toLowerCase() === 'k') {
      e.preventDefault();
      paletteOpen = !paletteOpen;
    }
  }

  onMount(() => {
    const hash = window.location.hash.slice(1);
    if (hash) {
      requestAnimationFrame(() => {
        document.getElementById(hash)?.scrollIntoView({ behavior: 'instant' });
      });
    }
  });
</script>

<svelte:window onkeydown={handleKeyDown} />

<div class="site-shell">
  <Navbar onOpenPalette={() => (paletteOpen = true)} />

  <main>
    <Hero
      {activeThemeId}
      onSelectTheme={(id) => (activeThemeId = id)}
      onOpenPalette={() => (paletteOpen = true)}
    />
    <FeaturesBento />
    <GitWorkflowSection />
    <ThemeShowcase
      {activeThemeId}
      onSelectTheme={(id) => (activeThemeId = id)}
    />
    <ArchitectureSection />
    <GetStarted />
  </main>

  <Footer />

  <CommandPaletteModal
    open={paletteOpen}
    {activeThemeId}
    onClose={() => (paletteOpen = false)}
    onSelectTheme={(id) => (activeThemeId = id)}
    onNotify={notify}
  />

  {#if toastMessage}
    <div class="site-toast" role="status" aria-live="polite">
      <Icons name="check" size={14} />
      <span>{toastMessage}</span>
    </div>
  {/if}
</div>

<style>
  .site-shell {
    min-height: 100vh;
    display: flex;
    flex-direction: column;
    overflow-x: clip;
  }

  main {
    flex: 1;
  }

  .site-toast {
    position: fixed;
    bottom: 24px;
    right: 24px;
    z-index: 150;
    display: inline-flex;
    align-items: center;
    gap: 8px;
    padding: 10px 15px;
    border-radius: 8px;
    background: var(--sheet-muted);
    border: 1px solid var(--cobalt-ring);
    color: var(--ink);
    font-size: 13.5px;
    font-weight: 500;
    box-shadow: 0 18px 40px -12px rgba(0, 0, 0, 0.65);
    animation: toastSlide 0.2s var(--ease-standard);
  }

  @keyframes toastSlide {
    from { opacity: 0; transform: translateY(8px); }
    to { opacity: 1; transform: translateY(0); }
  }
</style>
