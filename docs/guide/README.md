# Learning guide

[`clean-architecture-in-go.pdf`](clean-architecture-in-go.pdf) teaches the ideas in this repository with diagrams, exercises and questions. It is for readers who know Go but not clean architecture.

- Part 1 explains the application in this repository.
- Part 2 has worked examples. Their code is in [`examples`](examples/README.md), except for chapter 20, which follows one commit of the application.

The PDF describes the code at the commit named on its first page. The [notes](../../README.md#read-the-notes) are the current reference.

## Change it

Edit the text and figures in [`build.py`](build.py), then run `docs/guide/make.sh`. It needs:

- Python 3.12 or later, and Node.js with Playwright and its Chromium
- `git`, and `pdftotext` from poppler-utils
- the fonts Inter, Inter Display and JetBrains Mono

The build stops if a code excerpt no longer matches the repository. It counts the lines of code that the text mentions. For chapter 20 it reads the commit that the chapter names, so that commit must be in the history of your clone. It does not check the rest of the text, the figures or the exercises, so read those again when the code changes. Also update the commit on the first page, in `build.py` (`LATEST`): it is the last one that changed the application or the examples.

It reports labels in the figures that overlap or do not fit. Look at the pages too: it does not see a label that lies on a line, or a page that is nearly empty.
