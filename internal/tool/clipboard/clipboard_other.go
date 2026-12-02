//go:build !windows

package clipboard

// GrabImagePNG 非 Windows 不支持。
func GrabImagePNG() ([]byte, error) { return nil, ErrUnsupported }

// SaveTo 非 Windows 不支持。
func SaveTo(dir string) (string, error) { return "", ErrUnsupported }