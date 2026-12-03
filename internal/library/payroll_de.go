package library

var payrollDE = Template{
	Key:                "payroll_de",
	Category:           "Payroll / HR",
	Name:               "Gehaltsabrechnung (DE)",
	Description:        "Deutschsprachige Benachrichtigung über eine angeblich neue Gehaltsabrechnung, mit Link zu einer nachgebauten HR-Portal-Anmeldeseite. Prüft, ob Mitarbeitende auf vermeintliche Gehalts-/HR-Mitteilungen klicken, ohne Absender oder Link zu verifizieren.",
	Difficulty:         "medium",
	Subject:            "Ihre Gehaltsabrechnung für den aktuellen Zeitraum ist verfügbar",
	EnvelopeSenderHint: "Anzeigename wie \"HR-Service\" oder \"Personalabteilung\"; Absenderadresse an die Zieldomain anpassen, z. B. hr-service@<zieldomain>",
	EmailText: `Guten Tag {{.FirstName}},

Ihre aktuelle Gehaltsabrechnung wurde soeben im HR-Portal bereitgestellt.

Bitte rufen Sie das Dokument zeitnah ab, da der Zugriffslink aus Sicherheitsgründen nur begrenzt gültig ist:

{{.URL}}

Mit freundlichen Grüßen
Ihre Personalabteilung`,
	EmailHTML: `<!DOCTYPE html>
<html>
<body style="font-family: Arial, sans-serif; color: #222; max-width: 600px; margin: 0 auto;">
  <p>Guten Tag {{.FirstName}},</p>
  <p>Ihre aktuelle Gehaltsabrechnung wurde soeben im HR-Portal bereitgestellt.</p>
  <p>Bitte rufen Sie das Dokument zeitnah ab, da der Zugriffslink aus Sicherheitsgründen nur begrenzt gültig ist.</p>
  <p style="text-align: center; margin: 32px 0;">
    <a href="{{.URL}}" style="background: #1a5f3c; color: #fff; padding: 12px 28px; text-decoration: none; border-radius: 4px; font-weight: bold;">
      Gehaltsabrechnung ansehen
    </a>
  </p>
  <p>Mit freundlichen Grüßen<br>Ihre Personalabteilung</p>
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
  <title>HR-Portal – Anmeldung</title>
  <style>
    body { font-family: Arial, sans-serif; background: #f4f4f4; display: flex; align-items: center; justify-content: center; height: 100vh; margin: 0; }
    .box { background: #fff; padding: 40px; border-radius: 8px; box-shadow: 0 2px 8px rgba(0,0,0,0.1); width: 340px; }
    .box h1 { font-size: 20px; color: #1a5f3c; margin-bottom: 4px; }
    .box p.sub { color: #666; font-size: 13px; margin-top: 0; margin-bottom: 24px; }
    input { width: 100%; padding: 10px; margin-bottom: 14px; border: 1px solid #ccc; border-radius: 4px; box-sizing: border-box; }
    button { width: 100%; padding: 10px; background: #1a5f3c; color: #fff; border: none; border-radius: 4px; font-weight: bold; cursor: pointer; }
  </style>
</head>
<body>
  <div class="box">
    <h1>HR-Portal</h1>
    <p class="sub">Bitte melden Sie sich an, um Ihre Gehaltsabrechnung einzusehen.</p>
    <form method="post">
      <input type="text" name="username" placeholder="Benutzername / E-Mail" required>
      <input type="password" name="password" placeholder="Passwort" required>
      <button type="submit">Anmelden</button>
    </form>
  </div>
</body>
</html>`,
	RedirectURL: "",
	FollowUpEmailHTML: `<!DOCTYPE html>
<html>
<body style="font-family: Arial, sans-serif; color: #222; max-width: 600px; margin: 0 auto;">
  <p>Guten Tag {{.FirstName}},</p>
  <p>die E-Mail "Ihre Gehaltsabrechnung für den aktuellen Zeitraum ist verfügbar", auf die Sie soeben reagiert haben, war Teil einer internen Sicherheitsübung.</p>
  <p>Es wurden keine echten Daten erfasst oder weitergegeben. Bitte lesen Sie die unten aufgeführten Erkennungsmerkmale – sie helfen Ihnen, echte Phishing-Versuche künftig schneller zu erkennen.</p>
  <p>Vielen Dank für Ihre Mitwirkung an unserem Sicherheitstraining.</p>
</body>
</html>`,
	AwarenessTitle: "Diese Gehaltsabrechnungs-E-Mail war eine Sicherheitsübung",
	AwarenessRedFlags: []string{
		"Dringlichkeit ohne Begründung: Der Link sei „nur begrenzt gültig“ – ein klassischer Druckmechanismus, der zu unüberlegtem Klicken verleiten soll.",
		"Die Absenderadresse stimmt nicht mit der echten Domain der Personalabteilung überein (genau prüfen, nicht nur den Anzeigenamen).",
		"Echte Gehaltsabrechnungen werden in der Regel nicht per E-Mail-Link mit erneuter Anmeldung verschickt, sondern sind im bereits eingeloggten HR-System verfügbar.",
		"Beim Klick auf den Link öffnet sich eine Anmeldeseite außerhalb der gewohnten URL des HR-Portals – die Adresszeile des Browsers vor jeder Anmeldung prüfen.",
	},
	OSINTTips: []string{
		"Name der tatsächlich genutzten HR-/Lohnabrechnungssoftware recherchieren (Stellenanzeigen, Impressum, LinkedIn-Jobtitel von HR-Mitarbeitenden nennen oft das System).",
		"Zeitpunkt an den üblichen Gehaltszahlungstermin der Zielorganisation anpassen (häufig Monatsende/-anfang) – erhöht die Plausibilität erheblich.",
		"Bei bekannten HR-Kontaktpersonen deren Namen als Absender-Anzeigenamen verwenden (From-Header), nicht nur „HR-Service“.",
	},
	PretextNotes: "Funktioniert am besten kurz vor oder nach dem bekannten Gehaltszahlungstermin. Je näher die Absenderdomain optisch an der echten Firmendomain liegt (Typo-Domain), desto höher die Klickrate – aber auch desto eher als Lehrbeispiel für Domain-Spoofing geeignet.",
}
