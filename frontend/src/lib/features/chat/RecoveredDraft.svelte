<script>
  import AlertBox from '../../components/AlertBox.svelte';
  import Button from '../../components/Button.svelte';
  import CopyButton from '../../components/CopyButton.svelte';
  import { chatStore } from '../../stores/chatStore.svelte.js';
  import { t } from '../../stores/i18n.svelte.js';
</script>

{#if chatStore.recoveredDraft && chatStore.sessionType === 'general'}
  <AlertBox variant="info" role="status" class="mb-2">
    <p>{t('mobile.chat.recoveredDraft')}</p>
    <p class="my-2 max-h-24 overflow-auto whitespace-pre-wrap wrap-anywhere select-text" dir="auto" data-testid="chat-recovered-draft">{chatStore.recoveredDraft}</p>
    <div class="flex items-center gap-2">
      <CopyButton text={chatStore.recoveredDraft} size="sm" title={t('common.copy')} label={t('common.copy')} dataTestid="chat-copy-draft" />
      <Button variant="ghost" size="small" onclick={chatStore.dismissRecoveredDraft} dataTestid="chat-dismiss-draft">{t('common.dismiss')}</Button>
    </div>
  </AlertBox>
{/if}
