package library

var qrishing = Template{
	Key:         "qrishing",
	Category:    "QRishing",
	Name:        "QRishing (gescanntes Dokument)",
	Description: "E-Mail mit einem pro Empfänger individuell generierten QR-Code statt eines klickbaren Links, getarnt als Benachrichtigung über ein eingescanntes Dokument vom Multifunktionsdrucker. Testet, ob Mitarbeitende einen QR-Code mit dem privaten Smartphone scannen, wodurch viele unternehmensseitige Link-Scanner/Mail-Gateways umgangen werden, da die eigentliche URL für automatisierte Scanner nicht als Klartext-Link erkennbar ist.",
	Difficulty:  "high",

	Subject:            "Neues eingescanntes Dokument wartet auf Sie",
	EnvelopeSenderHint: "Anzeigename wie \"Multifunktionsdrucker\" oder \"Scan-Service\"; Absenderadresse des internen Druckerservers oder einer Typo-Domain",
	EmailText: `Guten Tag {{.FirstName}},

ein Dokument wurde an Ihre Adresse gescannt und steht zum Abruf bereit.

Da der Anhang aus Sicherheitsgründen nicht per E-Mail versendet werden kann, scannen Sie bitte den beigefügten QR-Code mit Ihrem Smartphone, um das Dokument anzuzeigen.

Alternativ können Sie den Link auch direkt öffnen: {{.URL}}`,
	EmailHTML: `<!DOCTYPE html>
<html>
<body style="font-family: Arial, sans-serif; color: #222; max-width: 600px; margin: 0 auto;">
  <p>Guten Tag {{.FirstName}},</p>
  <p>ein Dokument wurde an Ihre Adresse gescannt und steht zum Abruf bereit.</p>
  <p>Da der Anhang aus Sicherheitsgründen nicht per E-Mail versendet werden kann, scannen Sie bitte den folgenden QR-Code mit Ihrem Smartphone, um das Dokument anzuzeigen:</p>
  <p style="text-align: center; margin: 32px 0;">
    <img src="{{qrcode .URL}}" alt="QR-Code zum Dokument" width="220" height="220">
  </p>
  <p style="text-align: center; color: #999; font-size: 12px;">Scan-ID: {{.RId}}</p>
  <p>Alternativ können Sie den Link auch direkt öffnen: <a href="{{.URL}}">Dokument anzeigen</a></p>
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
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Dokument anzeigen</title>
  <style>
    body { font-family: Arial, sans-serif; background: #f4f4f4; display: flex; align-items: center; justify-content: center; min-height: 100vh; margin: 0; padding: 20px; box-sizing: border-box; }
    .box { background: #fff; padding: 32px; border-radius: 8px; box-shadow: 0 2px 8px rgba(0,0,0,0.1); width: 100%; max-width: 340px; box-sizing: border-box; }
    .box h1 { font-size: 18px; color: #2c3e50; margin-bottom: 4px; }
    .box p.sub { color: #666; font-size: 13px; margin-top: 0; margin-bottom: 24px; }
    input { width: 100%; padding: 10px; margin-bottom: 14px; border: 1px solid #ccc; border-radius: 4px; box-sizing: border-box; }
    button { width: 100%; padding: 10px; background: #2c3e50; color: #fff; border: none; border-radius: 4px; font-weight: bold; cursor: pointer; }
  </style>
</head>
<body>
  <div class="box">
    <h1>Mit Firmenkonto anmelden</h1>
    <p class="sub">Um das eingescannte Dokument anzuzeigen, melden Sie sich bitte an.</p>
    <form method="post">
      <input type="text" name="username" placeholder="Benutzername / E-Mail" required>
      <input type="password" name="password" placeholder="Passwort" required>
      <button type="submit">Dokument anzeigen</button>
    </form>
  </div>
</body>
</html>`,
	RedirectURL: "",
	FollowUpEmailHTML: `<!DOCTYPE html>
<html>
<body style="font-family: Arial, sans-serif; color: #222; max-width: 600px; margin: 0 auto;">
  <p>Guten Tag {{.FirstName}},</p>
  <p>die E-Mail "Neues eingescanntes Dokument wartet auf Sie" mit dem QR-Code war Teil einer internen Sicherheitsübung (sogenanntes "QRishing"). Es wurden keine echten Daten erfasst.</p>
  <p>QR-Codes in E-Mails sind besonders riskant: Sie werden häufig mit dem privaten Smartphone gescannt, außerhalb des Schutzes durch unternehmenseigene Sicherheitslösungen (Virenscanner, Link-Filter) auf dem Diensthandy/-rechner. Bitte beachten Sie die unten genannten Erkennungsmerkmale.</p>
  <p>Vielen Dank für Ihre Mitwirkung an unserem Sicherheitstraining.</p>
</body>
</html>`,
	AwarenessTitle: "Diese QR-Code-E-Mail war eine Sicherheitsübung (QRishing)",
	AwarenessRedFlags: []string{
		"Ein QR-Code in einer E-Mail verschleiert das eigentliche Linkziel – es lässt sich vor dem Scannen nicht erkennen, wohin er führt.",
		"Druckerscans landen normalerweise direkt als E-Mail-Anhang im Postfach, nicht hinter einem zusätzlichen QR-Code-Umweg.",
		"Das Scannen mit dem privaten Smartphone umgeht häufig den Schutz, den Sicherheitslösungen auf dem Diensthandy/-rechner bieten – seien Sie bei QR-Codes aus E-Mails besonders vorsichtig.",
		"Nach dem Scannen: Ziel-URL vor dem Öffnen prüfen (bei den meisten Smartphone-Kameras wird die URL vor dem Antippen angezeigt).",
		"Eine Anmeldung mit Firmenzugangsdaten wird für das bloße Anzeigen eines gescannten Dokuments in der Regel nicht verlangt.",
	},
	OSINTTips: []string{
		"Prüfen, ob im Zielunternehmen tatsächlich \"Scan-to-Email\"-Multifunktionsdrucker im Einsatz sind (häufig in Büroumgebungen Standard) – erhöht die Plausibilität, ist aber meist auch ohne diese Information wirksam.",
		"QR-Code-Größe und -Kontrast testen, bevor die Kampagne live geht – manche E-Mail-Clients skalieren eingebettete Bilder stark herunter.",
		"Gut kombinierbar mit einer vorherigen Mitteilung über ein neues/ausgefallenes Drucker-/Scan-System, um den Pretext vorzubereiten.",
	},
	PretextNotes: "Der QR-Code wird serverseitig pro Empfänger individuell erzeugt und kodiert denselben Tracking-Link, der auch im normalen Klartext-Link dieser Vorlage steckt – ein Scan führt also zur selben, pro Empfänger eindeutigen Landingpage wie bei den link-basierten Vorlagen. Besonders geeignet, um zu testen, ob Mitarbeitende Inhalte vom Diensthandy/-rechner auf das private Smartphone \"auslagern\", um Sicherheitskontrollen zu umgehen.",
}
