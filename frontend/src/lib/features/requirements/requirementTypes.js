export const REQUIREMENT_TYPES = [
  'business_requirement',
  'functional_requirement',
  'non_functional_requirement',
  'business_rule',
  'use_case',
  'business_process',
  'system_specification',
  'api_specification',
  'data_model',
  'architecture_decision',
  'glossary_entry',
];

export function requirementTypeLabel(t, id, types) {
  const name = types?.find((type) => type.id === id)?.name;
  return name || (REQUIREMENT_TYPES.includes(id) ? t(`requirements.type.${id}`) : id);
}

export function requirementTypeOptions(t, types, includeDisabled = false) {
  return types
    .filter((type) => includeDisabled || type.enabled)
    .map(({ id, enabled }) => {
      const label = requirementTypeLabel(t, id, types);
      return { value: id, label: enabled ? label : `${label} (${t('common.disabled')})` };
    });
}
