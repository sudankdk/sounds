package snippet

import (
	"io/fs"
	"path/filepath"
	"strings"
)

type Registery struct {
	items map[string]*Snippet
}

func NewRegistery() *Registery {
	return &Registery{
		items: make(map[string]*Snippet),
	}
}

func (r *Registery) Load(dir string) error {
	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(d.Name()))
		if !supported(ext) {
			return nil
		}

		name := strings.TrimSuffix(d.Name(), ext)
		r.items[name] = &Snippet{
			Name: name,
			Path: path,
		}
		return nil

	})
}

func (r *Registery) Get(name string) (*Snippet, bool) {
	snippet, ok := r.items[name]
	if !ok {
		return nil, false
	}
	return snippet, true
}

func (r *Registery) List() []*Snippet {
	snippets := make([]*Snippet, 0, len(r.items))
	for _, snippet := range r.items {
		snippets = append(snippets, snippet)
	}
	return snippets
}

func supported(ext string) bool {
	switch ext {
	case ".wav", ".mp3":
		return true
	default:
		return false
	}
}
