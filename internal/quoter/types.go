package quoter

// MessageEntity represents a Telegram message entity.
type MessageEntity struct {
	Type          string `json:"type"`
	Offset        int    `json:"offset"`
	Length        int    `json:"length"`
	CustomEmojiID string `json:"custom_emoji_id"`
	URL           string `json:"url,omitempty"`
}

// MessageInput is one message in the JSON array sent to /api/generate.
type MessageInput struct {
	FirstName        string          `json:"firstName"`
	LastName         string          `json:"lastName"`
	Message          string          `json:"message"`
	NameColorID      int             `json:"nameColorId"`
	EmojiProvider    string          `json:"emojiProvider"`
	AvatarBase64     string          `json:"avatarBase64"`
	MediaBase64      string          `json:"mediaBase64"`
	MediaType        string          `json:"mediaType"`
	ReplySender      string          `json:"replySender"`
	ReplyMessage     string          `json:"replyMessage"`
	ReplySenderColor int             `json:"replySenderColor"`
	ReplyEntities    []MessageEntity `json:"replyEntities"`
	CustomEmojiID    string          `json:"customEmojiId"`
	Entities         []MessageEntity `json:"entities"`
	ForwardName      string          `json:"forwardName"`
	IsSticker        bool            `json:"isSticker"`
}

// Message is the fully-hydrated internal struct used during render.
type Message struct {
	ID               string
	FirstName        string
	LastName         string
	Message          string
	NameColorID      int
	EmojiProvider    string
	AvatarBase64     string
	MediaBase64      string
	MediaType        string
	ReplySender      string
	ReplyMessage     string
	ReplySenderColor int
	ReplyEntities    []MessageEntity
	CustomEmojiID    string
	Entities         []MessageEntity
	IsSticker        bool
	ForwardName      string
	IsAbsoluteLast   bool
}

// row is the enriched per-message render state.
type row struct {
	msg         Message
	name        string
	color       string
	nameHTML    string
	avatarB64   string
	mediaB64    string
	rColor      string
	rNameHTML   string
	rMsgHTML    string
	statusHTML  string
	msgHTML     string
	isSticker   bool
	isPhotoOnly bool
	fwdHTML     string
	groupClass  string
	breakClass  string
	showName    bool
	showAvatar  bool
}

// GenerateRequest is the /api/generate JSON body.
type GenerateRequest struct {
	Messages      []MessageInput `json:"messages"`
	EmojiProvider string         `json:"emojiProvider"`
	WebP          *bool          `json:"webp"`
	Transparent   *bool          `json:"transparent"`

	// Legacy single-message mode
	FirstName        string          `json:"firstName"`
	LastName         string          `json:"lastName"`
	Message          string          `json:"message"`
	NameColorID      int             `json:"nameColorId"`
	AvatarBase64     string          `json:"avatarBase64"`
	MediaBase64      string          `json:"mediaBase64"`
	MediaType        string          `json:"mediaType"`
	ReplySender      string          `json:"replySender"`
	ReplyMessage     string          `json:"replyMessage"`
	ReplySenderColor int             `json:"replySenderColor"`
	ReplyEntities    []MessageEntity `json:"replyEntities"`
	CustomEmojiID    string          `json:"customEmojiId"`
	Entities         []MessageEntity `json:"entities"`
	ForwardName      string          `json:"forwardName"`
	IsSticker        bool            `json:"isSticker"`
}