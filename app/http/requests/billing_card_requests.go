package requests

/*
BillingCardRequest names one of the workspace's saved cards.
*/
type BillingCardRequest struct {
	Card string `path:"card" validate:"required,max=64"`
}

/*
BillingCardUpdateBody is the body of PATCH /billing/cards/{card}:
is_default true makes the card the one invoices are charged to first.
*/
type BillingCardUpdateBody struct {
	IsDefault bool `json:"is_default" validate:"eq=true"`
}

/*
BillingCardUpdateRequest is the input of PATCH /billing/cards/{card}.
*/
type BillingCardUpdateRequest struct {
	Card string `path:"card" validate:"required,max=64"`
	Body BillingCardUpdateBody
}
