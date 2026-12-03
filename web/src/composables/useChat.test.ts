import { afterEach, describe, expect, it, vi } from 'vitest'

import { setToken } from '@/lib/api'
import { useChat } from './useChat'

function sseBody(events: { event: string; data: string }[]): ReadableStream<Uint8Array> {
  const text = events.map((e) => `event: ${e.event}\ndata: ${e.data}\n\n`).join('')
  return new ReadableStream({
    start(controller) {
      controller.enqueue(new TextEncoder().encode(text))
      controller.close()
    },
  })
}

function stubStorage() {
  const storage = new Map<string, string>()
  vi.stubGlobal('sessionStorage', {
    getItem: (key: string) => storage.get(key) ?? null,
    setItem: (key: string, value: string) => {
      storage.set(key, value)
    },
    removeItem: (key: string) => {
      storage.delete(key)
    },
  })
  setToken('dev')
}

function chatResponse(events: { event: string; data: string }[]) {
  return new Response(sseBody(events), {
    status: 200,
    headers: { 'Content-Type': 'text/event-stream' },
  })
}

describe('useChat', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('appends tokens and stores the conversation from meta', async () => {
    stubStorage()
    const bodies: unknown[] = []
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      if (url.startsWith('/v1/chat')) {
        const headers = init?.headers as Record<string, string>
        expect(headers.Authorization).toBe('Bearer dev')
        bodies.push(JSON.parse(String(init?.body)))
        if (bodies.length === 1) {
          return chatResponse([
            { event: 'meta', data: '{"conversation_id":"c1","message_id":"m1"}' },
            { event: 'token', data: '{"text":"Hel"}' },
            { event: 'token', data: '{"text":"lo"}' },
            { event: 'warning', data: '{"message":"provider_fallback"}' },
            { event: 'citation', data: '{"n":1,"quote":"quoted words","document_id":7}' },
            { event: 'done', data: '{"usage":{"input_tokens":0,"output_tokens":0,"reasoning_tokens":0,"cached_input_tokens":0},"model":"","provider":""}' },
          ])
        }
        return chatResponse([{ event: 'done', data: '{}' }])
      }
      return new Response(JSON.stringify({ conversations: [] }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      })
    }))

    const chat = useChat()
    await chat.send('  question  ')
    const user = chat.messages.value.find((m) => m.role === 'user')
    const assistant = chat.messages.value.find((m) => m.role === 'assistant')
    expect(user?.content).toBe('question')
    expect(assistant?.content).toBe('Hello')
    expect(chat.conversationId.value).toBe('c1')
    expect(assistant?.id).toBe('m1')
    expect(assistant?.warning).toBe('provider_fallback')
    expect(assistant?.citations[0]?.quote).toBe('quoted words')
    expect(bodies[0]).toEqual({ message: 'question' })

    await chat.send('next')
    expect(bodies[1]).toEqual({ message: 'next', conversation_id: 'c1' })
  })

  it('stores an SSE error without throwing', async () => {
    stubStorage()
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      if (url.startsWith('/v1/chat')) {
        return chatResponse([
          { event: 'error', data: '{"code":"answer_failed","message":"answer failed"}' },
          { event: 'done', data: '{}' },
        ])
      }
      return new Response(JSON.stringify({ conversations: [] }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      })
    }))
    const chat = useChat()
    await expect(chat.send('question')).resolves.toBeUndefined()
    const assistant = chat.messages.value.find((m) => m.role === 'assistant')
    expect(assistant?.error).toBe('answer failed')
  })

  it('stores an HTTP error message on the assistant', async () => {
    stubStorage()
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      if (url.startsWith('/v1/chat')) {
        return new Response(JSON.stringify({ error: 'unauthorized', message: 'missing or invalid token' }), {
          status: 401,
          headers: { 'Content-Type': 'application/json' },
        })
      }
      return new Response(JSON.stringify({ conversations: [] }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      })
    }))
    const chat = useChat()
    await chat.send('question')
    const assistant = chat.messages.value.find((m) => m.role === 'assistant')
    expect(assistant?.error).toBe('missing or invalid token')
  })

  it('keeps partial text when the stream is aborted', async () => {
    stubStorage()
    let signal: AbortSignal | undefined
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      if (url.startsWith('/v1/chat')) {
        signal = init?.signal ?? undefined
        const stream = new ReadableStream({
          start(controller) {
            controller.enqueue(new TextEncoder().encode('event: token\ndata: {"text":"Part"}\n\n'))
            init?.signal?.addEventListener('abort', () => {
              controller.error(new DOMException('aborted', 'AbortError'))
            })
          },
        })
        return new Response(stream, {
          status: 200,
          headers: { 'Content-Type': 'text/event-stream' },
        })
      }
      return new Response(JSON.stringify({ conversations: [] }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      })
    }))
    const chat = useChat()
    const pending = chat.send('question')
    await vi.waitFor(() => {
      expect(chat.messages.value.some((m) => m.content.includes('Part'))).toBe(true)
    })
    chat.stop()
    await pending
    expect(chat.streaming.value).toBe(false)
    expect(chat.messages.value.some((m) => m.content.includes('Part'))).toBe(true)
    expect(signal?.aborted).toBe(true)
  })

  it('does not let a late history load replace the live answer', async () => {
    stubStorage()
    let release: ((res: Response) => void) | undefined
    const deferred = new Promise<Response>((resolve) => {
      release = resolve
    })
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      if (url === '/v1/conversations/abc') {
        return deferred
      }
      if (url.startsWith('/v1/chat')) {
        return chatResponse([
          { event: 'meta', data: '{"conversation_id":"c1","message_id":"m1"}' },
          { event: 'token', data: '{"text":"Kept"}' },
          { event: 'done', data: '{}' },
        ])
      }
      return new Response(JSON.stringify({ conversations: [] }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      })
    }))
    const chat = useChat()
    const load = chat.loadConversation('abc')
    await chat.send('question')
    const assistant = chat.messages.value.find((m) => m.content.includes('Kept'))
    release?.(new Response(JSON.stringify({
      id: 'abc',
      created_at: '',
      updated_at: '',
      messages: [{ id: 'old', role: 'assistant', content: 'Old', created_at: '' }],
    }), {
      status: 200,
      headers: { 'Content-Type': 'application/json' },
    }))
    await load
    expect(chat.messages.value).toContain(assistant)
    expect(chat.messages.value.some((m) => m.content.includes('Kept'))).toBe(true)
  })

  it('sends kind and source filters when they are non-empty', async () => {
    stubStorage()
    const bodies: unknown[] = []
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      if (url.startsWith('/v1/chat')) {
        bodies.push(JSON.parse(String(init?.body)))
        return chatResponse([{ event: 'done', data: '{}' }])
      }
      return new Response(JSON.stringify({ conversations: [] }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      })
    }))
    const chat = useChat()
    await chat.send('question', { kinds: ['book'], sources: ['pg-1'] })
    expect(bodies[0]).toEqual({ message: 'question', kinds: ['book'], sources: ['pg-1'] })
  })

  it('omits empty kind and source filters', async () => {
    stubStorage()
    const bodies: unknown[] = []
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      if (url.startsWith('/v1/chat')) {
        bodies.push(JSON.parse(String(init?.body)))
        return chatResponse([{ event: 'done', data: '{}' }])
      }
      return new Response(JSON.stringify({ conversations: [] }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      })
    }))
    const chat = useChat()
    await chat.send('question', { kinds: [], sources: [] })
    expect(bodies[0]).toEqual({ message: 'question' })
    expect(bodies[0]).not.toHaveProperty('kinds')
    expect(bodies[0]).not.toHaveProperty('sources')
  })

  it('stores searching, reading, and writing, and ignores other events', async () => {
    stubStorage()
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      if (url.startsWith('/v1/chat')) {
        return chatResponse([
          { event: 'status', data: '{"phase":"searching"}' },
          { event: 'status', data: '{"phase":"reading"}' },
          { event: 'status', data: '{"phase":"writing"}' },
          { event: 'status', data: '{"phase":"thinking"}' },
          { event: 'token', data: '{"text":"Hi"}' },
          { event: 'done', data: '{"message":"finished","text":"extra"}' },
          { event: 'ping', data: '{"message":"nope"}' },
        ])
      }
      return new Response(JSON.stringify({ conversations: [{ id: 'after', created_at: '', updated_at: '' }] }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      })
    }))
    const chat = useChat()
    await chat.send('question')
    const assistant = chat.messages.value.find((m) => m.role === 'assistant')
    expect(assistant?.phase).toBe('writing')
    expect(assistant?.content).toBe('Hi')
    expect(assistant?.error).toBe('')
    expect(assistant?.warning).toBe('')
    expect(chat.conversations.value.map((item) => item.id)).toEqual(['after'])
  })

  it('stores an error code when the message is empty', async () => {
    stubStorage()
    vi.stubGlobal('fetch', vi.fn(async (url: string) => {
      if (url.startsWith('/v1/chat')) {
        return chatResponse([
          { event: 'error', data: '{"code":"answer_failed","message":""}' },
          { event: 'done', data: '{}' },
        ])
      }
      return new Response(JSON.stringify({ conversations: [] }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      })
    }))
    const chat = useChat()
    await chat.send('question')
    const assistant = chat.messages.value.find((m) => m.role === 'assistant')
    expect(assistant?.error).toBe('answer_failed')
  })

  it('does not record an abort as an assistant error', async () => {
    stubStorage()
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      if (url.startsWith('/v1/chat')) {
        const stream = new ReadableStream({
          start(controller) {
            controller.enqueue(new TextEncoder().encode('event: token\ndata: {"text":"Part"}\n\n'))
            init?.signal?.addEventListener('abort', () => {
              controller.error(new DOMException('aborted', 'AbortError'))
            })
          },
        })
        return new Response(stream, {
          status: 200,
          headers: { 'Content-Type': 'text/event-stream' },
        })
      }
      return new Response(JSON.stringify({ conversations: [] }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      })
    }))
    const chat = useChat()
    const pending = chat.send('question')
    await vi.waitFor(() => {
      expect(chat.messages.value.some((m) => m.content.includes('Part'))).toBe(true)
    })
    chat.stop()
    await pending
    const assistant = chat.messages.value.find((m) => m.role === 'assistant')
    expect(assistant?.error).toBe('')
    expect(assistant?.content).toContain('Part')
  })

  it('drops an empty assistant turn when the stream is aborted', async () => {
    stubStorage()
    vi.stubGlobal('fetch', vi.fn(async (url: string, init?: RequestInit) => {
      if (url.startsWith('/v1/chat')) {
        const stream = new ReadableStream({
          start(controller) {
            init?.signal?.addEventListener('abort', () => {
              controller.error(new DOMException('aborted', 'AbortError'))
            })
          },
        })
        return new Response(stream, {
          status: 200,
          headers: { 'Content-Type': 'text/event-stream' },
        })
      }
      return new Response(JSON.stringify({ conversations: [] }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      })
    }))
    const chat = useChat()
    const pending = chat.send('question')
    await vi.waitFor(() => {
      expect(chat.streaming.value).toBe(true)
    })
    chat.stop()
    await pending
    expect(chat.messages.value.map((item) => item.role)).toEqual(['user'])
    expect(chat.messages.value[0]?.content).toBe('question')
  })

  it('records a failed request that is not an API error', async () => {
    stubStorage()
    vi.stubGlobal('fetch', vi.fn(async () => {
      throw new TypeError('network down')
    }))
    const chat = useChat()
    await chat.send('question')
    const assistant = chat.messages.value.find((item) => item.role === 'assistant')
    expect(assistant?.error).toBe('The answer failed.')
  })
})
