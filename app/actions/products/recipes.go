package products

import "github.com/dimmihq/dimmi/app/integrations/browser"

/*
Step is one step of a recipe: open an address, or click, point at or
press a key on what the target names.
*/
type Step struct {
	Do      string          `json:"do"`
	Address string          `json:"address,omitempty"`
	Key     string          `json:"key,omitempty"`
	Target  *browser.Target `json:"target,omitempty"`
}

/*
RecipeMark is a mark by the element it is on, so that it lands on the
same thing when the picture is taken again.
*/
type RecipeMark struct {
	Kind   string         `json:"kind"`
	Number int            `json:"number,omitempty"`
	Target browser.Target `json:"target"`
}

/*
Recipe is how a picture was taken: the steps to it, what it is cut to,
and its marks.
*/
type Recipe struct {
	Steps    []Step           `json:"steps"`
	Around   []browser.Target `json:"around,omitempty"`
	Marks    []RecipeMark     `json:"marks,omitempty"`
	Pointing bool             `json:"pointing,omitempty"`
}
