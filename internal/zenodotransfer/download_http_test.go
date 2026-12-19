package zenodotransfer

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/edithatogo/osf-cli-go/internal/download"
)

const (
	fixtureDownloadAPI = "https://sandbox.zenodo.org/api/files/fixture/data"
	// The final query component deliberately has no key=value form, matching
	// the gateway's signed-token URL shape without containing a real token.
	fixtureDownloadURL = "https://zenodo-download-test.cern.ch/fixture/data?download=1&fixture-signed-bare-token"
)

type downloadTransport func(*http.Request) (*http.Response, error)

func (transport downloadTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return transport(request)
}

func downloadResponse(request *http.Request, status int, body string, headers http.Header) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: headers, Request: request}
}

func TestSandboxDownloadDelegationKeepsRangeAndRemovesCredentials(t *testing.T) {
	t.Parallel()
	const token = "fixture-bearer-token"
	const content = "bounded synthetic download bytes"
	digest := md5.Sum([]byte(content)) // #nosec G401 -- Zenodo supplies MD5 integrity receipts.
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	jar.SetCookies(mustURL(t, fixtureDownloadAPI), []*http.Cookie{{Name: "api-session", Value: "fixture-cookie"}})
	jar.SetCookies(mustURL(t, fixtureDownloadURL), []*http.Cookie{{Name: "gateway-session", Value: "fixture-cookie"}})
	apiRequests, gatewayRequests, rangeRequests := 0, 0, 0
	transport := downloadTransport(func(request *http.Request) (*http.Response, error) {
		if request.Method != http.MethodGet || request.Body != nil {
			t.Fatal("download was not a bodyless GET")
		}
		if request.URL.Host == "sandbox.zenodo.org" {
			apiRequests++
			if request.Header.Get("Authorization") != "Bearer "+token {
				t.Fatal("initial API request lost its bearer credential")
			}
			return downloadResponse(request, http.StatusTemporaryRedirect, "", http.Header{"Location": {fixtureDownloadURL}}), nil
		}
		if request.URL.Host != sandboxDownloadHost {
			t.Fatal("unexpected download origin")
		}
		gatewayRequests++
		for _, name := range []string{"Authorization", "Proxy-Authorization", "Cookie", "Cookie2", "Referer"} {
			for key := range request.Header {
				if strings.EqualFold(key, name) {
					t.Errorf("gateway received %s", name)
				}
			}
		}
		if request.URL.RawQuery != "download=1&fixture-signed-bare-token" {
			t.Fatal("signed request query was changed before transmission")
		}
		if value := request.Header.Get("Range"); value != "" {
			rangeRequests++
			offset, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(value, "bytes="), "-"))
			if err != nil || offset != 7 {
				t.Fatalf("invalid range %q", value)
			}
			return downloadResponse(request, http.StatusPartialContent, content[offset:], http.Header{
				"Content-Range": {fmt.Sprintf("bytes %d-%d/%d", offset, len(content)-1, len(content))},
			}), nil
		}
		return downloadResponse(request, http.StatusOK, content, make(http.Header)), nil
	})
	original := &http.Client{Transport: transport, Jar: jar, CheckRedirect: func(request *http.Request, _ []*http.Request) error {
		// Even an existing callback cannot reattach authentication or a signed
		// referrer to a delegated gateway request.
		request.Header.Set("Authorization", "Bearer "+token)
		request.Header.Set("Proxy-Authorization", "fixture-proxy")
		request.Header.Set("Cookie", "callback-session=fixture-cookie")
		request.Header.Set("Cookie2", "callback-session=fixture-cookie")
		request.Header.Set("Referer", fixtureDownloadURL)
		request.Header["aUtHoRiZaTiOn"] = []string{"Bearer " + token}
		request.Header["proxy-authorization"] = []string{"fixture-proxy"}
		request.Header["cookie"] = []string{"callback-session=fixture-cookie"}
		request.Header["cOoKiE2"] = []string{"callback-session=fixture-cookie"}
		request.Header["referer"] = []string{fixtureDownloadURL}
		return nil
	}}
	client, err := New(defaultSandboxBaseURL, token, WithHTTPClient(original), WithRetryPolicy(0, 0))
	if err != nil {
		t.Fatal(err)
	}
	if original.Jar != jar || client.httpClient.Jar != jar || client.downloadClient.Jar != nil {
		t.Fatal("download cookie policy changed the separate API client")
	}
	remote := RemoteFile{ID: "fixture", Name: "data", Size: int64(len(content)), Checksum: "md5:" + hex.EncodeToString(digest[:]), DownloadURL: fixtureDownloadAPI}
	directory := t.TempDir()
	result, err := client.DownloadFile(t.Context(), remote, filepath.Join(directory, "whole"), download.ConflictFail)
	if err != nil || !result.Completed {
		t.Fatalf("download=%+v error=%v", result, err)
	}
	result, err = client.ValidateResumableDownload(t.Context(), remote, filepath.Join(directory, "resumed"), 7)
	if err != nil || !result.Completed || !result.Resumed {
		t.Fatalf("resume=%+v error=%v", result, err)
	}
	actual, err := os.ReadFile(filepath.Join(directory, "resumed"))
	if err != nil || string(actual) != content || apiRequests != 3 || gatewayRequests != 3 || rangeRequests != 1 {
		t.Fatalf("download counts API=%d gateway=%d range=%d, data=%q, error=%v", apiRequests, gatewayRequests, rangeRequests, actual, err)
	}
}

