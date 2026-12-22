package clipboard

import "github.com/atotto/clipboard"

func Copy(text string) error {
	return clipboard.WriteAll(text)
}

func Supported() bool {
	return !clipboard.Unsupported
}
