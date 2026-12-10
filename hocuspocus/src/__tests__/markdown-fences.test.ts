// Markdown from other tools: fence languages read by their first word, and
// Azure DevOps `::: mermaid` blocks taken as Mermaid code blocks.

import test from "node:test";
import assert from "node:assert/strict";
import { azureMermaidToFences, fenceLanguage } from "../markdown-fences.js";
import { parseOutlineMarkdown } from "../markdown-parser.js";

test("fenceLanguage reads the first word, lowercased", () => {
  assert.equal(fenceLanguage("mermaid"), "mermaid");
  assert.equal(fenceLanguage("Mermaid"), "mermaid");
  assert.equal(fenceLanguage("  python title=\"app.py\""), "python");
  assert.equal(fenceLanguage("{.mermaid}"), "mermaid");
  assert.equal(fenceLanguage("c++"), "c++");
  assert.equal(fenceLanguage(""), null);
  assert.equal(fenceLanguage(null), null);
});

test("an Azure DevOps mermaid block becomes a mermaid fence", () => {
  const md = "Intro\n\n::: mermaid\ngraph LR\n  a --> b\n:::\n\nAfter";
  assert.equal(
    azureMermaidToFences(md),
    "Intro\n\n```mermaid\ngraph LR\n  a --> b\n```\n\nAfter",
  );
});

test("Azure blocks: no closing marker or inside a fence is left alone", () => {
  const unclosed = "::: mermaid\ngraph LR\n  a --> b";
  assert.equal(azureMermaidToFences(unclosed), unclosed);
  const fenced = "```\n::: mermaid\ngraph LR\n:::\n```";
  assert.equal(azureMermaidToFences(fenced), fenced);
});

test("Azure blocks holding backticks get a longer fence", () => {
  const md = "::: mermaid\ngraph LR\n  a[\"```\"] --> b\n:::";
  assert.equal(azureMermaidToFences(md), "````mermaid\ngraph LR\n  a[\"```\"] --> b\n````");
});

function codeBlocks(markdown: string): Array<{ language: unknown; text: string }> {
  const out: Array<{ language: unknown; text: string }> = [];
  parseOutlineMarkdown(markdown).descendants((node) => {
    if (node.type.name === "codeBlock") out.push({ language: node.attrs.language, text: node.textContent });
    return true;
  });
  return out;
}

test("pages written from Markdown get mermaid code blocks from every form", () => {
  assert.deepEqual(codeBlocks("```Mermaid\ngraph LR\n  a --> b\n```"), [
    { language: "mermaid", text: "graph LR\n  a --> b" },
  ]);
  assert.deepEqual(codeBlocks('```mermaid title="Flow"\ngraph LR\n```'), [
    { language: "mermaid", text: "graph LR" },
  ]);
  assert.deepEqual(codeBlocks("::: mermaid\nsequenceDiagram\n  A->>B: hi\n:::"), [
    { language: "mermaid", text: "sequenceDiagram\n  A->>B: hi" },
  ]);
});

test("notices still parse beside an Azure mermaid block", () => {
  const types: string[] = [];
  parseOutlineMarkdown(":::info\nNote\n:::\n\n::: mermaid\ngraph LR\n:::").forEach((n) => {
    types.push(n.type.name);
  });
  assert.deepEqual(types, ["wikiNotice", "codeBlock"]);
});
