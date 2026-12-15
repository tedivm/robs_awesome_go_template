#!/usr/bin/env node
// Enforce data-testid on interactive elements and verify every test ID used by
// the test suite exists in the source tree.
import { readFileSync, readdirSync, statSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import path from 'node:path';
import { parse } from 'svelte/compiler';

const FRONTEND_ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const SRC = path.join(FRONTEND_ROOT, 'src');
const TESTS = path.join(FRONTEND_ROOT, 'tests');
const INTERACTIVE = new Set(['button', 'input', 'select', 'textarea', 'a']);

function walkFiles(dir, predicate) {
	const out = [];
	if (!statSync(dir).isDirectory()) return out;
	const walk = (d) => {
		for (const entry of readdirSync(d)) {
			const full = path.join(d, entry);
			if (statSync(full).isDirectory()) walk(full);
			else if (predicate(full)) out.push(full);
		}
	};
	walk(dir);
	return out;
}

const svelteFiles = walkFiles(SRC, (f) => f.endsWith('.svelte'));
const testFiles = walkFiles(TESTS, (f) => f.endsWith('.ts') || f.endsWith('.js'));
const failures = [];
let checkedElements = 0;

for (const file of svelteFiles) {
	const source = readFileSync(file, 'utf8');
	let ast;
	try {
		ast = parse(source, { modern: true });
	} catch (err) {
		failures.push(`${path.relative(FRONTEND_ROOT, file)}: parse error: ${err.message}`);
		continue;
	}
	const walk = (node) => {
		if (!node || typeof node !== 'object') return;
		if (Array.isArray(node)) {
			node.forEach(walk);
			return;
		}
		if (node.type === 'RegularElement' && INTERACTIVE.has(node.name)) {
			checkedElements++;
			const attrs = node.attributes ?? [];
			const ok = attrs.some(
				(a) =>
					a.name === 'data-testid' ||
					a.name === 'data-testid-ignore' ||
					a.type === 'SpreadAttribute'
			);
			if (!ok) {
				const line = source.slice(0, node.start).split('\n').length;
				failures.push(
					`${path.relative(FRONTEND_ROOT, file)}:${line} <${node.name}> is missing data-testid`
				);
			}
		}
		for (const key of Object.keys(node)) {
			if (key === 'parent') continue;
			walk(node[key]);
		}
	};
	walk(ast.fragment);
}

const sourceText = svelteFiles.map((f) => readFileSync(f, 'utf8')).join('\n');
const referenced = new Map();
for (const file of testFiles) {
	const text = readFileSync(file, 'utf8');
	const pattern = /(?:getByTestId\(|data-testid\s*[:=]\s*)['"]([^'"]+)['"]/g;
	for (const match of text.matchAll(pattern)) {
		if (!referenced.has(match[1])) referenced.set(match[1], []);
		referenced.get(match[1]).push(path.relative(FRONTEND_ROOT, file));
	}
}
for (const [testId, files] of referenced) {
	const literal = `data-testid="${testId}"`;
	const single = `data-testid='${testId}'`;
	if (!sourceText.includes(literal) && !sourceText.includes(single)) {
		failures.push(`${files[0]}: getByTestId("${testId}") has no matching data-testid in src`);
	}
}

if (failures.length > 0) {
	console.error('check-testids failed:\n' + failures.join('\n'));
	process.exit(1);
}
console.log(
	`check-testids: ${svelteFiles.length} files, ${checkedElements} interactive elements, ${referenced.size} test IDs OK`
);
