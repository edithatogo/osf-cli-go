package main

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type publicationTransport func(*http.Request) (*http.Response, error)

func (transport publicationTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return transport(request)
}

func TestFailedLiveRunStillWritesEvidence(t *testing.T) {
	t.Setenv(liveOptIn, "1")
	t.Setenv("ZENODO_TOKEN", "")
	t.Setenv("ZENODO_BASE_URL", defaultBaseURL)
	path := filepath.Join(t.TempDir(), "evidence.md")
	result, err := runAndWriteEvidence(t.Context(), true, path)
	if err == nil || result.Outcome != "failed" || result.ValidationLevel != "not-validated" {
		t.Fatalf("result=%+v error=%v", result, err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), "Run outcome: failed") || !strings.Contains(string(content), "Original draft cleanup: not-created") {
		t.Fatalf("evidence=%s", content)
	}
}

func TestEvidenceWriteFailurePreservesRunError(t *testing.T) {
	t.Setenv(liveOptIn, "")
	_, err := runAndWriteEvidence(t.Context(), true, filepath.Join(t.TempDir(), "absent", "evidence.md"))
	if err == nil || !strings.Contains(err.Error(), liveOptIn) || !strings.Contains(err.Error(), "write Zenodo publication evidence") {
		t.Fatalf("error=%v", err)
	}
}