func TestSandboxDownloadRejectsUnapprovedRedirects(t *testing.T) {
	t.Parallel()
	for name, destination := range map[string]string{
		"other-host":      "https://example.invalid/fixture/data",
		"host-suffix":     "https://zenodo-download-test.cern.ch.example.invalid/fixture/data",
		"production-host": "https://zenodo-download.cern.ch/fixture/data",
		"cleartext":       "http://zenodo-download-test.cern.ch/fixture/data",
		"alternate-port":  "https://zenodo-download-test.cern.ch:443/fixture/data",
		"userinfo":        "https://fixture-user@zenodo-download-test.cern.ch/fixture/data",
		"fragment":        "https://zenodo-download-test.cern.ch/fixture/data#fragment",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			requests := 0
			transport := downloadTransport(func(request *http.Request) (*http.Response, error) {
				requests++
				if requests > 1 {
					t.Fatal("rejected redirect was requested")
				}
				return downloadResponse(request, http.StatusTemporaryRedirect, "", http.Header{"Location": {destination}}), nil
			})
			client, err := New(defaultSandboxBaseURL, "fixture-bearer", WithHTTPClient(&http.Client{Transport: transport}), WithRetryPolicy(0, 0))
			if err != nil {
				t.Fatal(err)
			}
			_, err = client.openDownload(t.Context(), mustURL(t, fixtureDownloadAPI), 0)
			if !errors.Is(err, ErrCrossOrigin) || requests != 1 {
				t.Fatalf("requests=%d error=%v", requests, err)
			}
		})
	}
}

func TestDownloadGatewayDoesNotExpandAPIOrUploadOrigins(t *testing.T) {
	t.Parallel()
	for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			t.Parallel()
			requests := 0
			client, err := New(defaultSandboxBaseURL, "fixture-bearer", WithRetryPolicy(0, 0), WithHTTPClient(&http.Client{Transport: downloadTransport(func(request *http.Request) (*http.Response, error) {
				requests++
				if requests > 1 {
					t.Fatal("API operation reached download gateway")
				}
				return downloadResponse(request, http.StatusTemporaryRedirect, "", http.Header{"Location": {fixtureDownloadURL}}), nil
			})}))
			if err != nil {
				t.Fatal(err)
			}
			_, _, err = client.do(t.Context(), method, mustURL(t, defaultSandboxBaseURL+"deposit/depositions"), nil, 0, false)
			if !errors.Is(err, ErrCrossOrigin) || requests != 1 {
				t.Fatalf("requests=%d error=%v", requests, err)
			}
			assertQueryRedacted(t, err)
			if _, err := client.approveLink(fixtureDownloadURL); !errors.Is(err, ErrCrossOrigin) {
				t.Fatalf("API link accepted gateway: %v", err)
			}
			if _, err := client.openDownload(t.Context(), mustURL(t, fixtureDownloadURL), 0); !errors.Is(err, ErrCrossOrigin) || requests != 1 {
				t.Fatalf("direct gateway link accepted: requests=%d error=%v", requests, err)
			}
		})
	}
}

func TestDownloadGatewayCannotRedirectBackToAPI(t *testing.T) {
	t.Parallel()
	requests := 0
	client, err := New(defaultSandboxBaseURL, "fixture-bearer", WithRetryPolicy(0, 0), WithHTTPClient(&http.Client{Transport: downloadTransport(func(request *http.Request) (*http.Response, error) {
		requests++
		if requests > 2 {
			t.Fatal("gateway redirected back to the authenticated API")
		}
		location := fixtureDownloadURL
		if request.URL.Host == sandboxDownloadHost {
			location = fixtureDownloadAPI
		}
		return downloadResponse(request, http.StatusTemporaryRedirect, "", http.Header{"Location": {location}}), nil
	})}))
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.openDownload(t.Context(), mustURL(t, fixtureDownloadAPI), 0)
	if !errors.Is(err, ErrCrossOrigin) || requests != 2 {
		t.Fatalf("requests=%d error=%v", requests, err)
	}
}

