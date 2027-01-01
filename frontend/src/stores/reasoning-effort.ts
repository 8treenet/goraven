import type { ReasoningEffort } from '@/api/types'

const REASONING_EFFORTS: readonly ReasoningEffort[] = ['low', 'medium', 'high', 'xhigh', 'max']

// 解析已存档的思考强度（本地记录或会话存档）：合法五档透传，缺失/非法回退 high
export function resolveStoredReasoningEffort(stored: string | null | undefined): ReasoningEffort {
  return stored != null && (REASONING_EFFORTS as readonly string[]).includes(stored)
    ? (stored as ReasoningEffort)
    : 'high'
}

// 按模型字段给出的可选档位过滤范围：仅保留合法档位并保持梯度顺序、去重；
// 字段缺失或无合法档位时按历史兼容回退全五档。
export function normalizeReasoningEffortOptions(
  options: readonly ReasoningEffort[] | null | undefined,
): ReasoningEffort[] {
  if (!options || options.length === 0) return [...REASONING_EFFORTS]
  const filtered = REASONING_EFFORTS.filter((e) => options.includes(e))
  return filtered.length > 0 ? filtered : [...REASONING_EFFORTS]
}

// 在模型允许档位范围内解析选用档：存档档位在范围内透传；
// 不在范围内（或非法存档）优先 high，范围内无 high 时取第一个档位。
export function resolveReasoningEffortForOptions(
  stored: string | null | undefined,
  options: readonly ReasoningEffort[] | null | undefined,
): ReasoningEffort {
  const allowed = normalizeReasoningEffortOptions(options)
  if (stored != null && (allowed as readonly string[]).includes(stored)) {
    return stored as ReasoningEffort
  }
  return allowed.includes('high') ? 'high' : allowed[0]
}
