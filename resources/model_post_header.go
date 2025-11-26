/*
 * GENERATED. Do not modify. Your changes might be overwritten!
 */

package resources

type PostHeader struct {
	Key
	Attributes    PostHeaderAttributes     `json:"attributes"`
	Relationships *PostHeaderRelationships `json:"relationships,omitempty"`
}
type PostHeaderResponse struct {
	Data     PostHeader `json:"data"`
	Included Included   `json:"included"`
}

type PostHeaderListResponse struct {
	Data     []PostHeader `json:"data"`
	Included Included     `json:"included"`
	Links    *Links       `json:"links"`
}

// MustPostHeader - returns PostHeader from include collection.
// if entry with specified key does not exist - returns nil
// if entry with specified key exists but type or ID mismatches - panics
func (c *Included) MustPostHeader(key Key) *PostHeader {
	var postHeader PostHeader
	if c.tryFindEntry(key, &postHeader) {
		return &postHeader
	}
	return nil
}
