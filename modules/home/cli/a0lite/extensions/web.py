"""Web access: search the web with DuckDuckGo HTML and fetch pages as plain text."""

import asyncio
import re
import urllib.error
import urllib.parse
import urllib.request
from html import unescape
from html.parser import HTMLParser

from .tools import Result, tool

TIMEOUT = 20
MAX_BYTES = 2_000_000
MAX_RESULTS = 8
MAX_FETCH = 20_000
UA = "Mozilla/5.0"  # the full browser UA gets a 202 challenge from DuckDuckGo HTML/Lite


class Page(HTMLParser):
    """Plain text of an HTML page: no scripts, styles or tags; blocks on separate lines."""

    BLOCKS = {"p", "div", "section", "article", "header", "footer", "main", "aside", "nav", "li", "tr", "table",
              "ul", "ol", "dl", "dt", "dd", "h1", "h2", "h3", "h4", "h5", "h6", "pre", "blockquote", "br", "hr"}
    SKIP = {"script", "style", "noscript", "template", "svg"}

    def __init__(self, html: str) -> None:
        super().__init__(convert_charrefs=True)
        self.skip = 0
        self.parts: list[str] = []
        self.title = ""
        self.in_title = False
        self.feed(html)
        self.close()

    def handle_starttag(self, tag: str, attrs) -> None:
        if tag in self.SKIP:
            self.skip += 1
        elif tag == "title":
            self.in_title = True
        elif tag in self.BLOCKS:
            self.parts.append("\n")

    def handle_endtag(self, tag: str) -> None:
        if tag in self.SKIP and self.skip:
            self.skip -= 1
        elif tag == "title":
            self.in_title = False
        elif tag in self.BLOCKS:
            self.parts.append("\n")

    def handle_data(self, data: str) -> None:
        if self.in_title:
            self.title += data
        elif not self.skip:
            self.parts.append(data)

    def text(self) -> str:
        text = unescape("".join(self.parts)).replace("\xa0", " ")
        lines = [" ".join(line.split()) for line in text.splitlines()]
        return "\n".join(line for line in lines if line)


class SearchResults(HTMLParser):
    """Title, URL and snippet of the results of DuckDuckGo HTML and Lite."""

    def __init__(self, html: str) -> None:
        super().__init__(convert_charrefs=True)
        self.field = ""
        self.close_tag = ""
        self.href = ""
        self.buf: list[str] = []
        self.items: list[dict[str, str]] = []
        self.feed(html)
        self.close()

    def handle_starttag(self, tag: str, attrs) -> None:
        attrs = dict(attrs)
        classes = (attrs.get("class") or "").split()
        if tag == "a" and "result-link" in classes or tag == "a" and "result__a" in classes:
            self.field, self.close_tag, self.href, self.buf = "title", "a", attrs.get("href") or "", []
        elif "result-snippet" in classes or "result__snippet" in classes:
            self.field, self.close_tag, self.buf = "snippet", tag, []

    def handle_endtag(self, tag: str) -> None:
        if not self.field or tag != self.close_tag:
            return
        text = " ".join("".join(self.buf).split())
        if self.field == "title":
            self.items.append({"title": text, "url": clean_url(self.href), "snippet": ""})
        elif self.items:
            self.items[-1]["snippet"] = text
        self.field = ""

    def handle_data(self, data: str) -> None:
        if self.field:
            self.buf.append(data)


def clean_url(url: str) -> str:
    """Direct URL behind a DuckDuckGo redirect, when there is one."""
    if url.startswith("//"):
        url = "https:" + url
    parsed = urllib.parse.urlparse(url)
    if parsed.netloc.endswith("duckduckgo.com") and parsed.path.startswith("/l/"):
        target = urllib.parse.parse_qs(parsed.query).get("uddg")
        if target:
            return target[0]
    return url


def request(url: str, data: bytes | None = None) -> str:
    headers = {"User-Agent": UA, "Accept-Language": "en-US,en;q=0.9"}
    if data is not None:
        headers["Content-Type"] = "application/x-www-form-urlencoded"
    req = urllib.request.Request(url, data=data, headers=headers)
    with urllib.request.urlopen(req, timeout=TIMEOUT) as resp:
        final = resp.geturl()
        if urllib.parse.urlparse(final).scheme not in ("http", "https"):
            raise ValueError(f"Refusing non-http URL: {final}")
        raw = resp.read(MAX_BYTES + 1)
        if len(raw) > MAX_BYTES:
            raw = raw[:MAX_BYTES]
        charset = resp.headers.get_content_charset() or "utf-8"
    return raw.decode(charset, errors="replace")


def search_sync(query: str) -> str:
    data = urllib.parse.urlencode({"q": query}).encode()
    try:
        html = request("https://lite.duckduckgo.com/lite/", data)
    except urllib.error.HTTPError as error:
        if error.code in (202, 429, 403):
            return f"DuckDuckGo refused the search (HTTP {error.code}); try again later or use web_fetch on a known URL."
        raise ValueError(f"Search failed: HTTP {error.code}") from error
    if "anomaly-modal" in html or "Unfortunately, bots use DuckDuckGo too" in html:
        return "DuckDuckGo blocked the search with a challenge (CAPTCHA); try again later or use web_fetch on a known URL."
    items = SearchResults(html).items[:MAX_RESULTS]
    if not items:
        return "No results."
    out = []
    for item in items:
        out.append(f"{item['title']}\n{item['url']}" + (f"\n{item['snippet']}" if item["snippet"] else ""))
    return "\n\n".join(out)


def fetch_sync(url: str, max_chars: int) -> str:
    if urllib.parse.urlparse(url).scheme not in ("http", "https"):
        raise ValueError("URL must start with http:// or https://")
    max_chars = max(500, min(int(max_chars), MAX_FETCH))
    try:
        body = request(url)
    except urllib.error.HTTPError as error:
        raise ValueError(f"Fetch failed: HTTP {error.code} {error.reason}") from error
    page = Page(body)
    title = " ".join(page.title.split())
    text = page.text()
    if title and not text.startswith(title):
        text = f"{title}\n\n{text}"
    if len(text) > max_chars:
        text = text[:max_chars].rstrip() + f"\n\n[truncated at {max_chars} characters]"
    return text or "Page has no readable text."


@tool(
    "web_search",
    "Search the web with DuckDuckGo HTML; returns titles, URLs and snippets.",
    {
        "type": "object",
        "properties": {
            "query": {"type": "string", "description": "Search query."},
        },
        "required": ["query"],
    },
)
async def web_search(query: str) -> str | Result:
    if not query.strip():
        return Result("Query cannot be empty.", False)
    try:
        return await asyncio.to_thread(search_sync, query)
    except (ValueError, urllib.error.URLError, TimeoutError, OSError) as error:
        return Result(str(error), False)


@tool(
    "web_fetch",
    "Fetch an http/https URL and return its readable plain text, optionally truncated.",
    {
        "type": "object",
        "properties": {
            "url": {"type": "string", "description": "Absolute http or https URL."},
            "max_chars": {"type": "integer", "description": "Maximum characters to return (default 8000, max 20000)."},
        },
        "required": ["url"],
    },
)
async def web_fetch(url: str, max_chars: int = 8000) -> str | Result:
    try:
        return await asyncio.to_thread(fetch_sync, url, max_chars)
    except (ValueError, urllib.error.URLError, TimeoutError, OSError) as error:
        return Result(str(error), False)
