#!/usr/bin/env node
// Claude Code PreToolUse hook: blocks a `git commit` whose message breaks
// .claude/rules/commits.md. Reads the tool call as JSON on stdin; exit 2 blocks
// the call and shows stderr to Claude. Commits whose message it can't see
// (--no-edit, an editor) pass.
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';

const TYPES = 'feat|fix|perf|refactor|test|docs|build|ci|chore|revert';
const HEADER = new RegExp(`^(${TYPES})(\\([a-z0-9][a-z0-9./-]*\\))?!?: (.+)$`);

let input;
try {
  input = JSON.parse(readFileSync(0, 'utf8'));
} catch {
  process.exit(0);
}
const command = input?.tool_input?.command;
if (typeof command !== 'string' || !/\bgit\b[^\n;|&]*\bcommit\b/.test(command)) process.exit(0);

const message = findMessage(command, input.cwd);
if (message === null) process.exit(0);

const problems = check(message);
if (problems.length === 0) process.exit(0);

process.stderr.write(
  `Commit blocked: the message breaks .claude/rules/commits.md.\n` +
    problems.map((p) => `- ${p}`).join('\n') +
    `\nRewrite it as one line, \`type(scope)!: summary\` (≤ 72 characters), and commit again.\n`,
);
process.exit(2);

function findMessage(cmd, cwd) {
  // Heredoc: -m "$(cat <<'EOF' … EOF)" or -F - <<EOF … EOF
  const heredoc = cmd.match(/<<-?\s*(['"]?)(\w+)\1[^\n]*\n([\s\S]*?)\n\s*\2\b/);
  if (heredoc) return heredoc[3];
  // PowerShell here-string: -m @' … '@ or @" … "@
  const here = cmd.match(/@(['"])\r?\n([\s\S]*?)\r?\n\1@/);
  if (here) return here[2];

  const parts = [];
  const flag = /(?:^|\s)(?:-m|--message)(?:=|\s+)("((?:\\.|[^"\\])*)"|'([^']*)'|(\S+))/g;
  const short = /(?:^|\s)-[a-zA-Z]*m\s*("((?:\\.|[^"\\])*)"|'([^']*)')/g; // -am "…", -m"…"
  for (const re of [flag, short]) {
    for (const m of cmd.matchAll(re)) {
      parts.push(m[2] !== undefined ? m[2].replace(/\\(["\\$`])/g, '$1') : (m[3] ?? m[4]));
    }
  }
  if (parts.length > 0) return [...new Set(parts)].join('\n\n');

  const file = cmd.match(/(?:^|\s)(?:-F|--file)(?:=|\s+)(?:"([^"]+)"|'([^']+)'|(\S+))/);
  if (file) {
    const path = file[1] ?? file[2] ?? file[3];
    if (path === '-') return null;
    try {
      return readFileSync(resolve(cwd ?? '.', path), 'utf8');
    } catch {
      return null;
    }
  }
  return null;
}

function check(raw) {
  const message = raw.replace(/\r/g, '').replace(/\n+$/, '');
  const lines = message.split('\n');
  const header = lines[0];
  const problems = [];
  if (lines.length > 1) problems.push('One line only: no body, footers or trailers (no Co-Authored-By).');
  if (header.length > 72) problems.push(`The line is ${header.length} characters; the limit is 72.`);
  const m = header.match(HEADER);
  if (!m) {
    problems.push(`Start with a type and a colon: ${TYPES.split('|').join(', ')}; scope in lowercase parentheses.`);
  } else {
    const summary = m[3];
    if (/^[A-Z][a-z]/.test(summary)) problems.push('Start the summary in lowercase.');
    if (/\.$/.test(summary)) problems.push('No period at the end.');
    if (/^\s/.test(summary)) problems.push('One space after the colon.');
  }
  return problems;
}
