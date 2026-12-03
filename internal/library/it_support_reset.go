package library

var itSupportPasswordReset = Template{
	Key:                "it_support_reset",
	Category:           "IT Support",
	Name:               "IT-Support: Passwort-Reset",
	Description:        "Angebliche IT-Support-Aufforderung, das Passwort wegen eines Sicherheitsvorfalls zurückzusetzen. Klassischer Credential-Harvesting-Pretext mit hoher Dringlichkeit.",
	Difficulty:         "medium",
	Subject:            "Wichtig: Ihr Passwort muss zurückgesetzt werden",
	EnvelopeSenderHint: "Anzeigename wie \"IT-Support\" oder \"IT-Sicherheit\"; Absenderadresse an die Zieldomain anpassen, z. B. it-support@<zieldomain>",
	EmailText: `Guten Tag {{.FirstName}},

im Rahmen einer routinemäßigen Sicherheitsüberprüfung haben wir ungewöhnliche Anmeldeaktivitäten auf Ihrem Konto festgestellt.

Um Ihr Konto zu schützen, setzen Sie Ihr Passwort bitte innerhalb der nächsten 24 Stunden über folgenden Link zurück:

{{.URL}}

Sollten Sie dies nicht innerhalb der Frist tun, wird Ihr Konto aus Sicherheitsgründen vorübergehend gesperrt.

IT-Support`,
	EmailHTML: `<!DOCTYPE html>
<html>
<body style="font-family: Arial, sans-serif; color: #222; max-width: 600px; margin: 0 auto;">
  <p>Guten Tag {{.FirstName}},</p>
  <p>im Rahmen einer routinemäßigen Sicherheitsüberprüfung haben wir <strong>ungewöhnliche Anmeldeaktivitäten</strong> auf Ihrem Konto festgestellt.</p>
  <p>Um Ihr Konto zu schützen, setzen Sie Ihr Passwort bitte innerhalb der nächsten 24 Stunden zurück:</p>
  <p style="text-align: center; margin: 32px 0;">
    <a href="{{.URL}}" style="background: #c0392b; color: #fff; padding: 12px 28px; text-decoration: none; border-radius: 4px; font-weight: bold;">
      Passwort jetzt zurücksetzen
    </a>
  </p>
  <p style="color: #c0392b; font-weight: bold;">Sollten Sie dies nicht innerhalb der Frist tun, wird Ihr Konto aus Sicherheitsgründen vorübergehend gesperrt.</p>
  <p>IT-Support</p>
  {{.Tracker}}
</body>
</html>`,
	HasLandingPage:     true,
	CaptureCredentials: true,
	CapturePasswords:   true,
	LandingPageHTML: `<!DOCTYPE html>
<html lang="de">
<head>
  <meta charset="utf-8">
  <title>Passwort zurücksetzen</title>
  <style>
    body { font-family: Arial, sans-serif; background: #f4f4f4; display: flex; align-items: center; justify-content: center; height: 100vh; margin: 0; }
    .box { background: #fff; padding: 40px; border-radius: 8px; box-shadow: 0 2px 8px rgba(0,0,0,0.1); width: 340px; }
    .box h1 { font-size: 20px; color: #c0392b; margin-bottom: 4px; }
    .box p.sub { color: #666; font-size: 13px; margin-top: 0; margin-bottom: 24px; }
    input { width: 100%; padding: 10px; margin-bottom: 14px; border: 1px solid #ccc; border-radius: 4px; box-sizing: border-box; }
    button { width: 100%; padding: 10px; background: #c0392b; color: #fff; border: none; border-radius: 4px; font-weight: bold; cursor: pointer; }
  </style>
</head>
<body>
  <div class="box">
    <h1>Konto-Sicherheit</h1>
    <p class="sub">Bitte bestätigen Sie Ihre aktuellen Zugangsdaten, um fortzufahren.</p>
    <form method="post">
      <input type="text" name="username" placeholder="Benutzername / E-Mail" required>
      <input type="password" name="password" placeholder="Aktuelles Passwort" required>
      <button type="submit">Bestätigen und fortfahren</button>
    </form>
  </div>
</body>
</html>`,
	RedirectURL: "",
	FollowUpEmailHTML: `<!DOCTYPE html>
<html>
<body style="font-family: Arial, sans-serif; color: #222; max-width: 600px; margin: 0 auto;">
  <p>Guten Tag {{.FirstName}},</p>
  <p>die E-Mail "Wichtig: Ihr Passwort muss zurückgesetzt werden" war Teil einer internen Sicherheitsübung. Es wurden keine echten Zugangsdaten gespeichert oder weitergegeben.</p>
  <p>Dieser Pretext gehört zu den häufigsten Phishing-Mustern überhaupt. Bitte beachten Sie die unten genannten Erkennungsmerkmale.</p>
  <p>Vielen Dank für Ihre Mitwirkung an unserem Sicherheitstraining.</p>
</body>
</html>`,
	AwarenessTitle: "Diese Passwort-Reset-E-Mail war eine Sicherheitsübung",
	AwarenessRedFlags: []string{
		"Künstlicher Zeitdruck (\"innerhalb von 24 Stunden\") mit Drohung einer Kontosperrung – ein typisches Manipulationsmuster.",
		"Die IT-Abteilung fordert in der Regel nicht per E-Mail-Link zur erneuten Eingabe des aktuellen Passworts auf.",
		"Der Link führt nicht auf die offizielle, intern bekannte Login-/Self-Service-Seite.",
		"Unspezifische Angabe \"ungewöhnliche Anmeldeaktivitäten\" ohne konkrete, überprüfbare Details (Gerät, Standort, Zeitpunkt).",
	},
	OSINTTips: []string{
		"Internen Namen des IT-Self-Service-Portals oder Ticket-Systems recherchieren (Intranet-Screenshots, Stellenanzeigen, Mitarbeiter-Reviews auf Jobportalen).",
		"Üblichen Sprachstil interner IT-Kommunikation übernehmen, falls aus Leaks/öffentlichen Quellen bekannt (z. B. Signatur-Formate).",
		"Zielgruppe auf neue oder weniger erfahrene Mitarbeitende eingrenzen, falls das Ziel der Übung die Einarbeitungsphase betrifft.",
	},
	PretextNotes: "Sehr hohe Erfolgsquote bei unspezifischer Dringlichkeit + Angst vor Kontoverlust. Eignet sich gut als Baseline-Test, da der Pretext in nahezu jeder Branche funktioniert.",
}
