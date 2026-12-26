# Learning guide

[`clean-architecture-in-go.pdf`](clean-architecture-in-go.pdf) teaches the ideas in this repository with diagrams, exercises and questions. It is for readers who know Go but not clean architecture.

- Part 1 explains the application in this repository.
- Part 2 has worked examples. Their code is in [`examples`](examples/README.md).

The PDF describes the code at the commit named on its first page. The [notes](../../README.md#read-the-notes) are the current reference.

## Change it

Edit the text and figures in [`build.py`](build.py), then run `docs/guide/make.sh`. It needs:

- Python 3.12 or later, and Node.js with Playwright and its Chromium
- `git`, and `pdftotext` from poppler-utils
- the fonts Inter, Inter Display and JetBrains Mono

The build stops if a code excerpt no longer matches the repository or the patch, or if the patch no longer applies. It counts the lines of code that the text mentions. It does not check the rest of the text, the figures or the exercises, so read those again when the code changes. Also update the commit on the first page, in `build.py`.

It reports labels in the figures that overlap or do not fit. Look at the pages too: it does not see a label that lies on a line, or a page that is nearly empty.
