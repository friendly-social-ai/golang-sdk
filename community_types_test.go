package sdk

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func MockCommunityPostId(i int64) CommunityPostId {
	return CommunityPostId{value: i}
}

func MockCommunityPostAccessHash(s string) CommunityPostAccessHash {
	return CommunityPostAccessHash{value: s}
}

func MockCommunityPostText(s string) CommunityPostText {
	return CommunityPostText{value: s}
}

func MockCommunityPostRich(markdown string, entities map[RichEntityId]RichEntityPayload) CommunityPostRich {
	return CommunityPostRich{markdown: markdown, entities: entities}
}

func MockCursorId(s string) CursorId {
	return CursorId{value: s}
}

func TestCommunityTypes(t *testing.T) {
	t.Run("CommunityPostId", func(t *testing.T) {
		id := NewCommunityPostId(123)
		require.Equal(t, MockCommunityPostId(123), id)
		require.Equal(t, int64(123), id.Value())

		data, err := json.Marshal(id)
		require.NoError(t, err)
		require.Equal(t, `123`, string(data))

		var loadedId CommunityPostId
		err = json.Unmarshal(data, &loadedId)
		require.NoError(t, err)
		require.Equal(t, id, loadedId)
	})

	t.Run("CommunityPostAccessHash", func(t *testing.T) {
		valid := strings.Repeat("a", 256)
		hash, err := NewCommunityPostAccessHash(valid)
		require.NoError(t, err)
		require.Equal(t, MockCommunityPostAccessHash(valid), hash)
		require.Equal(t, valid, hash.Value())

		_, err = NewCommunityPostAccessHash("short")
		require.Error(t, err)
		require.ErrorIs(t, err, ErrCommunityPostAccessHashLengthMustBe256)

		data, err := json.Marshal(hash)
		require.NoError(t, err)
		require.Equal(t, `"`+valid+`"`, string(data))

		var loadedHash CommunityPostAccessHash
		err = json.Unmarshal(data, &loadedHash)
		require.NoError(t, err)
		require.Equal(t, hash, loadedHash)
	})

	t.Run("CommunityPostText", func(t *testing.T) {
		text, err := NewCommunityPostText("hello")
		require.NoError(t, err)
		require.Equal(t, MockCommunityPostText("hello"), text)
		require.Equal(t, "hello", text.Value())

		_, err = NewCommunityPostText(strings.Repeat("😀", 4096))
		require.NoError(t, err)

		_, err = NewCommunityPostText(strings.Repeat("1", 4097))
		require.Error(t, err)
		require.ErrorIs(t, err, ErrTooLongCommunityPostText)

		_, err = NewCommunityPostText("")
		require.Error(t, err)
		require.ErrorIs(t, err, ErrEmptyCommunityPostText)

		data, err := json.Marshal(text)
		require.NoError(t, err)
		require.Equal(t, `"hello"`, string(data))

		var loadedText CommunityPostText
		err = json.Unmarshal(data, &loadedText)
		require.NoError(t, err)
		require.Equal(t, text, loadedText)
	})

	t.Run("CommunityPostRich", func(t *testing.T) {
		rich, err := NewCommunityPostRich("hello", nil)
		require.NoError(t, err)
		require.Equal(t, MockCommunityPostRich("hello", nil), rich)

		_, err = NewCommunityPostRich(strings.Repeat("1", 10240), nil)
		require.NoError(t, err)

		_, err = NewCommunityPostRich(strings.Repeat("😀", 5121), nil)
		require.Error(t, err)
		require.ErrorIs(t, err, ErrTooLongCommunityPostRich)

		_, err = NewCommunityPostRich("", nil)
		require.Error(t, err)
		require.ErrorIs(t, err, ErrEmptyCommunityPostRich)

		entities := map[RichEntityId]RichEntityPayload{}
		for i := range 1001 {
			entities[NewRichEntityId(int64(i))] = NewRichMention(MockUserId(1))
		}
		_, err = NewCommunityPostRich("hello", entities)
		require.Error(t, err)
		require.ErrorIs(t, err, ErrTooManyCommunityPostEntities)

		data, err := json.Marshal(rich)
		require.NoError(t, err)
		require.Equal(t, `{"markdown":"hello","entities":{}}`, string(data))

		mention := MockCommunityPostRich("hi "+NewRichEntityId(0).Markdown(), map[RichEntityId]RichEntityPayload{NewRichEntityId(0): NewRichMention(MockUserId(3))})
		data, err = json.Marshal(mention)
		require.NoError(t, err)
		require.Equal(t, `{"markdown":"hi ![](friendly://entity?id=0)","entities":{"0":{"type":"mention","userId":3}}}`, string(data))
	})

	t.Run("CursorId", func(t *testing.T) {
		var id CursorId
		err := json.Unmarshal([]byte(`"next"`), &id)
		require.NoError(t, err)
		require.Equal(t, MockCursorId("next"), id)
		require.Equal(t, "next", id.Value())

		data, err := json.Marshal(id)
		require.NoError(t, err)
		require.Equal(t, `"next"`, string(data))
	})
}
