<script>
  import ArrowUp from '@lucide/svelte/icons/arrow-up'
  import CalendarDays from '@lucide/svelte/icons/calendar-days'
  import CheckSquare from '@lucide/svelte/icons/check-square'
  import ChevronRight from '@lucide/svelte/icons/chevron-right'
  import Clock3 from '@lucide/svelte/icons/clock-3'
  import Copy from '@lucide/svelte/icons/copy'
  import GitBranch from '@lucide/svelte/icons/git-branch'
  import History from '@lucide/svelte/icons/history'
  import Info from '@lucide/svelte/icons/info'
  import Link2 from '@lucide/svelte/icons/link-2'
  import ListChecks from '@lucide/svelte/icons/list-checks'
  import MessageSquare from '@lucide/svelte/icons/message-square'
  import MoreHorizontal from '@lucide/svelte/icons/more-horizontal'
  import Send from '@lucide/svelte/icons/send'
  import Checkbox from '../../../lib/components/Checkbox.svelte'

  let criteria = $state([
    {
      id: 'permission',
      text: 'Only workspace administrators can publish a release.',
      checked: true,
    },
    {
      id: 'validation',
      text: 'Required release notes are validated before publishing.',
      checked: false,
    },
    {
      id: 'confirmation',
      text: 'The confirmation identifies the destination, audience, and every channel that will be notified.',
      checked: false,
    },
    {
      id: 'denial',
      text: 'People without publish permission cannot discover or invoke the action.',
      checked: true,
    },
  ])

  const activityTabs = [
    { id: 'comments', label: 'Comments', icon: MessageSquare, count: 3 },
    { id: 'time', label: 'Time tracking', icon: Clock3 },
    { id: 'details', label: 'Details', icon: Info },
    { id: 'history', label: 'History', icon: History },
  ]

  let activeTab = $state('comments')
  let completed = $derived(criteria.filter((criterion) => criterion.checked).length)
</script>

