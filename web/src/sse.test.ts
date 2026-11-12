import { describe, expect, it } from 'vitest'
import { consumeSSE, type SSEFrame } from './sse'

function streamFromBytes(bytes: Uint8Array, chunkSize = bytes.length): ReadableStream<Uint8Array> {
  return new ReadableStream<Uint8Array>({
    start(controller) {
      for (let offset = 0; offset < bytes.length; offset += chunkSize) {
        controller.enqueue(bytes.slice(offset, offset + chunkSize))
      }
      controller.close()
    },
  })
}

describe('consumeSSE', () => {
  it('parses CRLF frames split across chunks and flushes a final unterminated frame', async () => {
    const source = 'event: delta\r\ndata: {"delta":"你好🌊"}\r\n\r\nevent: done\r\ndata: {"ok":true}'
    const frames: SSEFrame[] = []

    await consumeSSE(streamFromBytes(new TextEncoder().encode(source), 1), (frame) => frames.push(frame))

    expect(frames).toEqual([
      { event: 'delta', data: '{"delta":"你好🌊"}' },
      { event: 'done', data: '{"ok":true}' },
    ])
  })

  it('joins multiple data lines and ignores comments', async () => {
    const source = ': heartbeat\n\nevent: message\ndata: first\ndata: second\n\n'
    const frames: SSEFrame[] = []

    await consumeSSE(streamFromBytes(new TextEncoder().encode(source), 3), (frame) => frames.push(frame))

    expect(frames).toEqual([{ event: 'message', data: 'first\nsecond' }])
  })

  it('supports CR-only line endings and dispatches the last event at EOF', async () => {
    const source = 'event: error\rdata: unavailable'
    const frames: SSEFrame[] = []

    await consumeSSE(streamFromBytes(new TextEncoder().encode(source), 2), (frame) => frames.push(frame))

    expect(frames).toEqual([{ event: 'error', data: 'unavailable' }])
  })

  it('emits no frames for an empty stream', async () => {
    const frames: SSEFrame[] = []

    await consumeSSE(streamFromBytes(new Uint8Array()), (frame) => frames.push(frame))

    expect(frames).toEqual([])
  })
})
