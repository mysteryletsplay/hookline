package library

import (
	"fmt"
	"html"
	"strings"
)

// RenderAwarenessHTML builds the "you were phished" page shown to a target
// after they click/submit on a landing page with the awareness module
// enabled (see Page.AwarenessEnabled / Page.AwarenessHTML and the phishing
// controller), from this entry's AwarenessTitle and AwarenessRedFlags.
//
// The result is itself a HookLine template: it contains {{.FirstName}} and
// is rendered through models.ExecuteTemplate at serve time, exactly like
// Page.HTML, with the same PhishingTemplateContext variables available.
// LibraryImport (internal/controllers/api/library.go) copies this output
// into a real Page's AwarenessHTML, where it's then plain, editable HTML -
// this function only decides what that starting point looks like.
//
// The optional self-check quiz below is pure client-side JavaScript with
// no network calls: it asks which red flags the target noticed and gives
// immediate feedback, so it introduces no new tracking mechanism beyond
// what the landing page already has.
func (t Template) RenderAwarenessHTML() string {
	var flagItems, quizItems strings.Builder
	for i, flag := range t.AwarenessRedFlags {
		escaped := html.EscapeString(flag)
		fmt.Fprintf(&flagItems, "        <li>%s</li>\n", escaped)
		fmt.Fprintf(&quizItems, "        <label class=\"quiz-item\"><input type=\"checkbox\" data-flag=\"%d\"> %s</label>\n", i, escaped)
	}
	return fmt.Sprintf(awarenessPageTemplate, html.EscapeString(t.AwarenessTitle), flagItems.String(), quizItems.String(), len(t.AwarenessRedFlags))
}

const awarenessPageTemplate = `<!DOCTYPE html>
<html lang="de">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>%[1]s</title>
  <style>
    body { font-family: Arial, sans-serif; background: #f4f4f4; color: #222; margin: 0; padding: 24px; }
    .box { max-width: 640px; margin: 0 auto; background: #fff; border-radius: 8px; box-shadow: 0 2px 8px rgba(0,0,0,0.1); padding: 32px 40px; }
    .banner { background: #fff3cd; border: 1px solid #ffe69c; border-radius: 6px; padding: 12px 16px; font-weight: bold; color: #664d03; margin-bottom: 24px; }
    h1 { font-size: 22px; color: #1a1a1a; margin-top: 0; }
    .red-flags { padding-left: 20px; line-height: 1.6; }
    .quiz { margin-top: 32px; padding-top: 24px; border-top: 1px solid #e5e5e5; }
    .quiz-item { display: block; margin-bottom: 10px; line-height: 1.4; }
    .quiz button { margin-top: 12px; padding: 10px 20px; background: #1a5f3c; color: #fff; border: none; border-radius: 4px; font-weight: bold; cursor: pointer; }
    #quiz-result { margin-top: 16px; padding: 12px 16px; border-radius: 6px; display: none; }
  </style>
</head>
<body>
  <div class="box">
    <div class="banner">⚠️ Dies war eine simulierte Phishing-Übung Ihres Unternehmens. Es wurden keine echten Daten gespeichert oder weitergegeben.</div>
    <h1>%[1]s</h1>
    <p>{{if .FirstName}}Hallo {{.FirstName}},{{else}}Hallo,{{end}} Sie haben gerade mit einer simulierten Phishing-E-Mail interagiert. Im echten Ernstfall hätten Angreifer dadurch Zugriff auf Ihre Daten oder Ihr Konto erhalten können.</p>
    <p>Diese Merkmale hätten die E-Mail als Phishing-Versuch erkennbar gemacht:</p>
    <ul class="red-flags">
%[2]s    </ul>

    <div class="quiz">
      <h2>Kurzer Selbsttest (optional)</h2>
      <p>Welche dieser Warnzeichen haben Sie bemerkt, bevor Sie geklickt haben?</p>
      <form id="awareness-quiz-form">
%[3]s      </form>
      <button type="button" onclick="showAwarenessQuizResult()">Auswertung anzeigen</button>
      <p id="quiz-result"></p>
    </div>
  </div>
  <script>
    function showAwarenessQuizResult() {
      var total = %[4]d;
      var checked = document.querySelectorAll('#awareness-quiz-form input[type="checkbox"]:checked').length;
      var result = document.getElementById('quiz-result');
      result.style.display = 'block';
      if (total === 0) {
        result.style.backgroundColor = '#e2e3e5';
        result.textContent = 'Für diese Übung sind keine Warnzeichen hinterlegt.';
        return;
      }
      if (checked === total) {
        result.style.backgroundColor = '#d1e7dd';
        result.textContent = 'Sehr gut! Sie haben alle ' + total + ' Warnzeichen erkannt.';
      } else if (checked > 0) {
        result.style.backgroundColor = '#fff3cd';
        result.textContent = 'Sie haben ' + checked + ' von ' + total + ' Warnzeichen erkannt. Schauen Sie sich die Liste oben noch einmal an.';
      } else {
        result.style.backgroundColor = '#f8d7da';
        result.textContent = 'Sie haben keines der ' + total + ' Warnzeichen angekreuzt. Schauen Sie sich die Liste oben in Ruhe an.';
      }
    }
  </script>
</body>
</html>`
