/*
 * GENERATED. Do not modify. Your changes might be overwritten!
 */

package resources

type EditUser struct {
	Key
	Attributes EditUserAttributes `json:"attributes"`
}
type EditUserResponse struct {
	Data     EditUser `json:"data"`
	Included Included `json:"included"`
}

type EditUserListResponse struct {
	Data     []EditUser `json:"data"`
	Included Included   `json:"included"`
	Links    *Links     `json:"links"`
}

// MustEditUser - returns EditUser from include collection.
// if entry with specified key does not exist - returns nil
// if entry with specified key exists but type or ID mismatches - panics
func (c *Included) MustEditUser(key Key) *EditUser {
	var editUser EditUser
	if c.tryFindEntry(key, &editUser) {
		return &editUser
	}
	return nil
}
