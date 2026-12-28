# Learning guide

[`clean-architecture-in-go.pdf`](clean-architecture-in-go.pdf) is a book with diagrams, exercises and worked examples, for readers who know Go but not clean architecture. It stands on its own: it prints the code that it discusses, and needs nothing else from this repository.

- Part 1 follows one program, which signs up users. Chapter 4 shows a do and a don't for each layer.
- Part 2 has eight worked examples.
- Chapter 24 prints one example in full, to type in and run.

This directory stands on its own too. [`examples`](examples/README.md) is a Go module with all the code that the book quotes. It includes its own copy of the sign-up program, so a change to the application in `internal` does not affect the book.

## Change it

Edit the text and figures in [`build.py`](build.py), then run `make.sh`. It needs:

- Python 3.12 or later, and Node.js with Playwright and its Chromium
- `pdftotext` from poppler-utils
- the fonts Inter, Inter Display and JetBrains Mono

The build stops if a quoted piece of code does not match `examples`, or if the text sends the reader to this repository. It does not check the rest of the text, the figures or the exercises, so read those again when the examples change.

It reports labels in the figures that overlap or do not fit. Look at the pages too: it does not see a label that lies on a line, or a page that is nearly empty.
