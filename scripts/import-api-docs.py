#!/usr/bin/env python3
"""Import the public WeChat Shop API reference into the SDK manifest."""

from __future__ import annotations

import argparse
import concurrent.futures
import gzip
import html
import json
import re
import subprocess
from pathlib import Path


BASE = "https://developers.weixin.qq.com"
INDEX = f"{BASE}/doc/store/shop/dev_before/guide.html"
OUTPUT = Path(__file__).resolve().parents[1] / "resources" / "api-manifest.json"
CALLBACK_OUTPUT = Path(__file__).resolve().parents[1] / "resources" / "callback-manifest.json"


def fetch(url: str) -> bytes:
    data = subprocess.check_output(['curl', '-fsSL', '--retry', '2', '--retry-all-errors', '--max-time', '30', url])
    return gzip.decompress(data) if data.startswith(bytes([31, 139])) else data


def clean(value: str) -> str:
    return re.sub(r"\s+", " ", html.unescape(re.sub(r"<[^>]+>", " ", value))).strip()


def parse_tables(text: str) -> dict:
    schemas = {}
    sections = re.split(r"^###\s+", text, flags=re.M)
    for section in sections:
        heading = section.splitlines()[0].strip() if section.splitlines() else ""
        fence = re.search(r"```json\s*\n(.*?)\n```", section, re.S)
        if not heading or not fence:
            continue
        try:
            payload = json.loads(fence.group(1))
        except json.JSONDecodeError:
            continue
        if isinstance(payload, list) and payload and isinstance(payload[0], dict) and "参数名" in payload[0]:
            schemas[heading] = payload

    return schemas


def parse_page(item: tuple[str, str]) -> dict:
    path, title = item
    markdown_path = re.sub(r"\.html(?:\?.*)?$", ".md", path)
    text = fetch(BASE + markdown_path).decode("utf-8")

    name_match = re.search(r"接口英文名[：:]\s*`?([A-Za-z0-9_.-]+)", text)
    if not name_match:
        raise ValueError(f"Missing API name: {path}")
    name = name_match.group(1)
    call_match = re.search(r"```(?:bash|http)?\s*\n(GET|POST|PUT|DELETE|PATCH)\s+(https?://[^\s`]+)", text, re.I)
    method = "POST"
    endpoint = None
    if call_match:
        method = call_match.group(1).upper()
        endpoint = re.sub(r"\?.*$", "", call_match.group(2))

    schemas = parse_tables(text)

    cloud_match = re.search(r"调用方法[：:]\s*`?([A-Za-z0-9_.-]+)", text)
    permission_sets = re.findall(r"权限集\s*id\s*为[：:]\s*([0-9,，、\s]+)", text, re.I)
    permission_ids = []
    for permission_text in permission_sets:
        permission_ids.extend(re.findall(r"\d+", permission_text))

    operation = re.sub(r"[^A-Za-z0-9]+", " ", name).strip()
    operation = "".join(word[:1].upper() + word[1:] for word in operation.split())
    relative = path.split("/API/", 1)[-1].rsplit("/", 1)[0]
    category = re.sub(r"[^A-Za-z0-9]+", " ", relative)
    category = "".join(word[:1].upper() + word[1:] for word in category.split()) or "General"
    return {
        "name": name,
        "operation": operation,
        "title": title,
        "category": "Compass" if category == "CompassV1" else category,
        "method": method,
        "endpoint": endpoint,
        "cloudMethod": cloud_match.group(1) if cloud_match else None,
        "permissionSetIds": sorted(set(permission_ids), key=int),
        "supportsThirdParty": "支持第三方平台代微信小店商家调用" in text,
        "doc": BASE + path,
        "schemas": schemas,
        "unavailable": False,
    }


def parse_callback(item: tuple[str, str]) -> dict:
    path, title = item
    markdown_path = re.sub(r"\.html(?:\?.*)?$", ".md", path)
    text = fetch(BASE + markdown_path).decode("utf-8")

    event_match = re.search(r"事件英文名[：:]\s*`?([A-Za-z0-9_.-]+)", text)
    schemas = parse_tables(text)

    return {
        "title": title,
        "eventName": event_match.group(1) if event_match else None,
        "doc": BASE + path,
        "schemas": schemas,
        "unavailable": False,
    }


def catalog(source, section, dest, key, identifier, parser, refresh):
    html_text = fetch(source).decode('utf-8')
    links = re.findall(r'<a\b[^>]*href="([^"]+)"[^>]*>(.*?)</a>', html_text, re.S | re.I)
    pages = {path: clean(label) for path, label in links
             if path.startswith('/doc/store/shop/' + section + '/') and path.endswith('.html')}
    if not pages:
        raise ValueError(f'Empty directory: {source}')
    previous = json.loads(dest.read_text(encoding='utf-8'))[key] if dest.exists() else []
    cached = {e['doc']: e for e in previous} if not refresh else {}
    entries = [cached[BASE + p] for p in pages if BASE + p in cached]
    missing = [(p, label) for p, label in pages.items() if BASE + p not in cached]
    with concurrent.futures.ThreadPoolExecutor(max_workers=4) as pool:
        entries.extend(pool.map(parser, missing))
    for entry in entries:
        if not entry[identifier] or not entry['schemas'] or (key == 'apis' and not entry['endpoint']):
            raise ValueError(f'Incomplete entry: {entry["doc"]}')
    current = {e[identifier] for e in entries}
    dropped = {e[identifier] for e in previous} - current
    if dropped or len(entries) != len(current):
        raise ValueError(f'Check duplicate entries or missing names: {sorted(dropped)}')
    entries.sort(key=lambda e: (e.get('category', ''), e[identifier]))
    print(f'{len(entries)} {key}, {len(missing)} downloaded')
    return json.dumps({'source': source, key: entries}, ensure_ascii=False, indent=2) + '\n'


def main():
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument('--refresh', action='store_true', help='Also fetch pages with unchanged URLs')
    args = cli.parse_args()
    api = catalog(INDEX, 'API', OUTPUT, 'apis', 'name', parse_page, args.refresh)
    callback = catalog(f'{BASE}/doc/store/shop/dev_before/message_push.html', 'notify',
                       CALLBACK_OUTPUT, 'events', 'eventName', parse_callback, args.refresh)
    OUTPUT.parent.mkdir(parents=True, exist_ok=True)
    for path, text in [(OUTPUT, api), (CALLBACK_OUTPUT, callback)]:
        tmp = path.with_suffix('.tmp')
        tmp.write_text(text, encoding='utf-8')
        tmp.replace(path)


if __name__ == '__main__':
    main()
