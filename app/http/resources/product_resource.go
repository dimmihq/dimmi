/*
|--------------------------------------------------------------------------
| Product Resources
|--------------------------------------------------------------------------
|
| A product connection and a screenshot as the dashboard sees them. A
| connection never shows its password, only whether it has one.
|
*/

package resources

import (
	"encoding/json"
	"time"

	"github.com/dimmihq/dimmi/app/actions/products"
	"github.com/dimmihq/dimmi/app/models"
	"github.com/dimmihq/dimmi/app/support/markup"
)

/*
ProductConnection is one connection, its secrets withheld.
*/
type ProductConnection struct {
	ID            string     `json:"id"`
	Object        string     `json:"object"`
	Name          string     `json:"name"`
	Address       string     `json:"address"`
	SignInAddress *string    `json:"sign_in_address"`
	Username      *string    `json:"username"`
	HasPassword   bool       `json:"has_password"`
	Instructions  string     `json:"instructions"`
	Hosts         []string   `json:"hosts"`
	AllowChanges  bool       `json:"allow_changes"`
	SignedInAt    *time.Time `json:"signed_in_at"`
	LastError     *string    `json:"last_error"`
	LastErrorAt   *time.Time `json:"last_error_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

/*
NewProductConnection shapes a connection for the dashboard.
*/
func NewProductConnection(c models.ProductConnection) ProductConnection {
	return ProductConnection{
		ID: models.PublicID(models.PrefixProductConnection, c.ID), Object: "product_connection", Name: c.Name,
		Address: c.Address, SignInAddress: c.SignInAddress, Username: c.Username,
		HasPassword: len(c.CredentialsEncrypted) > 0, Instructions: c.Instructions, Hosts: c.Hosts,
		AllowChanges: c.AllowChanges,
		SignedInAt:   c.SignedInAt, LastError: c.LastError, LastErrorAt: c.LastErrorAt, CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}
}

/*
NewProductConnections shapes a list of connections.
*/
func NewProductConnections(rows []models.ProductConnection) []ProductConnection {
	out := make([]ProductConnection, len(rows))
	for i, c := range rows {
		out[i] = NewProductConnection(c)
	}
	return out
}

/*
ArticleCapture is one screenshot: the picture readers see, the earlier
ones oldest first, and the marks on it in the picture's own size.
Elements are where the page's buttons, fields and texts are in it.
CanRetake is false once its product is no longer connected.
*/
type ArticleCapture struct {
	ID          string        `json:"id"`
	Object      string        `json:"object"`
	Status      string        `json:"status"`
	Description string        `json:"description"`
	PageTitle   string        `json:"page_title"`
	Path        string        `json:"path"`
	Paths       []string      `json:"paths"`
	Width       float32       `json:"width"`
	Height      float32       `json:"height"`
	Marks       []markup.Mark `json:"marks"`
	Crop        *markup.Crop  `json:"crop"`
	Elements    []markup.Crop `json:"elements"`
	CanRetake   bool          `json:"can_retake"`
	TakenAt     *time.Time    `json:"taken_at"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

/*
NewArticleCapture shapes a screenshot for the dashboard.
*/
func NewArticleCapture(c models.ArticleCapture) ArticleCapture {
	out := ArticleCapture{
		ID: models.PublicID(models.PrefixArticleCapture, c.ID), Object: "article_capture", Status: c.Status,
		Description: c.Description, PageTitle: c.PageTitle, Path: products.PathOf(c), Paths: c.Paths, Width: c.Width,
		Height: c.Height, Marks: []markup.Mark{}, Elements: []markup.Crop{},
		CanRetake: c.ConnectionID != nil, TakenAt: c.TakenAt,
		CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
	}
	_ = json.Unmarshal(c.Marks, &out.Marks)
	_ = json.Unmarshal(c.Elements, &out.Elements)
	var crop markup.Crop
	if json.Unmarshal(c.Crop, &crop) == nil && crop.Width > 0 {
		out.Crop = &crop
	}
	return out
}

/*
NewArticleCaptures shapes a list of screenshots.
*/
func NewArticleCaptures(rows []models.ArticleCapture) []ArticleCapture {
	out := make([]ArticleCapture, len(rows))
	for i, c := range rows {
		out[i] = NewArticleCapture(c)
	}
	return out
}
