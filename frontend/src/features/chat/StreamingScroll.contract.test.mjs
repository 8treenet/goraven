import { readFileSync } from 'node:fs'
import { test } from 'node:test'
import assert from 'node:assert/strict'

const chatPage = readFileSync(new URL('./ChatPage.tsx', import.meta.url), 'utf8')
const messageList = readFileSync(new URL('./MessageList.tsx', import.meta.url), 'utf8')
const markdown = readFileSync(new URL('../../components/common/markdown.tsx', import.meta.url), 'utf8')
const chatStore = readFileSync(new URL('../../stores/chat-store.ts', import.meta.url), 'utf8')
const appCss = readFileSync(new URL('../../app.css', import.meta.url), 'utf8')

test('streaming chunks are batched before reaching the store', () => {
  assert.match(chatStore, /createStreamBatcher/)
  assert.match(chatStore, /batcher\.flush\(\)/)
})

test('pinned scroll uses stick-to-bottom spring follow with back-to-bottom affordance', () => {
  assert.match(chatPage, /useStickToBottom\(\{ resize: 'smooth', initial: 'instant' \}\)/)
  assert.match(chatPage, /data-testid="chat-scroll-to-bottom"/)
  assert.match(chatPage, /absolute bottom-3 right-\[max\(1\.5rem,calc\(\(100%_-_48rem\)\/2\)\)\]/)
  assert.match(chatPage, /<ChevronDown className="size-4" \/>/)
  assert.match(chatPage, /aria-label=\{t\('chat\.scrollToBottom'\)\}/)
  assert.doesNotMatch(chatPage, /usePinnedScroll/)
  assert.doesNotMatch(chatPage, /\[scroll\//)
})

test('streaming assistant content renders in streaming mode', () => {
  assert.match(messageList, /isAnimating=\{!!isStreaming\}/)
  assert.match(messageList, /'streaming' : 'static'/)
})

test('completed messages are memoized and markdown props are stable', () => {
  assert.match(messageList, /const MessageBlock = memo\(/)
  assert.match(markdown, /const STREAMDOWN_PLUGINS/)
  assert.match(markdown, /const STREAMDOWN_SHIKI_THEME/)
  assert.match(markdown, /export const Markdown = memo\(/)
})

test('streaming tables use fixed layout so columns do not shift per row', () => {
  assert.match(appCss, /\.goraven-markdown \.table \{[^}]*table-layout: fixed/)
  assert.match(appCss, /\.goraven-markdown \.table-cell \{[^}]*overflow-wrap: anywhere/)
})
