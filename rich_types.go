package sdk

import (
	"fmt"
	"strconv"
)

// RichEntityURLPrefix starts the image link that rich markdown uses to refer to an entity, as in
// ![](friendly://entity?id=1).
const RichEntityURLPrefix = "friendly://entity?id="

// --- RICH ENTITY ID ---

// RichEntityId identifies entity within one rich text.
type RichEntityId struct {
	value int64
}

// NewRichEntityId creates new RichEntityId from int64.
func NewRichEntityId(i int64) RichEntityId {
	return RichEntityId{value: i}
}

// Value returns RichEntityId as a plain int64.
func (i RichEntityId) Value() int64 {
	return i.value
}

// Markdown returns the markdown that refers to entity i.
func (i RichEntityId) Markdown() string {
	return fmt.Sprintf("![](%s%d)", RichEntityURLPrefix, i.value)
}

func (i RichEntityId) MarshalText() ([]byte, error) {
	return strconv.AppendInt(nil, i.value, 10), nil
}

func (i *RichEntityId) UnmarshalText(text []byte) error {
	value, err := strconv.ParseInt(string(text), 10, 64)
	if err != nil {
		return fmt.Errorf("invalid rich entity id %q: %w", text, err)
	}

	i.value = value
	return nil
}

// --- RICH DETAILS ---

// RichDetails represents received rich text. Markdown refers to each of Entities by RichEntityId.Markdown.
type RichDetails struct {
	Markdown string                             `json:"markdown"`
	Entities map[RichEntityId]RichEntityDetails `json:"entities"`
}

// RichEntityDetails represents entity of RichDetails. Type "mention" means User is mentioned.
type RichEntityDetails struct {
	Type string       `json:"type"`
	User *UserDetails `json:"user"`
}

// --- RICH ENTITY PAYLOAD ---

// RichEntityPayload represents entity of rich text to send. Type "mention" mentions UserId.
type RichEntityPayload struct {
	Type   string `json:"type"`
	UserId UserId `json:"userId"`
}

// NewRichMention creates RichEntityPayload that mentions user id.
func NewRichMention(id UserId) RichEntityPayload {
	return RichEntityPayload{Type: "mention", UserId: id}
}

// --- RICH ENTITY NOT ALLOWED ---

// RichEntityNotAllowedError reports entity Id of rich text that Authorization may not use. Reason "not_found" means
// the mentioned user isn't Authorization's friend.
type RichEntityNotAllowedError struct {
	Id     RichEntityId
	Reason string
}

func (e RichEntityNotAllowedError) Error() string {
	return fmt.Sprintf("rich entity %d not allowed: %s", e.Id.value, e.Reason)
}
