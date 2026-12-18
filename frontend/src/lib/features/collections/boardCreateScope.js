import { NodeType, QLParser, QLTokenizer, TokenType } from '../../utils/ql.js';

function parseFilter(query) {
  if (!query?.trim()) return true;
  try {
    return new QLParser(new QLTokenizer(query).tokenize()).parse();
  } catch {
    return null;
  }
}

function fieldValues(field, operand, { workspace, itemType, status }) {
  switch (field) {
    case 'workspace':
      return [workspace?.key, workspace?.name];
    case 'workspacekey':
      return [workspace?.key];
    case 'workspaceid':
    case 'workspace_id':
      return [workspace?.id];
    case 'itemtype':
    case 'itemtypeid':
    case 'item_type_id':
      return [operand.dataType === TokenType.NUMBER ? itemType?.id : itemType?.name];
    case 'itemtypename':
    case 'type':
      return [itemType?.name];
    case 'status':
      return [status.name];
    case 'status_id':
    case 'statusid':
      return [status.id];
    case 'statuscompleted':
    case 'status_completed':
      return [status.is_completed ?? status.category?.is_completed];
    default:
      return [];
  }
}

function and(a, b) {
  if (a === false || b === false) return false;
  return a && b;
}

function or(a, b) {
  if (a === true || b === true) return true;
  return a === null || b === null ? null : false;
}

/** @returns {boolean|null} Null means a server-side check is required. */
function matches(node, draft) {
  if (node === true || node === null) return node;
  const op = node.operator;
  if (node.type === NodeType.BINARY_OP) {
    const right = matches(node.right, draft);
    if (op === 'NOT') return right === null ? null : !right;
    const left = matches(node.left, draft);
    return op === 'AND' ? and(left, right) : or(left, right);
  }
  if (!['=', '!=', '<>', 'IN', 'NOT IN'].includes(op)) return null;
  const field = node.field ?? node.left;
  if (field.type !== NodeType.IDENTIFIER) return null;
  const name = field.value.toLowerCase();
  const operands = node.values?.values ?? [node.right];
  let result = false;
  for (const operand of operands) {
    if (![NodeType.LITERAL, NodeType.IDENTIFIER].includes(operand.type) || operand.value == null) {
      return null;
    }
    const values = fieldValues(name, operand, draft);
    if (!values.length || values.some((value) => value == null)) return null;
    const expected = String(operand.value).toLowerCase();
    result = values.some((value) => String(value).toLowerCase() === expected);
    if (result) break;
  }
  return op === '=' || op === 'IN' ? result : !result;
}

export function boardCreateScope(collectionQL, subFilterQL, statuses) {
  const saved = parseFilter(collectionQL);
  const view = parseFilter(subFilterQL);
  const byId = new Map(statuses.map((status) => [status.id, status]));
  return (statusIds, workspace, itemType, workflowStatuses = null) => {
    let possible = null;
    for (const statusId of statusIds) {
      if (workflowStatuses?.length && !workflowStatuses.some((s) => s.id === statusId)) continue;
      const draft = { workspace, itemType, status: byId.get(statusId) ?? { id: statusId } };
      const match = and(matches(saved, draft), matches(view, draft));
      if (match === true) return { statusId, verified: true };
      if (match === null) possible ??= { statusId, verified: false };
    }
    return possible;
  };
}
