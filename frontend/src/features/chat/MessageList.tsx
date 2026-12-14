import { memo, useState, useCallback } from 'react'
import { Brain, ChevronRight, ChevronDown, Copy, Check, ThumbsUp, ThumbsDown, Loader2, Clock, Timer } from 'lucide-react'
import { cn } from '@/lib/utils'
import { useChatStore, type Message, type RetryInfo, type ThinkingSegment } from '@/stores/chat-store'
import { Markdown } from '@/components/common/markdown'
import { Tooltip, TooltipTrigger, TooltipContent } from '@/components/ui/tooltip'
import { useT } from '@/i18n'
import { BackgroundThinking } from './BackgroundThinking'
import { formatDurationLabel, formatMsgTime } from './message-meta'

function MessageList({ messages, isGenerating, isBackground, startTime }: { messages: Message[]; isGenerating: boolean; isBackground: boolean; startTime?: string }) {
  const streamingContent = useChatStore((s) => s.streamingContent)
  const streamingThinkingSegments = useChatStore((s) => s.streamingThinkingSegments)
  const streamingRetry = useChatStore((s) => s.streamingRetry)

  return (
    <div className="px-6 py-8">
      <div className="mx-auto max-w-[780px] space-y-7">
        {messages.map((msg) => (
          <MessageBlock key={msg.id} message={msg} />
        ))}
        {isGenerating && (
          <AssistantMessage
            content={streamingContent}
            thinkingSegments={streamingThinkingSegments}
            retry={streamingRetry}
            isStreaming
          />
        )}
      </div>
      {isBackground && (
        <div
          data-testid="background-thinking-full-bleed"
          className="mt-8"
        >
          <BackgroundThinking startTime={startTime} />
        </div>
      )}
    </div>
  )
}

const MessageBlock = memo(function MessageBlock({ message }: { message: Message }) {
  if (message.role === 'user') {
    return <UserMessage content={message.content} />
  }
  if (message.role === 'assistant') {
    return (
      <AssistantMessage
        content={message.content}
        thinkingSegments={message.thinkingSegments}
        created={message.created}
        duration={message.duration}
      />
    )
  }
  return null
})

function UserMessage({ content }: { content: string }) {
  return (
    <div className="flex justify-end">
      <div className="max-w-[75%] rounded-xl border border-accent-border/50 bg-accent-soft px-4 py-2.5">
        <Markdown mode="static" className="text-[15px] leading-7 text-text-1 [&_p]:m-0 [&_p]:whitespace-pre-wrap">
          {content}
        </Markdown>
      </div>
    </div>
  )
}

