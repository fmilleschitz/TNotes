import type { Action } from 'svelte/action';

/**
 * Triggers a callback once when an element enters the viewport.
 * Used intentionally for data-driven visual reveals (such as proportional size bars).
 */
export const onVisible: Action<HTMLElement, () => void> = (node, callback) => {
  if (typeof IntersectionObserver === 'undefined') {
    callback();
    return {};
  }

  const observer = new IntersectionObserver(
    (entries) => {
      for (const entry of entries) {
        if (entry.isIntersecting) {
          callback();
          observer.unobserve(node);
        }
      }
    },
    { threshold: 0.25 }
  );

  observer.observe(node);

  return {
    destroy() {
      observer.disconnect();
    },
  };
};
