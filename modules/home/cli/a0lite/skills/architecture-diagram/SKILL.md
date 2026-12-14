---
name: architecture-diagram
description: Load when asked for an interactive, click-through architecture diagram (system, data flow, CI/CD, multi-agent): single self-contained HTML with animated step-by-step flows, modes, dark/light theme.
---

# Interactive architecture diagrams (single HTML)

Start from `template.html` next to this file; copy it, then edit only its marked sections. Do not build CSS, player, wires, side panel or linter yourself.

Save the result as `/tmp/a0lite-diagrams/<name>.html` (create the dir if missing).
Only move it to a persistent location when the user explicitly asks.
Call `serve_diagrams` (optionally with `file: "<name>.html"`) to serve it and open it in the browser.

## Template editing

Read the top comment and the "EDIT THESE THINGS" notes in the template.

1. Replace `{{SYSTEM_NAME}}`, `{{PROJECT_LABEL}}`, `{{TAGLINE}}`, `{{SUBTITLE}}` in `<title>`/`<header>`; set `<html lang="it">` for Italian.
2. `.modepick` buttons: mode keys (snake_case, e.g. `offline`/`online` or `dev`/`prod`), one button per mode; remove the block for a single-mode diagram. Update `state.mode`.
3. `.legend`: one item per role used (`user`, `orch`, `compute`, `embed`, `vector`, `seed`, `ext`), remove unused ones.
4. `.flowtabs`: one button per key in `flows` (`data-flow` must match the key); digits 1-9 derive from order. Update `state.flow`.
5. `.node` divs in `.stage`: one per component with unique `data-id`, `data-role`, inline `style="left: …%; top: …%;"`. Place user left (~2%), orchestrator middle (~26-52%), datastores/compute right (~78%), spread rows (top ~8/38/70%) and keep >=24% horizontal gap and >=30% vertical gap to avoid tile overlap/wire crossings. Keep the `.step-badge` span. Optional per-mode attributes: `data-label-<mode>`, `data-tech-<mode>`, `data-port-<mode>` on child divs, `data-modes="modeA"` on a node to show only in those modes.
6. `flows` object in JS: one key per scenario, `name`, `note`, `steps[]`. Keep it plain data (strings/arrays/objects; no variables or function calls). Each step: `from`, `to` (node `data-id`s; `from == to` renders a loop), `color` (`--c-orch`, `--c-user`, `--c-vector`, `--c-compute`, `--c-embed`, `--c-seed`, `--c-ext`), `title`, `route`, `desc` (inline HTML allowed: `<em>`, `<strong>`, `<code>`, `<br>`), `payload` (or `payload<ModeName>` per mode), `chips`. In strings write closing script tags as `<\/script>`.
7. A first step usually goes from the user/entry to the orchestrator, the last returns a result to the user.

After editing, remove every `{{...}}` placeholder (grep for `{{`), remove template nodes/flows not used, and keep ids consistent between nodes and steps. No companion markdown file unless the user asks.

## Grounding

When drawing from a real repo, read the actual files first; cite `data-src="path:lines"` on nodes and `src: "path:lines"` on steps at the current commit, set `SOURCE.repo`/`SOURCE.commit`, and mark inferred things with `data-assumed="why"` / `assumed:"why"`. Do not invent components.
