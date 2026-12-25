package recorder

import (
	"context"
	"fmt"

	"github.com/dimmihq/dimmi/app/integrations/browser"
	"github.com/dimmihq/dimmi/app/integrations/film"
)

/*
painter has the browser draw what is not the product.
*/
type painter struct {
	stage *stage
	page  *browser.Session
	style film.Style
}

/*
paint draws all pages a video needs.
*/
func (p painter) paint(ctx context.Context, plan film.Plan, captions []film.Caption) (film.Painted, error) {
	var out film.Painted

	page, err := p.stage.launcher.Open(ctx, browser.Options{Width: film.Width, Height: film.Height, Scale: 1})
	if err != nil {
		return out, err
	}
	defer page.Close(ctx)

	p.page = page

	if out.Back, err = page.Paint(ctx, p.style.BackPage()); err != nil {
		return out, err
	}

	if err := p.staging(ctx, &out); err != nil {
		return out, err
	}

	if out.Pointer, err = page.Paint(ctx, film.PointerPage()); err != nil {
		return out, err
	}

	if err = p.slides(ctx, plan, &out); err != nil || p.style.Captions == film.CaptionsOff {
		return out, err
	}

	for _, c := range captions {
		png, err := page.Paint(ctx, p.style.CaptionPage(c))
		if err != nil {
			return out, err
		}

		out.Captions = append(out.Captions, png)
	}

	return out, nil
}

/*
staging draws what is behind a host, where they need something else there
than the product does.
*/
func (p painter) staging(ctx context.Context, out *film.Painted) error {
	var err error

	switch p.style.Staging {
	case film.StagingDesk, film.StagingBeside:
		out.Beside, err = p.page.Paint(ctx, p.style.Beside().BackPage())
	case film.StagingPanel:
		out.PanelBack, err = p.page.Paint(ctx, p.style.PanelBack())
	case film.StagingFront:
		out.Bare, err = p.page.Paint(ctx, p.style.SlideBack())
	}

	return err
}

/*
slides draws every slide.
*/
func (p painter) slides(ctx context.Context, plan film.Plan, out *film.Painted) error {
	for _, scene := range plan.Scenes {
		var (
			parts [][]byte
			err   error
		)

		switch {
		case scene.Host == film.HostPanel:
			parts, err = p.panel(ctx, *scene.Slide)
		case scene.Kind == film.SceneSlide:
			parts, err = p.slide(ctx, *scene.Slide)
		default:
			continue
		}

		if err != nil {
			return err
		}

		out.Slides = append(out.Slides, parts)
	}

	if len(out.Slides) == 0 {
		return nil
	}

	var err error

	out.SlideBack, err = p.page.Paint(ctx, p.style.SlideBack())

	return err
}

/*
panel draws the words of a panel beside the host part by part.
*/
func (p painter) panel(ctx context.Context, slide film.Slide) ([][]byte, error) {
	parts := make([][]byte, 0, len(slide.Points)+1)

	for part := range len(slide.Points) + 1 {
		png, err := p.page.Paint(ctx, p.style.PanelPage(slide, part))
		if err != nil {
			return nil, err
		}

		parts = append(parts, png)
	}

	return parts, nil
}

/*
slide draws a slide part by part.
*/
func (p painter) slide(ctx context.Context, slide film.Slide) ([][]byte, error) {
	var (
		picture []byte
		err     error
	)

	if slide.Screen != nil {
		if picture, err = p.stage.scratch.Read(stillName(*slide.Screen)); err != nil {
			return nil, fmt.Errorf("read a screen for a slide: %w", err)
		}
	}

	parts := make([][]byte, 0, len(slide.Points)+1)

	for part := range len(slide.Points) + 1 {
		png, err := p.page.Paint(ctx, p.style.SlidePage(slide, part, picture))
		if err != nil {
			return nil, err
		}

		parts = append(parts, png)
	}

	return parts, nil
}
