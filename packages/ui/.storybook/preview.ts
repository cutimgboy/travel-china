import { createElement } from "react";
import type { Preview } from "@storybook/nextjs-vite";

import "./preview.css";

const preview: Preview = {
  globalTypes: {
    density: {
      description: "UI density scope",
      defaultValue: "default",
      toolbar: {
        items: [
          { value: "default", title: "Default" },
          { value: "compact", title: "Compact" },
        ],
      },
    },
  },
  decorators: [
    (Story, context) =>
      createElement(
        "div",
        context.globals.density === "compact"
          ? { "data-density": "compact" }
          : {},
        createElement(Story),
      ),
  ],
};

export default preview;
