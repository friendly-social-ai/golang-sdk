package sdk

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func MockRichEntityId(i int64) RichEntityId {
	return RichEntityId{value: i}
}

func TestRichTypes(t *testing.T) {
	t.Run("RichEntityId", func(t *testing.T) {
		id := NewRichEntityId(3)
		require.Equal(t, MockRichEntityId(3), id)
		require.Equal(t, int64(3), id.Value())
		require.Equal(t, "![](friendly://entity?id=3)", id.Markdown())

		data, err := json.Marshal(map[RichEntityId]int{id: 1})
		require.NoError(t, err)
		require.Equal(t, `{"3":1}`, string(data))

		var loaded map[RichEntityId]int
		err = json.Unmarshal(data, &loaded)
		require.NoError(t, err)
		require.Equal(t, map[RichEntityId]int{id: 1}, loaded)

		err = json.Unmarshal([]byte(`{"x":1}`), &loaded)
		require.Error(t, err)
	})
}
