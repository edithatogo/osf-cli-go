package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type copyTransport func(*http.Request) (*http.Response, error)

func (transport copyTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return transport(request)
}

func TestFailedLiveRunStillWritesEvidence(t *testing.T) {
	t.Setenv(liveOptIn, "1")
	t.Setenv("ZENODO_TOKEN", "")
	t.Setenv("ZENODO_BASE_URL", defaultBaseURL)
	path := filepath.Join(t.TempDir(), "evidence.md")
	result, err := runAndWriteEvidence(t.Context(), true, path)
	if err == nil || result.Outcome != "failed" || result.Level != "not-validated" {
		t.Fatalf("result=%+v error=%v", result, err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), "Run outcome: failed") || !strings.Contains(string(content), "Destination draft: not-created") {
		t.Fatalf("evidence=%s", content)
	}
}

func TestEvidenceWriteFailurePreservesRunError(t *testing.T) {
	t.Setenv(liveOptIn, "")
	_, err := runAndWriteEvidence(t.Context(), true, filepath.Join(t.TempDir(), "absent", "evidence.md"))
	if err == nil || !strings.Contains(err.Error(), liveOptIn) || !strings.Contains(err.Error(), "write cross-provider evidence") {
		t.Fatalf("error=%v", err)
	}
}

func TestPartialCopyFailureRetainsCleanupState(t *testing.T) {
	for _, cleanupFails := range []bool{false, true} {
		t.Run(fmt.Sprintf("cleanup-failed-%t", cleanupFails), func(t *testing.T) {
			const token = "private-validation-token"
			t.Setenv(liveOptIn, "1")
			t.Setenv("ZENODO_TOKEN", token)
			t.Setenv("ZENODO_BASE_URL", defaultBaseURL)
			originalTransport := http.DefaultTransport
			t.Cleanup(func() { http.DefaultTransport = originalTransport })
			deleteRequests := 0
			http.DefaultTransport = copyTransport(func(request *http.Request) (*http.Response, error) {
				if request.URL.Host != "sandbox.zenodo.org" {
					t.Fatalf("unexpected host %s", request.URL.Host)
				}
				respond := func(status int, body string) (*http.Response, error) {
					return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: request}, nil
				}
				switch request.Method + " " + request.URL.Path {
				case "POST /api/deposit/depositions":
					return respond(201, `{"id":200,"links":{"bucket":"https://sandbox.zenodo.org/api/files/bucket"}}`)
				case "PUT /api/deposit/depositions/200":
					return respond(403, `{"private_response":"`+token+`"}`)
				case "DELETE /api/deposit/depositions/200":
					deleteRequests++
					if cleanupFails {
						return respond(403, `{"private_response":"`+token+`"}`)
					}
					return respond(204, "")
				default:
					return nil, fmt.Errorf("unexpected fixture request %s %s", request.Method, request.URL.Path)
				}
			})
			path := filepath.Join(t.TempDir(), "evidence.md")
			result, runErr := runAndWriteEvidence(t.Context(), true, path)
			if runErr == nil || result.Level != "not-validated" || result.Outcome != "failed" || result.ExecutionStatus != "partial" {
				t.Fatalf("result=%+v error=%v", result, runErr)
			}
			if result.DestinationDraft != "200" || result.Published || result.CompensationStatus != "emergency-cleanup" || result.DraftDeleted == cleanupFails || deleteRequests != 1 {
				t.Fatalf("result=%+v deletions=%d", result, deleteRequests)
			}
			content, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(content), token) || strings.Contains(string(content), "private_response") {
				t.Fatal("evidence exposed secret material or a provider response")
			}
			if !strings.Contains(string(content), "Destination draft: 200") || !strings.Contains(string(content), "Execution status: partial") {
				t.Fatalf("lost partial execution evidence: %s", content)
			}
		})
	}
}

func TestOfflineEvidenceIsIntegrationReadyAndUnpublished(t *testing.T) {
	t.Setenv(liveOptIn, "")
	result, err := run(context.Background(), false)
	if err != nil {
		t.Fatal(err)
	}
	if result.Level != "integration-ready" || result.Published || result.IdempotencyKey == "" || result.DeclaredScopes != "deposit:write" {
		t.Fatalf("result = %+v", result)
	}
	markdown := result.markdown()
	if !strings.Contains(markdown, "Published: false") || strings.Contains(markdown, "deposit:actions") {
		t.Fatalf("markdown = %s", markdown)
	}
}

func TestLiveRequiresExplicitOptInBeforeCredentials(t *testing.T) {
	t.Setenv(liveOptIn, "")
	t.Setenv("ZENODO_TOKEN", "")
	_, err := run(context.Background(), true)
	if err == nil || !strings.Contains(err.Error(), liveOptIn) {
		t.Fatalf("error = %v", err)
	}
}
