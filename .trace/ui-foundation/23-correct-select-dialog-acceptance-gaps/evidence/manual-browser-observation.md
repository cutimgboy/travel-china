# Select manual-browser completion

Storybook story: `components-select--uncontrolled`.

## User-observed keyboard sequence

Source: user-operated visible local Storybook browser. This is a human observation, not synthetic IAB input evidence.

The user explicitly confirmed `Select 键盘通过` after completing the full sequence:

1. Starting from browser/body focus, `Tab` reached the Select trigger without pointer activation.
2. `Enter` opened the listbox.
3. Arrow keys visibly moved the highlight and skipped the disabled high option.
4. `Enter` selected an option and returned focus to the trigger.
5. `Space` opened the listbox again; `Escape` closed it and returned focus to the trigger.

## Controller-observed computed styles

Source: controller's independent browser inspection; this is separate from the user keyboard observation.

- Highlighted `低`: background `rgb(248, 250, 252)` and text color `rgb(15, 23, 42)`.
- Listbox: background `rgb(255, 255, 255)`.
- Normal `中`: transparent background and the same readable text color.

The highlighted option is therefore visibly distinct from both the listbox surface and a normal option while retaining readable text.
