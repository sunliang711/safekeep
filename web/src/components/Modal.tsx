import React, { useEffect, useRef } from 'react'
import { createPortal } from 'react-dom'
import { X } from 'lucide-react'
import { useI18n } from '../contexts/I18nContext'
import { isTopDialog, registerDialog } from './dialogLayers'

interface Props {
  title: string
  onClose: () => void
  busy?: boolean
  dismissible?: boolean
  size?: 'md' | 'lg' | 'xl'
  children: React.ReactNode
  role?: 'dialog' | 'alertdialog'
  descriptionId?: string
  backdropClassName?: string
}

export function Modal({ title, onClose, busy = false, dismissible = true, size = 'lg', children, role = 'dialog', descriptionId, backdropClassName = '' }: Props) {
  const { t } = useI18n()
  const root = useRef<HTMLDivElement>(null)
  const close = useRef(onClose)
  const blocked = useRef(false)
  close.current = onClose
  blocked.current = busy || !dismissible

  useEffect(() => {
    const unregister = registerDialog(root.current!)
    const focusable = () => Array.from(root.current?.querySelectorAll<HTMLElement>(
      'button:not(:disabled), a[href], input:not(:disabled), select:not(:disabled), textarea:not(:disabled), [tabindex="0"]'
    ) || []).filter((el) => el.getClientRects().length > 0)
    const first =
      root.current?.querySelector<HTMLElement>('[data-autofocus]') ||
      root.current?.querySelector<HTMLElement>('input:not(:disabled), select:not(:disabled), textarea:not(:disabled)')
    ;(first || focusable()[0] || root.current)?.focus()
    const onKeyDown = (event: KeyboardEvent) => {
      if (!isTopDialog(root.current)) return
      if (event.key === 'Escape' && !blocked.current) {
        // Let an expanded select handle Escape before closing the dialog.
        if (event.target instanceof Element && event.target.closest('[role="combobox"][aria-expanded="true"]')) return
        event.preventDefault()
        event.stopPropagation()
        close.current()
      }
      if (event.key === 'Tab') {
        // 搜索下拉自行将 Tab 接回表单顺序，避免浮层末尾触发弹窗循环。
        if (event.target instanceof Element && event.target.closest('.audit-select-search')) return
        // Keep keyboard focus inside the active dialog.
        const elements = focusable()
        const first = elements[0]
        const last = elements[elements.length - 1]
        if (!first) {
          event.preventDefault()
          root.current?.focus()
        } else if (event.shiftKey && (document.activeElement === first || document.activeElement === root.current)) {
          event.preventDefault()
          last.focus()
        } else if (!event.shiftKey && document.activeElement === last) {
          event.preventDefault()
          first.focus()
        }
      }
    }
    document.addEventListener('keydown', onKeyDown, true)
    return () => {
      document.removeEventListener('keydown', onKeyDown, true)
      unregister()
    }
  }, [])

  return createPortal(
    <div className={`modal-backdrop ${backdropClassName}`.trim()}>
      <div ref={root} role={role} aria-modal="true" aria-label={title} aria-describedby={descriptionId} aria-busy={busy} tabIndex={-1} className={`modal-container ${size === 'md' ? 'max-w-md' : size === 'xl' ? 'max-w-3xl' : 'max-w-2xl'}`}>
        {dismissible && <button type="button" onClick={onClose} disabled={busy} aria-label={t('common.closeModal')} className="modal-close"><X className="w-4 h-4" /></button>}
        {children}
      </div>
    </div>,
    document.body
  )
}
