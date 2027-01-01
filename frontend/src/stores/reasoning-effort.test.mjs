import { test } from 'node:test'
import assert from 'node:assert/strict'
import { resolveStoredReasoningEffort, normalizeReasoningEffortOptions, resolveReasoningEffortForOptions } from './reasoning-effort.ts'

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

// 模型字段驱动的档位范围：以字段为准过滤五档（保持梯度顺序、剔除非法/重复）；
// 字段缺失或无有效档位时按历史兼容回退全五档。
test('normalizeReasoningEffortOptions 按梯度顺序过滤子集', () => {
  assert.deepEqual(normalizeReasoningEffortOptions(['max', 'low', 'low', 'bogus']), ['low', 'max'])
  assert.deepEqual(normalizeReasoningEffortOptions(['xhigh', 'high', 'low']), ['low', 'high', 'xhigh'])
})

test('normalizeReasoningEffortOptions 缺失/无效回退全五档', () => {
  const all = ['low', 'medium', 'high', 'xhigh', 'max']
  assert.deepEqual(normalizeReasoningEffortOptions(undefined), all)
  assert.deepEqual(normalizeReasoningEffortOptions([]), all)
  assert.deepEqual(normalizeReasoningEffortOptions(['bogus']), all)
})

test('resolveReasoningEffortForOptions 在模型范围内解析选用档', () => {
  // 范围内透传
  assert.equal(resolveReasoningEffortForOptions('xhigh', ['low', 'xhigh']), 'xhigh')
  // 不在范围：优先 high
  assert.equal(resolveReasoningEffortForOptions('medium', ['low', 'high', 'xhigh']), 'high')
  assert.equal(resolveReasoningEffortForOptions('max', ['low', 'high', 'xhigh']), 'high')
  // 范围内无 high 时取第一个档位
  assert.equal(resolveReasoningEffortForOptions('medium', ['low', 'xhigh']), 'low')
  // 非法存档同样优先 high、再取首个
  assert.equal(resolveReasoningEffortForOptions('bogus', ['low', 'xhigh']), 'low')
  assert.equal(resolveReasoningEffortForOptions(null, ['xhigh']), 'xhigh')
  // 无模型范围（Auto/历史）：回退 resolveStored 行为
  assert.equal(resolveReasoningEffortForOptions('medium', undefined), 'medium')
  assert.equal(resolveReasoningEffortForOptions('bogus', undefined), 'high')
})
