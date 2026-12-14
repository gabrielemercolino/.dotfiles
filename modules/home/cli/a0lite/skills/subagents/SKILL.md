---
name: subagents
description: Load when delegating work to a subagent, running a second model call or writing a temporary Python script that uses the a0lite LLM API with its own restricted tools.
---

# Subagents as temporary Python scripts

A subagent is a temporary Python script run with `python3` from the terminal tool.
`python3` is on PATH, and `PYTHONPATH` already points at the a0lite package, so `from core import config` and `from extensions import llm` work.
The script makes its own `llm.complete()` calls and implements only the tools you pass to it; it has no a0lite UI, memory, skills, or session state.

Use one when a task would flood the main context (long codebase exploration, many files, independent checks) or when the subagent needs a smaller, read-only tool set. The main agent only reads what the script prints.

## Template

```python
import asyncio
import json
from pathlib import Path

from core import config
from extensions import llm

# Optional: choose a cheaper model for the subagent without touching config.json on disk.
# config.save({"provider": "deepseek", "model": "deepseek-flash"}, persist=False)

SYSTEM = """You are a read-only codebase explorer.
Use the provided tools; never modify files. Finish with a concise report using absolute paths."""

def read_file(path: str, start: int = 1, end: int = 400) -> str:
    lines = Path(path).read_text(errors="replace").splitlines()
    return "\n".join(f"{i}: {line}" for i, line in enumerate(lines[start - 1:end], start))

def search_text(pattern: str, root: str = ".") -> str:
    hits = []
    for file in Path(root).rglob("*"):
        if file.is_file() and ".git" not in file.parts:
            try:
                for no, line in enumerate(file.read_text(errors="replace").splitlines(), 1):
                    if pattern in line:
                        hits.append(f"{file}:{no}: {line}")
                        if len(hits) >= 80:
                            return "\n".join(hits)
            except OSError:
                pass
    return "\n".join(hits) or "No matches."

TOOLS = {
    "read_file": {
        "fn": read_file,
        "schema": {
            "type": "function",
            "function": {
                "name": "read_file",
                "description": "Read a text file with line numbers (read-only).",
                "parameters": {
                    "type": "object",
                    "properties": {
                        "path": {"type": "string"},
                        "start": {"type": "integer"},
                        "end": {"type": "integer"},
                    },
                    "required": ["path"],
                },
            },
        },
    },
    "search_text": {
        "fn": search_text,
        "schema": {
            "type": "function",
            "function": {
                "name": "search_text",
                "description": "Search files under root for a literal text pattern (read-only).",
                "parameters": {
                    "type": "object",
                    "properties": {
                        "pattern": {"type": "string"},
                        "root": {"type": "string"},
                    },
                    "required": ["pattern"],
                },
            },
        },
    },
}

async def main() -> None:
    provider, model = llm.current()
    # Merge model-specific request body, as the running a0lite params extension does.
    settings = config.load()
    own = settings.get("providers", {}).get(provider.name, {}).get("models", {}).get(model, {}).get("body", {})
    provider.body = config.merge(provider.body, own)

    messages = [
        {"role": "system", "content": SYSTEM},
        {"role": "user", "content": "Find where A0LITE_HOME is read."},
    ]
    schemas = [tool["schema"] for tool in TOOLS.values()]

    while True:
        reply = await llm.complete(messages, on_text=lambda text: None, tools=schemas)
        messages.append({k: v for k, v in reply.items() if not k.startswith("_")})
        calls = reply.get("tool_calls") or []
        if not calls:
            print(reply.get("content", ""))
            return
        for call in calls:
            name = call["function"]["name"]
            try:
                arguments = json.loads(call["function"].get("arguments") or "{}")
                name_in_tools = name in TOOLS
                result = TOOLS[name]["fn"](**arguments) if name_in_tools else f"Unknown tool: {name}"
            except Exception as error:
                result = f"Error: {error}"
            messages.append({"role": "tool", "tool_call_id": call["id"], "content": str(result)})

asyncio.run(main())
```

## Rules

- Write the temporary script under `/tmp`, run it with `python3`, and delete it when done.
- Keep the subagent's tool list as small as the task allows; implement read-only tools with Python or a strict whitelist of commands, not general shell access.
- Print only the final report or selected findings so the main context stays small.
- Model override is a single in-memory `config.save(..., persist=False)`; include `"provider"` too if changing provider.
- If the script fails, read stderr and fix the script; do not retry blindly.
