/*
|--------------------------------------------------------------------------
| Product Requests
|--------------------------------------------------------------------------
|
| The inputs of the product connection endpoints. A
| password is only ever written; fields left out stay as they are.
|
*/

package requests

/*
ProductConnectionsRequest lists the connections.
*/
type ProductConnectionsRequest struct{}

/*
ProductConnectionRequest names a connection in the path.
*/
type ProductConnectionRequest struct {
	Connection string `path:"connection"`
}

/*
ProductConnectionBody is a connection's fields. Password and
AuthenticatorKey are never returned; an empty one clears it.
AllowChanges lets Operator fill in forms and save in the test account.
*/
type ProductConnectionBody struct {
	Name             *string   `json:"name,omitempty"              validate:"omitempty,max=60"`
	Address          *string   `json:"address,omitempty"           validate:"omitempty,max=512"`
	SignInAddress    *string   `json:"sign_in_address,omitempty"   validate:"omitempty,max=512"`
	Username         *string   `json:"username,omitempty"          validate:"omitempty,max=256"`
	Password         *string   `json:"password,omitempty"          validate:"omitempty,max=1024"`
	AuthenticatorKey *string   `json:"authenticator_key,omitempty" validate:"omitempty,max=512"`
	Instructions     *string   `json:"instructions,omitempty"      validate:"omitempty,max=2000"`
	Hosts            *[]string `json:"hosts,omitempty"             validate:"omitempty,max=20"`
	AllowChanges     *bool     `json:"allow_changes,omitempty"`
}

/*
StoreProductConnectionRequest is the input of POST /product-connections.
*/
type StoreProductConnectionRequest struct {
	Body ProductConnectionBody
}

/*
UpdateProductConnectionRequest is the input of PATCH
/product-connections/{connection}.
*/
type UpdateProductConnectionRequest struct {
	Connection string `path:"connection"`
	Body       ProductConnectionBody
}
