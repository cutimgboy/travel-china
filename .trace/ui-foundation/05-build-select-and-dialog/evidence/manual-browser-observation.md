# Manual browser observation

Source: controller observation in Codex In-app Browser on 2026-08-09.

Storybook isolation URL:

```text
http://localhost:6006/iframe.html?id=components-dialog--uncontrolled&viewMode=story
```

Observed:

1. Pointer activation opened the Dialog.
2. The localized `关闭` control was the active element after opening.
3. An IAB `Tab` attempt left focus in the Dialog but did not advance it.
4. `Escape` on the close control closed the Dialog; dialog count was zero, and trigger `打开编辑` was active with `aria-expanded=false`.
5. IAB could not synthesize native `Enter` or `Space` activation from the active trigger.
6. A Chrome surface was unavailable for a second browser check.

Conclusion: this confirms browser opening by pointer, initial focus, Escape close, and focus return. It does not prove keyboard trigger activation or an actual Dialog Tab loop. The matching real-DOM test is passing, but AC-006 still requires independent manual keyboard evidence before closure.
