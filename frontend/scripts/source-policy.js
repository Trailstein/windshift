import { parse } from 'svelte/compiler';
import ts from 'typescript';

const prose =
  'Express the behavior in code or a regression test; fix the cause rather than explaining a workaround.';

function isToolComment(text) {
  return (
    /^(?:\/\/|\/\*|<!--)\s*(?:svelte-ignore\s+\w|biome-ignore(?:-all|-start|-end)?\s+\S|shortcut-guard-exempt\b|@ts-(?:check|nocheck|expect-error|ignore)\b|@vite-ignore\b|[#@]__PURE__\b|SPDX-License-Identifier:|Copyright\b|@license\b)/i.test(
      text
    ) ||
    /^\/\/\/\s*<reference\b/.test(text) ||
    (text.startsWith('/**') &&
      /(?:^\/\*\*|\n\s*\*)\s*@(param|returns?|type|typedef|property|template|satisfies|import|deprecated)\b/.test(
        text
      ))
  );
}

function scriptComments(path, source, visit) {
  const file = ts.createSourceFile(path, source, ts.ScriptTarget.Latest);
  const seen = new Set();
  function walk(node) {
    if (ts.isJSDoc(node)) return;
    if (node.kind <= ts.SyntaxKind.LastToken) {
      const collect = (start, end) => {
        if (!seen.has(start)) visit(start, end);
        seen.add(start);
      };
      ts.forEachLeadingCommentRange(source, node.pos, collect);
      ts.forEachTrailingCommentRange(source, node.pos, collect);
    } else {
      for (const child of node.getChildren(file)) walk(child);
    }
  }
  walk(file);
}

function walkMarkup(node, comment) {
  if (!node || typeof node !== 'object') return;
  if (node.type === 'Comment') {
    comment(node.start, node.end);
    return;
  }
  for (const child of Object.values(node)) {
    if (Array.isArray(child)) {
      for (const element of child) walkMarkup(element, comment);
    } else if (child?.type) walkMarkup(child, comment);
  }
}

export function checkFrontend(path, source, report) {
  const lines = ts.computeLineStarts(source);
  const line = (offset) => ts.computeLineAndCharacterOfPosition(lines, offset).line + 1;
  const comment = (start, end) => {
    if (!isToolComment(source.slice(start, end))) report(line(start), line(end - 1), prose);
  };
  if (!path.endsWith('.svelte')) {
    scriptComments(path, source, comment);
    return;
  }
  const component = parse(source, { modern: true, filename: path });
  for (const { start, end } of component.comments) comment(start, end);
  walkMarkup(component.fragment, comment);
}
