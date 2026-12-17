package sdk

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// CommunityPostDescriptor identifies community post.
type CommunityPostDescriptor struct {
	Id         CommunityPostId         `json:"id"`
	AccessHash CommunityPostAccessHash `json:"accessHash"`
}

// Cursor represents single page of paginated results. NextId is nil on the last page.
type Cursor[T any] struct {
	Data   []T       `json:"data"`
	NextId *CursorId `json:"nextId"`
}

// CommunityPost represents community post. Rich and Owner are nil when post is deleted. NewUnreadId is nil when there is no unread reply.
// Private post is visible only to its owner and to users mentioned in its thread.
// SharedBy lists up to 10 users who shared the post, newest first. It includes only Authorization and its friends.
type CommunityPost struct {
	Type          string                  `json:"type"`
	Id            CommunityPostId         `json:"id"`
	AccessHash    CommunityPostAccessHash `json:"accessHash"`
	Instant       time.Time               `json:"instant"`
	Private       bool                    `json:"private"`
	ReplyPreviews []UserDetails           `json:"replyPreviews"`
	NewUnreadId   *CommunityPostId        `json:"newUnreadId"`
	SharedBy      []UserDetails           `json:"sharedBy"`
	Rich          *RichDetails            `json:"rich"`
	Owner         *UserDetails            `json:"owner"`
	Edited        bool                    `json:"edited"`
}

// Deleted reports whether post was deleted by its owner.
func (p CommunityPost) Deleted() bool {
	return p.Type == "deleted"
}

// Descriptor returns CommunityPostDescriptor of post.
func (p CommunityPost) Descriptor() CommunityPostDescriptor {
	return CommunityPostDescriptor{Id: p.Id, AccessHash: p.AccessHash}
}

// CommunityPostReply represents reply to community post: either single post (Type "single") or thread of posts (Type "thread").
type CommunityPostReply struct {
	Type   string          `json:"type"`
	Post   *CommunityPost  `json:"post"`
	Thread []CommunityPost `json:"thread"`
}

// Posts returns all posts of reply in order regardless of its type.
func (r CommunityPostReply) Posts() []CommunityPost {
	if r.Post != nil {
		return []CommunityPost{*r.Post}
	}

	return r.Thread
}

// CommunityPostDetails represents community post with its first page of replies and chain of posts it replies to.
type CommunityPostDetails struct {
	Post     CommunityPost              `json:"post"`
	Replies  Cursor[CommunityPostReply] `json:"replies"`
	Upstream []CommunityPost            `json:"upstream"`
}

type communityPostRequest struct {
	Rich    CommunityPostRich     `json:"rich"`
	ReplyTo *communityPostReplyTo `json:"replyTo,omitempty"`
	Private bool                  `json:"private,omitempty"`
}

type communityPostReplyTo struct {
	Post           CommunityPostDescriptor `json:"post"`
	ContinueThread bool                    `json:"continueThread"`
}

type communityEditRequest struct {
	Rich editAccountValue[CommunityPostRich] `json:"rich"`
}

// richEntityNotAllowed reads RichEntityNotAllowedError from a 409 response.
func richEntityNotAllowed(err error) (RichEntityNotAllowedError, bool) {
	var apiErr APIError
	if !errors.As(err, &apiErr) || apiErr.Code != http.StatusConflict {
		return RichEntityNotAllowedError{}, false
	}

	var body struct {
		Id     int64 `json:"id"`
		Reason struct {
			Type string `json:"type"`
		} `json:"reason"`
	}
	if json.Unmarshal(apiErr.Body, &body) != nil {
		return RichEntityNotAllowedError{}, false
	}

	return RichEntityNotAllowedError{Id: NewRichEntityId(body.Id), Reason: body.Reason.Type}, true
}

func cursorPath(path string, cursor *CursorId) string {
	if cursor == nil {
		return path
	}

	return path + "/" + cursor.value
}

// PostCommunity creates community post with provided rich text, as a reply when replyTo is not nil, and returns it.
// It returns RichEntityNotAllowedError when rich text mentions a user who isn't Authorization's friend.
func (c *Client) PostCommunity(ctx context.Context, auth *Authorization, rich CommunityPostRich, replyTo *CommunityPostDescriptor) (*CommunityPost, error) {
	req := communityPostRequest{Rich: rich}
	if replyTo != nil {
		req.ReplyTo = &communityPostReplyTo{Post: *replyTo}
	}

	return c.postCommunity(ctx, auth, req)
}

// PostPrivateCommunity creates community post visible only to Authorization and users mentioned in its thread, and returns it.
// Replies can't be private.
func (c *Client) PostPrivateCommunity(ctx context.Context, auth *Authorization, rich CommunityPostRich) (*CommunityPost, error) {
	return c.postCommunity(ctx, auth, communityPostRequest{Rich: rich, Private: true})
}

// ContinueCommunityThread replies to replyTo as the end of its thread. When the thread went on since replyTo was read,
// the reply goes to its latest post instead. When the thread split, the reply goes to replyTo. Returns the reply.
func (c *Client) ContinueCommunityThread(ctx context.Context, auth *Authorization, rich CommunityPostRich, replyTo CommunityPostDescriptor) (*CommunityPost, error) {
	return c.postCommunity(ctx, auth, communityPostRequest{Rich: rich, ReplyTo: &communityPostReplyTo{Post: replyTo, ContinueThread: true}})
}

