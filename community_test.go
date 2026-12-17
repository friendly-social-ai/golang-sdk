package sdk

import (
	"context"
	"testing"
	"time"

	"github.com/h2non/gock"
	"github.com/stretchr/testify/require"
)

func mockCommunityPost(id int64, owner int64, text string) CommunityPost {
	return CommunityPost{
		Type:          "plain",
		Id:            MockCommunityPostId(id),
		AccessHash:    MockCommunityPostAccessHash("hash"),
		Instant:       time.Date(2026, 10, 6, 8, 40, 32, 308976000, time.UTC),
		ReplyPreviews: []UserDetails{},
		Rich:          &RichDetails{Markdown: text, Entities: map[RichEntityId]RichEntityDetails{}},
		Owner:         &UserDetails{Id: MockUserId(owner)},
	}
}

func TestPostCommunity_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/community").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		JSON(`{"rich":{"markdown":"hello","entities":{}}}`).
		Reply(200).
		JSON(`{"type":"plain","id":5,"accessHash":"hash","instant":"2026-10-06T08:40:32.308976Z","replyPreviews":[],"rich":{"markdown":"hello","entities":{}},"owner":{"id":1},"edited":false}`)

	client := NewClient()
	auth := &Authorization{Id: MockUserId(1), Token: MockToken("token")}
	post, err := client.PostCommunity(context.Background(), auth, MockCommunityPostRich("hello", nil), nil)

	require.NoError(t, err)
	expected := mockCommunityPost(5, 1, "hello")
	require.Equal(t, &expected, post)
}

func TestPostCommunity_Reply(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/community").
		JSON(`{"rich":{"markdown":"hello","entities":{}},"replyTo":{"post":{"id":4,"accessHash":"parent"},"continueThread":false}}`).
		Reply(200).
		JSON(`{"type":"plain","id":5,"accessHash":"hash","instant":"2026-10-06T08:40:32.308976Z","replyPreviews":[],"rich":{"markdown":"hello","entities":{}},"owner":{"id":1},"edited":false}`)

	client := NewClient()
	auth := &Authorization{Id: MockUserId(1), Token: MockToken("token")}
	replyTo := &CommunityPostDescriptor{Id: MockCommunityPostId(4), AccessHash: MockCommunityPostAccessHash("parent")}
	_, err := client.PostCommunity(context.Background(), auth, MockCommunityPostRich("hello", nil), replyTo)

	require.NoError(t, err)
}

func TestPostPrivateCommunity_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/community").
		JSON(`{"rich":{"markdown":"hello","entities":{}},"private":true}`).
		Reply(200).
		JSON(`{"type":"plain","id":5,"accessHash":"hash","instant":"2026-10-06T08:40:32.308976Z","private":true,"replyPreviews":[],"rich":{"markdown":"hello","entities":{}},"owner":{"id":1},"edited":false}`)

	client := NewClient()
	auth := &Authorization{Id: MockUserId(1), Token: MockToken("token")}
	post, err := client.PostPrivateCommunity(context.Background(), auth, MockCommunityPostRich("hello", nil))

	require.NoError(t, err)
	expected := mockCommunityPost(5, 1, "hello")
	expected.Private = true
	require.Equal(t, &expected, post)
}

func TestContinueCommunityThread_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/community").
		JSON(`{"rich":{"markdown":"hello","entities":{}},"replyTo":{"post":{"id":4,"accessHash":"parent"},"continueThread":true}}`).
		Reply(200).
		JSON(`{"type":"plain","id":5,"accessHash":"hash","instant":"2026-10-06T08:40:32.308976Z","replyPreviews":[],"rich":{"markdown":"hello","entities":{}},"owner":{"id":1},"edited":false}`)

	client := NewClient()
	auth := &Authorization{Id: MockUserId(1), Token: MockToken("token")}
	replyTo := CommunityPostDescriptor{Id: MockCommunityPostId(4), AccessHash: MockCommunityPostAccessHash("parent")}
	post, err := client.ContinueCommunityThread(context.Background(), auth, MockCommunityPostRich("hello", nil), replyTo)

	require.NoError(t, err)
	expected := mockCommunityPost(5, 1, "hello")
	require.Equal(t, &expected, post)
}

func TestPostCommunity_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/community").
		Reply(400)

	client := NewClient()
	_, err := client.PostCommunity(context.Background(), nil, MockCommunityPostRich("hello", nil), nil)
	require.Error(t, err)
}

