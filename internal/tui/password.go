package tui

// passwordTarget is what sudo asks in: brew's session in the Apps tab, or the sudo login
// of the settings tabs.
type passwordTarget interface {
	Answer(password string) error
	Stop()
}

// passwordPrompt asks for the admin password when sudo wants it and Touch ID was not used;
// reason says what needs admin rights.
func passwordPrompt(reason string, retry bool) *dialog {
	d := &dialog{kind: passwordDialog, title: "Admin password", body: []string{
		reason + " Enter the password of your Mac account; blumac passes it straight to sudo and does not keep it.",
	}}
	if retry {
		d.body = append(d.body, "", notAppliedStyle.Render("Wrong password, try again."))
	}
	d.field, d.label = &textField{editing: true, masked: true}, "Password"
	d.buttons = dialogButtons(button{label: "OK", key: "enter"}, button{label: "Cancel", key: "esc"})
	return d
}

// answerPrompt types the password into sudo's prompt, or stops the target on esc.
// It reports whether the user cancelled.
func answerPrompt(target passwordTarget, password, key string) (cancelled bool) {
	if key == "esc" {
		target.Stop()
		return true
	}
	if err := target.Answer(password); err != nil {
		target.Stop()
	}
	return false
}
