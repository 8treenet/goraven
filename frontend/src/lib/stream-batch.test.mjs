import { test } from 'node:test'
import assert from 'node:assert/strict'
import { createStreamBatcher } from './stream-batch.ts'

function manualScheduler() {
  const timers = new Map()
  let nextId = 1
  let scheduled = 0
  return {
    schedule(fn) {
      const id = nextId++
      timers.set(id, fn)
      scheduled++
      return id
    },
    cancel(id) {
      timers.delete(id)
    },
    runAll() {
      const fns = [...timers.values()]
      timers.clear()
      for (const fn of fns) fn()
    },
    get scheduled() {
      return scheduled
    },
    get pending() {
      return timers.size
    },
  }
}

function setup() {
  const scheduler = manualScheduler()
  const emitted = []
  const batcher = createStreamBatcher({
    onChunk: (kind, text) => emitted.push({ kind, text }),
    schedule: scheduler.schedule,
    cancel: scheduler.cancel,
  })
  return { scheduler, emitted, batcher }
}

test('coalesces consecutive same-kind chunks into one emission on flush', () => {
  const { scheduler, emitted, batcher } = setup()
  batcher.push('content', 'a')
  batcher.push('content', 'b')
  batcher.push('content', 'c')
  assert.deepEqual(emitted, [])
  scheduler.runAll()
  assert.deepEqual(emitted, [{ kind: 'content', text: 'abc' }])
})

test('preserves arrival order across content and reasoning kinds', () => {
  const { scheduler, emitted, batcher } = setup()
  batcher.push('reasoning', 'r1')
  batcher.push('content', 'c1')
  batcher.push('reasoning', 'r2')
  scheduler.runAll()
  assert.deepEqual(emitted, [
    { kind: 'reasoning', text: 'r1' },
    { kind: 'content', text: 'c1' },
    { kind: 'reasoning', text: 'r2' },
  ])
})

test('flush emits immediately and cancels the pending timer', () => {
  const { scheduler, emitted, batcher } = setup()
  batcher.push('content', 'x')
  batcher.flush()
  assert.deepEqual(emitted, [{ kind: 'content', text: 'x' }])
  assert.equal(scheduler.pending, 0)
  scheduler.runAll()
  assert.deepEqual(emitted, [{ kind: 'content', text: 'x' }])
})

test('schedules at most one timer for many pushes', () => {
  const { scheduler, batcher } = setup()
  for (let i = 0; i < 5; i++) batcher.push('content', String(i))
  assert.equal(scheduler.scheduled, 1)
})

test('dispose drops pending chunks and ignores later pushes', () => {
  const { scheduler, emitted, batcher } = setup()
  batcher.push('content', 'lost')
  batcher.dispose()
  batcher.push('content', 'also-lost')
  scheduler.runAll()
  batcher.flush()
  assert.deepEqual(emitted, [])
})

test('flush with an empty queue emits nothing', () => {
  const { emitted, batcher } = setup()
  batcher.flush()
  assert.deepEqual(emitted, [])
})
