package network

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestTimeoutAndPayloads(t *testing.T) {
	if got := Timeout(0); got != 15*time.Second {
		t.Fatalf("Timeout(0) = %v, want 15s", got)
	}
	if got := Timeout(5); got != 5*time.Second {
		t.Fatalf("Timeout(5) = %v, want 5s", got)
	}

	raw := []byte{0x01, 0x02, 0xff}
	b64 := base64.StdEncoding.EncodeToString(raw)
	gotBytes, err := netPayloadBytes(b64, SocketOptions{Mode: "Binary"})
	if err != nil || string(gotBytes) != string(raw) {
		t.Fatalf("netPayloadBytes binary = (%v, %v)", gotBytes, err)
	}
	if got := netPayloadString(raw, SocketOptions{Mode: "Binary"}); got != b64 {
		t.Fatalf("netPayloadString binary = %q, want %q", got, b64)
	}
}

func TestClientRequestTextBinaryAndSSE(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/text":
			w.Header().Set("Content-Type", "text/plain")
			_, _ = w.Write([]byte("ok:" + r.Header.Get("X-Test")))
		case "/bin":
			_, _ = w.Write([]byte{0xde, 0xad, 0xbe, 0xef})
		case "/sse":
			w.Header().Set("Content-Type", "text/event-stream")
			// Include UTF-8 BOM, CRLF, comment, multi-line data, custom event, id, retry.
			_, _ = fmt.Fprint(w, "\xef\xbb\xbf: keepalive\r\nevent: update\r\nid: 7\r\nretry: 1500\r\ndata: line1\r\ndata: line2\r\n\r\ndata: tail")
		}
	}))
	defer srv.Close()

	var events []map[string]any
	client := &Client{
		Emit: func(_ string, args ...any) bool {
			if len(args) == 1 {
				if payload, ok := args[0].(map[string]any); ok {
					events = append(events, payload)
				}
			}
			return false
		},
	}
	defer client.ServiceShutdown()

	resp, err := client.Request(context.Background(), "GET", srv.URL+"/text", map[string]string{"X-Test": "hi"}, "", RequestOptions{Mode: "Text"})
	if err != nil || resp.Status != 200 || resp.Body != "ok:hi" {
		t.Fatalf("text request = (%+v, %v)", resp, err)
	}

	binResp, err := client.Request(context.Background(), "GET", srv.URL+"/bin", nil, "", RequestOptions{Mode: "Binary"})
	wantBin := base64.StdEncoding.EncodeToString([]byte{0xde, 0xad, 0xbe, 0xef})
	if err != nil || binResp.Body != wantBin {
		t.Fatalf("binary request = (%+v, %v)", binResp, err)
	}

	sseResp, err := client.Request(context.Background(), "GET", srv.URL+"/sse", nil, "", RequestOptions{Stream: "sse-1", Mode: "Text"})
	if err != nil || sseResp.Status != 200 {
		t.Fatalf("sse request = (%+v, %v)", sseResp, err)
	}
	if len(events) != 4 {
		t.Fatalf("got %d SSE events (%+v), want 4 (response, 2 messages, done)", len(events), events)
	}
	if events[0]["type"] != "response" {
		t.Fatalf("event[0] = %+v, want response", events[0])
	}
	if events[1]["event"] != "update" || events[1]["data"] != "line1\nline2" || events[1]["id"] != "7" || events[1]["retry"] != 1500 {
		t.Fatalf("event[1] = %+v", events[1])
	}
	if events[2]["event"] != "message" || events[2]["data"] != "tail" {
		t.Fatalf("event[2] = %+v", events[2])
	}
	if events[3]["type"] != "done" {
		t.Fatalf("event[3] = %+v, want done", events[3])
	}
}
