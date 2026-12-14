import { afterEach, expect, test } from "bun:test"
import fs from "node:fs/promises"
import os from "node:os"
import path from "node:path"
import { docsAssets } from "../website/llms"
import { isPublished, rewriteHref } from "../website/src/lib/markdown-source"
import { site } from "../website/src/lib/site"

const temporary: string[] = []
afterEach(async () => {
  for (const dir of temporary.splice(0)) await fs.rm(dir, { recursive: true, force: true })
})

test("publishes the docs the READMEs list and those they link to, with nested README paths and no repository-only instructions", async () => {
  const repo = await fs.mkdtemp(path.join(os.tmpdir(), "mygo-llms-"))
  temporary.push(repo)
  await fs.mkdir(path.join(repo, "docs/ui"), { recursive: true })
  await fs.mkdir(path.join(repo, "docs/plugins"), { recursive: true })
  await fs.mkdir(path.join(repo, "docs/rfc"), { recursive: true })
  const readme = "# Introduction\n\nOverview.\n\n[Native UI](ui/README.md)\n\n## Plugins\n\n- [Fetch](plugins/fetch.md): fetch data.\n"
  const sources = {
    "README.md": readme,
    // Only linked to, from fetch.md: published, though no README lists it.
    "linked.md": "# Linked\n\nA page fetch.md links to.\n",
    // Neither listed nor linked to: it stays on GitHub.
    "rfc/draft.md": "# Draft\n\nNot on the site. [Fetch](../plugins/fetch.md)\n",
    "ui/README.md": "# Native UI\n\nNative overview.\n\n[Home](../README.md)\n",
    "plugins/fetch.md": `# Fetch

Fetch data.

[UI](../ui/README.md#input) and [Go file](../../app.go).
[External](https://example.com) and [Local](#options). [Linked](../linked.md)
[Reference][ui]

[ui]: ../ui/README.md?view=all#input

<!-- repository-only:start -->

## Private instructions

Never publish this.

<!-- repository-only:end -->

## Options

| Option | Value |
| --- | --- |
| Method | GET |

~~~html
<!-- repository-only:start -->
This is a code example.
<!-- repository-only:end -->
~~~
`,
  }
  for (const [file, source] of Object.entries(sources)) await fs.writeFile(path.join(repo, "docs", file), source)
  // The Chinese tree, as the repository has it: its pages are published, not listed.
  await fs.mkdir(path.join(repo, "docs-zh"), { recursive: true })
  await fs.writeFile(path.join(repo, "docs-zh/README.md"), "# 介绍\n\n概述。\n\n[原生界面](ui/README.md)\n")
  const assets = await docsAssets(repo)
  expect([...assets.keys()]).toEqual([
    "/docs.md",
    "/docs/linked.md",
    "/docs/plugins/fetch.md",
    "/docs/ui.md",
    "/zh/docs.md",
    "/zh/docs/ui.md",
    "/llms.txt",
    "/llms-full.txt",
  ])
  expect(assets.get("/zh/docs.md")).toContain(`${site.url}/zh/docs/ui.md`)
  expect(assets.get("/llms.txt")).not.toContain("/zh/docs")
  expect(assets.get("/llms-full.txt")).not.toContain("介绍")
  const index = assets.get("/llms.txt")!
  expect(index).toStartWith("# MyGo\n\n> ")
  expect(index).not.toContain("draft")
  expect(assets.get("/llms-full.txt")).not.toContain("Not on the site")
  for (const file of ["/docs.md", "/docs/linked.md", "/docs/plugins/fetch.md", "/docs/ui.md"]) {
    expect(index).toContain(`${site.url}${file}`)
    expect(assets.get("/llms-full.txt")).toContain(assets.get(file)!.trimEnd())
  }
  const fetch = assets.get("/docs/plugins/fetch.md")!
  expect(fetch).toContain(`${site.url}/docs/ui.md#input`)
  expect(fetch).toContain(`${site.url}/docs/ui.md?view=all#input`)
  expect(fetch).toContain("https://github.com/egoist/mygo/blob/main/app.go")
  expect(fetch).toContain("[External](https://example.com)")
  expect(fetch).toContain("[Local](#options)")
  expect(fetch).toContain("| Method | GET")
  expect(fetch).toContain("```html\n<!-- repository-only:start -->\nThis is a code example.")
  for (const text of assets.values()) {
    expect(text).not.toContain("Private instructions")
    expect(text).not.toContain("Never publish this")
  }
  expect(assets.get("/docs/ui.md")).toContain(`${site.url}/docs.md`)

  // The dev server and subsequent builds read the current source each time.
  await fs.writeFile(path.join(repo, "docs/README.md"), readme + "- [New page](new.md): a page.\n")
  await fs.writeFile(path.join(repo, "docs/new.md"), "# New page\n\n`go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.4 init my-app`\n")
  const updated = await docsAssets(repo, "1.0.0-beta.5")
  expect(updated.get("/llms.txt")).toContain(`[New page](${site.url}/docs/new.md)`)
  expect(updated.get("/docs/new.md")).toContain("github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.5")
})

test("shared link rules keep HTML docs URLs and repository links intact", () => {
  const links = { docsDir: "/repo/docs", repoDir: "/repo", repoUrl: "https://github.com/egoist/mygo" }
  const file = "/repo/docs/ui/button.md"
  expect(rewriteHref("README.md#views", file, links)).toBe("/docs/ui#views")
  expect(rewriteHref("../README.md", file, links)).toBe("/docs")
  expect(rewriteHref("../../ui/button.go", file, links)).toBe("https://github.com/egoist/mygo/blob/main/ui/button.go")
  expect(rewriteHref("../../examples", file, links)).toBe("https://github.com/egoist/mygo/tree/main/examples")
  for (const href of ["#input", "/docs/ui", "https://example.com", "//example.com", "mailto:hello@example.com"]) {
    expect(rewriteHref(href, file, links)).toBe(href)
  }
})

test("leaves local and agents' notes out of the published docs", () => {
  for (const file of ["README.md", "ui/README.md", "plugins/agents.md", "agentsguide.md"]) expect(isPublished(file)).toBe(true)
  for (const file of ["superpowers/plan.md", "agents/domain.md", "adr/0001-x.md", "agents"]) expect(isPublished(file)).toBe(false)
})
