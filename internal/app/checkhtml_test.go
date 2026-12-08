package app

import (
	"errors"
	"strings"
	"testing"
)

const goodCheck = `<!DOCTYPE html><html><head><title>Q</title><style>body{margin:0;padding-top:4px;background:url("data:image/png;base64,AA")}</style></head>
<body><button id="b">Done</button><script>
// count answers
const r = document.body.getBoundingClientRect().top;
document.getElementById('b').onclick = () => { gbysReport(3, 5); };
</script></body></html>`

func TestSanitizeCheckHTMLAcceptsAndInjectsCSP(t *testing.T) {
	out, err := SanitizeCheckHTML("```html\n" + goodCheck + "\n```")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `<head><meta http-equiv="Content-Security-Policy" content="`+CheckCSP+`">`+checkBridgeScript) {
		t.Fatalf("CSP not injected first in head: %.200s", out)
	}
	noHead := strings.Replace(strings.Replace(goodCheck, "<head><title>Q</title>", "", 1), "</head>", "", 1)
	out, err = SanitizeCheckHTML(noHead)
	if err != nil || !strings.Contains(out, "<html><head><meta http-equiv=\"Content-Security-Policy\"") {
		t.Fatalf("expected head added: %v", err)
	}
}

func TestSanitizeCheckHTMLRejects(t *testing.T) {
	cases := map[string]string{
		"no doctype":    strings.TrimPrefix(goodCheck, "<!DOCTYPE html>"),
		"external url":  strings.Replace(goodCheck, "<button", `<img src="https://x.test/a.png"><button`, 1),
		"proto rel":     strings.Replace(goodCheck, "<button", `<img src="//evil.test/a.png"><button`, 1),
		"script src":    strings.Replace(goodCheck, "<button", `<script src="a.js"></script><button`, 1),
		"link":          strings.Replace(goodCheck, "<title>", `<link rel="stylesheet" href="a.css"><title>`, 1),
		"fetch":         strings.Replace(goodCheck, "// count", "fetch('/api/v1/dashboard'); //", 1),
		"xhr":           strings.Replace(goodCheck, "// count", "new XMLHttpRequest(); //", 1),
		"cookie":        strings.Replace(goodCheck, "// count", "const c = document.cookie; //", 1),
		"storage":       strings.Replace(goodCheck, "// count", "localStorage.x = 1; //", 1),
		"top":           strings.Replace(goodCheck, "// count", "top.location = 'x'; //", 1),
		"parent prop":   strings.Replace(goodCheck, "// count", "parent.document.body; //", 1),
		"parent []":     strings.Replace(goodCheck, "// count", "parent['document']; //", 1),
		"navigation":    strings.Replace(goodCheck, "// count", "window.location = 'x'; //", 1),
		"css url":       strings.Replace(goodCheck, `url("data:image/png;base64,AA")`, `url(/x.png)`, 1),
		"import":        strings.Replace(goodCheck, "// count", "import('x'); //", 1),
		"form":          strings.Replace(goodCheck, "<button", "<form></form><button", 1),
		"no result":     strings.Replace(goodCheck, "gbysReport(3, 5)", "done()", 1),
		"too large":     strings.Replace(goodCheck, "// count", "// "+strings.Repeat("a", checkHTMLMaxBytes), 1),
		"empty":         "",
		"meta refresh":  strings.Replace(goodCheck, "<title>", `<meta http-equiv="refresh" content="0"><title>`, 1),
		"window.open":   strings.Replace(goodCheck, "// count", "window.open('x'); //", 1),
		"websocket":     strings.Replace(goodCheck, "// count", "new WebSocket('ws:x'); //", 1),
		"opener":        strings.Replace(goodCheck, "// count", "opener.x; //", 1),
		"iframe nested": strings.Replace(goodCheck, "<button", "<iframe></iframe><button", 1),
	}
	for name, html := range cases {
		if _, err := SanitizeCheckHTML(html); !errors.Is(err, ErrCheckHTMLRejected) {
			t.Errorf("%s: expected rejection, got %v", name, err)
		}
	}
}
