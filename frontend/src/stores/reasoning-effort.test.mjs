import { test } from 'node:test'
import assert from 'node:assert/strict'
import { resolveStoredReasoningEffort } from './reasoning-effort.ts'

// 新建会话默认思考强度的本地记录解析：合法五档透传，
// 缺失记录或非法值回退 high（新建会话默认档位）。
// 期望均为手写字面量，与被测代码的档位列表独立推导。

test('合法五档原样透传', () => {
  for (const v of ['low', 'medium', 'high', 'xhigh', 'max']) {
    assert.equal(resolveStoredReasoningEffort(v), v)
  }
})

test('缺失本地记录回退 high', () => {
  assert.equal(resolveStoredReasoningEffort(null), 'high')
  assert.equal(resolveStoredReasoningEffort(undefined), 'high')
})

test('非法存储值回退 high', () => {
  for (const v of ['', 'bogus', 'MAX', 'auto', 'none']) {
    assert.equal(resolveStoredReasoningEffort(v), 'high', `stored=${JSON.stringify(v)}`)
  }
})
