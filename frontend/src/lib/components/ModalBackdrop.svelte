<script>
  import { tick } from 'svelte';
  import { portal as portalAction } from '../actions/portal.js';
  import { createOverlayScope, mountOverlay, overlayOwnsFocus, overlayHasFocusedControl, isFocusEligible, tabStops } from '../utils/overlayScope.js';

  let {
    show = $bindable(false),
    opacity = 0.5,
    blur = 2,
    extraFilter = '',
    spotlight = null,
    spotlightPanelWidth = 'auto',
    returnFocus = null,
    zIndex = 50,
    portal = false,
    align = 'center',
    paddingTop = '',
    scrollable = false,
    closeOnClick = true,
    closeOnEscape = true,
    ariaLabelledBy = undefined,
    ariaLabel = undefined,
    initialFocus = /** @type {string | false} */ ('[data-autofocus], [autofocus]'),
    focusOnOpen = true,
    backdropElement = $bindable(null),
    class: className = '',
    dataTestid = undefined,
    id = undefined,
    onBackdropClick = undefined,
    onKeydown = undefined,
    onclose = undefined,
    children = undefined,
  } = $props();

  const scope = createOverlayScope();
  const instanceId = $props.id();
  const titleId = `${instanceId}-title`;
  let headingId = $state(undefined);
  let validExplicitId = $state(undefined);
  const bgStyle = $derived(`rgba(0, 0, 0, ${opacity})`);
  const filterStyle = $derived([blur > 0 ? `blur(${blur}px)` : '', extraFilter].filter(Boolean).join(' ') || 'none');
  const layoutClasses = $derived(align === 'center' ? 'flex items-center justify-center p-4'
    : align === 'top' ? `flex items-start justify-center ${paddingTop}${scrollable ? ' overflow-y-auto' : ''}` : '');

  let highlight = $state.raw(null);

  $effect(() => {
    if (!show || !spotlight?.target || !spotlight.viewport) {
      highlight = null;
      return;
    }
    const { target, viewport, topInset = 0 } = spotlight;
    function measure() {
      const box = target.getBoundingClientRect();
      const clip = viewport.getBoundingClientRect();
      const left = Math.max(0, clip.left, box.left);
      const right = Math.min(window.innerWidth, clip.right, box.right);
      const top = Math.max(0, clip.top + topInset, box.top);
      const bottom = Math.min(window.innerHeight, clip.bottom, box.bottom);
      if (right <= left || bottom <= top) {
        highlight = null;
        return;
      }
      const spaceRight = window.innerWidth - right;
      const reserved = Math.min(right, window.innerWidth - left) + 12;
      const padding = spotlightPanelWidth === 'auto' ? null
        : `clamp(0px, ${2 * reserved}px + ${spotlightPanelWidth} - 100vw, 100vw - ${spotlightPanelWidth})`;
      highlight = {
        left, top, width: right - left, height: bottom - top,
        paddingLeft: spaceRight > left ? padding : null,
        paddingRight: spaceRight > left ? null : padding,
        clipPath: `polygon(evenodd, 0 0, 100% 0, 100% 100%, 0 100%, 0 0,
          ${left}px ${top}px, ${right}px ${top}px, ${right}px ${bottom}px,
          ${left}px ${bottom}px, ${left}px ${top}px)`,
      };
    }
    const observer = new ResizeObserver(measure);
    observer.observe(viewport);
    observer.observe(target);
    window.addEventListener('resize', measure);
    window.addEventListener('scroll', measure, true);
    measure();
    return () => {
      observer.disconnect();
      window.removeEventListener('resize', measure);
      window.removeEventListener('scroll', measure, true);
    };
  });

  function resolveName(root) {
    const explicit = ariaLabelledBy?.split(/\s+/).filter(Boolean);
    validExplicitId = explicit?.every((id) => document.getElementById(id)) ? ariaLabelledBy : undefined;
    const heading = [...scope.headings, ...root.querySelectorAll('h1, h2, h3, [data-dialog-title]')]
      .find((element) => element.closest('[role="dialog"]') === root && element.textContent.trim());
    if (heading && !heading.id) heading.id = titleId;
    headingId = heading?.id;
  }

  $effect(() => {
    if (backdropElement) resolveName(backdropElement);
  });

  function manageOverlay(root) {
    const teardown = mountOverlay(scope, root, handleKeydown);
    if (returnFocus) scope.trigger = returnFocus;
    let mounted = true;
    resolveName(root);
    const names = new MutationObserver(() => resolveName(root));
    names.observe(root, { childList: true, subtree: true, characterData: true });
    void tick().then(() => {
      if (!mounted || !focusOnOpen || !overlayOwnsFocus(root) || overlayHasFocusedControl(root)) return;
      const preferred = typeof initialFocus === 'string' ? root.querySelector(initialFocus) : null;
      const target = initialFocus === false ? root : isFocusEligible(preferred) ? preferred : tabStops(root)[0] || root;
      target.focus({ preventScroll: true });
    });
    return { destroy() { mounted = false; names.disconnect(); teardown(); } };
  }

  function handleClick(event) {
    if (!overlayOwnsFocus(backdropElement) || event.target !== event.currentTarget) return;
    onBackdropClick?.(event);
    // Editing dialogs opt out of outside-click dismissal to avoid losing input.
    if (show && closeOnClick && !event.defaultPrevented) close();
  }

  function handleKeydown(event) {
    onKeydown?.(event);
    if (show && !event.defaultPrevented && closeOnEscape && event.key === 'Escape') {
      event.preventDefault();
      close();
    }
  }

  function close() {
    if (!show) return;
    show = false;
    onclose?.();
  }
</script>

{#if show}
  <!-- Keyboard dispatch is shared across this root and its owned portals. -->
  <!-- svelte-ignore a11y_click_events_have_key_events -->
  <div
    use:portalAction={portal ? document.body : null}
    bind:this={backdropElement}
    use:manageOverlay
    {id}
    class="fixed inset-0 {layoutClasses} focus:outline-none {className}"
    style:z-index={zIndex}
    style:background-color={highlight ? null : bgStyle}
    style:backdrop-filter={highlight ? null : filterStyle}
    style:padding-left={highlight?.paddingLeft}
    style:padding-right={highlight?.paddingRight}
    onclick={handleClick}
    role="dialog"
    aria-modal="true"
    aria-labelledby={validExplicitId || (!ariaLabel ? headingId : undefined)}
    aria-label={!validExplicitId ? ariaLabel : undefined}
    data-testid={dataTestid}
    tabindex="-1"
  >
    {#if highlight}
      <div
        aria-hidden="true"
        class="pointer-events-none fixed inset-0 -z-10"
        style:background-color={bgStyle}
        style:backdrop-filter={filterStyle}
        style:clip-path={highlight.clipPath}
      ></div>
      <div
        aria-hidden="true"
        data-testid="modal-spotlight"
        class="spotlight pointer-events-none fixed -z-10 rounded"
        style:--accent={spotlight?.color || 'var(--ds-interactive)'}
        style:left="{highlight.left}px"
        style:top="{highlight.top}px"
        style:width="{highlight.width}px"
        style:height="{highlight.height}px"
      ></div>
    {/if}
    {@render children?.()}
  </div>
{/if}

<style>
  .spotlight {
    background: color-mix(in srgb, var(--accent) 5%, transparent);
    box-shadow:
      0 0 0 2px var(--accent),
      0 0 0 5px color-mix(in srgb, var(--ds-surface) 55%, transparent),
      0 0 32px color-mix(in srgb, var(--accent) 35%, transparent);
  }
</style>
