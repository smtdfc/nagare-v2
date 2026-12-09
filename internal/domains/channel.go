package domains

// Channel is the messaging link bound 1:1 to a session. Plugin sessions use
// ExternalID as the identifier the plugin addresses its messages by (for
// example a Telegram chat id); user sessions carry an empty ExternalID.
type Channel struct {
	ID            string
	SessionID     string
	SessionTitle  string
	PluginID      string
	ExternalID    string
	IsActive      bool
	AllowMessages bool
}
