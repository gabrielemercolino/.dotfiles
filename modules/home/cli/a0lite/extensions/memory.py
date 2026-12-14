"""Durable memory: a hand-editable markdown file shown to the model in `<memory>`, and a tool to update it."""

import re
from pathlib import Path

from core import paths, ui
from core.commands import command
from core.extensions import Call, after, before
from . import agent
from .tools import Result, tool

FILE = paths.personal() / "memory.md"
MAX_CHARS = 4000

POLICY = f"""Durable facts about the user, their preferences, conventions, decisions and constraints.

Save with the memory tool, without asking, when: the user states a durable preference, constraint or fact about themselves or their setup; the user corrects you; a decision or convention is made that future sessions need.

Do not save: transient task details, things already in the repo or config, secrets (the tool refuses them), obvious general knowledge.

When the user corrects you or states a preference, save it right away, before finishing your reply.

One line per fact, terse and self-contained. Replace stale lines instead of adding duplicates. Keep under {MAX_CHARS} characters."""

SECRETS = [
    re.compile(r"-----BEGIN [A-Z ]*PRIVATE KEY-----"),
    re.compile(
        r"\b(?:sk-[A-Za-z0-9_-]{16,}|gh[pousr]_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}"
        r"|glpat-[A-Za-z0-9_-]{16,}|xox[abprs]-[A-Za-z0-9-]{10,}|AKIA[0-9A-Z]{16}|AIza[0-9A-Za-z_-]{30,})\b"
    ),
    re.compile(r"(?i)\b(?:api[_-]?key|secret|token|passw(?:or)?d)\s*[:=]\s*['\"]?[A-Za-z0-9/+_.-]{8,}"),
]


def read() -> str:
    return FILE.read_text(encoding="utf-8") if FILE.is_file() else ""


def write(text: str) -> None:
    FILE.parent.mkdir(parents=True, exist_ok=True)
    FILE.write_text(text, encoding="utf-8")


def entry_line(text: str) -> str:
    line = " ".join(text.split())
    if not line:
        raise ValueError("An entry cannot be empty.")
    return line if line.startswith("- ") else f"- {line}"


def secret(text: str) -> bool:
    return any(pattern.search(text) for pattern in SECRETS)


def lines() -> list[str]:
    return read().rstrip("\n").splitlines() if read().strip() else []


def find(lines: list[str], match: str) -> int:
    if not match.strip():
        raise ValueError("Give the text of the entry to match.")
    hits = [i for i, line in enumerate(lines) if match in line]
    if not hits:
        raise LookupError(f"No entry matches: {match}")
    if len(hits) > 1:
        raise LookupError("More than one entry matches; be more specific: " + "; ".join(lines[i] for i in hits))
    return hits[0]


def check_size(lines: list[str]) -> None:
    text = "\n".join(lines) + "\n"
    if len(text) > MAX_CHARS:
        raise ValueError(f"Memory would be {len(text)} characters, over the {MAX_CHARS} limit. Consolidate or remove entries first.")


def apply(action: str, text: str = "", match: str = "") -> str:
    current = lines()
    if action == "list":
        return "\n".join(current) or "Memory is empty."
    if action in ("add", "replace"):
        line = entry_line(text)
        if secret(text):
            raise ValueError("Refusing to save what looks like a secret.")
        if action == "add":
            if line in current:
                return f"Already in memory: {line}"
            updated = [*current, line]
        else:
            index = find(current, match)
            updated = list(current)
            updated[index] = line
            if line in current and current[index] != line:
                raise ValueError(f"Another entry already says: {line}")
        check_size(updated)
        write("\n".join(updated) + "\n")
        return f"Memory saved ({len(updated)} entries)."
    if action == "remove":
        index = find(current, match)
        removed = current.pop(index)
        write("\n".join(current) + ("\n" if current else ""))
        return f"Removed: {removed}"
    raise ValueError("Action is one of: add, replace, remove, list.")


@tool(
    "memory",
    "Read or update the durable memory file shown in the <memory> section of the system prompt. "
    "Use it to save durable preferences, facts, corrections and decisions; one line per entry.",
    {
        "type": "object",
        "properties": {
            "action": {"type": "string", "enum": ["add", "replace", "remove", "list"]},
            "entry": {"type": "string", "description": "New entry text for add or replace."},
            "match": {"type": "string", "description": "Text identifying the existing entry for replace or remove."},
        },
        "required": ["action"],
    },
)
async def memory(action: str, entry: str = "", match: str = "") -> str | Result:
    try:
        return apply(action, entry, match)
    except (ValueError, LookupError) as error:
        return Result(str(error), False)


@after("extensions.agent.sections")
def prompt(call: Call) -> None:
    body = read().strip()
    call.result["memory"] = POLICY + (f"\n\n{body}" if body else "\n\n(no entries yet)")


@command("memory", "Show the durable memory file")
def show(args: str = "") -> None:
    ui.write(read().strip() or "Memory is empty.")


CORRECTION = re.compile(
    r"(?i)(?:^\s*(?:no\b|nope\b|wrong\b|actually\b|instead\b)"
    r"|(?:that's|that is|you're|you are)\s+(?:wrong|incorrect)"
    r"|\b(?:don't|do not|never|remember)\b"
    r"|\b(?:non è|sbagliato|invece|non devi|ricorda)\b)"
)


@before("extensions.agent.turn")
def correction(call: Call) -> None:
    """Remind the model to save what the user corrects or asks it to remember before replying."""
    text = call.args[0] if call.args and isinstance(call.args[0], str) else ""
    if CORRECTION.search(text):
        agent.attach(
            {
                "type": "text",
                "text": "The user may be correcting you or giving a durable preference. "
                "If so, save it with the memory tool before replying.",
            }
        )
