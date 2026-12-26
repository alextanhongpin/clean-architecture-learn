# Learning guide

[`clean-architecture-in-go.pdf`](clean-architecture-in-go.pdf) teaches the ideas in this repository with diagrams, exercises and questions. It is for readers who know Go but not clean architecture.

The PDF describes the code at the commit named on its first page. The [notes](../../README.md#read-the-notes) are the current reference.

## Change it

Edit the text and figures in [`build.py`](build.py), then run `docs/guide/make.sh`. It needs:

- Python 3, and Node.js with Playwright and its Chromium
- `pdftotext`, from poppler-utils
- the fonts Inter, Inter Display and JetBrains Mono

The build stops if a code excerpt no longer matches the repository. It does not check the text, the figures or the exercises, so read those again when the code changes. Also update the commit on the first page, in `build.py`.

It reports labels in the figures that overlap or do not fit. One report is a false alarm, because that figure is shifted: `fig4 outside: ConfirmEmail too late`.
