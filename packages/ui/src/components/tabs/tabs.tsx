"use client";

import {
  createContext,
  useContext,
  useId,
  type HTMLAttributes,
  type KeyboardEvent,
  type ReactNode,
} from "react";

import { mergeClasses } from "../../internal/merge-classes";
import { tabsStyles } from "./tabs.styles";

interface TabsContextValue {
  baseId: string;
  onValueChange: (value: string) => void;
  value: string;
}

const TabsContext = createContext<TabsContextValue | undefined>(undefined);

function useTabsContext(componentName: string): TabsContextValue {
  const context = useContext(TabsContext);
  if (context === undefined) {
    throw new Error(`${componentName} must be rendered within Tabs.`);
  }
  return context;
}

function tabId(baseId: string, value: string): string {
  return `${baseId}-tab-${value}`;
}

function panelId(baseId: string, value: string): string {
  return `${baseId}-panel-${value}`;
}

export interface TabsProps {
  children: ReactNode;
  onValueChange: (value: string) => void;
  value: string;
}

export interface TabsTriggerProps {
  children: ReactNode;
  disabled?: boolean;
  value: string;
}

export interface TabsListProps extends HTMLAttributes<HTMLDivElement> {}

export interface TabsPanelProps extends HTMLAttributes<HTMLDivElement> {
  children: ReactNode;
  value: string;
}

export function Tabs({ children, onValueChange, value }: TabsProps) {
  const baseId = useId();

  return (
    <TabsContext.Provider value={{ baseId, onValueChange, value }}>
      {children}
    </TabsContext.Provider>
  );
}

export function TabsList({ className, ...props }: TabsListProps) {
  return (
    <div
      {...props}
      className={mergeClasses(tabsStyles.list, className)}
      role="tablist"
    />
  );
}

function enabledTabTriggers(target: HTMLButtonElement): HTMLButtonElement[] {
  const tabList = target.closest<HTMLElement>("[role=tablist]");
  if (tabList === null) return [];

  return Array.from(
    tabList.querySelectorAll<HTMLButtonElement>("[role=tab]"),
  ).filter((trigger) => !trigger.disabled);
}

function focusAndSelect(
  triggers: HTMLButtonElement[],
  index: number,
  onValueChange: (value: string) => void,
): void {
  const nextTrigger = triggers[index];
  if (nextTrigger === undefined) return;

  nextTrigger.focus();
  onValueChange(nextTrigger.dataset.value ?? "");
}

export function TabsTrigger({
  children,
  disabled = false,
  value,
}: TabsTriggerProps) {
  const context = useTabsContext("TabsTrigger");
  const active = context.value === value;

  const handleKeyDown = (event: KeyboardEvent<HTMLButtonElement>) => {
    const triggers = enabledTabTriggers(event.currentTarget);
    const currentIndex = triggers.indexOf(event.currentTarget);
    if (currentIndex === -1) return;

    let nextIndex: number | undefined;
    if (event.key === "ArrowRight") {
      nextIndex = (currentIndex + 1) % triggers.length;
    } else if (event.key === "ArrowLeft") {
      nextIndex = (currentIndex - 1 + triggers.length) % triggers.length;
    } else if (event.key === "Home") {
      nextIndex = 0;
    } else if (event.key === "End") {
      nextIndex = triggers.length - 1;
    }

    if (nextIndex !== undefined) {
      event.preventDefault();
      focusAndSelect(triggers, nextIndex, context.onValueChange);
    }
  };

  return (
    <button
      aria-controls={panelId(context.baseId, value)}
      aria-selected={active}
      className={tabsStyles.trigger(active)}
      data-value={value}
      disabled={disabled}
      id={tabId(context.baseId, value)}
      onClick={() => context.onValueChange(value)}
      onKeyDown={handleKeyDown}
      role="tab"
      tabIndex={active ? 0 : -1}
      type="button"
    >
      {children}
    </button>
  );
}

export function TabsPanel({
  children,
  className,
  value,
  ...props
}: TabsPanelProps) {
  const context = useTabsContext("TabsPanel");
  const active = context.value === value;

  return (
    <div
      {...props}
      aria-labelledby={tabId(context.baseId, value)}
      className={mergeClasses(tabsStyles.panel, className)}
      hidden={!active}
      id={panelId(context.baseId, value)}
      role="tabpanel"
      tabIndex={0}
    >
      {children}
    </div>
  );
}
