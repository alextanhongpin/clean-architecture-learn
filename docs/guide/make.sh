#!/usr/bin/env bash
# Builds clean-architecture-in-go.pdf. See README.md for what it needs.
set -euo pipefail
cd "$(dirname "$0")"
rm -rf build
mkdir build
export PYTHONDONTWRITEBYTECODE=1
# The second run fills in the page numbers of the contents.
for _ in 1 2; do
  python3 build.py
  node render.js
  python3 - <<'P'
import json, re, subprocess
text = subprocess.run(['pdftotext', '-layout', 'build/guide.pdf', '-'], capture_output=True, text=True, check=True).stdout
pages = {}
for n, page in enumerate(text.split('\f'), 1):
    m = re.match(r'\s*(\d+)\. \S', page)
    # The next chapter only: a numbered heading can also start a page.
    if m and n > 1 and int(m[1]) == len(pages) + 1:
        pages[m[1]] = n
json.dump(pages, open('build/pages.json', 'w'))
P
done
mv build/guide.pdf clean-architecture-in-go.pdf
rm -r build
