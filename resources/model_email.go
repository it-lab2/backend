/*
 * GENERATED. Do not modify. Your changes might be overwritten!
 */

package resources

type Email struct {
	Key
	Attributes EmailAttributes `json:"attributes"`
}
type EmailResponse struct {
	Data     Email    `json:"data"`
	Included Included `json:"included"`
}

type EmailListResponse struct {
	Data     []Email  `json:"data"`
	Included Included `json:"included"`
	Links    *Links   `json:"links"`
}

// MustEmail - returns Email from include collection.
// if entry with specified key does not exist - returns nil
// if entry with specified key exists but type or ID mismatches - panics
func (c *Included) MustEmail(key Key) *Email {
	var email Email
	if c.tryFindEntry(key, &email) {
		return &email
	}
	return nil
}