func TestPostCommunity_EntityNotAllowed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/community").
		Reply(409).
		JSON(`{"id":0,"reason":{"type":"not_found"}}`)

	client := NewClient()
	rich := MockCommunityPostRich(NewRichEntityId(0).Markdown(), map[RichEntityId]RichEntityPayload{NewRichEntityId(0): NewRichMention(MockUserId(3))})
	_, err := client.PostCommunity(context.Background(), nil, rich, nil)

	var notAllowed RichEntityNotAllowedError
	require.ErrorAs(t, err, &notAllowed)
	require.Equal(t, RichEntityNotAllowedError{Id: MockRichEntityId(0), Reason: "not_found"}, notAllowed)
}

func TestListCommunity_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/community/list").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		Reply(200).
		JSON(`{"data":[{"id":7,"accessHash":"hash","instant":"2026-10-06T08:40:32.308976Z","replyPreviews":[],"rich":{"markdown":"hello","entities":{}},"owner":{"id":2},"edited":false}],"nextId":"next"}`)

	client := NewClient()
	auth := &Authorization{Id: MockUserId(1), Token: MockToken("token")}
	page, err := client.ListCommunity(context.Background(), auth, nil)

	require.NoError(t, err)

	post := mockCommunityPost(7, 2, "hello")
	post.Type = ""
	next := MockCursorId("next")
	require.Equal(t, &Cursor[CommunityPost]{Data: []CommunityPost{post}, NextId: &next}, page)
	require.False(t, page.Data[0].Deleted())
}

func TestListUserCommunity_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/community/from/2/hash").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		Reply(200).
		JSON(`{"data":[{"id":7,"accessHash":"hash","instant":"2026-10-06T08:40:32.308976Z","replyPreviews":[],"rich":{"markdown":"hello","entities":{}},"owner":{"id":2},"edited":false}],"nextId":"next"}`)

	client := NewClient()
	auth := &Authorization{Id: MockUserId(1), Token: MockToken("token")}
	page, err := client.ListUserCommunity(context.Background(), auth, MockUserId(2), MockUserAccessHash("hash"), nil)

	require.NoError(t, err)

	post := mockCommunityPost(7, 2, "hello")
	post.Type = ""
	next := MockCursorId("next")
	require.Equal(t, &Cursor[CommunityPost]{Data: []CommunityPost{post}, NextId: &next}, page)
}

func TestListUserCommunity_Cursor(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/community/from/2/hash/next").
		Reply(200).
		JSON(`{"data":[],"nextId":null}`)

	client := NewClient()
	cursor := MockCursorId("next")
	page, err := client.ListUserCommunity(context.Background(), nil, MockUserId(2), MockUserAccessHash("hash"), &cursor)

	require.NoError(t, err)
	require.Equal(t, &Cursor[CommunityPost]{Data: []CommunityPost{}}, page)
}

func TestListUserCommunity_NotFriend(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/community/from/2/hash").
		Reply(404)

	client := NewClient()
	_, err := client.ListUserCommunity(context.Background(), nil, MockUserId(2), MockUserAccessHash("hash"), nil)
	require.Error(t, err)
}

func TestListCommunity_Cursor(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/community/list/next").
		Reply(200).
		JSON(`{"data":[],"nextId":null}`)

	client := NewClient()
	cursor := MockCursorId("next")
	page, err := client.ListCommunity(context.Background(), nil, &cursor)

	require.NoError(t, err)
	require.Equal(t, &Cursor[CommunityPost]{Data: []CommunityPost{}}, page)
}

func TestListCommunity_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/community/list").
		Reply(400)

	client := NewClient()
	_, err := client.ListCommunity(context.Background(), nil, nil)
	require.Error(t, err)
}

func TestGetCommunityPost_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/community/2/7/hash").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		Reply(200).
		JSON(`{
			"post":{"type":"plain","id":7,"accessHash":"hash","instant":"2026-10-06T08:40:32.308976Z","replyPreviews":[],"rich":{"markdown":"hello","entities":{}},"owner":{"id":2},"edited":false},
			"replies":{"data":[
				{"type":"single","post":{"type":"plain","id":8,"accessHash":"hash","instant":"2026-10-06T08:40:32.308976Z","replyPreviews":[],"rich":{"markdown":"single","entities":{}},"owner":{"id":3},"edited":false}},
				{"type":"thread","thread":[
					{"type":"deleted","id":9,"accessHash":"hash","instant":"2026-10-06T08:40:32.308976Z","replyPreviews":[]},
					{"type":"plain","id":10,"accessHash":"hash","instant":"2026-10-06T08:40:32.308976Z","replyPreviews":[],"rich":{"markdown":"thread","entities":{}},"owner":{"id":2},"edited":true}
				]}
			],"nextId":null},
			"upstream":[]
		}`)

	client := NewClient()
	auth := &Authorization{Id: MockUserId(1), Token: MockToken("token")}
	desc := CommunityPostDescriptor{Id: MockCommunityPostId(7), AccessHash: MockCommunityPostAccessHash("hash")}
	details, err := client.GetCommunityPost(context.Background(), auth, desc)

	require.NoError(t, err)

	single := mockCommunityPost(8, 3, "single")
	deleted := CommunityPost{
		Type:          "deleted",
		Id:            MockCommunityPostId(9),
		AccessHash:    MockCommunityPostAccessHash("hash"),
		Instant:       time.Date(2026, 10, 6, 8, 40, 32, 308976000, time.UTC),
		ReplyPreviews: []UserDetails{},
	}
	edited := mockCommunityPost(10, 2, "thread")
	edited.Edited = true

	require.Equal(t, &CommunityPostDetails{
		Post: mockCommunityPost(7, 2, "hello"),
		Replies: Cursor[CommunityPostReply]{Data: []CommunityPostReply{
			{Type: "single", Post: &single},
			{Type: "thread", Thread: []CommunityPost{deleted, edited}},
		}},
		Upstream: []CommunityPost{},
	}, details)
	require.Equal(t, desc, details.Post.Descriptor())
	require.Equal(t, []CommunityPost{single}, details.Replies.Data[0].Posts())
	require.Equal(t, []CommunityPost{deleted, edited}, details.Replies.Data[1].Posts())
	require.True(t, deleted.Deleted())
}