<div class="lab-page" data-testid="acceptance-criteria-lab">
  <div class="item-layout">
    <main class="item-main">
      <nav class="breadcrumbs" aria-label="Item breadcrumb">
        <span>Windshift</span>
        <ChevronRight aria-hidden="true" />
        <span>Q3 launch</span>
        <ChevronRight aria-hidden="true" />
        <span class="item-type"><CheckSquare aria-hidden="true" />Task</span>
        <span class="item-key">WIND-248</span>
        <button type="button" class="icon-button" aria-label="Copy item key" title="Copy item key">
          <Copy aria-hidden="true" />
        </button>
      </nav>

      <h1>Publish the mobile app release</h1>

      <section class="description-section" aria-labelledby="description-title">
        <h2 id="description-title">Description</h2>
        <p>
          Prepare the release candidate, complete the rollout checks, and publish the release notes.
          The release can proceed when every acceptance criterion below has been met.
        </p>
      </section>

      <section class="criteria-section">
        <div class="section-heading">
          <div class="section-title-group">
            <ListChecks aria-hidden="true" />
            <h2 id="acceptance-criteria-title">Acceptance criteria</h2>
          </div>
          <p class="criterion-count" aria-live="polite" aria-atomic="true">{completed} of {criteria.length} met</p>
        </div>

        <p id="acceptance-criteria-keyboard-hint" class="sr-only">
          Tab moves between criteria. Press Space to check or uncheck the focused criterion.
        </p>
        <div
          class="criteria-list"
          role="group"
          aria-labelledby="acceptance-criteria-title"
          aria-describedby="acceptance-criteria-keyboard-hint"
        >
          {#each criteria as criterion (criterion.id)}
            <Checkbox
              id="acceptance-criterion-{criterion.id}"
              bind:checked={criterion.checked}
              label={criterion.text}
              class="acceptance-criterion {criterion.checked ? 'is-checked' : ''}"
              dataTestid="acceptance-criterion-{criterion.id}"
            />
          {/each}
        </div>
      </section>

      <section class="linked-section" aria-labelledby="linked-items-title">
        <div class="section-heading">
          <div class="section-title-group">
            <Link2 aria-hidden="true" />
            <h2 id="linked-items-title">Linked items</h2>
          </div>
          <span class="section-count">2</span>
        </div>
        <div class="linked-list">
          <div class="linked-item">
            <span class="relation">Is blocked by</span>
            <span class="linked-key">WIND-241</span>
            <span class="linked-title">Confirm storefront metadata and release assets</span>
            <span class="linked-status done">Done</span>
          </div>
          <div class="linked-item">
            <span class="relation">Relates to</span>
            <span class="linked-key">WIND-236</span>
            <span class="linked-title">Coordinate customer launch communication</span>
            <span class="linked-status">In progress</span>
          </div>
        </div>
      </section>

      <section class="activity-section" aria-label="Item activity">
        <div class="activity-tabs" role="tablist" aria-label="Activity views">
          {#each activityTabs as tab (tab.id)}
            {@const TabIcon = tab.icon}
            <button
              type="button"
              role="tab"
              aria-selected={activeTab === tab.id}
              data-testid="acceptance-lab-tab-{tab.id}"
              class:active={activeTab === tab.id}
              onclick={() => (activeTab = tab.id)}
            >
              <TabIcon aria-hidden="true" />
              {tab.label}
              {#if tab.count}<span class="tab-count">{tab.count}</span>{/if}
            </button>
          {/each}
        </div>

        <div class="activity-panel" role="tabpanel" data-testid="acceptance-lab-activity-panel">
          {#if activeTab === 'comments'}
            <article class="comment">
              <span class="avatar avatar-teal" aria-hidden="true">MC</span>
              <div>
                <p class="comment-meta"><strong>Maya Chen</strong><span>Today, 09:42</span></p>
                <p>The release candidate is ready. I have verified the storefront checklist; the remaining publish checks are tracked above.</p>
              </div>
            </article>
            <article class="comment">
              <span class="avatar avatar-purple" aria-hidden="true">NW</span>
              <div>
                <p class="comment-meta"><strong>Noah Williams</strong><span>Today, 10:05</span></p>
                <p>I will confirm the notification copy before we publish.</p>
              </div>
            </article>
            <div class="comment-composer">
              <span class="avatar" aria-hidden="true">PS</span>
              <div class="composer-box">
                <p>Add a comment…</p>
                <div class="composer-actions">
                  <span>Use Markdown to format your comment</span>
                  <button type="button" aria-label="Send comment" title="Send comment"><Send aria-hidden="true" /></button>
                </div>
              </div>
            </div>
          {:else if activeTab === 'time'}
            <div class="activity-summary"><Clock3 aria-hidden="true" /><strong>2h 30m logged</strong><span>of a 4h estimate</span></div>
          {:else if activeTab === 'details'}
            <div class="activity-summary"><GitBranch aria-hidden="true" /><strong>Active today</strong><span>Due in 6 days</span></div>
          {:else}
            <div class="history-entry"><span class="avatar avatar-teal" aria-hidden="true">MC</span><p><strong>Maya Chen</strong> moved this item from In progress to In review.</p><span>09:42</span></div>
          {/if}
        </div>
      </section>
    </main>

    <aside class="details-sidebar" aria-label="Item details">
      <div class="details-heading">
        <h2>Details</h2>
        <button type="button" class="icon-button" aria-label="Item actions" title="Item actions"><MoreHorizontal aria-hidden="true" /></button>
      </div>

      <div class="detail-row">
        <span class="field-label">Status</span>
        <span class="status-badge"><span></span>In review</span>
      </div>
      <div class="detail-row">
        <span class="field-label">Priority</span>
        <span class="field-value"><ArrowUp class="priority-icon" aria-hidden="true" />High</span>
      </div>
      <div class="detail-row">
        <span class="field-label">Assignee</span>
        <span class="field-value"><span class="avatar avatar-small avatar-teal" aria-hidden="true">MC</span>Maya Chen</span>
      </div>
      <div class="detail-row">
        <span class="field-label">Team</span>
        <span class="field-value"><span class="team-dot"></span>Release team</span>
      </div>
      <div class="detail-row">
        <span class="field-label">Iteration</span>
        <span class="field-value">Release 4.8</span>
      </div>
      <div class="detail-row detail-row-labels">
        <span class="field-label">Labels</span>
        <span class="label-list"><span class="item-label">Release</span><span class="item-label">Mobile</span></span>
      </div>
      <div class="detail-row">
        <span class="field-label">Estimate</span>
        <span class="field-value">4h</span>
      </div>
      <div class="detail-row">
        <span class="field-label">Story points</span>
        <span class="field-value">3</span>
      </div>

      <div class="sidebar-divider"></div>
      <h3>Scheduling</h3>
      <div class="detail-row">
        <span class="field-label">Start date</span>
        <span class="field-value">Aug 8, 2026</span>
      </div>
      <div class="detail-row">
        <span class="field-label">Due date</span>
        <span class="field-value"><CalendarDays aria-hidden="true" />Aug 14, 2026</span>
      </div>

      <div class="sidebar-metadata">
        <p>Created August 4, 2026</p>
        <p>Updated 12 minutes ago</p>
      </div>
    </aside>
  </div>
</div>

<style>
  .lab-page {
    min-height: 100%;
    color: var(--ds-text);
    background: var(--ds-surface-raised);
  }

  .item-layout {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 16.5rem;
    min-height: 100vh;
  }

  .item-main {
    min-width: 0;
    padding: 1.5rem 2rem 2.5rem;
  }

  .breadcrumbs {
    display: flex;
    align-items: center;
    gap: 0.375rem;
    min-width: 0;
    margin-bottom: 1rem;
    color: var(--ds-text-subtle);
    font-size: 0.75rem;
    line-height: 1.5;
  }

  .breadcrumbs :global(svg) {
    width: 0.75rem;
    height: 0.75rem;
    flex-shrink: 0;
  }

  .item-type,
  .item-key {
    display: inline-flex;
    align-items: center;
    gap: 0.25rem;
  }

  .item-type :global(svg) {
    color: var(--ds-icon-subtle);
  }

  .item-key {
    color: var(--ds-text);
    font-family: var(--ds-font-mono);
    font-size: 0.6875rem;
  }

  .icon-button {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 1.75rem;
    height: 1.75rem;
    padding: 0;
    border: 0;
    border-radius: 0.25rem;
    color: var(--ds-icon-subtle);
    background: transparent;
    cursor: pointer;
  }

  .icon-button:hover {
    color: var(--ds-text);
    background: var(--ds-background-neutral-hovered);
  }

  .icon-button :global(svg) {
    width: 0.875rem;
    height: 0.875rem;
  }

  h1 {
    margin: 0 0 1.5rem;
    font-size: 1.25rem;
    font-weight: var(--ds-weight-medium);
    line-height: 1.4;
  }

  .description-section p {
    max-width: 44rem;
    margin: 0.375rem 0 0;
    color: var(--ds-text);
    font-size: 0.8125rem;
    line-height: 1.6;
  }

  h2,
  h3,
  p {
    margin-top: 0;
  }

  .description-section h2,
  .section-heading h2 {
    margin: 0;
    font-size: 0.8125rem;
    font-weight: var(--ds-weight-medium);
    line-height: 1.5;
  }

  .criteria-section,
  .linked-section {
    margin-top: 1.5rem;
  }

  .section-heading {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    margin-bottom: 0.625rem;
  }

  .section-title-group {
    display: flex;
    align-items: center;
    gap: 0.375rem;
  }

  .section-title-group > :global(svg) {
    width: 0.875rem;
    height: 0.875rem;
    color: var(--ds-icon-subtle);
  }

  .criterion-count,
  .section-count {
    flex-shrink: 0;
    margin: 0;
    color: var(--ds-text-subtle);
    font-size: 0.6875rem;
    line-height: 1.5;
  }

  .criteria-list {
    --checkbox-size: 1.125rem;
    --item-padding: 0.625rem;
    --control-gap: 0.5rem;
    display: grid;
    gap: 0.375rem;
  }

  .criteria-list :global(.acceptance-criterion) {
    position: relative;
    display: flex;
    width: 100%;
    min-height: 2.25rem;
    gap: 0;
    border: 1px solid var(--ds-border);
    border-radius: 0.5rem;
    background: var(--ds-surface-raised);
  }

  .criteria-list :global(.acceptance-criterion.is-checked) {
    border-color: var(--ds-interactive);
    background: var(--ds-surface-selected);
  }

  .criteria-list :global(.acceptance-criterion:hover),
  .criteria-list :global(.acceptance-criterion:focus-within) {
    border-color: var(--ds-border-focused);
  }

  .criteria-list :global(.acceptance-criterion:has(.checkbox-input:focus-visible)) {
    outline: 2px solid var(--ds-border-focused);
    outline-offset: 2px;
  }

  .criteria-list :global(.acceptance-criterion .checkbox-box:has(.checkbox-input:focus-visible)) {
    outline: none;
  }

  .criteria-list :global(.acceptance-criterion .checkbox-box) {
    position: absolute;
    top: 50%;
    left: var(--item-padding);
    width: var(--checkbox-size);
    height: var(--checkbox-size);
    border-width: 1px;
    border-color: var(--ds-border-bold);
    border-radius: 50%;
    background: var(--ds-surface-raised);
    transform: translateY(-50%);
  }

  .criteria-list :global(.acceptance-criterion .checkbox-box.checked) {
    border-color: var(--ds-interactive);
    background: var(--ds-interactive);
  }

  .criteria-list :global(.acceptance-criterion .checkbox-box .checkmark) {
    width: 0.75rem;
    height: 0.75rem;
  }

  .criteria-list :global(.acceptance-criterion .checkbox-text) {
    justify-content: center;
    width: 100%;
    min-width: 0;
    padding: 0.375rem 0.75rem 0.375rem calc(var(--item-padding) + var(--checkbox-size) + var(--control-gap));
  }

  .criteria-list :global(.acceptance-criterion .checkbox-label) {
    color: var(--ds-text);
    font-size: 0.75rem;
    line-height: 1.5;
    white-space: normal;
  }

  .linked-list {
    overflow: hidden;
    border: 1px solid var(--ds-border);
    border-radius: 0.5rem;
  }

  .linked-item {
    display: grid;
    grid-template-columns: 5rem auto minmax(0, 1fr) auto;
    align-items: center;
    gap: 0.625rem;
    min-height: 2.25rem;
    padding: 0.375rem 0.625rem;
    font-size: 0.75rem;
  }

  .linked-item + .linked-item {
    border-top: 1px solid var(--ds-border);
  }

  .relation,
  .linked-key {
    color: var(--ds-text-subtle);
  }

  .linked-key {
    font-family: var(--ds-font-mono);
    font-size: 0.6875rem;
  }

  .linked-title {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .linked-status,
  .status-badge {
    display: inline-flex;
    align-items: center;
    gap: 0.25rem;
    padding: 0.125rem 0.375rem;
    border-radius: 0.25rem;
    color: var(--ds-accent-blue);
    background: var(--ds-accent-blue-subtler);
    font-size: 0.625rem;
    line-height: 1.5;
    white-space: nowrap;
  }

  .linked-status.done {
    color: var(--ds-accent-green);
    background: var(--ds-accent-green-subtler);
  }

  .activity-section {
    margin-top: 1.5rem;
  }

  .activity-tabs {
    display: flex;
    gap: 1rem;
    overflow-x: auto;
    border-bottom: 1px solid var(--ds-border);
  }

  .activity-tabs button {
    position: relative;
    display: inline-flex;
    align-items: center;
    gap: 0.375rem;
    min-height: 2.25rem;
    padding: 0 0 0.5rem;
    border: 0;
    color: var(--ds-text-subtle);
    background: transparent;
    font-size: 0.75rem;
    white-space: nowrap;
    cursor: pointer;
  }

  .activity-tabs button::after {
    position: absolute;
    right: 0;
    bottom: -1px;
    left: 0;
    height: 2px;
    content: '';
    background: transparent;
  }

  .activity-tabs button.active {
    color: var(--ds-text);
  }

  .activity-tabs button.active::after {
    background: var(--ds-interactive);
  }

  .activity-tabs button :global(svg) {
    width: 0.875rem;
    height: 0.875rem;
  }

  .tab-count {
    padding: 0 0.25rem;
    border-radius: 0.25rem;
    background: var(--ds-background-neutral);
    font-size: 0.625rem;
  }

  .activity-panel {
    padding-top: 1rem;
  }

  .comment,
  .comment-composer {
    display: flex;
    align-items: flex-start;
    gap: 0.625rem;
  }

  .comment + .comment {
    margin-top: 1rem;
  }

  .comment p {
    margin-bottom: 0;
    font-size: 0.75rem;
    line-height: 1.6;
  }

  .comment .comment-meta {
    display: flex;
    align-items: baseline;
    gap: 0.5rem;
    margin-bottom: 0.125rem;
    line-height: 1.5;
  }

  .comment-meta strong,
  .history-entry strong {
    font-weight: var(--ds-weight-medium);
  }

  .comment-meta span,
  .history-entry > span:last-child {
    color: var(--ds-text-subtlest);
    font-size: 0.6875rem;
  }

  .avatar {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 1.75rem;
    height: 1.75rem;
    flex-shrink: 0;
    border-radius: 50%;
    color: var(--ds-text);
    background: var(--ds-background-neutral);
    font-size: 0.625rem;
    font-weight: var(--ds-weight-medium);
  }

  .avatar-teal {
    color: var(--ds-accent-teal);
    background: var(--ds-accent-teal-subtler);
  }

  .avatar-purple {
    color: var(--ds-accent-purple);
    background: var(--ds-accent-purple-subtler);
  }

  .avatar-small {
    width: 1.125rem;
    height: 1.125rem;
    font-size: 0.5rem;
  }

  .comment-composer {
    margin-top: 1.25rem;
  }

  .composer-box {
    width: 100%;
    overflow: hidden;
    border: 1px solid var(--ds-border);
    border-radius: 0.375rem;
    background: var(--ds-background-input);
  }

  .composer-box > p {
    margin: 0;
    padding: 0.625rem;
    color: var(--ds-text-subtlest);
    font-size: 0.75rem;
  }

  .composer-actions {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
    padding: 0.375rem 0.625rem;
    border-top: 1px solid var(--ds-border);
    color: var(--ds-text-subtlest);
    font-size: 0.625rem;
  }

  .composer-actions button {
    display: inline-flex;
    padding: 0.25rem;
    border: 0;
    border-radius: 0.25rem;
    color: var(--ds-icon-subtle);
    background: transparent;
  }

  .composer-actions button :global(svg) {
    width: 0.875rem;
    height: 0.875rem;
  }

  .activity-summary,
  .history-entry {
    display: flex;
    align-items: center;
    gap: 0.625rem;
    min-height: 4rem;
    color: var(--ds-text-subtle);
    font-size: 0.75rem;
  }

  .activity-summary :global(svg) {
    width: 1rem;
    height: 1rem;
  }

  .activity-summary strong {
    color: var(--ds-text);
    font-weight: var(--ds-weight-medium);
  }

  .history-entry p {
    flex: 1;
    margin: 0;
  }

  .details-sidebar {
    min-width: 0;
    padding: 0.75rem;
    border-left: 1px solid var(--ds-border);
    background: var(--ds-surface);
  }

  .details-heading {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 0.375rem;
  }

  .details-heading h2,
  .details-sidebar h3 {
    margin: 0;
    color: var(--ds-text-subtle);
    font-size: 0.625rem;
    font-weight: var(--ds-weight-medium);
    letter-spacing: 0.06em;
    line-height: 1.5;
    text-transform: uppercase;
  }

  .detail-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.5rem;
    min-height: 1.875rem;
    padding: 0.25rem 0.5rem;
    border-radius: 0.25rem;
    font-size: 0.6875rem;
    line-height: 1.5;
  }

  .detail-row:hover {
    background: var(--ds-background-neutral-hovered);
  }

  .field-label {
    flex-shrink: 0;
    color: var(--ds-text-subtle);
  }

  .field-value {
    display: inline-flex;
    align-items: center;
    justify-content: flex-end;
    gap: 0.375rem;
    min-width: 0;
    text-align: right;
  }

  .field-value :global(svg) {
    width: 0.75rem;
    height: 0.75rem;
    color: var(--ds-icon-subtle);
  }

  .field-value :global(.priority-icon) {
    color: var(--ds-icon-warning);
  }

  .team-dot {
    width: 0.5rem;
    height: 0.5rem;
    border-radius: 50%;
    background: var(--ds-accent-teal);
  }

  .status-badge > span {
    width: 0.375rem;
    height: 0.375rem;
    border-radius: 50%;
    background: currentColor;
  }

  .detail-row-labels {
    align-items: flex-start;
  }

  .label-list {
    display: flex;
    flex-wrap: wrap;
    justify-content: flex-end;
    gap: 0.25rem;
  }

  .item-label {
    padding: 0 0.375rem;
    border: 1px solid var(--ds-border);
    border-radius: 999px;
    color: var(--ds-text-subtle);
    font-size: 0.625rem;
  }

  .sidebar-divider {
    margin: 0.625rem 0.5rem;
    border-top: 1px solid var(--ds-border);
  }

  .details-sidebar h3 {
    margin: 0 0.5rem 0.375rem;
  }

  .sidebar-metadata {
    margin: 1rem 0.5rem 0;
    color: var(--ds-text-subtlest);
    font-size: 0.625rem;
    line-height: 1.6;
  }

  .sidebar-metadata p {
    margin-bottom: 0;
  }

  @media (max-width: 900px) {
    .item-layout {
      grid-template-columns: minmax(0, 1fr);
    }

    .item-main {
      padding: 1.25rem;
    }

    .details-sidebar {
      border-top: 1px solid var(--ds-border);
      border-left: 0;
    }

    .linked-item {
      grid-template-columns: 5rem auto minmax(0, 1fr);
    }

    .linked-status {
      display: none;
    }
  }
</style>
