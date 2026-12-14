export type StreamBatchKind = 'content' | 'reasoning'

export interface StreamBatcher {
  push(kind: StreamBatchKind, chunk: string): void
  flush(): void
  dispose(): void
}

export interface StreamBatcherOptions {
  onChunk: (kind: StreamBatchKind, text: string) => void
  intervalMs?: number
  schedule?: (fn: () => void, ms: number) => unknown
  cancel?: (id: unknown) => void
}

export const STREAM_BATCH_INTERVAL_MS = 50

interface BatchEntry {
  kind: StreamBatchKind
  text: string
}

/**
 * Coalesces high-frequency SSE chunks before they reach the store.
 * Reception is never throttled or dropped (except via dispose): chunks
 * accumulate in order and flush as one larger chunk per interval, so the
 * React tree re-renders at most ~20x/s instead of once per token.
 */
export function createStreamBatcher(options: StreamBatcherOptions): StreamBatcher {
  const intervalMs = options.intervalMs ?? STREAM_BATCH_INTERVAL_MS
  const schedule = options.schedule ?? ((fn: () => void, ms: number) => setTimeout(fn, ms))
  const cancel = options.cancel ?? ((id: unknown) => clearTimeout(id as ReturnType<typeof setTimeout>))

  let queue: BatchEntry[] = []
  let timer: unknown = null
  let disposed = false

  const flush = () => {
    if (timer !== null) {
      cancel(timer)
      timer = null
    }
    if (queue.length === 0) return
    const entries = queue
    queue = []
    for (const entry of entries) {
      options.onChunk(entry.kind, entry.text)
    }
  }

  return {
    push(kind, chunk) {
      if (disposed || chunk === '') return
      const last = queue[queue.length - 1]
      if (last && last.kind === kind) {
        last.text += chunk
      } else {
        queue.push({ kind, text: chunk })
      }
      if (timer === null) {
        timer = schedule(flush, intervalMs)
      }
    },
    flush,
    dispose() {
      disposed = true
      queue = []
      if (timer !== null) {
        cancel(timer)
        timer = null
      }
    },
  }
}
