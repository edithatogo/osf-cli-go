package zenodotransfer

import (
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/edithatogo/osf-cli-go/internal/auth"
)

// The sandbox API delegates file reads to this CERN EOS gateway using short-lived
// signed URLs. Only file downloads may follow it; API and upload traffic retain
// their separate same-origin client. No production gateway is enabled here.
const sandboxDownloadHost = "zenodo-download-test.cern.ch"

func (client *Client) newDownloadClient(original *http.Client) *http.Client {
	configured := *original
	previousRedirect := configured.CheckRedirect
	// These downloads authenticate only their initial API request with a bearer
	// token. A jar could otherwise reattach cookies after CheckRedirect returns.
	configured.Jar = nil
	configured.CheckRedirect = func(request *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return errors.New("stopped after 10 Zenodo download redirects")
		}
		if !client.approveDownloadRedirect(request, via) {
			return ErrCrossOrigin
		}
		if previousRedirect != nil {
			if err := previousRedirect(request, via); err != nil {
				return err
			}
		}
		// A caller's redirect hook may narrow the policy, but cannot expand the
		// destination or reattach credentials to a delegated download request.
		if !client.approveDownloadRedirect(request, via) {
			return ErrCrossOrigin
		}
		external := !client.sameAPI(request.URL)
		for name := range request.Header {
			if strings.EqualFold(name, "Cookie") || strings.EqualFold(name, "Cookie2") ||
				strings.EqualFold(name, "Proxy-Authorization") || strings.EqualFold(name, "Referer") ||
				(external && strings.EqualFold(name, "Authorization")) {
				delete(request.Header, name)
			}
		}
		return nil
	}
	return &configured
}

func (client *Client) approveDownloadRedirect(request *http.Request, via []*http.Request) bool {
	if request.Method != http.MethodGet || (request.Body != nil && request.Body != http.NoBody) || len(via) == 0 || via[0].Method != http.MethodGet || !client.sameAPI(via[0].URL) {
		return false
	}
	target := request.URL
	if target == nil || target.User != nil || target.Fragment != "" || target.Opaque != "" || (request.Host != "" && !strings.EqualFold(request.Host, target.Host)) {
		return false
	}
	if client.sameAPI(target) {
		// Once a download leaves the API, it cannot redirect back and acquire
		// API credentials from the initial request's copied headers.
		for _, previous := range via {
			if !client.sameAPI(previous.URL) {
				return false
			}
		}
		return true
	}
	return client.baseURL.Scheme == "https" &&
		strings.EqualFold(client.baseURL.Host, "sandbox.zenodo.org") && client.baseURL.Path == "/api/" &&
		target.Scheme == "https" && strings.EqualFold(target.Host, sandboxDownloadHost)
}

var transferURLPattern = regexp.MustCompile(`(?i)https?://[^\s"'<>]+`)

func redactTransferText(message, token string) string {
	message = transferURLPattern.ReplaceAllStringFunc(message, func(raw string) string {
		if unsigned, _, ok := strings.Cut(raw, "?"); ok {
			return unsigned + "?[REDACTED]"
		}
		return raw
	})
	return auth.Redact(message, token)
}

type redactedTransferError struct {
	cause   error
	message string
}

func (err redactedTransferError) Error() string { return err.message }
func (err redactedTransferError) Unwrap() error { return err.cause }

func redactTransferError(err error, token string) error {
	if err == nil {
		return nil
	}
	message := redactTransferText(err.Error(), token)
	if message == err.Error() {
		return err
	}
	return redactedTransferError{cause: err, message: message}
}
