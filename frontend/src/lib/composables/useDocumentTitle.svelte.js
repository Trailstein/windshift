import { onDestroy } from 'svelte';
import { brandStore } from '../stores/brand.svelte.js';

const views = [];

function updateTitle() {
  const title = views.findLast((view) => view.title)?.title;
  document.title = title ? `${title} - ${brandStore.siteTitle}` : brandStore.siteTitle;
}

/** @param {() => string | undefined} getTitle */
export function useDocumentTitle(getTitle) {
  const view = { title: '' };
  views.push(view);
  $effect(() => {
    view.title = getTitle()?.trim() || '';
    updateTitle();
  });
  onDestroy(() => {
    views.splice(views.indexOf(view), 1);
    updateTitle();
  });
}