func TestGetCommunityPost_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/community/2/7/hash").
		Reply(404)

	client := NewClient()
	desc := CommunityPostDescriptor{Id: MockCommunityPostId(7), AccessHash: MockCommunityPostAccessHash("hash")}
	_, err := client.GetCommunityPost(context.Background(), nil, desc)
	require.Error(t, err)
}

func TestGetCommunityReplies_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/community/7/hash/replies2/next").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		Reply(200).
		JSON(`{"data":[{"type":"single","post":{"type":"plain","id":8,"accessHash":"hash","instant":"2026-10-06T08:40:32.308976Z","replyPreviews":[],"rich":{"markdown":"single","entities":{}},"owner":{"id":3},"edited":false}}],"nextId":null}`)

	client := NewClient()
	auth := &Authorization{Id: MockUserId(1), Token: MockToken("token")}
	desc := CommunityPostDescriptor{Id: MockCommunityPostId(7), AccessHash: MockCommunityPostAccessHash("hash")}
	cursor := MockCursorId("next")
	page, err := client.GetCommunityReplies(context.Background(), auth, desc, &cursor)

	require.NoError(t, err)

	single := mockCommunityPost(8, 3, "single")
	require.Equal(t, &Cursor[CommunityPostReply]{Data: []CommunityPostReply{{Type: "single", Post: &single}}}, page)
}

func TestGetCommunityReplies_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/community/7/hash/replies2").
		Reply(400)

	client := NewClient()
	desc := CommunityPostDescriptor{Id: MockCommunityPostId(7), AccessHash: MockCommunityPostAccessHash("hash")}
	_, err := client.GetCommunityReplies(context.Background(), nil, desc, nil)
	require.Error(t, err)
}

func TestEditCommunityPost_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/community/7/edit").
		MatchHeader("Content-Type", "application/json").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		JSON(`{"rich":{"value":{"markdown":"updated","entities":{}}}}`).
		Reply(200).
		JSON(`{"type":"plain","id":7,"accessHash":"hash","instant":"2026-10-06T08:40:32.308976Z","replyPreviews":[],"rich":{"markdown":"updated","entities":{}},"owner":{"id":1},"edited":true}`)

	client := NewClient()
	auth := &Authorization{Id: MockUserId(1), Token: MockToken("token")}
	post, err := client.EditCommunityPost(context.Background(), auth, MockCommunityPostId(7), MockCommunityPostRich("updated", nil))

	require.NoError(t, err)
	expected := mockCommunityPost(7, 1, "updated")
	expected.Edited = true
	require.Equal(t, &expected, post)
}

func TestEditCommunityPost_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/community/7/edit").
		Reply(404)

	client := NewClient()
	_, err := client.EditCommunityPost(context.Background(), nil, MockCommunityPostId(7), MockCommunityPostRich("updated", nil))
	require.Error(t, err)
}

func TestDeleteCommunityPost_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/community/7/delete").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		Reply(200)

	client := NewClient()
	auth := &Authorization{Id: MockUserId(1), Token: MockToken("token")}
	err := client.DeleteCommunityPost(context.Background(), auth, MockCommunityPostId(7))
	require.NoError(t, err)
}

func TestDeleteCommunityPost_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/community/7/delete").
		Reply(404)

	client := NewClient()
	err := client.DeleteCommunityPost(context.Background(), nil, MockCommunityPostId(7))
	require.Error(t, err)
}

