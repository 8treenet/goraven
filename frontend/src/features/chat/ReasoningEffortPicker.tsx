import { useEffect, useRef, useState } from 'react'
import { cn } from '@/lib/utils'
import { useT } from '@/i18n'
import type { ReasoningEffort } from '@/api/types'
import { normalizeReasoningEffortOptions } from '@/stores/reasoning-effort'

interface EffortOption {
  value: ReasoningEffort
  descKey: 'chat.reasoningEffortDesc.low' | 'chat.reasoningEffortDesc.medium' | 'chat.reasoningEffortDesc.high' | 'chat.reasoningEffortDesc.xhigh' | 'chat.reasoningEffortDesc.max'
}

const OPTIONS: EffortOption[] = [
  { value: 'low', descKey: 'chat.reasoningEffortDesc.low' },
  { value: 'medium', descKey: 'chat.reasoningEffortDesc.medium' },
  { value: 'high', descKey: 'chat.reasoningEffortDesc.high' },
  { value: 'xhigh', descKey: 'chat.reasoningEffortDesc.xhigh' },
  { value: 'max', descKey: 'chat.reasoningEffortDesc.max' },
]

const FILLED_BARS: Record<ReasoningEffort, number> = {
  low: 1,
  medium: 2,
  high: 3,
  xhigh: 4,
  max: 5,
}

const BAR_HEIGHTS = ['h-[3px]', 'h-[5px]', 'h-[7px]', 'h-[9px]', 'h-[11px]']

function EffortMeter({ effort, selected, fixedWidth }: { effort: ReasoningEffort; selected?: boolean; fixedWidth?: boolean }) {
  const filled = FILLED_BARS[effort]
  return (
    <span className={cn('flex shrink-0 items-end gap-[3px]', fixedWidth && 'w-[27px]')} aria-hidden="true">
      {BAR_HEIGHTS.slice(0, filled).map((h) => (
        <span
          key={h}
          className={cn(
            'w-[3px] rounded-full transition-colors',
            h,
            selected ? 'bg-amber-strong' : 'bg-amber-strong/60',
          )}
        />
      ))}
    </span>
  )
}

interface ReasoningEffortPickerProps {
  value: ReasoningEffort
  disabled?: boolean
  /** 当前模型允许的档位范围（模型字段 reasoningEfforts）；缺省为全五档 */
  options?: readonly ReasoningEffort[]
  /** 面板展开方向：'top' 在触发按钮上方展开（对话输入框，默认）；'bottom' 向下展开（自动化运行配置） */
  placement?: 'top' | 'bottom'
  onChange: (v: ReasoningEffort) => void
}

/**
 * 思考强度选择器：档位名直接使用 OpenAI reasoning_effort 原始英文值，
 * 灰色说明随界面语言（zh/en）。
 */
export function ReasoningEffortPicker({ value, disabled, options, placement = 'top', onChange }: ReasoningEffortPickerProps) {
  const t = useT()
  const visibleOptions = OPTIONS.filter((o) => normalizeReasoningEffortOptions(options).includes(o.value))
  const [open, setOpen] = useState(false)
  const ref = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (!open) return
    const onMouseDown = (e: MouseEvent) => {
      if (ref.current && !ref.current.contains(e.target as Node)) setOpen(false)
    }
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setOpen(false)
    }
    document.addEventListener('mousedown', onMouseDown)
    document.addEventListener('keydown', onKeyDown)
    return () => {
      document.removeEventListener('mousedown', onMouseDown)
      document.removeEventListener('keydown', onKeyDown)
    }
  }, [open])

  return (
    <div ref={ref} className="relative">
      <button
        type="button"
        disabled={disabled}
        onClick={() => setOpen(!open)}
        className={cn(
          'flex items-center gap-2 rounded-md px-2 py-1 text-[13px] font-medium transition-colors',
          'text-amber-strong',
          disabled
            ? 'cursor-not-allowed opacity-40'
            : open
              ? 'bg-bg-hover'
              : 'hover:bg-bg-hover',
        )}
      >
        <EffortMeter effort={value} selected />
        <span>{value}</span>
      </button>

      {open && !disabled && (
        <div
          className={cn(
            'fixed inset-x-0 bottom-0 z-50 rounded-t-lg border border-border-strong bg-bg-layer-2 p-1.5 shadow-pop md:absolute md:w-64 md:rounded-lg',
            placement === 'bottom'
              ? 'md:left-auto md:right-0 md:top-full md:bottom-auto md:mt-1'
              : 'md:inset-x-auto md:bottom-full md:left-0 md:mb-2',
          )}
        >
          <div className="px-2.5 pb-1 pt-1.5 text-xs font-medium text-text-muted">
            {t('chat.reasoningEffortLabel')}
          </div>
          {visibleOptions.map((o) => {
            const selected = value === o.value
            return (
              <button
                key={o.value}
                type="button"
                onClick={() => {
                  onChange(o.value)
                  setOpen(false)
                }}
                className={cn(
                  'flex w-full items-center gap-3 rounded-md px-2.5 py-2 text-left transition-colors hover:bg-bg-layer-3',
                )}
              >
                <EffortMeter effort={o.value} selected={selected} fixedWidth />
                <span className="min-w-0 flex-1">
                  <span
                    className={cn(
                      'block text-sm font-medium',
                      selected ? 'text-amber-strong' : 'text-text-1',
                    )}
                  >
                    {o.value}
                  </span>
                  <span className="block truncate text-xs text-text-muted">{t(o.descKey)}</span>
                </span>
                <span
                  className={cn(
                    'shrink-0 text-sm',
                    selected ? 'text-amber-strong' : 'text-text-muted opacity-0',
                  )}
                >
                  {'✓'}
                </span>
              </button>
            )
          })}
        </div>
      )}
    </div>
  )
}