func (c *Client) postCommunity(ctx context.Context, auth *Authorization, req communityPostRequest) (*CommunityPost, error) {
	var resp CommunityPost
	err := c.do(ctx, auth, "POST", "/community", req, &resp)
	if err != nil {
		if notAllowed, ok := richEntityNotAllowed(err); ok {
			err = notAllowed
		}

		return nil, fmt.Errorf("failed to post community: %w", err)
	}

	return &resp, nil
}

// ListCommunity returns page of community posts starting from cursor, or the first page when cursor is nil.
func (c *Client) ListCommunity(ctx context.Context, auth *Authorization, cursor *CursorId) (*Cursor[CommunityPost], error) {
	var resp Cursor[CommunityPost]
	err := c.do(ctx, auth, "GET", cursorPath("/community/list", cursor), nil, &resp)
	if err != nil {
		return nil, fmt.Errorf("failed to list community: %w", err)
	}

	return &resp, nil
}

// ListUserCommunity returns page of top-level community posts of provided user starting from cursor, or the first page
// when cursor is nil. Authorization can list only its own posts and posts of its friends.
func (c *Client) ListUserCommunity(ctx context.Context, auth *Authorization, userId UserId, accessHash UserAccessHash, cursor *CursorId) (*Cursor[CommunityPost], error) {
	path := fmt.Sprintf("/community/from/%d/%s", userId.value, accessHash.value)

	var resp Cursor[CommunityPost]
	err := c.do(ctx, auth, "GET", cursorPath(path, cursor), nil, &resp)
	if err != nil {
		return nil, fmt.Errorf("failed to list user community: %w", err)
	}

	return &resp, nil
}

// GetCommunityPost returns CommunityPostDetails for provided descriptor.
func (c *Client) GetCommunityPost(ctx context.Context, auth *Authorization, post CommunityPostDescriptor) (*CommunityPostDetails, error) {
	var resp CommunityPostDetails
	err := c.do(ctx, auth, "GET", fmt.Sprintf("/community/2/%d/%s", post.Id.value, post.AccessHash.value), nil, &resp)
	if err != nil {
		return nil, fmt.Errorf("failed to get community post: %w", err)
	}

	return &resp, nil
}

// GetCommunityReplies returns page of replies to provided post starting from cursor, or the first page when cursor is nil.
func (c *Client) GetCommunityReplies(ctx context.Context, auth *Authorization, post CommunityPostDescriptor, cursor *CursorId) (*Cursor[CommunityPostReply], error) {
	path := fmt.Sprintf("/community/%d/%s/replies2", post.Id.value, post.AccessHash.value)

	var resp Cursor[CommunityPostReply]
	err := c.do(ctx, auth, "GET", cursorPath(path, cursor), nil, &resp)
	if err != nil {
		return nil, fmt.Errorf("failed to get community replies: %w", err)
	}

	return &resp, nil
}

// EditCommunityPost replaces rich text of Authorization's community post and returns the edited post.
func (c *Client) EditCommunityPost(ctx context.Context, auth *Authorization, id CommunityPostId, rich CommunityPostRich) (*CommunityPost, error) {
	req := communityEditRequest{
		Rich: editAccountValue[CommunityPostRich]{Value: rich},
	}

	var resp CommunityPost
	err := c.do(ctx, auth, "POST", fmt.Sprintf("/community/%d/edit", id.value), req, &resp)
	if err != nil {
		return nil, fmt.Errorf("failed to edit community post: %w", err)
	}

	return &resp, nil
}

// DeleteCommunityPost deletes Authorization's community post.
func (c *Client) DeleteCommunityPost(ctx context.Context, auth *Authorization, id CommunityPostId) error {
	err := c.do(ctx, auth, "POST", fmt.Sprintf("/community/%d/delete", id.value), nil, nil)
	if err != nil {
		return fmt.Errorf("failed to delete community post: %w", err)
	}

	return nil
}

// ReadCommunityPost marks post, its upstream and its first page of replies as read by Authorization.
func (c *Client) ReadCommunityPost(ctx context.Context, auth *Authorization, post CommunityPostDescriptor) error {
	err := c.do(ctx, auth, "POST", fmt.Sprintf("/community/%d/%s/read", post.Id.value, post.AccessHash.value), nil, nil)
	if err != nil {
		return fmt.Errorf("failed to read community post: %w", err)
	}

	return nil
}

// ShareCommunityPost shares post with Authorization's friends and subscribes Authorization to it.
// Authorization can't share private posts, replies or its own posts.
func (c *Client) ShareCommunityPost(ctx context.Context, auth *Authorization, post CommunityPostDescriptor) error {
	err := c.do(ctx, auth, "POST", fmt.Sprintf("/community/%d/%s/share", post.Id.value, post.AccessHash.value), nil, nil)
	if err != nil {
		return fmt.Errorf("failed to share community post: %w", err)
	}

	return nil
}

// UnshareCommunityPost removes Authorization's share of post.
func (c *Client) UnshareCommunityPost(ctx context.Context, auth *Authorization, post CommunityPostDescriptor) error {
	err := c.do(ctx, auth, "POST", fmt.Sprintf("/community/%d/%s/unshare", post.Id.value, post.AccessHash.value), nil, nil)
	if err != nil {
		return fmt.Errorf("failed to unshare community post: %w", err)
	}

	return nil
}
