/*
 * GENERATED. Do not modify. Your changes might be overwritten!
 */

package resources

type Post struct {
	Key
	Attributes    PostAttributes     `json:"attributes"`
	Relationships *PostRelationships `json:"relationships,omitempty"`
}
type PostResponse struct {
	Data     Post     `json:"data"`
	Included Included `json:"included"`
}

type PostListResponse struct {
	Data     []Post   `json:"data"`
	Included Included `json:"included"`
	Links    *Links   `json:"links"`
}

// MustPost - returns Post from include collection.
// if entry with specified key does not exist - returns nil
// if entry with specified key exists but type or ID mismatches - panics
func (c *Included) MustPost(key Key) *Post {
	var post Post
	if c.tryFindEntry(key, &post) {
		return &post
	}
	return nil
}
