package orbyte

import (
 "bytes"
 "context"
 "net/http"
 "net/http/httptest"
 "testing"
)

func TestClientRouteAndRateLimit(t *testing.T) {
 srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
  if r.URL.Path == "/" {
   w.WriteHeader(http.StatusOK)
   return
  }
  if r.Header.Get("X-Orbyte-Target") == "blocked" {
   w.WriteHeader(http.StatusTooManyRequests)
   return
  }
  w.WriteHeader(http.StatusOK)
  _, _ = w.Write([]byte(`{"status":"ok"}`))
 }))
 defer srv.Close()

 c := NewClient("test-key", WithBaseURL(srv.URL))
 ctx := context.Background()

 if err := c.Health(ctx); err != nil {
  t.Fatalf("expected healthy gateway, got %v", err)
 }

 out, err := c.Route(ctx, "openai-primary", []byte(`{"prompt":"hello"}`))
 if err != nil {
  t.Fatalf("unexpected route error: %v", err)
 }
 if string(out) != `{"status":"ok"}` {
  t.Fatalf("unexpected response: %s", string(out))
 }

 _, err = c.Route(ctx, "blocked", []byte(`{}`))
 if err != ErrRateLimited {
  t.Fatalf("expected ErrRateLimited, got %v", err)
 }
}

func BenchmarkBufferPoolZeroAlloc(b *testing.B) {
 payload := []byte(`{"model":"gpt-4o","prompt":"ping"}`)
 b.ReportAllocs()
 b.ResetTimer()
 for i := 0; i < b.N; i++ {
  buf := bufPool.Get().(*bytes.Buffer)
  buf.Reset()
  buf.Write(payload)
  bufPool.Put(buf)
 }
}
