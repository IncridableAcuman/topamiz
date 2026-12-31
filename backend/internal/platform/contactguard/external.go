package contactguard

import "regexp"

// Kinds of off-platform contact that are flagged, not refused: a message
// with them is delivered, both people see a warning, and moderators get it
// in their queue. Card and phone numbers are refused outright (Find, D7).
const (
	Telegram  = "telegram"
	Instagram = "instagram"
	WhatsApp  = "whatsapp"
	Email     = "email"
	Link      = "link"
)

var (
	emailRe     = regexp.MustCompile(`(?i)\b[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}\b`)
	telegramRe  = regexp.MustCompile(`(?i)\b(?:t\.me|telegram\.(?:me|dog)|tg://)\S*`)
	instagramRe = regexp.MustCompile(`(?i)\b(?:instagram\.com|instagr\.am|ig\.me)/\S+`)
	whatsappRe  = regexp.MustCompile(`(?i)\b(?:wa\.me|api\.whatsapp\.com|chat\.whatsapp\.com)/\S*`)
	// @handle at a word start (Telegram and Instagram usernames: 5–32 chars).
	handleRe = regexp.MustCompile(`(?:^|[\s(,;:])@[A-Za-z][A-Za-z0-9_.]{4,31}\b`)
	// Any other web link.
	linkRe = regexp.MustCompile(`(?i)\b(?:https?://|www\.)\S+`)
)

// FindExternal reports the first kind of off-platform contact in s, or "".
func FindExternal(s string) string {
	switch {
	case telegramRe.MatchString(s):
		return Telegram
	case instagramRe.MatchString(s):
		return Instagram
	case whatsappRe.MatchString(s):
		return WhatsApp
	case emailRe.MatchString(s):
		return Email
	case handleRe.MatchString(s):
		return Telegram // a bare @handle is almost always Telegram here
	case linkRe.MatchString(s):
		return Link
	}
	return ""
}
