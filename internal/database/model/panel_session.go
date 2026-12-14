package model

// PanelSession stores a digest only. ID is a public revocation handle.
type PanelSession struct {
	BotLabel                string
	ID                      int64 `gorm:"primaryKey"`
	UserID                  int   `gorm:"index"`
	Epoch                   int64
	Digest                  string `gorm:"size:64;uniqueIndex"`
	IP, LastIP, Peer, Agent string
	Started, Seen           int64
	Expires                 int64 `gorm:"index"`
	Ended                   int64
	Reason                  string
}
