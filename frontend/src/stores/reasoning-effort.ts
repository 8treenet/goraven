import type { ReasoningEffort } from '@/api/types'

const REASONING_EFFORTS: readonly ReasoningEffort[] = ['low', 'medium', 'high', 'xhigh', 'max']

// 解析已存档的思考强度（本地记录或会话存档）：合法五档透传，缺失/非法回退 high
export function resolveStoredReasoningEffort(stored: string | null | undefined): ReasoningEffort {
  return stored != null && (REASONING_EFFORTS as readonly string[]).includes(stored)
    ? (stored as ReasoningEffort)
    : 'high'
}
