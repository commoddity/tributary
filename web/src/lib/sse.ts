/** One parsed SSE event (data is JSON when the server sent JSON). */
export type SSEMessage = {
  event: string;
  data: unknown;
};

/**
 * Incrementally read an HTTP response body and yield SSE events.
 * Stub in S1; implemented in S3.
 */
export async function* feedSSE(
  reader: ReadableStreamDefaultReader<Uint8Array>,
): AsyncGenerator<SSEMessage> {
  void reader;
  return;
}