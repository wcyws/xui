// SPDX-License-Identifier: GPL-3.0-only
// Save/cancel layout and field rows adapted from MHSanaei/3x-ui
// frontend/src/pages/nodes/NodeFormModal.{tsx,css} (2730e4d).
// Resource header, body and action slots adapted from 1Panel DrawerPro
// at 283ce138. Copyright 1Panel contributors, see ../../LICENSE.1panel.
import { useLayoutEffect, useRef, type ReactNode } from 'react';

export function NodeFormModal({ open, title, submitting, children, save, onCancel, headingId = "node-form-title", cancelLabel = '取消' }: {
  open: boolean;
  title: string;
  headingId?: string;
  submitting: boolean;
  children: ReactNode;
  save?: ReactNode;
  cancelLabel?: string;
  onCancel: () => void;
}) {
  const modal = useRef<HTMLDialogElement>(null);
  const heading = useRef<HTMLHeadingElement>(null);
  useLayoutEffect(() => {
    const dialog = modal.current;
    if (!dialog) return;
    if (open && !dialog.open) {
      dialog.showModal();
      heading.current?.focus();
    } else if (!open && dialog.open) {
      dialog.close();
    }
  }, [open]);

  function close() {
    if (!submitting) onCancel();
  }

  return <dialog ref={modal} className="node-form-modal" aria-labelledby={headingId} onCancel={event => {
    event.preventDefault();
    close();
  }}>
    <header className="node-form-modal__header">
      <h2 id={headingId} ref={heading} tabIndex={-1}>{title}</h2>
    </header>
    <div className="node-form-modal__body">
      {children}
    </div>
    <footer className="node-form-modal__actions">
      <button type="button" disabled={submitting} onClick={close}>{cancelLabel}</button>
      {save}
    </footer>
  </dialog>;
}
