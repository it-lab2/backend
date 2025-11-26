/*
 * GENERATED. Do not modify. Your changes might be overwritten!
 */

package resources

type PostsAmount struct {
	Key
	Attributes PostsAmountAttributes `json:"attributes"`
}
type PostsAmountResponse struct {
	Data     PostsAmount `json:"data"`
	Included Included    `json:"included"`
}

type PostsAmountListResponse struct {
	Data     []PostsAmount `json:"data"`
	Included Included      `json:"included"`
	Links    *Links        `json:"links"`
}

// MustPostsAmount - returns PostsAmount from include collection.
// if entry with specified key does not exist - returns nil
// if entry with specified key exists but type or ID mismatches - panics
func (c *Included) MustPostsAmount(key Key) *PostsAmount {
	var postsAmount PostsAmount
	if c.tryFindEntry(key, &postsAmount) {
		return &postsAmount
	}
	return nil
}