func TestListCommunity_NewUnreadId(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/community/list").
		Reply(200).
		JSON(`{"data":[{"type":"plain","id":7,"accessHash":"hash","instant":"2026-10-06T08:40:32.308976Z","replyPreviews":[],"newUnreadId":9,"rich":{"markdown":"hello","entities":{}},"owner":{"id":2},"edited":false}],"nextId":null}`)

	client := NewClient()
	page, err := client.ListCommunity(context.Background(), nil, nil)

	require.NoError(t, err)
	expected := MockCommunityPostId(9)
	require.Equal(t, &expected, page.Data[0].NewUnreadId)
}

func TestListCommunity_SharedBy(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/community/list").
		Reply(200).
		JSON(`{"data":[{"type":"plain","id":7,"accessHash":"hash","instant":"2026-10-06T08:40:32.308976Z","replyPreviews":[],"sharedBy":[{"id":3,"nickname":"bob"}],"rich":{"markdown":"hello","entities":{}},"owner":{"id":2},"edited":false}],"nextId":null}`)

	client := NewClient()
	page, err := client.ListCommunity(context.Background(), nil, nil)

	require.NoError(t, err)
	require.Equal(t, []UserDetails{{Id: MockUserId(3), Nickname: MockNickname("bob")}}, page.Data[0].SharedBy)
}

func TestListCommunity_Mention(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Get("/community/list").
		Reply(200).
		JSON(`{"data":[{"type":"plain","id":7,"accessHash":"hash","instant":"2026-10-06T08:40:32.308976Z","replyPreviews":[],"rich":{"markdown":"hi ![](friendly://entity?id=0)","entities":{"0":{"type":"mention","user":{"id":3,"nickname":"bob"}}}},"owner":{"id":2},"edited":false}],"nextId":null}`)

	client := NewClient()
	page, err := client.ListCommunity(context.Background(), nil, nil)

	require.NoError(t, err)
	require.Equal(t, &RichDetails{
		Markdown: "hi ![](friendly://entity?id=0)",
		Entities: map[RichEntityId]RichEntityDetails{
			MockRichEntityId(0): {Type: "mention", User: &UserDetails{Id: MockUserId(3), Nickname: MockNickname("bob")}},
		},
	}, page.Data[0].Rich)
}

func TestReadCommunityPost_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/community/7/hash/read").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		Reply(200)

	client := NewClient()
	auth := &Authorization{Id: MockUserId(1), Token: MockToken("token")}
	post := CommunityPostDescriptor{Id: MockCommunityPostId(7), AccessHash: MockCommunityPostAccessHash("hash")}
	err := client.ReadCommunityPost(context.Background(), auth, post)
	require.NoError(t, err)
}

func TestReadCommunityPost_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/community/7/hash/read").
		Reply(404)

	client := NewClient()
	post := CommunityPostDescriptor{Id: MockCommunityPostId(7), AccessHash: MockCommunityPostAccessHash("hash")}
	err := client.ReadCommunityPost(context.Background(), nil, post)
	require.Error(t, err)
}

func TestShareCommunityPost_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/community/7/hash/share").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		Reply(200)

	client := NewClient()
	auth := &Authorization{Id: MockUserId(1), Token: MockToken("token")}
	post := CommunityPostDescriptor{Id: MockCommunityPostId(7), AccessHash: MockCommunityPostAccessHash("hash")}
	err := client.ShareCommunityPost(context.Background(), auth, post)
	require.NoError(t, err)
}

func TestShareCommunityPost_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/community/7/hash/share").
		Reply(403)

	client := NewClient()
	post := CommunityPostDescriptor{Id: MockCommunityPostId(7), AccessHash: MockCommunityPostAccessHash("hash")}
	err := client.ShareCommunityPost(context.Background(), nil, post)
	require.Error(t, err)
}

func TestUnshareCommunityPost_Success(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/community/7/hash/unshare").
		MatchHeader("X-User-Id", "1").
		MatchHeader("X-Token", "token").
		Reply(200)

	client := NewClient()
	auth := &Authorization{Id: MockUserId(1), Token: MockToken("token")}
	post := CommunityPostDescriptor{Id: MockCommunityPostId(7), AccessHash: MockCommunityPostAccessHash("hash")}
	err := client.UnshareCommunityPost(context.Background(), auth, post)
	require.NoError(t, err)
}

func TestUnshareCommunityPost_Failed(t *testing.T) {
	defer gock.Off()

	gock.New("https://api.getfriend.ly").
		Post("/community/7/hash/unshare").
		Reply(404)

	client := NewClient()
	post := CommunityPostDescriptor{Id: MockCommunityPostId(7), AccessHash: MockCommunityPostAccessHash("hash")}
	err := client.UnshareCommunityPost(context.Background(), nil, post)
	require.Error(t, err)
}
