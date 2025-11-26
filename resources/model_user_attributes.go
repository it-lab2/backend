/*
 * GENERATED. Do not modify. Your changes might be overwritten!
 */

package resources

type UserAttributes struct {
	AuthorId       int32   `json:"author_id"`
	CreatedAt      int32   `json:"created_at"`
	Email          string  `json:"email"`
	EmailVerified  bool    `json:"email_verified"`
	Name           string  `json:"name"`
	Oauth2Provider *string `json:"oauth2_provider,omitempty"`
	Oauth2User     bool    `json:"oauth2_user"`
	UpdatedAt      int32   `json:"updated_at"`
}
