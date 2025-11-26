/*
 * GENERATED. Do not modify. Your changes might be overwritten!
 */

package resources

type CreatePost struct {
	Key
	Attributes CreatePostAttributes `json:"attributes"`
}
type CreatePostResponse struct {
	Data     CreatePost `json:"data"`
	Included Included   `json:"included"`
}

type CreatePostListResponse struct {
	Data     []CreatePost `json:"data"`
	Included Included     `json:"included"`
	Links    *Links       `json:"links"`
}

// MustCreatePost - returns CreatePost from include collection.
// if entry with specified key does not exist - returns nil
// if entry with specified key exists but type or ID mismatches - panics
func (c *Included) MustCreatePost(key Key) *CreatePost {
	var createPost CreatePost
	if c.tryFindEntry(key, &createPost) {
		return &createPost
	}
	return nil
}
