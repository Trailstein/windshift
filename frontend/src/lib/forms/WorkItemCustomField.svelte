<script>
  import CustomFieldRenderer from '../features/items/CustomFieldRenderer.svelte';
  import { screenFieldHint } from '../utils/screenFields.js';

  let { store, field } = $props();
</script>

<CustomFieldRenderer
  {field}
  hint={screenFieldHint(store.screenFields, { customFieldId: field.id })}
  bind:value={store.customFieldValues[field.id]}
  onChange={(value) => store.customFieldValues[field.id] = value}
  onDeferredImageUpload={(image) => store.addPendingCustomFieldImage(field.id, image)}
  workspaceId={store.formData.workspace_id}
  milestones={store.milestones}
  iterations={store.iterations}
  readonly={false}
  isDarkMode={false}
/>
