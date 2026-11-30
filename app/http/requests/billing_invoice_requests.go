package requests

/*
BillingInvoiceRequest names one of the workspace's invoices.
*/
type BillingInvoiceRequest struct {
	Invoice string `path:"invoice" validate:"required,max=64"`
}
