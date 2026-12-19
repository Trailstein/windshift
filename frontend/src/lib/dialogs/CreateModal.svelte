<script>
  import FragmentSlot from '../components/FragmentSlot.svelte';
  import { untrack } from 'svelte';
  import { useEventListener } from 'runed';
  import { navigate, currentRoute } from '../router.js';
  import { milestonesStore } from '../stores/milestones.js';
  import { workspacesStore } from '../stores/workspaces.svelte.js';
  import { shouldNavigateAfterCreate } from '../stores/navigationConfig.svelte.js';
  import { workItemFormStore } from '../stores/workItemFormStore.svelte.js';
  import { workspaceDataStore } from '../stores/workspaceDataStore.svelte.js';
  import { permissionStore, isSystemAdmin } from '../stores/permissions.svelte.js';
  import { workspacePermissions } from '../stores/workspacePermissions.svelte.js';
  import { packs as packsApi } from '../api/packs.js';
  import { workspaces } from '../api/workspaces.js';
  import { attachments, search } from '../api/misc.js';
  import { items } from '../api/items.js';
  import ItemTypeIcon from '../components/ItemTypeIcon.svelte';
  import ItemKey from '../components/ItemKey.svelte';
  import StatusPill from '../components/StatusPill.svelte';
  import Columns3 from '@lucide/svelte/icons/columns-3';
  import { childItemTypesForParent, canHaveChildren } from '../utils/hierarchy.js';
  import { collections } from '../api/collections.js';
  import X from '@lucide/svelte/icons/x';
  import Target from '@lucide/svelte/icons/target';
  import Building from '@lucide/svelte/icons/building';
  import FolderOpen from '@lucide/svelte/icons/folder-open';
  import ChevronRight from '@lucide/svelte/icons/chevron-right';
  import ChevronDown from '@lucide/svelte/icons/chevron-down';
  import FileText from '@lucide/svelte/icons/file-text';
  import { t } from '../stores/i18n.svelte.js';
  import Button from '../components/Button.svelte';
  import AlertBox from '../components/AlertBox.svelte';
  import ModalBackdrop from '../components/ModalBackdrop.svelte';
  import CreateFormFrame from '../forms/CreateFormFrame.svelte';
  import ChipPicker from '../pickers/ChipPicker.svelte';
  import WorkspacePicker from '../pickers/WorkspacePicker.svelte';
  import { getShortcut, matchesShortcut, getDisplayString } from '../utils/keyboardShortcuts.js';
  import { errorToast, surfaceError } from '../stores/toasts.svelte.js';
  import { showCreatedItemToast } from '../utils/createdItemToast.js';
  import { runWithConcurrency } from '../utils/concurrency.js';

  // Import form components
  import WorkItemForm from '../forms/WorkItemForm.svelte';
  import MilestoneForm from '../forms/MilestoneForm.svelte';
  import WorkspaceForm from '../forms/WorkspaceForm.svelte';
  import CollectionForm from '../forms/CollectionForm.svelte';

  // Type icons and options
  const typeIcons = {
    'work-item': FileText,
    'milestone': Target,
    'workspace': Building,
    'collection': FolderOpen
  };

  let {
    isOpen = $bindable(false),
    lockedType = null,
    initialType = 'work-item',
    initialWorkspaceId = null,
    initialParentContext = null,
    boardContext = null,
    skipNavigate = false,
    onclose = null,
    oncreated = null
  } = $props();

  const workspaceOptions = $derived(boardContext?.workspaces() ?? null);
  const boardWorkspace = $derived(workspaceOptions?.find(workspace =>
    workspace.id === workItemFormStore.formData.workspace_id
  ));
  const configReady = $derived(boardWorkspace &&
    workItemFormStore.configSetLoadedForWorkspace === boardWorkspace.id);
  const boardType = $derived(configReady && workItemFormStore.currentConfigSet
    ? workItemFormStore.selectedItemType : null);
  let workflow = $state.raw(null);

  $effect(() => {
    const workspaceId = boardWorkspace?.id;
    const typeId = boardType?.id;
    workflow = null;
    if (!isOpen || !workspaceId || !typeId) return;
    const controller = new AbortController();
    const { signal } = controller;
    workspaces.getStatuses(workspaceId, typeId, { signal }).then(statuses => {
      if (!signal.aborted) workflow = { statuses };
    }).catch(error => {
      if (signal.aborted) return;
      surfaceError(error, { silent: true, context: 'boardCreateStatuses' });
      workflow = { failed: true };
    });
    return () => controller.abort();
  });

  const placement = $derived(boardContext?.placement(boardWorkspace, boardType, workflow?.statuses));
  const destination = $derived(boardContext?.spotlight(workItemFormStore.formData, workItemFormStore.parentItem));
  const boardWarning = $derived.by(() => {
    if (!boardContext) return null;
    if (!typeAllowed || (configReady && workItemFormStore.itemTypesLoaded && !boardType)) {
      return t('collections.boardCreateUnavailable');
    }
    if (!boardType) return null;
    if (!placement) return t('collections.boardCreateStatusUnavailable', { column: boardContext.name });
    if (!placement.verified || workflow?.failed || boardContext.searching() || !destination ||
        (boardContext.iteration && workItemFormStore.formData.iteration_id !== boardContext.iteration.id)) {
      return t('collections.boardCreateMayBeHidden');
    }
    return null;
  });
  const spotlight = $derived(boardWarning ? null : destination);

  const localMilestoneWorkspaceId = $derived(
    initialWorkspaceId && workspacePermissions.canEdit(initialWorkspaceId) ? Number(initialWorkspaceId) : null
  );

  const canCreateWorkItem = $derived.by(() => {
    if (workspaceOptions) return workspaceOptions.length > 0 || !$workspacesStore.loaded;
    if (typeof workspacePermissions.canCreate !== 'function') return true;
    if (workspacePermissions.loading) return true;
    const personalId = $workspacesStore.personalWorkspace?.id;
    if (
      initialWorkspaceId != null &&
      String(initialWorkspaceId) !== String(personalId ?? '') &&
      workspacePermissions.canCreate(initialWorkspaceId)
    ) {
      return true;
    }
    if (typeof workspacePermissions.canCreateAnywhere === 'function') {
      return workspacePermissions.canCreateAnywhere({
        workspaces: $workspacesStore.regularWorkspaces,
        excludeWorkspaceIds: [personalId],
      });
    }
    if (!$workspacesStore.loaded) return !$workspacesStore.loadError;
    return $workspacesStore.regularWorkspaces.some((workspace) =>
      workspacePermissions.canCreate(workspace.id)
    );
  });

  // Type options - reactive for i18n
  const typeOptions = $derived.by(() => {
    const options = [];
    if (canCreateWorkItem) {
      options.push({ value: 'work-item', label: t('createModal.workItem'), icon: FileText });
    }

    if (localMilestoneWorkspaceId || $permissionStore.userPermissionKeys?.has('milestone.create') || $isSystemAdmin) {
      options.push({ value: 'milestone', label: t('createModal.milestone'), icon: Target });
    }

    if ($permissionStore.userPermissionKeys?.has('workspace.create') || $isSystemAdmin) {
      options.push({ value: 'workspace', label: t('createModal.workspace'), icon: Building });
    }

    options.push({ value: 'collection', label: t('createModal.collection'), icon: FolderOpen });

    return options;
  });

  // Type display names - reactive for i18n
  const typeLabels = $derived({
    'work-item': t('createModal.workItem'),
    'milestone': t('createModal.milestone'),
    'workspace': t('createModal.workspace'),
    'collection': t('createModal.collection')
  });

  const submitShortcut = getShortcut('modal', 'submit');

  function resolveAllowedType(candidate, options) {
    return options.some((option) => option.value === candidate)
      ? candidate
      : (options[0]?.value ?? null);
  }

  // svelte-ignore state_referenced_locally
  let selectedType = $state(lockedType || resolveAllowedType(initialType, typeOptions));
  const typeAllowed = $derived(typeOptions.some(option => option.value === selectedType));

  // Set once item creation commits so a failed post-create step can be retried
  // without creating a duplicate.
  let recoverableItemId = $state(null);

  // Form references
  let milestoneFormRef = $state(null);
  let collectionFormRef = $state(null);
  let nameInputRef = $state(null);

  // Non-work-item form data
  let milestoneFormData = $state({
    name: '',
    description: '',
    target_date: '',
    status: 'planning'
  });

  let workspaceFormData = $state({
    name: '',
    key: '',
    description: '',
    template_workspace_id: null,
    template_pack: '',
    restricted_to_creator: false
  });

  let workspaceTemplateOptions = $state([]);
  let workspaceTemplatesLoading = $state(false);
  let workspaceTemplatesError = $state(null);
  let workspaceTemplatesLoaded = $state(false);

  let workspacePackOptions = $state([]);
  let workspacePacksLoading = $state(false);
  let workspacePacksError = $state(null);
  let workspacePacksLoaded = $state(false);

  let collectionFormData = $state({
    name: '',
    description: '',
    workspace_id: null
  });
  let collectionCategoryId = $state(null);
  let submitting = $state(false);

  // Parent chosen from the header picker (as opposed to a pre-set parent context).
  const NO_PARENT = '__none__';
  let parentPickedHere = $state(false);
  let parentSearchResults = $state([]);
  let parentSearchTimer;
  let parentSearchController;
  let pickedParent = $state(null);
  // Workspace-bound item types for the candidate filter: only parents whose
  // children this workspace's configuration set actually binds are offered.
  let parentCandidateTypes = $state([]);
  const parentCandidateTypesByWorkspace = new Map();
  let parentItems = $derived([
    { id: NO_PARENT, title: t('createModal.noParentOption') },
    ...(pickedParent && !parentSearchResults.some((r) => r.id === pickedParent.id) ? [pickedParent] : []),
    ...parentSearchResults
  ]);

  // A candidate's own type is read from the global catalog so its hierarchy
  // level is known even when the workspace does not bind it; its child
  // candidates always come from the workspace-bound set.
  function parentTypeOf(item, catalog = workItemFormStore.itemTypes) {
    return catalog.find((ty) => ty.id === item.item_type_id);
  }

  async function loadParentCandidateTypes(workspaceId) {
    const id = Number(workspaceId);
    if (!Number.isInteger(id) || id <= 0) {
      parentCandidateTypes = [];
      return;
    }
    if (parentCandidateTypesByWorkspace.has(id)) {
      parentCandidateTypes = parentCandidateTypesByWorkspace.get(id);
      return;
    }
    try {
      const snapshot = await workspaceDataStore.getReferenceSnapshot(id);
      const types = snapshot?.item_types ?? [];
      parentCandidateTypesByWorkspace.set(id, types);
      if (Number(workItemFormStore.formData.workspace_id) === id) parentCandidateTypes = types;
    } catch (error) {
      // Keep the picker usable when the workspace reference read fails.
      surfaceError(error, { silent: true, context: 'loadParentCandidateTypes' });
      if (Number(workItemFormStore.formData.workspace_id) === id) {
        parentCandidateTypes = workItemFormStore.itemTypes;
      }
    }
  }

  // Re-resolve the bound types whenever the target workspace changes.
  $effect(() => {
    const workspaceId = workItemFormStore.formData.workspace_id;
    if (!workspaceId) {
      parentCandidateTypes = [];
      return;
    }
    // The loader reads the shared store's state; keep that out of this effect's
    // dependencies so only the target workspace re-triggers a load.
    untrack(() => void loadParentCandidateTypes(workspaceId));
  });

  function resetParentSearch() {
    clearTimeout(parentSearchTimer);
    parentSearchController?.abort();
    parentSearchResults = [];
  }

  function onParentSearchChange(query) {
    resetParentSearch();
    const workspaceId = workItemFormStore.formData.workspace_id;
    // Read both synchronously so the picker re-queries once the bound types and
    // the global catalog finish loading.
    const types = parentCandidateTypes;
    const catalog = workItemFormStore.itemTypes;
    if (!workspaceId || !types.length || !catalog.length) return;
    // Short or empty input browses the workspace's open items instead of searching.
    const browsing = query.trim().length < 2;
    const params = browsing ? { ql: 'statusCompleted = false', limit: 50 } : { query, limit: 20 };
    parentSearchTimer = setTimeout(async () => {
      const controller = new AbortController();
      parentSearchController = controller;
      try {
        const results = await search.items({ ...params, workspaceIds: [workspaceId], signal: controller.signal });
        if (controller.signal.aborted) return;
        parentSearchResults = (results || [])
          .filter((r) => canHaveChildren(types, parentTypeOf(r, catalog)))
          .slice(0, browsing ? 50 : 10);
      } catch (error) {
        if (!controller.signal.aborted) errorToast(error?.message || String(error));
      }
    }, 300);
  }

  function selectParent(item) {
    if (item.id === NO_PARENT) {
      clearPickedParent();
      return;
    }
    pickedParent = item;
    parentPickedHere = true;
    workItemFormStore.setParentItem(
      { id: item.id, title: item.title },
      childItemTypesForParent(parentCandidateTypes, parentTypeOf(item))
    );
  }

  function clearPickedParent() {
    pickedParent = null;
    parentPickedHere = false;
    workItemFormStore.setParentItem(null, null);
  }

  // Derived state for display
  let currentTypeName = $derived(typeLabels[selectedType] || 'Item');
  let currentFormData = $derived.by(() => {
    switch (selectedType) {
      case 'work-item': return workItemFormStore.formData;
      case 'milestone': return milestoneFormData;
      case 'workspace': return workspaceFormData;
      case 'collection': return collectionFormData;
      default: return { name: '' };
    }
  });

  // Check if form is valid for submit button
  let isFormValid = $derived.by(() => {
    if (!typeAllowed) return false;
    switch (selectedType) {
      case 'work-item':
        if (boardContext && (!boardType || !placement || !workflow)) return false;
        return workItemFormStore.formData.name.trim() !== '' && workItemFormStore.formData.workspace_id;
      case 'milestone':
        return milestoneFormData.name.trim() !== '' && milestoneFormData.target_date;
      case 'workspace':
        return workspaceFormData.name.trim() !== '' && workspaceFormData.key.trim() !== '';
      case 'collection':
        return collectionFormData.name.trim() !== '';
      default:
        return false;
    }
  });

  async function loadWorkspaces() {
    await workspacesStore.load();
  }

  function close() {
    isOpen = false;
    selectedType = lockedType || resolveAllowedType(initialType, typeOptions);
    recoverableItemId = null;
    parentPickedHere = false;
    pickedParent = null;
    resetParentSearch();

    // Reset work item form store
    workItemFormStore.resetForm();

    // Reset other forms
    milestoneFormData = {
      name: '',
      description: '',
      target_date: '',
      status: 'planning'
    };

    workspaceFormData = {
      name: '',
      key: '',
      description: '',
      template_workspace_id: null,
      template_pack: '',
      restricted_to_creator: false
    };

    collectionFormData = {
      name: '',
      description: '',
      workspace_id: null
    };
    collectionCategoryId = null;

    onclose?.();
  }

  function selectType(type) {
    selectedType = type;
    if (type === 'work-item' && !$workspacesStore.loaded) {
      loadWorkspaces();
    }
  }

  async function loadWorkspacePacks() {
    if (workspacePacksLoaded || workspacePacksLoading) return;
    workspacePacksLoading = true;
    workspacePacksError = null;
    try {
      const packs = await packsApi.list();
      workspacePackOptions = Array.isArray(packs) ? packs : [];
      workspacePacksLoaded = true;
    } catch (error) {
      console.error('Failed to load built-in packs:', error);
      workspacePackOptions = [];
      workspacePacksError = error?.message || String(error);
    } finally {
      workspacePacksLoading = false;
    }
  }

  async function loadWorkspaceTemplates() {
    if (workspaceTemplatesLoaded || workspaceTemplatesLoading) return;
    workspaceTemplatesLoading = true;
    workspaceTemplatesError = null;
    try {
      const templates = await workspaces.getTemplates();
      workspaceTemplateOptions = Array.isArray(templates) ? templates : [];
      workspaceTemplatesLoaded = true;
    } catch (error) {
      console.error('Failed to load workspace templates:', error);
      workspaceTemplateOptions = [];
      workspaceTemplatesError = error?.message || String(error);
    } finally {
      workspaceTemplatesLoading = false;
    }
  }

  async function uploadPendingDescriptionImages(itemId, description) {
    const pending = workItemFormStore.pendingDescriptionImages;
    if (pending.length === 0) {
      return description;
    }

    let updatedDescription = description || '';
    const toUpload = pending.filter((image) => updatedDescription.includes(image.url));
    const results = await runWithConcurrency(toUpload, async (image) => {
      const attachment = await attachments.uploadToItem(itemId, image.file);
      const attachmentId = attachment?.id;
      if (!attachmentId) {
        throw new Error('Image upload failed');
      }
      return { image, attachment };
    });

    for (const result of results) {
      if (!result.ok) throw result.error;
      const value = result.value;
      if (!value) throw new Error('Image upload failed');
      const { image, attachment } = value;
      const downloadUrl = attachments.getContentUrl(attachment.id);
      updatedDescription = updatedDescription.split(image.url).join(downloadUrl);
    }

    return updatedDescription;
  }

  // Deferred images pasted into rich-text custom fields carry a temporary blob
  // URL in the field's markdown. After the item exists, upload each image and
  // rewrite the blob URL to the stored attachment URL, returning the updated
  // markdown per field so the caller can persist custom_field_values.
  async function uploadPendingCustomFieldImages(itemId) {
    const pendingByField = workItemFormStore.pendingCustomFieldImages;
    const updates = {};
    for (const [fieldId, images] of Object.entries(pendingByField)) {
      if (!images || images.length === 0) continue;
      let value = workItemFormStore.customFieldValues[fieldId] || '';
      const toUpload = images.filter((image) => value.includes(image.url));
      if (toUpload.length === 0) continue;
      const results = await runWithConcurrency(toUpload, async (image) => {
        const attachment = await attachments.uploadToItem(itemId, image.file);
        const attachmentId = attachment?.id;
        if (!attachmentId) {
          throw new Error('Image upload failed');
        }
        return { image, attachment };
      });
      for (const result of results) {
        if (!result.ok) throw result.error;
        const { image, attachment } = result.value;
        const downloadUrl = attachments.getContentUrl(attachment.id);
        value = value.split(image.url).join(downloadUrl);
      }
      updates[fieldId] = value;
    }
    return updates;
  }

  async function handleSubmit() {
    if (submitting || !isFormValid) return;
    submitting = true;
    try {
      if (selectedType === 'work-item') {
        // Validate using store
        if (!workItemFormStore.validate()) {
          return;
        }

        const formData = workItemFormStore.getFormData();
        if (boardContext) formData.status_id = placement.statusId;

        if (!formData.workspace_id) {
          errorToast('Please select a workspace');
          return;
        }

        // Creation may have committed on an earlier attempt whose post-create
        // work failed. Reuse that item instead of posting a duplicate.
        const reusingItem = recoverableItemId != null;
        let result = reusingItem ? { id: recoverableItemId } : await items.create(formData);
        recoverableItemId = result.id;

        const originalDescription = formData.description || '';
        const updatedDescription = await uploadPendingDescriptionImages(result.id, originalDescription);
        // Always reconcile the description when retrying a committed item: the
        // first attempt stored the pre-upload text and may hold a temporary URL.
        if (updatedDescription !== originalDescription || reusingItem) {
          result = await items.update(result.id, { description: updatedDescription });
          formData.description = updatedDescription;
        }

        const customFieldImageUpdates = await uploadPendingCustomFieldImages(result.id);
        if (Object.keys(customFieldImageUpdates).length > 0) {
          result = await items.update(result.id, { custom_field_values: customFieldImageUpdates });
          // Commit the rewritten (blob URL -> attachment URL) values only after
          // persistence succeeds. A failed update leaves the blob URLs in the
          // store so a retry (recoverableItemId) re-uploads and reconciles
          // instead of submitting while the server keeps the temporary URL.
          for (const [fieldId, value] of Object.entries(customFieldImageUpdates)) {
            workItemFormStore.customFieldValues[fieldId] = value;
          }
        }

        window.dispatchEvent(new CustomEvent('refresh-work-items', {
          detail: {
            item: result, itemId: result.id, parentId: formData.parent_id ?? null,
            ...(boardContext && { boardCreate: true }),
          }
        }));
        oncreated?.(result);

        // When creating a child issue, stay on the parent so the user can see the new
        // child appear in the children list rather than being navigated away.
        const shouldNavigate = !boardContext && !formData.parent_id && shouldNavigateAfterCreate($currentRoute.view);
        if (shouldNavigate) {
          navigate(`/workspaces/${formData.workspace_id}/items/${result.id}`);
        } else if (!boardContext) {
          showCreatedItemToast(result);
        }
        recoverableItemId = null;
        close();
      } else if (selectedType === 'milestone') {
        await milestonesStore.add({
          name: milestoneFormData.name,
          description: milestoneFormData.description,
          target_date: milestoneFormData.target_date || null,
          status: milestoneFormData.status,
          category_id: null,
          is_global: !localMilestoneWorkspaceId,
          workspace_id: localMilestoneWorkspaceId
        });

        navigate('/milestones');
        close();
      } else if (selectedType === 'workspace') {
        // Icon and color are omitted on purpose: the server applies the
        // workspace defaults so every creation path renders consistently.
        const payload = {
          name: workspaceFormData.name,
          key: workspaceFormData.key,
          description: workspaceFormData.description || '',
          active: true,
          restricted_to_creator: workspaceFormData.restricted_to_creator === true
        };
        if (workspaceFormData.template_workspace_id) {
          payload.template_workspace_id = workspaceFormData.template_workspace_id;
        }
        if (workspaceFormData.template_pack) {
          payload.template_pack = workspaceFormData.template_pack;
        }
        const result = await workspaces.create(payload);

        // The creator becomes the workspace administrator server-side; refresh
        // the permission profile so the workspace nav immediately shows the
        // admin-only entries (Agents, Settings).
        await workspacePermissions.reload();

        workspacesStore.add(result);
        window.dispatchEvent(new CustomEvent('refresh-workspaces', {
          detail: { workspace: result }
        }));
        if (!skipNavigate) {
          navigate(`/workspaces/${result.id}`);
        }
        close();
      } else if (selectedType === 'collection') {
        const result = await collections.create({
          name: collectionFormData.name,
          description: collectionFormData.description || '',
          ql_query: '',
          is_public: false,
          workspace_id: collectionFormData.workspace_id,
          category_id: collectionCategoryId
        });

        navigate(`/collections/${result.id}`);
        close();
      }
    } catch (error) {
      console.error('Failed to create item:', error);
      const errorMsg = error.message || String(error);
      if (recoverableItemId != null && selectedType === 'work-item') {
        errorToast(t('createModal.createdPartialError', { error: errorMsg }));
      } else if (errorMsg.includes('UNIQUE constraint failed: workspaces.key')) {
        errorToast('A workspace with this key already exists. Please choose a different key.');
      } else {
        errorToast(`Failed to create ${currentTypeName.toLowerCase()}: ${errorMsg}`);
      }
    } finally {
      submitting = false;
    }
  }

  function handleKeydown(e) {
    if (!isOpen || e.isComposing) return;
    if (matchesShortcut(e, submitShortcut)) {
      e.preventDefault();
      if (isFormValid && !submitting) {
        handleSubmit();
      }
    }
  }

  // Initialize store when modal opens for work items
  $effect(() => {
    if (isOpen && selectedType === 'work-item') {
      workItemFormStore.init();
    }
  });

  // Load workspaces when modal opens
  $effect(() => {
    if (isOpen) untrack(() => {
      if (!$workspacesStore.loaded && $workspacesStore.regularWorkspaces.length === 0) {
        void loadWorkspaces();
      }
    });
  });

  // Load template summaries when the workspace form opens for a user who may
  // create workspaces. Blank creation works without them.
  $effect(() => {
    if (
      isOpen &&
      selectedType === 'workspace' &&
      ($permissionStore.userPermissionKeys?.has('workspace.create') || $isSystemAdmin)
    ) {
      loadWorkspaceTemplates();
      // Built-in packs are a system-administrator surface, matching GET /packs.
      if ($isSystemAdmin) {
        loadWorkspacePacks();
      }
    }
  });

  $effect(() => {
    const requested = lockedType || initialType;
    untrack(() => {
      selectedType = lockedType ? lockedType : resolveAllowedType(requested, typeOptions);
    });
  });

  // Apply opening context without overwriting later workspace selections.
  $effect(() => {
    const workspaceId = initialWorkspaceId;
    if (isOpen && workspaceId) {
      untrack(() => {
        if (workItemFormStore.formData.workspace_id !== Number(workspaceId)) {
          void applyWorkspace(workspaceId);
        }
      });
    }
  });

  $effect(() => {
    if (!isOpen || !boardContext) return;
    const { allowsType, milestoneId, iteration } = boardContext;
    untrack(() => {
      workItemFormStore.setItemTypeFilter(allowsType);
      if (milestoneId) workItemFormStore.formData.milestone_ids = [milestoneId];
      if (iteration) workItemFormStore.formData.iteration_id = iteration.id;
    });
    return () => untrack(() => workItemFormStore.setItemTypeFilter(null));
  });

  $effect(() => {
    if (isOpen && initialParentContext) {
      untrack(() => workItemFormStore.setParentItem(
        initialParentContext.parent,
        initialParentContext.allowedItemTypes,
      ));
    }
  });

  $effect(() => {
    if (isOpen && !lockedType && !typeAllowed) {
      selectedType = resolveAllowedType(selectedType, typeOptions);
    }
  });

  // Event handlers for global events
  function handleSetCreateType(event) {
    if (!lockedType && typeOptions.some(option => option.value === event.detail?.type)) {
      selectedType = event.detail.type;
      if (event.detail.type === 'work-item' && $workspacesStore.regularWorkspaces.length === 0) {
        loadWorkspaces();
      }
    }
  }

  function handleSetCreateWorkspace(event) {
    if (event.detail?.workspaceId) {
      applyWorkspace(event.detail.workspaceId);
    }
  }

  async function applyWorkspace(workspaceId) {
    const workspaceIdNum = Number.parseInt(String(workspaceId), 10);
    if (!Number.isFinite(workspaceIdNum)) return;

    collectionFormData.workspace_id = workspaceIdNum;
    if ($workspacesStore.regularWorkspaces.length === 0) {
      await loadWorkspaces();
    }
    const workspace = (workspaceOptions ?? $workspacesStore.regularWorkspaces).find(w => w.id === workspaceIdNum);
    if (workspace) {
      // Skip the work-item pre-selection when item.create is missing; the
      // picker offers the alternatives instead of a guaranteed denial.
      if (workspacePermissions.canCreate(workspace.id)) {
        workItemFormStore.setWorkspace(workspace);
      }
    }
  }

  function handleSetCreateParent(event) {
    if (event.detail?.parentId) {
      const parent = {
        id: event.detail.parentId,
        title: event.detail.parentTitle
      };
      const allowedItemTypes = event.detail.availableItemTypes || null;
      workItemFormStore.setParentItem(parent, allowedItemTypes);
    }
  }

  async function handleOpenCreateModal(event) {
    isOpen = true;
    if ($workspacesStore.regularWorkspaces.length === 0) {
      await loadWorkspaces();
    }
  }

  useEventListener(() => window, 'open-create-modal', handleOpenCreateModal);
  useEventListener(() => window, 'set-create-type', handleSetCreateType);
  useEventListener(() => window, 'set-create-workspace', handleSetCreateWorkspace);
  useEventListener(() => window, 'set-create-parent', handleSetCreateParent);
