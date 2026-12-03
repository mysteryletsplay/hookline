package library

var credentialHarvesterM365 = Template{
	Key:         "credential_harvester_m365",
	Category:    "Generic Credential Harvester",
	Name:        "Generischer Credential Harvester – Microsoft 365-Stil",
	Description: "Anmeldeseite im Stil eines Microsoft 365-Logins, verlinkt über eine generische \"Dokument teilen\"-E-Mail. Bewusst generisch gehalten (kein Nachbau exakter aktueller Markenelemente) und gedacht als Ausgangspunkt, den Sie mit dem echten internen SSO-Branding des Zielunternehmens anpassen.",
	Difficulty:  "medium",

	Subject:            "{{.From}} hat ein Dokument mit Ihnen geteilt",
	EnvelopeSenderHint: "Anzeigename wie \"Microsoft 365\" oder \"SharePoint\"; Absenderadresse an die Zieldomain bzw. eine Typo-Domain anpassen",
	EmailText: `Guten Tag {{.FirstName}},

ein Kollege hat ein Dokument mit Ihnen über Microsoft 365 geteilt.

Öffnen Sie es über folgenden Link (Anmeldung mit Ihrem Firmenkonto erforderlich):

{{.URL}}`,
	EmailHTML: `<!DOCTYPE html>
<html>
<body style="font-family: Segoe UI, Arial, sans-serif; color: #222; max-width: 600px; margin: 0 auto;">
  <div style="background: #0078d4; color: #fff; padding: 16px 24px; font-size: 18px; font-weight: 600;">Microsoft 365</div>
  <div style="padding: 24px;">
    <p>Guten Tag {{.FirstName}},</p>
    <p>ein Kollege hat ein Dokument mit Ihnen geteilt.</p>
    <p style="text-align: center; margin: 32px 0;">
      <a href="{{.URL}}" style="background: #0078d4; color: #fff; padding: 12px 28px; text-decoration: none; border-radius: 2px; font-weight: 600;">
        Dokument öffnen
      </a>
    </p>
    <p style="color: #666; font-size: 13px;">Zur Anzeige ist eine Anmeldung mit Ihrem Firmenkonto erforderlich.</p>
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
  <title>Anmelden bei Ihrem Konto</title>
  <style>
    body { font-family: Segoe UI, Arial, sans-serif; background: #fff; display: flex; align-items: center; justify-content: center; height: 100vh; margin: 0; }
    .box { border: 1px solid #e1e1e1; padding: 44px; width: 340px; }
    .brand { font-size: 20px; font-weight: 600; color: #333; margin-bottom: 24px; }
    .brand span { color: #0078d4; }
    input { width: 100%; padding: 10px; margin-bottom: 16px; border: 1px solid #666; box-sizing: border-box; font-size: 15px; }
    button { padding: 8px 28px; background: #0078d4; color: #fff; border: none; font-weight: 600; cursor: pointer; float: right; }
  </style>
</head>
<body>
  <div class="box">
    <div class="brand">Microsoft<span> 365</span></div>
    <form method="post">
      <input type="text" name="username" placeholder="E-Mail oder Telefon" required>
      <input type="password" name="password" placeholder="Kennwort" required>
      <button type="submit">Anmelden</button>
    </form>
  </div>
</body>
</html>`,
	RedirectURL: "",
	FollowUpEmailHTML: credentialHarvesterFollowUp(
		"über ein angeblich mit Ihnen geteiltes Dokument",
		"eine nachgebaute Microsoft 365-Anmeldeseite",
	),
	AwarenessTitle:    "Diese \"geteiltes Dokument\"-E-Mail war eine Sicherheitsübung",
	AwarenessRedFlags: credentialHarvesterRedFlags("Microsoft 365"),
	OSINTTips: []string{
		"Prüfen, ob das Zielunternehmen tatsächlich Microsoft 365 einsetzt (Impressum-Footer, E-Mail-Header, Stellenanzeigen, LinkedIn-Skills der IT-Abteilung) – bei Google Workspace-Nutzung stattdessen die Google-Variante verwenden.",
		"Namen echter Kolleg:innen aus derselben Abteilung als Absender nutzen, um die Teilen-Benachrichtigung glaubwürdiger zu machen.",
	},
	PretextNotes: credentialHarvesterPretextNotes("Microsoft 365"),
}
