<script lang="ts">
  import { PROJECT } from '../data/content';
  import Icons from './Icons.svelte';
  import WorkspaceMockup from './WorkspaceMockup.svelte';

  interface Props {
    activeThemeId: string;
    onSelectTheme: (id: string) => void;
    onOpenPalette: () => void;
  }

  let { activeThemeId, onSelectTheme, onOpenPalette }: Props = $props();
</script>

<section id="top" class="hero">
  <div class="wrap">
    <!-- Asymmetric editorial opening: headline on left, human pitch & actions on right -->
    <div class="hero-grid">
      <div class="hero-left hero-stagger-1">
        <h1 class="display-title">
          Technical documentation, written offline and stored in Git.
        </h1>
      </div>

      <div class="hero-right hero-stagger-2">
        <p class="hero-lead">
          TNotes is a native desktop editor built with Go, Wails v2, Svelte 5, and CodeMirror 6.
          Edit Markdown and LaTeX math side by side, search reusable code notes with SQLite FTS5,
          and review GitHub or GitLab pull requests directly beside your text.
        </p>

        <div class="hero-actions">
          <a
            href={PROJECT.repoUrl}
            target="_blank"
            rel="noopener noreferrer"
            class="action-primary"
          >
            <Icons name="github" size={17} />
            <span>View on GitHub</span>
          </a>

          <a href="#get-started" class="action-secondary">
            <span>Build from source</span>
          </a>
        </div>

        <p class="hero-note">
          Windows (~11 MB installer) and Linux, source-available under FSL-1.1-ALv2.
          <button type="button" class="inline-cmd" onclick={onOpenPalette}>
            Try command palette (Ctrl K)
          </button>
        </p>
      </div>
    </div>

    <!-- Single bold centerpiece: live interactive TNotes desktop instrument -->
    <div class="instrument-stage hero-stagger-3">
      <div class="stage-caption">
        <span>Edit Markdown and LaTeX on the left, drag the split divider, switch tabs, or click the theme swatches.</span>
      </div>
      <WorkspaceMockup {activeThemeId} {onSelectTheme} />
    </div>
  </div>
</section>

<style>
  .hero {
    padding: 120px 0 88px 0;
  }

  .hero-grid {
    display: grid;
    grid-template-columns: minmax(0, 1.2fr) minmax(0, 0.92fr);
    gap: 44px;
    align-items: end;
    margin-bottom: 52px;
  }

  .display-title {
    margin: 0;
    font-size: clamp(2.35rem, 4.7vw, 4rem);
    font-weight: 600;
    line-height: 1.06;
    letter-spacing: -0.038em;
    color: var(--ink);
  }

  .hero-right {
    display: flex;
    flex-direction: column;
    gap: 20px;
  }

  .hero-lead {
    margin: 0;
    max-width: 52ch;
    font-size: 1.03rem;
    line-height: 1.64;
    color: var(--graphite);
  }

  .hero-actions {
    display: flex;
    align-items: center;
    gap: 10px;
    flex-wrap: wrap;
  }

  .hero-note {
    margin: 0;
    font-size: 13.5px;
    color: var(--slate-muted);
    line-height: 1.55;
  }

  .inline-cmd {
    display: inline-block;
    border: none;
    background: transparent;
    padding: 0;
    margin-top: 2px;
    color: var(--cobalt);
    font-size: inherit;
    font-weight: 500;
    cursor: pointer;
    text-decoration: underline;
    text-underline-offset: 3px;
  }

  .inline-cmd:hover {
    color: var(--cobalt-hover);
  }

  .instrument-stage {
    width: 100%;
    min-width: 0;
  }

  .stage-caption {
    margin-bottom: 12px;
    font-size: 13.5px;
    color: var(--slate-muted);
  }

  @media (max-width: 960px) {
    .hero-grid {
      grid-template-columns: 1fr;
      gap: 22px;
      margin-bottom: 36px;
    }
  }

  @media (max-width: 600px) {
    .hero {
      padding: 96px 0 60px 0;
    }
    .display-title {
      font-size: clamp(1.95rem, 8.2vw, 2.5rem);
    }
  }
</style>