const AssistantMessage = memo(function AssistantMessage({
  content,
  thinkingSegments,
  retry,
  isStreaming,
  created,
  duration,
}: {
  content: string
  thinkingSegments?: ThinkingSegment[]
  retry?: RetryInfo | null
  isStreaming?: boolean
  created?: string
  duration?: number
}) {
  const [thinkingOpen, setThinkingOpen] = useState(true)
  const t = useT()
  const [copied, setCopied] = useState(false)
  const [liked, setLiked] = useState<'up' | 'down' | null>(null)

  const handleCopy = useCallback(() => {
    navigator.clipboard.writeText(content)
    setCopied(true)
    setTimeout(() => setCopied(false), 1000)
  }, [content])

  const hasThinking = isStreaming || (thinkingSegments && thinkingSegments.length > 0) || !!retry

  const segmentsToShow = isStreaming ? thinkingSegments?.slice(-20) : thinkingSegments

  // 耗时/创建时间由历史接口（MessageItem.duration/created）提供；SSE 实时消息没有这两个字段，不展示
  const metaTime = formatMsgTime(created)
  const metaDuration = duration && duration > 0 ? formatDurationLabel(duration) : undefined
  const showMeta = !!metaTime || !!metaDuration

  // A tool is "in flight" only while it is the very last segment AND no
  // content has started streaming yet. Once any new SSE content arrives
  // (reasoning, retry, another tool, or the actual reply text), the tool
  // has finished and the pulse animation should stop.
  const lastSegIdx = (segmentsToShow?.length ?? 0) - 1
  const activeToolIdx =
    isStreaming
    && segmentsToShow
    && lastSegIdx >= 0
    && segmentsToShow[lastSegIdx].type === 'tool'
      ? lastSegIdx
      : -1

  const renderSegment = (seg: ThinkingSegment, i: number) => {
    switch (seg.type) {
      case 'reasoning':
        return (
          <div key={i} className="flex gap-3 pb-2.5">
            <div className="shrink-0 w-2.5" />
            <div className="flex-1 min-w-0">
              <Markdown mode={isStreaming ? 'streaming' : 'static'} isAnimating={!!isStreaming} className="text-[13px] leading-relaxed text-text-3">
                {seg.content}
              </Markdown>
            </div>
          </div>
        )
      case 'tool':
        return (
          <div key={i} className="flex gap-3 pb-2 last:pb-0">
            <div className="relative shrink-0 pt-2">
              {i === activeToolIdx ? (
                <div
                  className="size-2.5 rounded-full border-2 border-transparent"
                  style={{
                    '--tool-angle': '0deg',
                    backgroundImage:
                      'linear-gradient(var(--bg-base), var(--bg-base)), conic-gradient(from var(--tool-angle), var(--cat-4), transparent 45%, transparent)',
                    backgroundOrigin: 'border-box',
                    backgroundClip: 'padding-box, border-box',
                    animation: 'tool-spin 1.4s linear infinite',
                  } as React.CSSProperties}
                />
              ) : (
                <div className="size-2.5 rounded-full border-2 border-border-custom bg-bg-base" />
              )}
            </div>
            <div className="flex-1 min-w-0">
              <ToolCallItem toolCall={seg} />
            </div>
          </div>
        )
      case 'retry':
        return (
          <div key={i} className="flex gap-3 pb-1">
            <div className="relative shrink-0 pt-1.5">
              <div className="size-2.5 rounded-full border-2 border-border-custom bg-bg-base" />
            </div>
            <div className="flex-1 min-w-0">
              <div className="flex items-center gap-1.5 text-xs text-warning">
                <Loader2 className="size-3 shrink-0 animate-spin" />
                <span>{t('chat.retrying')}</span>
                <span className="text-text-muted">
                  ({seg.attempt}/{seg.maxRetries}) · {seg.error}
                </span>
              </div>
            </div>
          </div>
        )
      default:
        return null
    }
  }

  const hasExtraRetry = retry && !thinkingSegments?.some(seg => seg.type === 'retry')

  return (
    <div>
      {hasThinking && (
        <div className="mb-4">
          <button
            onClick={() => setThinkingOpen(!thinkingOpen)}
            className="flex items-center gap-2 text-[13px] text-text-muted transition-colors hover:text-text-3 group mb-2"
          >
            {isStreaming ? (
              <Loader2 className="size-[15px] shrink-0 animate-spin text-amber-strong" />
            ) : (
              <Brain className="size-[15px] shrink-0 text-amber-strong" />
            )}
            <span className={cn(isStreaming && 'animate-pulse')}>
              {isStreaming ? t('chat.thinkingInProgress') : t('chat.thinkingCompleted')}
            </span>
            {thinkingOpen ? <ChevronDown className="size-3 shrink-0" /> : <ChevronRight className="size-3 shrink-0" />}
          </button>
          {thinkingOpen && (
            <div className="relative mt-1.5">
              <div className="absolute left-[5px] top-1.5 bottom-0 w-px bg-border-custom" />
              {segmentsToShow?.map(renderSegment)}
              {hasExtraRetry && (
                <div className="flex gap-3 pb-1">
                  <div className="relative shrink-0 pt-1.5">
                    <div className="size-2.5 rounded-full border-2 border-border-custom bg-bg-base" />
                  </div>
                  <div className="flex-1 min-w-0">
                    <div className="flex items-center gap-1.5 text-xs text-warning">
                      <Loader2 className="size-3 shrink-0 animate-spin" />
                      <span>{t('chat.retrying')}</span>
                      <span className="text-text-muted">
                        ({retry!.attempt}/{retry!.maxRetries}) · {retry!.error}
                      </span>
                    </div>
                  </div>
                </div>
              )}
            </div>
          )}
        </div>
      )}

      {content && (
        <Markdown
          mode={isStreaming ? 'streaming' : 'static'}
          isAnimating={!!isStreaming}
          className="text-[15px] leading-7 text-text-1"
        >
          {content}
        </Markdown>
      )}

      {!isStreaming && content && (
        <div className="mt-2 flex items-center gap-1">
          <Tooltip>
            <TooltipTrigger asChild>
              <button
                className="rounded p-1 text-text-muted transition-colors hover:bg-bg-layer-2 hover:text-text-2"
                onClick={handleCopy}
              >
                {copied ? <Check className="size-3.5" /> : <Copy className="size-3.5" />}
              </button>
            </TooltipTrigger>
            <TooltipContent>{t('chat.copyTooltip')}</TooltipContent>
          </Tooltip>
          <Tooltip>
            <TooltipTrigger asChild>
              <button
                className={cn(
                  'rounded p-1 transition-colors hover:bg-bg-layer-2',
                  liked === 'up' ? 'text-text-1' : 'text-text-muted hover:text-text-2',
                )}
                onClick={() => setLiked(liked === 'up' ? null : 'up')}
              >
                <ThumbsUp className="size-3.5" fill={liked === 'up' ? 'currentColor' : 'none'} />
              </button>
            </TooltipTrigger>
            <TooltipContent>{t('chat.likeTooltip')}</TooltipContent>
          </Tooltip>
          <Tooltip>
            <TooltipTrigger asChild>
              <button
                className={cn(
                  'rounded p-1 transition-colors hover:bg-bg-layer-2',
                  liked === 'down' ? 'text-text-1' : 'text-text-muted hover:text-text-2',
                )}
                onClick={() => setLiked(liked === 'down' ? null : 'down')}
              >
                <ThumbsDown className="size-3.5" fill={liked === 'down' ? 'currentColor' : 'none'} />
              </button>
            </TooltipTrigger>
            <TooltipContent>{t('chat.dislikeTooltip')}</TooltipContent>
          </Tooltip>
          {showMeta && (
            <span className="ml-auto flex shrink-0 items-center gap-2 text-meta text-text-muted tabular-nums">
              {metaTime && (
                <span className="flex items-center gap-1" title={created}>
                  <Clock className="size-3" />
                  {metaTime}
                </span>
              )}
              {metaDuration && (
                <span className="flex items-center gap-1">
                  <Timer className="size-3" />
                  {metaDuration}
                </span>
              )}
            </span>
          )}
        </div>
      )}
    </div>
  )
})

function ToolCallItem({ toolCall }: { toolCall: { icon: string, displayName: string, action: string, duration?: number, success?: boolean } }) {
  const { icon, displayName, action, duration, success } = toolCall
  return (
    <div className="flex items-center gap-1.5 text-[13px] text-text-3">
      <span className="shrink-0">{icon}</span>
      <span className="font-medium text-text-2">{displayName}</span>
      <span className="truncate">{action}</span>
      {duration !== undefined && (
        <span className="ml-auto shrink-0 text-meta text-text-muted tabular-nums">{duration}ms</span>
      )}
      {success !== undefined && (
        <span className={cn('shrink-0 text-xs', success ? 'text-success' : 'text-destructive')}>
          {success ? '✓' : '✗'}
        </span>
      )}
    </div>
  )
}

export { MessageList }
