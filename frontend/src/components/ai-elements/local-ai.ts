export type ChatRole = 'system' | 'user' | 'assistant'

export type ChatStatus = 'submitted' | 'streaming' | 'ready' | 'error'

export type FileUIPart = {
  type: 'file'
  mediaType: string
  filename?: string
  url: string
  providerMetadata?: unknown
}
