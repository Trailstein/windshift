import {
  draggable,
  dropTargetForElements,
} from '@atlaskit/pragmatic-drag-and-drop/element/adapter';
import { autoScrollForElements } from '@atlaskit/pragmatic-drag-and-drop-auto-scroll/element';
import { extractClosestEdge } from '@atlaskit/pragmatic-drag-and-drop-hitbox/closest-edge';
import { getContext, setContext, tick } from 'svelte';
import { VIRTUAL_SCROLL_CONTEXT } from '../virtualization/types';
import { registerReorderable } from './reorderableDrag.js';

const dashboardDrag = Symbol('dashboardDrag');

export function getDashboardWidgetDrag() {
  return getContext(dashboardDrag);
}

export function createDashboardWidgetDrag({ canMove, canAdd, onMoveWidget, onDropWidget }) {
  const scope = Symbol('dashboard');
  const scrollRoot = getContext(VIRTUAL_SCROLL_CONTEXT);
  const handles = new Map();
  let dragging = $state(false);
  let overSection = $state(null);
  let anchor = $state(null);
  let edge = $state(null);

  $effect(() => {
    const element = scrollRoot?.element;
    if (!element || !canMove()) return;
    return autoScrollForElements({
      element,
      canScroll: ({ source }) => source.data.scope === scope,
      getAllowedAxis: () => 'vertical',
    });
  });

  function clearTarget() {
    overSection = null;
    anchor = null;
    edge = null;
  }

  function endDrag() {
    dragging = false;
    clearTarget();
  }

  function catalogCard(element, widgetType) {
    const destroy = draggable({
      element,
      canDrag: canAdd,
      getInitialData: () => ({ scope, widgetType }),
      onDragStart: () => {
        dragging = true;
        element.style.opacity = '0.5';
      },
      onDrop: () => {
        element.style.opacity = '';
        endDrag();
      },
    });
    return { destroy };
  }

  function handle(dragHandle, widgetId) {
    const element = dragHandle.closest('[data-widget-wrapper]');
    handles.set(widgetId, dragHandle);
    const unregister = registerReorderable({
      element,
      dragHandle,
      getDragData: () => ({ scope, widgetId }),
      getDropData: () => ({ targetId: widgetId }),
      allowedEdges: ['left', 'right', 'top', 'bottom'],
      canDrop: ({ source }) => source.data.scope === scope && !!source.data.widgetId && canMove(),
      onDragStart: () => {
        dragging = true;
      },
      onDragEnd: endDrag,
    });
    return {
      destroy() {
        unregister();
        if (handles.get(widgetId) === dragHandle) handles.delete(widgetId);
      },
    };
  }

  function section(element, sectionId) {
    function accepts({ source }) {
      return source.data.scope === scope && (source.data.widgetId ? canMove() : canAdd());
    }

    function highlight({ source, location }) {
      const target = location.current.dropTargets[0].data;
      overSection = sectionId;
      anchor = target.targetId === source.data.widgetId ? null : target.targetId;
      edge = extractClosestEdge(target);
    }

    const destroy = dropTargetForElements({
      element,
      canDrop: accepts,
      onDragEnter: highlight,
      onDrag: highlight,
      onDragLeave: () => {
        if (overSection === sectionId) clearTarget();
      },
      onDrop: ({ source, location }) => {
        if (!accepts({ source })) return;
        const { widgetId, widgetType } = source.data;
        if (!widgetId) {
          onDropWidget(sectionId, widgetType);
          return;
        }
        const target = location.current.dropTargets[0].data;
        const side = extractClosestEdge(target);
        onMoveWidget({
          widgetId,
          sectionId,
          targetId: target.targetId,
          after: side === 'right' || side === 'bottom',
        });
      },
    });
    return { destroy };
  }

  async function keydown(event, widgetId) {
    if (!canMove() || event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
    const step = { ArrowUp: -1, ArrowLeft: -1, ArrowDown: 1, ArrowRight: 1 }[event.key];
    if (!step) return;
    event.preventDefault();
    event.stopPropagation();
    onMoveWidget({ widgetId, step });
    await tick();
    handles.get(widgetId)?.focus();
  }

  return setContext(dashboardDrag, {
    canMove,
    catalogCard,
    handle,
    section,
    keydown,
    edgeFor: (widgetId) => (anchor === widgetId ? edge : null),
    sectionStyle: (sectionId) => {
      if (!dragging) return '';
      return overSection === sectionId
        ? 'outline: 2px solid var(--ds-border-focused); background-color: var(--ds-surface-hovered);'
        : 'outline: 2px dashed var(--ds-border);';
    },
  });
}
