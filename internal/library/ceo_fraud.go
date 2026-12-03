package library

var ceoFraud = Template{
	Key:         "ceo_fraud",
	Category:    "Spear Phishing",
	Name:        "CEO Fraud / Spear Phishing",
	Description: "Personalisierte Chef-Betrugs-E-Mail (Business E-Mail Compromise), die Dringlichkeit und Diskretion vortäuscht, um eine schnelle Antwort oder Handlung ohne Rückfrage zu erzwingen. Nutzt Vorname/Nachname und Position für Personalisierung.",
	Difficulty:  "high",

	Subject:            "Kurze, vertrauliche Angelegenheit",
	EnvelopeSenderHint: "Anzeigename exakt wie der echte Name der Geschäftsführung, z. B. \"Vorname Nachname\"; Absenderadresse als Typo-Domain oder Freemail-Adresse, die der echten täuschend ähnlich sieht",
	EmailText: `{{.FirstName}},

ich bin aktuell in einem Termin und kann nicht telefonieren, brauche aber kurzfristig Ihre Hilfe bei einer vertraulichen Angelegenheit.

Können Sie mir in den nächsten 15 Minuten antworten? Es ist wichtig, dass das zwischen uns bleibt, bis ich es offiziell kommunizieren kann.

Danke,
[Name der Geschäftsführung]

Gesendet von meinem iPhone`,
	EmailHTML: `<!DOCTYPE html>
<html>
<body style="font-family: Arial, sans-serif; color: #222; max-width: 600px; margin: 0 auto;">
  <p>{{.FirstName}},</p>
  <p>ich bin aktuell in einem Termin und kann nicht telefonieren, brauche aber kurzfristig Ihre Hilfe bei einer vertraulichen Angelegenheit.</p>
  <p>Können Sie mir in den nächsten 15 Minuten antworten? Es ist wichtig, dass das zwischen uns bleibt, bis ich es offiziell kommunizieren kann.</p>
  <p>Danke,<br>[Name der Geschäftsführung]</p>
  <p style="color: #999; font-size: 12px;">Gesendet von meinem iPhone</p>
  {{.Tracker}}
</body>
</html>`,
	HasLandingPage: false,
	FollowUpEmailHTML: `<!DOCTYPE html>
<html>
<body style="font-family: Arial, sans-serif; color: #222; max-width: 600px; margin: 0 auto;">
  <p>Guten Tag {{.FirstName}},</p>
  <p>die E-Mail "Kurze, vertrauliche Angelegenheit", auf die Sie reagiert haben, war Teil einer internen Sicherheitsübung zum Thema CEO-Fraud / Business E-Mail Compromise (BEC).</p>
  <p>Es wurde keine echte Handlung (Überweisung, Datenweitergabe o. ä.) ausgelöst. Bitte beachten Sie die unten genannten Erkennungsmerkmale – BEC-Angriffe zählen zu den finanziell schädlichsten Angriffsarten überhaupt.</p>
  <p>Vielen Dank für Ihre Mitwirkung an unserem Sicherheitstraining.</p>
</body>
</html>`,
	AwarenessTitle: "Diese \"vertrauliche\" E-Mail war eine Sicherheitsübung (CEO-Fraud)",
	AwarenessRedFlags: []string{
		"Künstliche Dringlichkeit + Diskretion (\"muss zwischen uns bleiben\") verhindert gezielt, dass Sie bei Kolleg:innen nachfragen oder den üblichen Freigabeprozess einhalten.",
		"Die Bitte, auf einem ungewöhnlichen Kanal (persönliche Antwort statt offizieller Prozess) kurzfristig zu reagieren, ohne Rückruf-Möglichkeit (\"kann nicht telefonieren\").",
		"Absenderadresse exakt prüfen: Typo-Domains (z. B. vertauschte Buchstaben) oder private Freemail-Adressen statt der offiziellen Firmendomain.",
		"Echte Führungskräfte fordern sensible Handlungen (Überweisungen, Datenweitergabe, Zugangsdaten) praktisch nie ausschließlich per E-Mail ohne zweiten Bestätigungskanal an.",
		"Bei jeder ungewöhnlichen, dringenden Bitte per E-Mail: über einen zweiten, bekannten Kanal (persönlich, bekannte Telefonnummer) zurückrufen und verifizieren, statt auf die E-Mail zu antworten.",
	},
	OSINTTips: []string{
		"Namen und Position der tatsächlichen Geschäftsführung/Vorgesetzten aus Impressum, LinkedIn, Firmenwebsite oder Pressemitteilungen recherchieren.",
		"Organigramm/Berichtslinie klären: Wer berichtet an wen? Der Pretext wirkt glaubwürdiger, wenn Absender und Empfänger tatsächlich in einer Führungsbeziehung stehen.",
		"Abwesenheiten der echten Führungskraft (z. B. Konferenz-Teilnahme, öffentlich bekannte Reisetermine) für den Pretext \"bin gerade im Termin/auf Reisen\" nutzen – erhöht Plausibilität und erschwert Rückfragen deutlich.",
		"CSV-Feld \"Position\" der Zielgruppe nutzen, um gezielt Mitarbeitende mit Zahlungs- oder Freigabebefugnis (Finanzen, Buchhaltung, Assistenz der Geschäftsführung) anzusprechen.",
		"Schreibstil der echten Führungskraft berücksichtigen, falls aus öffentlichen Quellen (Blog, Interviews) ableitbar.",
	},
	PretextNotes: "Diese Vorlage enthält bewusst die Platzhalter \"[Name der Geschäftsführung]\" – vor dem Versand durch den echten Namen der recherchierten Führungskraft ersetzen. Funktioniert am besten mit Zielgruppen, deren Position (CSV-Feld) auf Finanzen, Einkauf oder Assistenz hindeutet. Kein Landingpage-Klick nötig: Erfolg wird über das Öffnungs-Tracking und über tatsächliche Antworten gemessen – für eine echte Antwort-Messung ein IMAP-Postfach für die Absenderadresse einrichten (siehe IMAP-Einstellungen) und berichtete Antworten manuell auswerten.",
}
