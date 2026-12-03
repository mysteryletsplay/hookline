package library

var credentialHarvesterVPN = Template{
	Key:         "credential_harvester_vpn",
	Category:    "Generic Credential Harvester",
	Name:        "Generischer Credential Harvester – VPN-/Remote-Access-Stil",
	Description: "Anmeldeseite im Stil eines Unternehmens-VPN-/Remote-Access-Portals, verlinkt über eine E-Mail zu einer angeblich erforderlichen VPN-Zertifikatserneuerung. Bewusst generisch gehalten und gedacht als Ausgangspunkt, den Sie mit dem echten internen VPN-Portal-Branding des Zielunternehmens anpassen.",
	Difficulty:  "medium",

	Subject:            "Aktion erforderlich: VPN-Zugang läuft ab",
	EnvelopeSenderHint: "Anzeigename wie \"IT-Infrastruktur\" oder \"VPN-Service\"; Absenderadresse an die Zieldomain bzw. eine Typo-Domain anpassen",
	EmailText: `Guten Tag {{.FirstName}},

Ihr VPN-Zugangszertifikat läuft in Kürze ab. Ohne erneute Bestätigung Ihrer Zugangsdaten verlieren Sie den Remote-Zugriff auf interne Systeme.

Bitte bestätigen Sie Ihre Zugangsdaten über das Remote-Access-Portal:

{{.URL}}`,
	EmailHTML: `<!DOCTYPE html>
<html>
<body style="font-family: Arial, sans-serif; color: #222; max-width: 600px; margin: 0 auto;">
  <div style="background: #1c2b39; color: #fff; padding: 16px 24px; font-size: 16px; font-weight: 600;">IT-Infrastruktur</div>
  <div style="padding: 24px;">
    <p>Guten Tag {{.FirstName}},</p>
    <p>Ihr <strong>VPN-Zugangszertifikat läuft in Kürze ab</strong>. Ohne erneute Bestätigung Ihrer Zugangsdaten verlieren Sie den Remote-Zugriff auf interne Systeme.</p>
    <p style="text-align: center; margin: 32px 0;">
      <a href="{{.URL}}" style="background: #1c2b39; color: #fff; padding: 12px 28px; text-decoration: none; border-radius: 4px; font-weight: 600;">
        Zugang jetzt bestätigen
      </a>
    </p>
    <p style="color: #666; font-size: 13px;">IT-Infrastruktur</p>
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
  <title>Remote-Access-Portal</title>
  <style>
    body { font-family: Arial, sans-serif; background: #1c2b39; display: flex; align-items: center; justify-content: center; height: 100vh; margin: 0; }
    .box { background: #fff; padding: 40px; border-radius: 6px; box-shadow: 0 2px 12px rgba(0,0,0,0.3); width: 340px; }
    .box h1 { font-size: 18px; color: #1c2b39; margin-bottom: 4px; }
    .box p.sub { color: #666; font-size: 13px; margin-top: 0; margin-bottom: 24px; }
    input { width: 100%; padding: 10px; margin-bottom: 14px; border: 1px solid #ccc; border-radius: 4px; box-sizing: border-box; }
    button { width: 100%; padding: 10px; background: #1c2b39; color: #fff; border: none; border-radius: 4px; font-weight: bold; cursor: pointer; }
  </style>
</head>
<body>
  <div class="box">
    <h1>Remote-Access-Portal</h1>
    <p class="sub">Bitte bestätigen Sie Ihre Zugangsdaten, um den VPN-Zugang zu verlängern.</p>
    <form method="post">
      <input type="text" name="username" placeholder="Benutzername" required>
      <input type="password" name="password" placeholder="Passwort" required>
      <button type="submit">Zugang verlängern</button>
    </form>
  </div>
</body>
</html>`,
	RedirectURL: "",
	FollowUpEmailHTML: credentialHarvesterFollowUp(
		"über einen angeblich ablaufenden VPN-Zugang",
		"eine nachgebaute VPN-/Remote-Access-Anmeldeseite",
	),
	AwarenessTitle:    "Diese VPN-Warnung war eine Sicherheitsübung",
	AwarenessRedFlags: credentialHarvesterRedFlags("das interne VPN-Portal"),
	OSINTTips: []string{
		"Prüfen, welchen VPN-/Remote-Access-Client das Zielunternehmen tatsächlich einsetzt (z. B. aus IT-Support-Dokumentation, Stellenanzeigen für IT-Rollen) und das Branding entsprechend anpassen.",
		"Funktioniert besonders gut bei Zielgruppen mit viel Remote-Arbeit (CSV-Feld \"Position\" z. B. Außendienst, Home-Office-Rollen), da der VPN-Zugang für diese Gruppe geschäftskritisch ist.",
	},
	PretextNotes: credentialHarvesterPretextNotes("VPN-/Remote-Access"),
}
