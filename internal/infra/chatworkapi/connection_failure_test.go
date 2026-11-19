package chatworkapi

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"net/url"
	"sync/atomic"
	"testing"

	"github.com/tasuku43/cwk/internal/domain/chatwork"
	"github.com/tasuku43/cwk/internal/domain/fault"
)

type evidenceRoundTripper func(*http.Request) (*http.Response, error)

func (f evidenceRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestProductionDoerRequiresOperationBoundFailureAndNoConnection(t *testing.T) {
	for _, tt := range []struct {
		name       string
		connected  bool
		otherToken bool
		canceled   bool
		wantProven bool
	}{
		{name: "current dial failed", wantProven: true},
		{name: "previous connection before later dial failure", connected: true},
		{name: "different operation", otherToken: true},
		{name: "canceled", canceled: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			client := &productionDoer{mutationClient: &http.Client{Transport: evidenceRoundTripper(func(r *http.Request) (*http.Response, error) {
				evidence := r.Context().Value(dialEvidenceKey{}).(*dialEvidence)
				if tt.connected {
					httptrace.ContextClientTrace(r.Context()).GotConn(httptrace.GotConnInfo{})
				}
				if tt.otherToken {
					evidence = &dialEvidence{}
				}
				if tt.canceled {
					cancel()
				}
				return nil, &failedProductionDial{evidence: evidence}
			})}}
			req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://example.test", nil)
			if err != nil {
				t.Fatal(err)
			}
			_, err = client.Do(req)
			var proven *provenConnectionFailure
			if got := errors.As(err, &proven); got != tt.wantProven {
				t.Fatalf("error = %v, proven = %v, want %v", err, got, tt.wantProven)
			}
		})
	}
}

func TestMutationRefusedConnectionIsKnownNotSent(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	client := newClient("http://"+address, syntheticToken, &productionDoer{mutationClient: productionMutationHTTPClient()}, func() (string, error) { return "dial-binding", nil }, boundedReadFile)
	session, err := client.Authenticate(context.Background(), testRequirement())
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Execute(context.Background(), session.BindingID, completeRequest(chatwork.TaskMessagesSend))
	var got *fault.Error
	if !errors.As(err, &got) || got.Code != "chatwork_mutation_connection_failed" || got.Kind != fault.KindUnavailable || !got.Retryable {
		t.Fatalf("error = %#v, want retryable known connection failure", err)
	}
}

func TestMutationLostResponseAfterConnectionRemainsUnknown(t *testing.T) {
	var calls atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		_, _ = io.Copy(io.Discard, r.Body)
		conn, _, err := w.(http.Hijacker).Hijack()
		if err != nil {
			t.Error(err)
			return
		}
		_ = conn.Close()
	}))
	defer server.Close()
	client := newClient(server.URL, syntheticToken, &productionDoer{mutationClient: productionMutationHTTPClient()}, func() (string, error) { return "lost-binding", nil }, boundedReadFile)
	session, err := client.Authenticate(context.Background(), testRequirement())
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Execute(context.Background(), session.BindingID, completeRequest(chatwork.TaskMessagesSend))
	var got *fault.Error
	if !errors.As(err, &got) || got.Code != "chatwork_mutation_outcome_unknown" || got.Retryable || calls.Load() != 1 {
		t.Fatalf("error = %#v, requests = %d, want one unknown mutation", err, calls.Load())
	}
}

func TestMutationProxyConnectFailureRemainsUnknown(t *testing.T) {
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodConnect {
			t.Errorf("proxy method = %s, want CONNECT", r.Method)
		}
		http.Error(w, "synthetic proxy rejection", http.StatusForbidden)
	}))
	defer proxy.Close()
	proxyURL, err := url.Parse(proxy.URL)
	if err != nil {
		t.Fatal(err)
	}
	httpClient := productionMutationHTTPClient()
	httpClient.Transport.(*http.Transport).Proxy = http.ProxyURL(proxyURL)
	client := newClient("https://example.test", syntheticToken, &productionDoer{mutationClient: httpClient}, func() (string, error) { return "proxy-binding", nil }, boundedReadFile)
	session, err := client.Authenticate(context.Background(), testRequirement())
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Execute(context.Background(), session.BindingID, completeRequest(chatwork.TaskMessagesSend))
	var got *fault.Error
	if !errors.As(err, &got) || got.Code != "chatwork_mutation_outcome_unknown" || got.Retryable {
		t.Fatalf("error = %#v, want unknown after proxy connection", err)
	}
}

func TestUntrustedDoerCannotClaimConnectionFailure(t *testing.T) {
	doer := &recordingErrorDoer{err: &provenConnectionFailure{}}
	client := newClient("http://example.test", syntheticToken, doer, func() (string, error) { return "untrusted-binding", nil }, boundedReadFile)
	session, err := client.Authenticate(context.Background(), testRequirement())
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Execute(context.Background(), session.BindingID, completeRequest(chatwork.TaskMessagesSend))
	var got *fault.Error
	if !errors.As(err, &got) || got.Code != "chatwork_mutation_outcome_unknown" || got.Retryable {
		t.Fatalf("error = %#v, want unknown for an untrusted doer", err)
	}
}

func TestProductionMutationUsesHTTP1WithHTTP2Server(t *testing.T) {
	protocol := make(chan int, 1)
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		protocol <- r.ProtoMajor
		w.WriteHeader(http.StatusOK)
	}))
	server.EnableHTTP2 = true
	server.StartTLS()
	defer server.Close()
	client := productionMutationHTTPClient()
	client.Transport.(*http.Transport).TLSClientConfig = server.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
	response, err := client.Post(server.URL, "text/plain", nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if got := <-protocol; got != 1 {
		t.Fatalf("mutation used HTTP/%d; want HTTP/1", got)
	}
}
