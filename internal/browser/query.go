package browser

import (
	"fmt"

	"github.com/playwright-community/playwright-go"
)

func (b *Browser) Query(css string) (playwright.Locator, error) {
	loc := b.page.Locator(css)
	count, err := loc.Count()
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, fmt.Errorf("element not found: %s", css)
	}
	return loc, nil
}

func (b *Browser) ClickPath(css string) error {
	loc, err := b.Query(css)
	if err != nil {
		return err
	}
	return loc.Click()
}

func (b *Browser) InputPath(css string, text string) error {
	loc, err := b.Query(css)
	if err != nil {
		return err
	}
	return loc.Fill(text)
}
