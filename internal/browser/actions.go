package browser

import "fmt"

func (b *Browser) Do(action string, target string, value string) error {
	switch action {

	case "navigate":
		return b.Navigate(target)

	case "click":
		// сначала пробуем как css-path
		if err := b.ClickPath(target); err == nil {
			return nil
		}
		// fallback — обычный click
		return b.Click(target)

	case "input":
		// css-path сначала
		if err := b.InputPath(target, value); err == nil {
			return nil
		}
		return b.Input(target, value)

	case "click-and-wait":
		if err := b.ClickPath(target); err != nil {
			return err
		}
		return b.WaitForLoad()

	case "note":
		return nil

	case "done":
		return nil

	default:
		return fmt.Errorf("unknown action: %s", action)
	}
}
