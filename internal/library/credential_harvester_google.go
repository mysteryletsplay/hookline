package library

var credentialHarvesterGoogle = Template{
	Key:         "credential_harvester_google",
	Category:    "Generic Credential Harvester",
	Name:        "Generischer Credential Harvester – Google Workspace-Stil",
	Description: "Anmeldeseite im Stil eines Google-Logins, verlinkt über eine generische \"Dokument teilen\"-E-Mail (Google Drive/Docs-Stil). Bewusst generisch gehalten und gedacht als Ausgangspunkt, den Sie mit dem echten internen SSO-Branding des Zielunternehmens anpassen.",
	Difficulty:  "medium",

	Subject:            "{{.From}} hat ein Dokument für Sie freigegeben",
	EnvelopeSenderHint: "Anzeigename wie \"Google Drive\" oder \"Google Docs\"; Absenderadresse an die Zieldomain bzw. eine Typo-Domain anpassen",
	EmailText: `Guten Tag {{.FirstName}},

ein Kollege hat ein Dokument über Google Drive für Sie freigegeben.

Öffnen Sie es über folgenden Link (Anmeldung mit Ihrem Google-/Firmenkonto erforderlich):

{{.URL}}`,
	EmailHTML: `<!DOCTYPE html>
<html>
<body style="font-family: Arial, sans-serif; color: #222; max-width: 600px; margin: 0 auto;">
  <div style="padding: 16px 24px; border-bottom: 1px solid #eee; font-size: 18px; color: #5f6368;">
    <span style="color:#4285f4;">G</span><span style="color:#ea4335;">o</span><span style="color:#fbbc05;">o</span><span style="color:#4285f4;">g</span><span style="color:#34a853;">l</span><span style="color:#ea4335;">e</span> Drive
  </div>
  <div style="padding: 24px;">
    <p>Guten Tag {{.FirstName}},</p>
    <p>ein Kollege hat ein Dokument für Sie freigegeben.</p>
    <p style="text-align: center; margin: 32px 0;">
      <a href="{{.URL}}" style="background: #1a73e8; color: #fff; padding: 12px 28px; text-decoration: none; border-radius: 4px; font-weight: 600;">
        Dokument öffnen
      </a>
    </p>
    <p style="color: #666; font-size: 13px;">Zur Anzeige ist eine Anmeldung mit Ihrem Google-/Firmenkonto erforderlich.</p>
  </div>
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
  <title>Anmelden</title>
  <style>
    body { font-family: Arial, sans-serif; background: #fff; display: flex; align-items: center; justify-content: center; height: 100vh; margin: 0; }
    .box { border: 1px solid #dadce0; border-radius: 8px; padding: 44px; width: 340px; }
    .brand { font-size: 22px; margin-bottom: 8px; text-align: center; }
    .sub { text-align: center; color: #202124; font-size: 16px; margin-bottom: 24px; }
    input { width: 100%; padding: 12px; margin-bottom: 16px; border: 1px solid #dadce0; border-radius: 4px; box-sizing: border-box; font-size: 15px; }
    button { width: 100%; padding: 10px; background: #1a73e8; color: #fff; border: none; border-radius: 4px; font-weight: 600; cursor: pointer; }
  </style>
</head>
<body>
  <div class="box">
    <div class="brand">
      <span style="color:#4285f4;">G</span><span style="color:#ea4335;">o</span><span style="color:#fbbc05;">o</span><span style="color:#4285f4;">g</span><span style="color:#34a853;">l</span><span style="color:#ea4335;">e</span>
    </div>
    <div class="sub">Anmelden</div>
    <form method="post">
      <input type="text" name="username" placeholder="E-Mail oder Telefon" required>
      <input type="password" name="password" placeholder="Passwort" required>
      <button type="submit">Weiter</button>
    </form>
  </div>
</body>
</html>`,
	RedirectURL: "",
	FollowUpEmailHTML: credentialHarvesterFollowUp(
		"über ein angeblich für Sie freigegebenes Google-Dokument",
		"eine nachgebaute Google-Anmeldeseite",
	),
	AwarenessTitle:    "Diese \"Dokument freigegeben\"-E-Mail war eine Sicherheitsübung",
	AwarenessRedFlags: credentialHarvesterRedFlags("Google"),
	OSINTTips: []string{
		"Prüfen, ob das Zielunternehmen tatsächlich Google Workspace einsetzt (Impressum-Footer, MX-Records, Stellenanzeigen) – bei Microsoft 365-Nutzung stattdessen die M365-Variante verwenden.",
		"Namen echter Kolleg:innen aus derselben Abteilung als Absender nutzen, um die Freigabe-Benachrichtigung glaubwürdiger zu machen.",
	},
	PretextNotes: credentialHarvesterPretextNotes("Google"),
}
