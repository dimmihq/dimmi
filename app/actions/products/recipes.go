package products

import (
	"encoding/json"
	"fmt"

	"github.com/dimmihq/dimmi/app/integrations/browser"
	"github.com/dimmihq/dimmi/app/models"
)

/*
Step is one step of a recipe: open an address, or click, type into, point at or
press a key on what the target names. Label is the text people see on
it, empty for an icon.
*/
type Step struct {
	Do        string          `json:"do"`
	Address   string          `json:"address,omitempty"`
	Key       string          `json:"key,omitempty"`
	Target    *browser.Target `json:"target,omitempty"`
	Onto      *browser.Target `json:"onto,omitempty"`
	Label     string          `json:"label,omitempty"`
	OntoLabel string          `json:"onto_label,omitempty"`
	Text      string          `json:"text,omitempty"`
}

/*
RecipeMark is a mark by the element it is on, so that it lands on the
same thing when the picture is taken again.
*/
type RecipeMark struct {
	Kind   string         `json:"kind"`
	Number int            `json:"number,omitempty"`
	Target browser.Target `json:"target"`
	Label  string         `json:"label,omitempty"`
}

/*
Recipe is how a picture was taken: the steps to it, what it is cut to,
and its marks. Changes is set when the steps changed the product.
*/
type Recipe struct {
	Steps    []Step           `json:"steps"`
	Around   []browser.Target `json:"around,omitempty"`
	Marks    []RecipeMark     `json:"marks,omitempty"`
	Pointing bool             `json:"pointing,omitempty"`
	Changes  bool             `json:"changes,omitempty"`
	/* A teammate placed the marks by hand, so taking it again leaves them where they are. */
	Edited bool `json:"edited,omitempty"`
}

/*
RecipeOf reads how a capture was taken.
*/
func RecipeOf(row models.ArticleCapture) (Recipe, error) {
	var out Recipe
	if err := json.Unmarshal(row.Recipe, &out); err != nil {
		return out, fmt.Errorf("read a capture's recipe: %w", err)
	}

	if len(out.Steps) == 0 {
		return out, ErrNoPicture
	}

	return out, nil
}
