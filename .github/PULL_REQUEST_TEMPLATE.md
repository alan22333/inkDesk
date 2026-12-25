## What changed / 改了什么

<!-- Describe the change and the problem it solves. Link related issues, e.g. "Closes #12". -->

## Why / 为什么

<!-- The user-facing motivation, or the bug being fixed. -->

## How I tested / 如何验证

<!-- Commands run, engines or platforms checked, screenshots for UI changes. -->

- [ ] `go test ./... -count=1` passes
- [ ] `cd frontend && npx tsc --noEmit && npx vitest run && npm run build` passes
- [ ] UI changes include light/dark screenshots and both `zh` / `en` strings

## Checklist

- [ ] No shell is involved for running commands; paths stay inside the site root
- [ ] Writes keep backup + atomic replace; deletions remain undoable
- [ ] No secrets, tokens or private blog content included
- [ ] Docs / CHANGELOG updated when behavior changes