</script>

<!-- shortcut-guard-exempt: Cmd+Enter is dispatched by the active overlay through onKeydown. -->
<ModalBackdrop
  bind:show={isOpen}
  {spotlight}
  spotlightPanelWidth="38rem"
  returnFocus={boardContext?.trigger}
  onKeydown={handleKeydown}
  initialFocus='input:not([type="hidden"]):not([tabindex="-1"])'
  opacity={0.4}
  align="top"
  paddingTop="pt-16"
  scrollable
  zIndex={60}
  closeOnClick={false}
  onclose={close}
>
    <CreateFormFrame dataTestid="create-modal" maxWidth="max-w-xl">
      {#snippet header()}
        <!-- Type Selector FIRST (independent of workspace) -->
        {#if (!workItemFormStore.parentItem || parentPickedHere) && !lockedType}
          <ChipPicker
            value={selectedType}
            items={typeOptions}
            getValue={(t) => t.value}
            getLabel={(t) => t.label}
            icon={typeIcons[selectedType]}
            placeholder={t('createModal.type')}
            testId="create-type-chip"
            onSelect={(type) => selectType(type.value)}
          >
            {#snippet itemSnippet({ item })}
              <item.icon size={16} style="color: var(--ds-text-subtle);" />
              <span>{item.label}</span>
            {/snippet}
          </ChipPicker>
          <ChevronRight size={14} style="color: var(--ds-text-subtle);" />
        {/if}

        <!-- Workspace Selector (only for work-items) -->
        {#if typeAllowed && selectedType === 'work-item' && (!workItemFormStore.parentItem || parentPickedHere)}
          <WorkspacePicker
            items={workspaceOptions}
            disabled={workspaceOptions?.length === 0}
            value={workItemFormStore.formData.workspace_id}
            multiple={false}
            filterWorkspace={(workspace) => workspacePermissions.canCreate(workspace.id)}
            placeholder={t(boardContext ? 'workspaces.selectWorkspace' : 'workspaces.workspace')}
            ariaLabel={t('workspaces.workspace')}
            triggerTestid="create-workspace-chip"
            searchTestid="create-workspace-chip-search"
            menuTestid="create-workspace-chip-dropdown"
            scrollTestid="create-workspace-chip-listbox"
            optionTestid={() => 'create-workspace-chip-option'}
            onSelect={(workspace) => {
              if (workspace) {
                if (parentPickedHere && workspace.id !== workItemFormStore.formData.workspace_id) clearPickedParent();
                workItemFormStore.setWorkspace(workspace);
              }
            }}
          >
            {#snippet trigger(name)}
              <span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-sm cursor-pointer border border-ds-border bg-ds-surface hover:bg-ds-background-neutral-hovered">
                <Building size={14} class="shrink-0 text-ds-text-subtle" />
                <span class="truncate max-w-[120px]">{workItemFormStore.selectedWorkspace?.key || name}</span>
                <ChevronDown size={12} class="shrink-0 text-ds-text-subtle" />
              </span>
            {/snippet}
            {#snippet optionContent({ item })}
              {#if item.avatar_url}
                <img
                  src={item.avatar_url}
                  alt={item.name}
                  class="w-5 h-5 rounded flex-shrink-0"
                />
              {:else}
                <div
                  class="w-5 h-5 rounded flex items-center justify-center flex-shrink-0"
                  style="background-color: {item.color || '#6366f1'};"
                >
                  <Building size={10} style="color: #fff;" />
                </div>
              {/if}
              <span class="truncate" data-testid={`create-workspace-name-${item.id}`}>{item.name}</span>
              {#if item.key}
                <span
                  class="text-xs px-1.5 py-0.5 rounded flex-shrink-0"
                  style="background-color: var(--ds-background-neutral); color: var(--ds-text-subtle);"
                >
                  {item.key}
                </span>
              {/if}
            {/snippet}
          </WorkspacePicker>
          <ChevronRight size={14} style="color: var(--ds-text-subtle);" />
        {/if}

        {#if typeAllowed && selectedType === 'work-item' && (!workItemFormStore.parentItem || parentPickedHere) && (!lockedType || boardContext)}
          <ChipPicker
            value={pickedParent?.id ?? null}
            items={parentItems}
            getValue={(p) => p.id}
            getLabel={(p) => p.id === NO_PARENT ? '' : p.title}
            placeholder={`${t('createModal.new')} ${currentTypeName}`}
            searchable={true}
            dropdownWidth="28rem"
            testId="create-parent-chip"
            onSearchChange={onParentSearchChange}
            onSelect={selectParent}
          >
            {#snippet itemSnippet({ item })}
              {#if item.id === NO_PARENT}
                <span>{item.title}</span>
              {:else}
                {@const itemType = workItemFormStore.itemTypes.find((ty) => ty.id === item.item_type_id)}
                {#if itemType}<ItemTypeIcon {itemType} />{/if}
                <ItemKey {item} workspace={{ key: item.workspace_key }} clickable={false} />
                <span class="text-sm truncate" title={item.title}>{item.title}</span>
              {/if}
            {/snippet}
          </ChipPicker>
        {:else}
          <span data-testid="create-modal-heading" style="color: var(--ds-text);">
            {#if workItemFormStore.parentItem}
              {t('createModal.newChildItem')}
            {:else}
              {t('createModal.new')} {currentTypeName}
            {/if}
          </span>
        {/if}

        <button
          data-testid="create-modal-close"
          onclick={close}
          class="ml-auto p-1.5 rounded transition-colors"
          style="color: var(--ds-text-subtle);"
          onmouseover={(e) => e.currentTarget.style.backgroundColor = 'var(--ds-background-neutral-hovered)'}
          onmouseout={(e) => e.currentTarget.style.backgroundColor = 'transparent'}
          onfocus={(e) => e.currentTarget.style.backgroundColor = 'var(--ds-background-neutral-hovered)'}
          onblur={(e) => e.currentTarget.style.backgroundColor = 'transparent'}
          aria-label={t('aria.close')}
        >
          <X size={16} />
        </button>
      {/snippet}

      {#snippet body()}
        {#if typeAllowed && selectedType === 'work-item'}
          <WorkItemForm
            {workspaceOptions}
            bind:nameInputRef={nameInputRef}
          />
          {#if workItemFormStore.formData.workspace_id && workItemFormStore.selectedItemType && workspacePermissions.canCreate(workItemFormStore.formData.workspace_id)}
            <FragmentSlot point="item.create.panel" context={{workspaceId:workItemFormStore.formData.workspace_id, itemTypeId:workItemFormStore.formData.item_type_id}} />
          {/if}
        {:else if typeAllowed && selectedType === 'milestone'}
          <MilestoneForm
            bind:this={milestoneFormRef}
            bind:formData={milestoneFormData}
            bind:nameInputRef={nameInputRef}
          />
        {:else if typeAllowed && selectedType === 'workspace'}
          <WorkspaceForm
            bind:formData={workspaceFormData}
            templates={workspaceTemplateOptions}
            templatesLoading={workspaceTemplatesLoading}
            templatesError={workspaceTemplatesError}
            packs={workspacePackOptions}
            packsLoading={workspacePacksLoading}
            packsError={workspacePacksError}
            bind:nameInputRef={nameInputRef}
          />
        {:else if typeAllowed && selectedType === 'collection'}
          <CollectionForm
            bind:this={collectionFormRef}
            bind:formData={collectionFormData}
            bind:categoryId={collectionCategoryId}
            bind:nameInputRef={nameInputRef}
          />
        {/if}
        {#if boardWarning}
          <AlertBox id="board-create-warning" role="status" class="mt-3" variant="warning" message={boardWarning} />
        {/if}
      {/snippet}

      {#snippet footer()}
        {#if boardContext && placement}
          <div class="mr-auto flex min-w-0 items-center gap-2 pr-3 text-ds-text-subtle" data-testid="create-board-destination">
            <Columns3 size={16} class="shrink-0" />
            <div class="truncate" title={boardContext.name}>
              <StatusPill name={boardContext.name} color={boardContext.color} />
            </div>
            {#if spotlight?.laneName}
              <ChevronRight size={12} class="shrink-0" />
              <span class="truncate text-xs" title={spotlight.laneName}>{spotlight.laneName}</span>
            {/if}
            {#if boardContext.iteration && workItemFormStore.formData.iteration_id === boardContext.iteration.id}
              <ChevronRight size={12} class="shrink-0" />
              <span class="truncate text-xs" title={boardContext.iteration.name}>{boardContext.iteration.name}</span>
            {/if}
          </div>
        {/if}
        <Button
          id="create-modal-submit"
          onclick={handleSubmit}
          variant="primary"
          size="medium"
          keyboardHint={getDisplayString(submitShortcut)}
          loading={submitting}
          disabled={!isFormValid || submitting}
        >
          {t('createModal.create')} {currentTypeName}
        </Button>
      {/snippet}
    </CreateFormFrame>
</ModalBackdrop>
