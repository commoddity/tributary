/** One parsed SSE event (data is JSON when the server sent JSON). */
export type SSEMessage = {
  event: string;
  data: unknown;
};

const decoder = new TextDecoder();

/** Incrementally read an HTTP response body and yield SSE events. */
export async function* feedSSE(
  reader: ReadableStreamDefaultReader<Uint8Array>,
): AsyncGenerator<SSEMessage> {
  let buffer = '';
  for (;;) {
    const { value, done } = await reader.read();
    if (done) {
      break;
    }
    if (value) {
      buffer += decoder.decode(value, { stream: true });
    }
    for (const msg of drainMessages(buffer)) {
      if (msg.buffer !== buffer) {
        buffer = msg.buffer;
      }
      if (msg.event) {
        yield msg.event;
      }
    }
  }
  buffer += decoder.decode();
  for (const msg of drainMessages(buffer)) {
    if (msg.buffer !== buffer) {
      buffer = msg.buffer;
    }
    if (msg.event) {
      yield msg.event;
    }
  }
  if (buffer.trim()) {
    yield* flushPartial(buffer);
  }
}

type DrainResult = { buffer: string; event?: SSEMessage };

function drainMessages(input: string): DrainResult[] {
  const out: DrainResult[] = [];
  let buffer = input;
  for (;;) {
    const idx = findEventBoundary(buffer);
    if (idx < 0) {
      out.push({ buffer });
      return out;
    }
    const block = buffer.slice(0, idx);
    buffer = buffer.slice(idx);
    const parsed = parseBlock(block);
    if (parsed) {
      out.push({ buffer, event: parsed });
    } else {
      out.push({ buffer });
    }
  }
}

function findEventBoundary(buf: string): number {
  const lf = buf.indexOf('\n\n');
  const crlf = buf.indexOf('\r\n\r\n');
  if (lf < 0 && crlf < 0) {
    return -1;
  }
  if (lf < 0) {
    return crlf + 4;
  }
  if (crlf < 0) {
    return lf + 2;
  }
  return Math.min(lf + 2, crlf + 4);
}

function parseBlock(block: string): SSEMessage | null {
  const lines = block.split(/\r?\n/);
  let eventName = 'message';
  let dataLine = '';
  let hasData = false;
  for (const raw of lines) {
    const line = raw.trimEnd();
    if (line === '' || line.startsWith(':')) {
      continue;
    }
    if (line.startsWith('event:')) {
      eventName = line.slice(6).trim();
      continue;
    }
    if (line.startsWith('data:')) {
      const piece = line.slice(5).trimStart();
      dataLine = hasData ? `${dataLine}\n${piece}` : piece;
      hasData = true;
    }
  }
  if (!hasData) {
    return null;
  }
  try {
    return { event: eventName, data: JSON.parse(dataLine) };
  } catch {
    return null;
  }
}

function* flushPartial(buffer: string): Generator<SSEMessage> {
  const parsed = parseBlock(buffer);
  if (parsed) {
    yield parsed;
  }
}
