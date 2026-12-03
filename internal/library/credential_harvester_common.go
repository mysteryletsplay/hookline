package library

import "fmt"

// credentialHarvesterFollowUp builds the standard awareness follow-up email
// shared by the Generic Credential Harvester variants (M365/Google/VPN),
// parameterized by which pretext email subject and which cloned login page
// the target encountered.
func credentialHarvesterFollowUp(subjectLabel, pageLabel string) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html>
<body style="font-family: Arial, sans-serif; color: #222; max-width: 600px; margin: 0 auto;">
  <p>Guten Tag {{.FirstName}},</p>
  <p>die E-Mail %s war Teil einer internen Sicherheitsübung. Die Seite, auf der Sie Ihre Zugangsdaten eingegeben haben, war %s.</p>
  <p>Es wurden keine echten Zugangsdaten gespeichert oder weitergegeben. Als Vorsichtsmaßnahme empfehlen wir trotzdem, Ihr Passwort zu ändern, falls Sie es auch anderswo verwenden.</p>
  <p>Bitte beachten Sie die unten genannten Erkennungsmerkmale für künftige Fälle.</p>
  <p>Vielen Dank für Ihre Mitwirkung an unserem Sicherheitstraining.</p>
</body>
</html>`, subjectLabel, pageLabel)
}

// credentialHarvesterRedFlags are the awareness red flags shared by all
// Generic Credential Harvester variants, with the spoofed service name
// substituted in.
func credentialHarvesterRedFlags(service string) []string {
	return []string{
		fmt.Sprintf("Die Anmeldeseite lag nicht auf der echten, offiziellen Domain von %s oder Ihres Unternehmens — Domain in der Adresszeile vor jeder Anmeldung prüfen.", service),
		"Eine unaufgefordert per E-Mail erhaltene \"Dokument geteilt\"- oder Anmelde-Aufforderung sollte immer mit Skepsis behandelt werden, besonders wenn Sie nicht mit einem konkreten Vorgang rechnen.",
		"Falls verfügbar: Multi-Faktor-Authentifizierung (MFA) hätte den Zugriff selbst mit abgegriffenem Passwort erschwert — prüfen, ob MFA für Ihr Konto aktiviert ist.",
		"Lesezeichen/offizielle App statt E-Mail-Link verwenden, um sich bei wichtigen Diensten anzumelden.",
	}
}

// credentialHarvesterPretextNotes are the operator-facing playbook notes
// shared by all Generic Credential Harvester variants.
func credentialHarvesterPretextNotes(service string) string {
	return fmt.Sprintf("Diese %s-Vorlage ist bewusst generisch gestaltet (keine exakte Nachbildung aktueller Markenelemente/Logos). Für höhere Erfolgsquoten empfiehlt es sich, Logo und Farbschema an das tatsächlich im Unternehmen genutzte interne Portal/SSO-Branding anzupassen, bevor die Kampagne live geht.", service)
}
