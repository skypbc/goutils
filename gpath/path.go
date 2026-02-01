package gpath

import "path/filepath"

func Clean(path string) string {
	return filepath.Clean(path)
}

func ToSlash(path string) string {
	return filepath.ToSlash(path)
}

func FromSlash(path string) string {
	return filepath.FromSlash(path)
}

func Split(path string) (dir, file string) {
	return filepath.Split(path)
}

func Join(elem ...string) string {
	return filepath.Join(elem...)
}

func Ext(path string) string {
	return filepath.Ext(path)
}

func Abs(path string) (string, error) {
	return filepath.Abs(path)
}

func Rel(basepath string, targpath string) (string, error) {
	return filepath.Rel(basepath, targpath)
}

func Base(path string) string {
	return filepath.Base(path)
}

func Dir(path string) string {
	return filepath.Dir(path)
}
