package browser

import (
	"os"
	"path/filepath"

	"github.com/playwright-community/playwright-go"
)

type Browser struct {
	pw   *playwright.Playwright
	ctx  playwright.BrowserContext
	page playwright.Page
}

func New() (*Browser, error) {
	if err := playwright.Install(); err != nil {
		return nil, err
	}

	pw, err := playwright.Run()
	if err != nil {
		return nil, err
	}

	// Абсолютный путь для persistent-сессии
	sessionDir, err := filepath.Abs("session")
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(sessionDir, 0755); err != nil {
		return nil, err
	}

	ctx, err := pw.Chromium.LaunchPersistentContext(
		sessionDir,
		playwright.BrowserTypeLaunchPersistentContextOptions{
			Headless: playwright.Bool(false),
		},
	)
	if err != nil {
		return nil, err
	}

	pages := ctx.Pages()
	var page playwright.Page
	if len(pages) > 0 {
		page = pages[0]
	} else {
		page, err = ctx.NewPage()
		if err != nil {
			return nil, err
		}
	}

	return &Browser{
		pw:   pw,
		ctx:  ctx,
		page: page,
	}, nil
}

func (b *Browser) Navigate(url string) error {
	_, err := b.page.Goto(url)
	if err != nil {
		return err
	}
	return b.WaitForLoad()
}

func (b *Browser) Click(selector string) error {
	return b.page.Click(selector)
}

func (b *Browser) Input(selector, text string) error {
	return b.page.Fill(selector, text)
}

func (b *Browser) WaitForLoad() error {
	return b.page.WaitForLoadState(playwright.PageWaitForLoadStateOptions{
		Timeout: playwright.Float(15000),
	})
}

func (b *Browser) ExtractDOM() (string, error) {
	content, err := b.page.Content()
	if err != nil {
		return "", err
	}
	return content, nil
}
