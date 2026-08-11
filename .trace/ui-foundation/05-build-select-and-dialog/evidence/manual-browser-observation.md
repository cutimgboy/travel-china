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

The preceding observation documents the IAB automation limitation only; it is not keyboard-pass evidence.

## Human-observed completion

Source: user-operated visible Storybook Dialog page after the Task 5 resume brief.

The user confirmed the full required keyboard sequence passed in a real local browser:

1. `Tab` reached `打开编辑`.
2. `Enter` opened the Dialog.
3. Forward `Tab` and backward `Shift+Tab` both wrapped among Dialog controls without escaping to the page or trigger.
4. `Escape` closed the Dialog and returned focus to `打开编辑`.
5. `Space` opened the Dialog again, and `Escape` closed it again.

This is the human-observed AC-006 browser evidence. It is intentionally separate from the prior IAB synthetic-input failures.
