import { SvelteSet } from 'svelte/reactivity';

export function createBoardCardRegistry() {
  const elements = new Map();
  const itemIds = new WeakMap();
  const visibleIds = new SvelteSet();
  const observer =
    typeof IntersectionObserver === 'undefined'
      ? null
      : new IntersectionObserver(updateVisibility, { rootMargin: '200px', threshold: 0 });

  function updateVisibility(entries) {
    for (const { target, isIntersecting } of entries) {
      const id = itemIds.get(target);
      if (elements.get(id) !== target) continue;
      if (isIntersecting) visibleIds.add(id);
      else visibleIds.delete(id);
    }
  }

  function register(element, itemId) {
    if (elements.has(itemId)) visibleIds.delete(itemId);
    elements.set(itemId, element);
    itemIds.set(element, itemId);
    if (observer) observer.observe(element);
    else visibleIds.add(itemId);

    return {
      destroy() {
        observer?.unobserve(element);
        itemIds.delete(element);
        if (elements.get(itemId) !== element) return;
        elements.delete(itemId);
        visibleIds.delete(itemId);
      },
    };
  }

  function destroy() {
    observer?.disconnect();
    elements.clear();
    visibleIds.clear();
  }

  return { register, visibleIds, get: (id) => elements.get(id), destroy };
}
