# Services

Services are cross-domain, that means they touch more than one entity.

This can be applied to package design too.

Example, a package that converts html to markdown, we have several choices

- create a html package with `to_markdown`, but it already touches the markdown entity
- or the opposite with markdown, `from_html`, but it is confusing too
- better option is `html2md`, which is a specific service to convert between two resources
- if we are dealing with multiple converters like pdf etc, we can just create a generic package, e.g. `mdconv` that converts different file types to markdown
