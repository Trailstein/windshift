import { items } from '../api/items.js';
import { attachments } from '../api/misc.js';
import { runWithConcurrency } from '../utils/concurrency.js';

async function uploadImages(itemId, markdown, images) {
  const pending = images.filter((image) => markdown.includes(image.url));
  if (!pending.length) return markdown;
  const results = await runWithConcurrency(pending, async (image) => {
    const attachment = await attachments.uploadToItem(itemId, image.file);
    if (!attachment?.id) throw new Error('Image upload failed');
    return { url: image.url, replacement: attachments.getContentUrl(attachment.id) };
  });
  let updated = markdown;
  for (const result of results) {
    if (!result.ok) throw result.error;
    updated = updated.split(result.value.url).join(result.value.replacement);
  }
  return updated;
}

/**
 * @param {import('../stores/workItemFormStore.svelte.js').WorkItemFormStore} store
 * @param {{statusId?: number, boardCreate?: boolean}} [options]
 */
export async function createWorkItem(store, { statusId, boardCreate = false } = {}) {
  if (!store.validate()) return null;
  const data = store.getFormData();
  if (boardCreate) data.status_id = statusId;

  const retry = store.recoverableItemId != null;
  let item = retry ? { id: store.recoverableItemId } : await items.create(data);
  store.recoverableItemId = item.id;
  const description = await uploadImages(item.id, data.description, store.pendingDescriptionImages);
  if (retry || description !== data.description) {
    item = await items.update(item.id, { description });
  }

  const updates = {};
  for (const [fieldId, images] of Object.entries(store.pendingCustomFieldImages)) {
    const value = store.customFieldValues[fieldId] || '';
    const updated = await uploadImages(item.id, value, images);
    if (updated !== value) updates[fieldId] = updated;
  }
  if (Object.keys(updates).length) {
    item = await items.update(item.id, { custom_field_values: updates });
    Object.assign(store.customFieldValues, updates);
  }

  window.dispatchEvent(
    new CustomEvent('refresh-work-items', {
      detail: {
        item,
        itemId: item.id,
        parentId: data.parent_id ?? null,
        ...(boardCreate && { boardCreate }),
      },
    })
  );
  store.recoverableItemId = null;
  return item;
}
