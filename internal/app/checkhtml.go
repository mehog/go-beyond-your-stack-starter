package app

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// ErrCheckHTMLRejected means generated HTML broke a sandbox rule; it is never stored.
var ErrCheckHTMLRejected = errors.New("generated knowledge check was rejected")

const checkHTMLMaxBytes = 60 << 10

// CheckCSP is injected into every stored check. With the iframe's
// sandbox="allow-scripts" (no allow-same-origin) it blocks all network access,
// navigation targets and external resources.
const CheckCSP = "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; " +
	"img-src data:; font-src data:; media-src 'none'; connect-src 'none'; form-action 'none'; base-uri 'none'"

// Patterns that are never allowed in generated check HTML (matched case-insensitively).
var checkForbidden = []struct {
	re   *regexp.Regexp
	what string
}{
	{regexp.MustCompile(`https?://`), "absolute URL"},
	{regexp.MustCompile(`(?:^|[^a-z])//[a-z0-9-]+\.[a-z]`), "protocol-relative URL"},
	{regexp.MustCompile(`<script[^>]*\bsrc\s*=`), "external script"},
	{regexp.MustCompile(`<(?:link|iframe|frame|object|embed|base|form|portal)\b`), "forbidden element"},
	{regexp.MustCompile(`<meta[^>]*http-equiv`), "meta http-equiv"},
	{regexp.MustCompile(`@import`), "CSS import"},
	{regexp.MustCompile(`\bfetch\s*\(`), "fetch"},
	{regexp.MustCompile(`xmlhttprequest|websocket|eventsource|sendbeacon|rtcpeerconnection`), "network API"},
	{regexp.MustCompile(`localstorage|sessionstorage|indexeddb|document\.cookie|caches\.`), "storage API"},
	{regexp.MustCompile(`\bimport\s*\(|importscripts|new\s+worker|sharedworker|serviceworker`), "dynamic code loading"},
	{regexp.MustCompile(`(?:^|[^.\w$])top\s*\.|window\.top\b|\bopener\b|window\.open\b`), "top/opener access"},
	{regexp.MustCompile(`(?:^|[^.\w$])(?:parent|top)\s*\[`), "bracket access to parent/top"},
	{regexp.MustCompile(`(?:window|document|self)\s*\.\s*location\b|\blocation\s*\.\s*(?:href|assign|replace)`), "navigation"},
}

// checkBridgeScript is injected before any generated script. It is the only
// channel out of the sandbox: it posts integer scores to the parent page,
// which accepts them only from this iframe.
const checkBridgeScript = `<script>window.gbysReport=function(s,t){s=Math.round(Number(s));t=Math.round(Number(t));` +
	`if(!(t>0)||!(s>=0)||s>t)return;parent.postMessage({type:"gbys-check-result",score:s,total:t},"*");};</script>`

var (
	cssURLRe     = regexp.MustCompile(`\burl\s*\(\s*['"]?\s*([^'")\s]*)`)
	parentPropRe = regexp.MustCompile(`(?:^|[^.\w$]|window\.)parent\s*\.\s*([a-z_$][a-z0-9_$]*)`)
	doctypeRe    = regexp.MustCompile(`(?i)^<!doctype\s+html\s*>`)
	headOpenRe   = regexp.MustCompile(`(?i)<head(?:\s[^>]*)?>`)
	htmlOpenRe   = regexp.MustCompile(`(?i)<html(?:\s[^>]*)?>`)
	codeFenceRe  = regexp.MustCompile("(?s)^```(?:html)?\\s*(.*?)\\s*```$")
)

// SanitizeCheckHTML validates model-generated check HTML and injects the CSP.
// It rejects instead of trying to repair: the sandboxed iframe and CSP are the
// security boundary, and this is defence in depth plus a quality gate.
func SanitizeCheckHTML(raw string) (string, error) {
	html := strings.TrimSpace(raw)
	if m := codeFenceRe.FindStringSubmatch(html); m != nil {
		html = strings.TrimSpace(m[1])
	}
	reject := func(why string) (string, error) {
		return "", fmt.Errorf("%w: %s", ErrCheckHTMLRejected, why)
	}
	if html == "" {
		return reject("empty")
	}
	if len(html) > checkHTMLMaxBytes {
		return reject(fmt.Sprintf("too large (%d bytes)", len(html)))
	}
	if !doctypeRe.MatchString(html) {
		return reject("missing <!DOCTYPE html>")
	}
	lower := strings.ToLower(html)
	for _, f := range checkForbidden {
		if loc := f.re.FindStringIndex(lower); loc != nil {
			return reject(f.what)
		}
	}
	for _, m := range cssURLRe.FindAllStringSubmatch(lower, -1) {
		if !strings.HasPrefix(m[1], "data:") {
			return reject("CSS url() that is not a data: URI")
		}
	}
	for _, m := range parentPropRe.FindAllStringSubmatch(lower, -1) {
		if m[1] != "postmessage" {
			return reject("parent access other than postMessage")
		}
	}
	if !strings.Contains(lower, "gbysreport(") {
		return reject("never calls gbysReport(score, total)")
	}
	if !strings.Contains(lower, "<script") {
		return reject("no script")
	}
	meta := `<meta http-equiv="Content-Security-Policy" content="` + CheckCSP + `">` + checkBridgeScript
	if loc := headOpenRe.FindStringIndex(html); loc != nil {
		return html[:loc[1]] + meta + html[loc[1]:], nil
	}
	if loc := htmlOpenRe.FindStringIndex(html); loc != nil {
		return html[:loc[1]] + "<head>" + meta + "</head>" + html[loc[1]:], nil
	}
	return reject("missing <html> or <head>")
}
