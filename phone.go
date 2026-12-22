package ruta

import "strings"

// PhoneFormat describes the phone numbers of one country for PhoneInput.
type PhoneFormat struct {
	// Prefix is the international prefix shown before the field ("+380").
	Prefix string
	// Flag is shown before the prefix ("🇺🇦"); optional.
	Flag string
	// Mask groups the national digits: each 0 is a digit, anything else is
	// inserted as typed ("00 000 00 00").
	Mask string
	// Trunk is the national prefix people type out of habit ("0" in
	// "050…"). A leading Trunk is dropped from a number written without
	// the country code, as soon as it is typed; a complete national number
	// (one that follows the country code) keeps it.
	Trunk string
	// Example is a sample number shown as the placeholder ("50 123 45 67");
	// defaults to Mask.
	Example string
}

// Phone formats for common cases. Define your own PhoneFormat for others.
var (
	PhoneUkraine = PhoneFormat{Prefix: "+380", Flag: "🇺🇦", Mask: "00 000 00 00", Trunk: "0", Example: "50 123 45 67"}
	PhonePoland  = PhoneFormat{Prefix: "+48", Flag: "🇵🇱", Mask: "000 000 000", Example: "512 345 678"}
)

// Digits is how many national digits a full number has.
func (f PhoneFormat) Digits() int { return strings.Count(f.Mask, "0") }

func (f PhoneFormat) valid() bool { return f.Prefix != "" && f.Digits() > 0 }

// national extracts the national digits from what a person typed, pasted
// or autofilled: "+380 50 123 45 67", "050-123-45-67" and "501234567" all
// give "501234567". The result may be shorter than Digits.
func (f PhoneFormat) national(raw string) string {
	d := onlyDigits(raw)
	n := f.Digits()
	if cc := onlyDigits(f.Prefix); len(d) > n && strings.HasPrefix(d, cc) {
		return d[len(cc):]
	}
	if f.Trunk != "" && len(d) != n && strings.HasPrefix(d, f.Trunk) {
		return d[len(f.Trunk):]
	}
	return d
}

// Normalize returns the full number (Prefix and national digits, as in
// "+380501234567") and whether raw held exactly one complete number. Use it
// on the server: without script the form sends the digits as typed.
func (f PhoneFormat) Normalize(raw string) (string, bool) {
	d := f.national(raw)
	if len(d) != f.Digits() {
		return "", false
	}
	return f.Prefix + d, true
}

// Format groups the national digits of raw by Mask ("50 123 45 67").
func (f PhoneFormat) Format(raw string) string {
	d := []rune(f.national(raw))
	var b strings.Builder
	i := 0
	for _, m := range f.Mask {
		if i >= len(d) {
			break
		}
		if m == '0' {
			b.WriteRune(d[i])
			i++
		} else {
			b.WriteRune(m)
		}
	}
	return b.String()
}

func onlyDigits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}
