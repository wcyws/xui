// SPDX-License-Identifier: GPL-3.0-only
// Adapted from 1Panel TableOperationActions.vue at 283ce138. Copyright 1Panel contributors.
import { useRef, type ReactNode } from 'react';

export function TableOperationActions({ actions, inline = 1 }: { actions: ReactNode[]; inline?: number }) {
  const menu = useRef<HTMLDetailsElement>(null);
  const visible = actions.filter(Boolean);
  return <div className="table-operations">
    {visible.slice(0, inline)}
    {visible.length > inline && <details ref={menu} onBlur={event => {
      if (!event.currentTarget.contains(event.relatedTarget)) event.currentTarget.open = false;
    }}>
      <summary>更多操作</summary>
      <div className="table-operations__menu" onClick={event => {
        if (menu.current && (event.target as HTMLElement).closest('a,button')) menu.current.open = false;
      }}>{visible.slice(inline)}</div>
    </details>}
  </div>;
}
