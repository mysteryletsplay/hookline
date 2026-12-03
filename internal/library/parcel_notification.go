package library

var parcelNotification = Template{
	Key:                "parcel_notification",
	Category:           "Paketbenachrichtigung",
	Name:               "Paketbenachrichtigung (Zustelldienst-Stil)",
	Description:        "Benachrichtigung im Stil eines Paketzustelldienstes über ein angeblich fehlgeschlagenes Zustellversuch, das eine erneute \"Identitätsbestätigung\" verlangt. Nutzt private Erwartungshaltung (Paketlieferungen) auch außerhalb der Arbeit.",
	Difficulty:         "low",
	Subject:            "Zustellung fehlgeschlagen – Aktion erforderlich",
	EnvelopeSenderHint: "Anzeigename wie \"Paketdienst\" oder \"Versand-Benachrichtigung\"; Absenderadresse als Typo-Domain eines bekannten Zustelldienstes",
	EmailText: `Guten Tag {{.FirstName}},

leider konnten wir Ihr Paket heute nicht zustellen, da die Adressangaben nicht vollständig bestätigt werden konnten.

Bitte bestätigen Sie Ihre Angaben über folgenden Link, damit wir einen neuen Zustellversuch veranlassen können:

{{.URL}}

Ohne Bestätigung innerhalb von 3 Werktagen wird das Paket an den Absender zurückgesendet.

Ihr Zustelldienst`,
	EmailHTML: `<!DOCTYPE html>
<html>
<body style="font-family: Arial, sans-serif; color: #222; max-width: 600px; margin: 0 auto;">
  <p>Guten Tag {{.FirstName}},</p>
  <p>leider konnten wir Ihr Paket heute <strong>nicht zustellen</strong>, da die Adressangaben nicht vollständig bestätigt werden konnten.</p>
  <p>Bitte bestätigen Sie Ihre Angaben, damit wir einen neuen Zustellversuch veranlassen können:</p>
  <p style="text-align: center; margin: 32px 0;">
    <a href="{{.URL}}" style="background: #e67e22; color: #fff; padding: 12px 28px; text-decoration: none; border-radius: 4px; font-weight: bold;">
      Zustellung erneut veranlassen
    </a>
  </p>
  <p style="color: #999; font-size: 13px;">Ohne Bestätigung innerhalb von 3 Werktagen wird das Paket an den Absender zurückgesendet.</p>
  <p>Ihr Zustelldienst</p>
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
  <title>Zustellung bestätigen</title>
  <style>
    body { font-family: Arial, sans-serif; background: #fdf6ee; display: flex; align-items: center; justify-content: center; height: 100vh; margin: 0; }
    .box { background: #fff; padding: 40px; border-radius: 8px; box-shadow: 0 2px 8px rgba(0,0,0,0.1); width: 360px; }
    .box h1 { font-size: 20px; color: #e67e22; margin-bottom: 4px; }
    .box p.sub { color: #666; font-size: 13px; margin-top: 0; margin-bottom: 24px; }
    input { width: 100%; padding: 10px; margin-bottom: 14px; border: 1px solid #ccc; border-radius: 4px; box-sizing: border-box; }
    button { width: 100%; padding: 10px; background: #e67e22; color: #fff; border: none; border-radius: 4px; font-weight: bold; cursor: pointer; }
    .small { font-size: 11px; color: #999; margin-top: 12px; }
  </style>
</head>
<body>
  <div class="box">
    <h1>Zustellung bestätigen</h1>
    <p class="sub">Bitte melden Sie sich mit Ihrem Konto an, um die Zustelladresse zu bestätigen.</p>
    <form method="post">
      <input type="text" name="username" placeholder="E-Mail-Adresse" required>
      <input type="password" name="password" placeholder="Passwort" required>
      <button type="submit">Bestätigen</button>
    </form>
    <p class="small">Sendungsverfolgung: DE{{.RId}}0000</p>
  </div>
</body>
</html>`,
	RedirectURL: "",
	FollowUpEmailHTML: `<!DOCTYPE html>
<html>
<body style="font-family: Arial, sans-serif; color: #222; max-width: 600px; margin: 0 auto;">
  <p>Guten Tag {{.FirstName}},</p>
  <p>die E-Mail "Zustellung fehlgeschlagen – Aktion erforderlich" war Teil einer internen Sicherheitsübung. Es wurden keine echten Daten erfasst oder weitergegeben.</p>
  <p>Dieser Pretext funktioniert oft auch auf Dienstgeräten, da fast jeder regelmäßig private Pakete erwartet. Bitte beachten Sie die unten genannten Erkennungsmerkmale.</p>
  <p>Vielen Dank für Ihre Mitwirkung an unserem Sicherheitstraining.</p>
</body>
</html>`,
	AwarenessTitle: "Diese Paketbenachrichtigung war eine Sicherheitsübung",
	AwarenessRedFlags: []string{
		"Zustelldienste verlangen zur erneuten Zustellung normalerweise keine Anmeldung mit Benutzername und Passwort eines Online-Kontos.",
		"Künstlicher Zeitdruck (\"innerhalb von 3 Werktagen\") mit Drohung der Rücksendung.",
		"Keine konkrete Sendungsnummer oder nur eine offensichtlich generische/erfundene Nummer.",
		"Absenderadresse und Link-Domain stimmen nicht mit der offiziellen Domain des angegebenen Zustelldienstes überein.",
		"Bei echten Benachrichtigungen: Sendungsverfolgung immer direkt über die offizielle App oder manuell eingegebene offizielle Website prüfen, nie über einen E-Mail-Link.",
	},
	OSINTTips: []string{
		"Prüfen, welche Zustelldienste im Zielunternehmen tatsächlich zum Einsatz kommen (z. B. für Büromaterial-Lieferungen) – erhöht die Trefferquote leicht, ist aber auch ohne diese Information meist sehr effektiv, da die meisten Menschen privat Pakete erwarten.",
		"Versandzeitpunkt rund um bekannte Rabattaktionen (z. B. Black Friday, Weihnachten) legen, wenn viele Mitarbeitende mit privaten Lieferungen rechnen.",
	},
	PretextNotes: "Niedrige Eintrittsbarriere, sehr breit wirksam – gut geeignet als erster, einfacher Test für eine neue Zielgruppe, bevor komplexere Pretexte (CEO-Fraud, IT-Support) eingesetzt werden.",
}
