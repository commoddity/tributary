import { describe, expect, it } from 'vitest';

import { feedSSE } from './sse';

function streamFromChunks(chunks: (string | Uint8Array)[]): ReadableStream<Uint8Array> {
  let i = 0;
  return new ReadableStream({
    pull(controller) {
      if (i >= chunks.length) {
        controller.close();
        return;
      }
      const chunk = chunks[i++]!;
      const bytes = typeof chunk === 'string' ? new TextEncoder().encode(chunk) : chunk;
      controller.enqueue(bytes);
    },
  });
}

async function collect(reader: ReadableStreamDefaultReader<Uint8Array>) {
  const out: { event: string; data: unknown }[] = [];
  for await (const msg of feedSSE(reader)) {
    out.push(msg);
  }
  return out;
}

describe('feedSSE', () => {
  const cases: {
    name: string;
    chunks: (string | Uint8Array)[];
    want: { event: string; data: unknown }[];
  }[] = [
    {
      name: 'token split across chunks',
      chunks: [
        'event: token\ndata: {"text":"he',
        'llo"}\n\n',
        'event: done\ndata: {"usage":{"input_tokens":1,"output_tokens":2}}\n\n',
      ],
      want: [
        { event: 'token', data: { text: 'hello' } },
        { event: 'done', data: { usage: { input_tokens: 1, output_tokens: 2 } } },
      ],
    },
    {
      name: 'heartbeat comment between events',
      chunks: [
        ': heartbeat\n\n',
        'event: status\ndata: {"phase":"searching"}\n\n',
      ],
      want: [{ event: 'status', data: { phase: 'searching' } }],
    },
    {
      name: 'CRLF framing',
      chunks: ['event: error\r\ndata: {"code":"x","message":"y"}\r\n\r\n'],
      want: [{ event: 'error', data: { code: 'x', message: 'y' } }],
    },
    {
      name: 'malformed data line skipped',
      chunks: ['event: token\ndata: not-json\n\nevent: done\ndata: {}\n\n'],
      want: [{ event: 'done', data: {} }],
    },
  ];

  it.each(cases)('$name', async ({ chunks, want }) => {
    const stream = streamFromChunks(chunks);
    const reader = stream.getReader();
    const got = await collect(reader);
    expect(got).toEqual(want);
  });
});
