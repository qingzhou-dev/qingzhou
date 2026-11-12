export type SSEFrame = {
  event: string
  data: string
}

export async function consumeSSE(
  body: ReadableStream<Uint8Array>,
  onFrame: (frame: SSEFrame) => void
): Promise<void> {
  const reader = body.getReader()
  const decoder = new TextDecoder()
  let buffer = ''
  let eventName = 'message'
  let dataLines: string[] = []

  const dispatch = () => {
    if (dataLines.length > 0) {
      onFrame({ event: eventName, data: dataLines.join('\n') })
    }
    eventName = 'message'
    dataLines = []
  }

  const processLine = (line: string) => {
    if (line === '') {
      dispatch()
      return
    }
    if (line.startsWith(':')) return

    const colon = line.indexOf(':')
    const field = colon === -1 ? line : line.slice(0, colon)
    let value = colon === -1 ? '' : line.slice(colon + 1)
    if (value.startsWith(' ')) value = value.slice(1)

    if (field === 'event') eventName = value || 'message'
    else if (field === 'data') dataLines.push(value)
  }

  const drainLines = (final: boolean) => {
    let start = 0
    let index = 0
    while (index < buffer.length) {
      const char = buffer[index]
      if (char !== '\n' && char !== '\r') {
        index++
        continue
      }
      // A CR at the end of a network chunk may be the first half of CRLF.
      if (char === '\r' && index === buffer.length - 1 && !final) break

      processLine(buffer.slice(start, index))
      if (char === '\r' && buffer[index + 1] === '\n') index++
      index++
      start = index
    }
    buffer = buffer.slice(start)

    if (final) {
      if (buffer.length > 0) processLine(buffer)
      buffer = ''
      dispatch()
    }
  }

  try {
    while (true) {
      const { done, value } = await reader.read()
      if (done) {
        buffer += decoder.decode()
        drainLines(true)
        return
      }
      buffer += decoder.decode(value, { stream: true })
      drainLines(false)
    }
  } finally {
    reader.releaseLock()
  }
}
