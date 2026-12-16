package model

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
)

// OAIReply is one scripted chat completion response.
type OAIReply struct {
	Status       int
	Content      string
	StreamChunks []string
	MidStreamErr bool
	Usage        struct {
		Prompt     int
		Completion int
	}
}

// OAIServer serves OpenAI-compatible chat/completions from a script.
type OAIServer struct {
	mu     sync.Mutex
	script []OAIReply
	srv    *httptest.Server
	bodies []string
	auths  []string
}

// NewOAIServer returns a server that advances through replies.
func NewOAIServer(script []OAIReply) *OAIServer {
	s := &OAIServer{script: append([]OAIReply(nil), script...)}
	s.srv = httptest.NewServer(http.HandlerFunc(s.handle))
	return s
}

func (s *OAIServer) Close() { s.srv.Close() }

func (s *OAIServer) URL() string { return s.srv.URL }

// Bodies returns every request body the server has received.
func (s *OAIServer) Bodies() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.bodies...)
}

// Auth returns every Authorization header the server has received.
func (s *OAIServer) Auth() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.auths...)
}

func (s *OAIServer) next() OAIReply {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.script) == 0 {
		return OAIReply{Status: http.StatusInternalServerError}
	}
	r := s.script[0]
	s.script = s.script[1:]
	return r
}

func (s *OAIServer) handle(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/chat/completions" {
		http.NotFound(w, r)
		return
	}
	body, _ := io.ReadAll(r.Body)
	r.Body = io.NopCloser(bytes.NewReader(body))
	s.mu.Lock()
	s.bodies = append(s.bodies, string(body))
	s.auths = append(s.auths, r.Header.Get("Authorization"))
	s.mu.Unlock()
	stream := strings.Contains(r.Header.Get("Accept"), "text/event-stream") ||
		streamBody(body)
	rep := s.next()
	if rep.Status == 0 {
		rep.Status = http.StatusOK
	}
	if stream && len(rep.StreamChunks) > 0 {
		s.stream(w, rep)
		return
	}
	if rep.Status != http.StatusOK {
		w.WriteHeader(rep.Status)
		_, _ = io.WriteString(w, `{"error":{"message":"fail"}}`)
		return
	}
	prompt, completion := rep.Usage.Prompt, rep.Usage.Completion
	if prompt == 0 && completion == 0 {
		prompt, completion = 5, 7
	}
	payload := map[string]any{
		"id": "c1", "object": "chat.completion", "model": "m",
		"choices": []map[string]any{{
			"index": 0, "message": map[string]string{"role": "assistant", "content": rep.Content},
			"finish_reason": "stop",
		}},
		"usage": map[string]int{"prompt_tokens": prompt, "completion_tokens": completion, "total_tokens": prompt + completion},
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(payload)
}

func streamBody(body []byte) bool {
	var probe struct {
		Stream bool `json:"stream"`
	}
	_ = json.Unmarshal(body, &probe)
	return probe.Stream
}

func (s *OAIServer) stream(w http.ResponseWriter, rep OAIReply) {
	w.Header().Set("Content-Type", "text/event-stream")
	flusher, _ := w.(http.Flusher)
	for i, chunk := range rep.StreamChunks {
		if rep.MidStreamErr && i == len(rep.StreamChunks)-1 {
			_, _ = fmt.Fprintf(w, "data: {\"error\":{\"message\":\"mid\"}}\n\n")
			_, _ = io.WriteString(w, "data: [DONE]\n\n")
			if flusher != nil {
				flusher.Flush()
			}
			return
		}
		payload := map[string]any{
			"choices": []map[string]any{{
				"delta": map[string]string{"content": chunk},
			}},
		}
		data, _ := json.Marshal(payload)
		_, _ = fmt.Fprintf(w, "data: %s\n\n", data)
		if flusher != nil {
			flusher.Flush()
		}
	}
	prompt, completion := rep.Usage.Prompt, rep.Usage.Completion
	if prompt == 0 {
		prompt = 3
	}
	if completion == 0 {
		completion = 4
	}
	_, _ = fmt.Fprintf(w, "data: {\"usage\":{\"prompt_tokens\":%d,\"completion_tokens\":%d}}\n\n", prompt, completion)
	_, _ = io.WriteString(w, "data: [DONE]\n\n")
	if flusher != nil {
		flusher.Flush()
	}
}