func TestPublicationFailureRetainsStateWithoutRetryingUnknownPublication(t *testing.T) {
	for _, scenario := range []string{"version-cleanup-failed", "publication-unknown", "completed"} {
		t.Run(scenario, func(t *testing.T) {
			const token = "private-validation-token"
			t.Setenv(liveOptIn, "1")
			t.Setenv("ZENODO_TOKEN", token)
			t.Setenv("ZENODO_BASE_URL", defaultBaseURL)
			originalTransport := http.DefaultTransport
			t.Cleanup(func() { http.DefaultTransport = originalTransport })
			var uploaded []byte
			publishRequests, originalDeletes := 0, 0
			http.DefaultTransport = publicationTransport(func(request *http.Request) (*http.Response, error) {
				if request.URL.Host != "sandbox.zenodo.org" {
					t.Fatalf("unexpected host %s", request.URL.Host)
				}
				if request.Header.Get("Authorization") != "Bearer "+token {
					t.Fatal("missing expected fixture authorization")
				}
				respond := func(status int, body string) (*http.Response, error) {
					return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: request}, nil
				}
				switch request.Method + " " + request.URL.Path {
				case "POST /api/deposit/depositions":
					return respond(201, `{"id":100,"links":{"bucket":"https://sandbox.zenodo.org/api/files/bucket"}}`)
				case "GET /api/deposit/depositions/100/files":
					if uploaded == nil {
						return respond(200, "[]")
					}
					digest := md5.Sum(uploaded) // #nosec G401 -- fixture for Zenodo's MD5 integrity receipt.
					return respond(200, fmt.Sprintf(`[{"id":"file","filename":"validation.txt","filesize":%d,"checksum":"md5:%s","links":{"download":"https://sandbox.zenodo.org/api/files/bucket/validation.txt"}}]`, len(uploaded), hex.EncodeToString(digest[:])))
				case "PUT /api/files/bucket/validation.txt":
					var err error
					uploaded, err = io.ReadAll(request.Body)
					if err != nil {
						t.Fatal(err)
					}
					digest := md5.Sum(uploaded) // #nosec G401 -- fixture for Zenodo's MD5 integrity receipt.
					return respond(200, fmt.Sprintf(`{"id":"file","key":"validation.txt","size":%d,"checksum":"md5:%s"}`, len(uploaded), hex.EncodeToString(digest[:])))
				case "GET /api/deposit/depositions/100":
					return respond(200, `{"id":100,"metadata":{"prereserve_doi":{"doi":"10.5072/zenodo.100"}}}`)
				case "PUT /api/deposit/depositions/100":
					return respond(200, `{"id":100}`)
				case "POST /api/deposit/depositions/100/actions/publish":
					publishRequests++
					if scenario == "publication-unknown" {
						return nil, errors.New("fixture: publication acknowledgement lost")
					}
					return respond(200, `{"id":100,"doi":"10.5072/zenodo.100"}`)
				case "POST /api/deposit/depositions/100/actions/newversion":
					return respond(200, `{"links":{"latest_draft":"https://sandbox.zenodo.org/api/deposit/depositions/101"}}`)
				case "GET /api/deposit/depositions/101":
					return respond(200, `{"id":101}`)
				case "DELETE /api/deposit/depositions/101":
					if scenario == "version-cleanup-failed" {
						return respond(403, `{"private_response":"`+token+`"}`)
					}
					return respond(204, "")
				case "DELETE /api/deposit/depositions/100":
					originalDeletes++
					return respond(204, "")
				default:
					return nil, fmt.Errorf("unexpected fixture request %s %s", request.Method, request.URL.Path)
				}
			})
			path := filepath.Join(t.TempDir(), "evidence.md")
			result, runErr := runAndWriteEvidence(t.Context(), true, path)
			content, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if publishRequests != 1 || originalDeletes != 0 {
				t.Fatalf("publish requests=%d original deletions=%d, error=%v", publishRequests, originalDeletes, runErr)
			}
			if strings.Contains(string(content), token) || strings.Contains(string(content), "private_response") {
				t.Fatal("evidence exposed secret material or a provider response")
			}
			if !strings.Contains(string(content), "Sandbox record or draft ID: 100") {
				t.Fatalf("lost provider identity: %s", content)
			}
			if scenario == "completed" {
				if runErr != nil || result.Outcome != "passed" || result.ValidationLevel != "live-validated" || !result.VersionDiscarded {
					t.Fatalf("result=%+v error=%v", result, runErr)
				}
				return
			}
			if runErr == nil || result.Outcome != "failed" || result.ValidationLevel != "not-validated" || result.VersionDiscarded {
				t.Fatalf("result=%+v error=%v", result, runErr)
			}
			if scenario == "publication-unknown" {
				if result.PublicationState != "unknown" || result.DraftCleanup != "requires-inspection" || !strings.Contains(string(content), "publish:failed") {
					t.Fatalf("ambiguous publication evidence=%s", content)
				}
			} else if result.PublicationState != "published" || result.VersionDraftID != "101" || !strings.Contains(string(content), "discard:failed") {
				t.Fatalf("partial publication evidence=%s", content)
			}
			// Audit serialization includes only action/outcome pairs, never the error message.
			encoded, err := json.Marshal(result.AuditOutcomes)
			if err != nil || strings.Contains(string(encoded), "private_response") {
				t.Fatalf("audit outcomes=%s error=%v", encoded, err)
			}
		})
	}
}

func TestOfflineValidationEvidence(t *testing.T) {
	t.Setenv(liveOptIn, "")
	result, err := run(t.Context(), false)
	if err != nil {
		t.Fatal(err)
	}
	if result.ValidationLevel != "integration-ready" || result.DraftCleanup != "not-created" {
		t.Fatalf("result = %+v", result)
	}
	markdown := result.markdown()
	if !strings.Contains(markdown, "Publication is irreversible") || !strings.Contains(markdown, "user:email excluded") || strings.Contains(markdown, "ZENODO_TOKEN") {
		t.Fatalf("evidence = %s", markdown)
	}
}

func TestLiveValidationFailsClosedWithoutOptIn(t *testing.T) {
	t.Setenv(liveOptIn, "")
	if _, err := run(t.Context(), true); err == nil {
		t.Fatal("live validation returned nil error")
	}
}

func TestValidationMetadataIsPublishable(t *testing.T) {
	metadata := validationMetadata(time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC))
	if metadata.Title == "" || metadata.License != "cc-by-4.0" || len(metadata.Creators) != 1 {
		t.Fatalf("metadata = %+v", metadata)
	}
}