func TestDownloadRedirectHonorsCallbacksAndCaps(t *testing.T) {
	t.Parallel()
	callbackErr := errors.New("fixture callback rejected redirect")
	for _, scenario := range []string{"callback-rejects", "callback-expands-host", "callback-changes-method", "redirect-limit"} {
		t.Run(scenario, func(t *testing.T) {
			t.Parallel()
			requests, callbacks := 0, 0
			httpClient := &http.Client{
				Transport: downloadTransport(func(request *http.Request) (*http.Response, error) {
					requests++
					return downloadResponse(request, http.StatusTemporaryRedirect, "", http.Header{"Location": {fixtureDownloadURL}}), nil
				}),
				CheckRedirect: func(request *http.Request, _ []*http.Request) error {
					callbacks++
					switch scenario {
					case "callback-rejects":
						return callbackErr
					case "callback-expands-host":
						request.URL.Host = "example.invalid"
					case "callback-changes-method":
						request.Method = http.MethodPost
					}
					return nil
				},
			}
			client, err := New(defaultSandboxBaseURL, "fixture-bearer", WithHTTPClient(httpClient), WithRetryPolicy(0, 0))
			if err != nil {
				t.Fatal(err)
			}
			_, err = client.openDownload(t.Context(), mustURL(t, fixtureDownloadAPI), 0)
			if err == nil {
				t.Fatal("redirect policy unexpectedly succeeded")
			}
			if scenario == "redirect-limit" {
				if requests != 10 || callbacks != 9 || !strings.Contains(err.Error(), "stopped after 10") {
					t.Fatalf("requests=%d callbacks=%d error=%v", requests, callbacks, err)
				}
			} else if requests != 1 || callbacks != 1 {
				t.Fatalf("requests=%d callbacks=%d", requests, callbacks)
			}
			if scenario == "callback-rejects" && !errors.Is(err, callbackErr) {
				t.Fatalf("callback error identity lost: %v", err)
			}
			if strings.HasPrefix(scenario, "callback-") && scenario != "callback-rejects" && !errors.Is(err, ErrCrossOrigin) {
				t.Fatalf("callback expanded redirect policy: %v", err)
			}
			assertQueryRedacted(t, err)
		})
	}
}

func TestSignedDownloadQueriesAreRedactedFromTransportAndAPIErrors(t *testing.T) {
	t.Parallel()
	transportErr := errors.New("fixture transport failed")
	client, err := New(defaultSandboxBaseURL, "fixture-bearer", WithRetryPolicy(0, 0), WithHTTPClient(&http.Client{Transport: downloadTransport(func(request *http.Request) (*http.Response, error) {
		if request.URL.Host == "sandbox.zenodo.org" {
			return downloadResponse(request, http.StatusTemporaryRedirect, "", http.Header{"Location": {fixtureDownloadURL}}), nil
		}
		return nil, fmt.Errorf("%w at %s", transportErr, request.URL)
	})}))
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.openDownload(t.Context(), mustURL(t, fixtureDownloadAPI), 0)
	if !errors.Is(err, transportErr) {
		t.Fatalf("transport cause lost: %v", err)
	}
	assertQueryRedacted(t, err)
	request, err := http.NewRequest(http.MethodGet, fixtureDownloadAPI, nil)
	if err != nil {
		t.Fatal(err)
	}
	err = client.responseError(request, &http.Response{StatusCode: http.StatusForbidden}, []byte(fmt.Sprintf(`{"message":"download failed at %s"}`, fixtureDownloadURL)))
	assertQueryRedacted(t, err)
	var apiError *APIError
	if !errors.As(err, &apiError) || apiError.StatusCode != http.StatusForbidden {
		t.Fatalf("API error details lost: %v", err)
	}
}

func TestGatewayExceptionIsSandboxSpecific(t *testing.T) {
	t.Parallel()
	for _, base := range []string{productionBaseURL, "http://localhost/api/", "https://sandbox.zenodo.org:443/api/"} {
		t.Run(base, func(t *testing.T) {
			t.Parallel()
			requests := 0
			client, err := New(base, "fixture-bearer", WithProductionWrites(), WithRetryPolicy(0, 0), WithHTTPClient(&http.Client{Transport: downloadTransport(func(request *http.Request) (*http.Response, error) {
				requests++
				return downloadResponse(request, http.StatusTemporaryRedirect, "", http.Header{"Location": {fixtureDownloadURL}}), nil
			})}))
			if err != nil {
				t.Fatal(err)
			}
			_, err = client.openDownload(t.Context(), mustURL(t, base+"files/fixture/data"), 0)
			if !errors.Is(err, ErrCrossOrigin) || requests != 1 {
				t.Fatalf("requests=%d error=%v", requests, err)
			}
		})
	}
}

func assertQueryRedacted(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("expected an error")
	}
	message := err.Error()
	if strings.Contains(message, "fixture-signed-bare-token") || strings.Contains(message, "download=1") {
		t.Fatal("signed query leaked into an error")
	}
	// The error still identifies the affected endpoint without exposing its query.
	if !strings.Contains(message, "?[REDACTED]") {
		t.Fatalf("expected redacted query marker, got %q", message)
	}
}
