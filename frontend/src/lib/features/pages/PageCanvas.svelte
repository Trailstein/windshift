<script>
  let {
    expanded = true,
    requirementContext = false,
    published = false,
    children,
  } = $props();
</script>

<div
  class="mx-auto flex w-full flex-col gap-4 [flex:1_0_auto] {expanded
    ? 'max-w-none'
    : 'min-[1281px]:max-w-[75%]'}"
  class:mt-4={requirementContext || published}
  class:requirement-narrow={requirementContext && !expanded}
  data-testid="page-canvas"
  data-width={expanded ? 'wide' : 'comfortable'}
>
  {@render children()}
</div>

<style>
  .requirement-narrow {
    max-width: 68rem;
  }

  @container (min-width: 52rem) {
    .requirement-narrow {
      max-width: min(75%, 68rem);
    }
  }
</style>
