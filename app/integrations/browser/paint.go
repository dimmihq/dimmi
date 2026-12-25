package browser

import (
	"context"
)

/*
Paint draws a page dimmi wrote itself and returns its picture as a PNG,
transparent where the page is. The session must have been opened for it:
the page replaces whatever was there.
*/
func (s *Session) Paint(ctx context.Context, html string) ([]byte, error) {
	var tree struct {
		Tree struct {
			Frame struct {
				ID string `json:"id"`
			} `json:"frame"`
		} `json:"frameTree"` //nolint:tagliatelle // Chrome's own field name.
	}

	if err := s.do(ctx, "Page.getFrameTree", nil, &tree); err != nil {
		return nil, err
	}

	nothing := params{"color": params{"r": 0, "g": 0, "b": 0, "a": 0}}
	if err := s.do(ctx, "Emulation.setDefaultBackgroundColorOverride", nothing, nil); err != nil {
		return nil, err
	}

	err := s.do(ctx, "Page.setDocumentContent", params{"frameId": tree.Tree.Frame.ID, "html": html}, nil)
	if err != nil {
		return nil, err
	}

	if err := s.evaluate(ctx, `document.fonts.ready.then(() => true)`, nil); err != nil {
		return nil, err
	}

	return s.shoot(ctx, Box{Width: float64(s.opts.Width), Height: float64(s.opts.Height)})
}
