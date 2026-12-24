package panes

import "context"

// Layers is the tree of a page's elements, as far as it is open.
type Layers struct {
	Rows []Layer `json:"rows"` // From top to bottom.
	Left int     `json:"left"` // How many there was no room for.
}

// Layer is one element of it.
type Layer struct {
	ID     int    `json:"id"`
	Depth  int    `json:"depth"`
	Tag    string `json:"tag"`
	Name   string `json:"name"` // Its id or its classes, as a selector has them.
	Text   string `json:"text"` // The words right in it.
	Kids   bool   `json:"kids"` // Whether there is anything to open.
	Open   bool   `json:"open"`
	Picked bool   `json:"picked"`
	Hidden bool   `json:"hidden"`
}

// Layers returns the tree of a pane's page. It opens or closes one element first, if one is given,
// and what is around the element that is picked is open. Grown says when to ask again.
func (s *Service) Layers(ctx context.Context, id, flip int) (Layers, error) {
	tree := Layers{Rows: []Layer{}}
	page, err := s.page(id)
	if err != nil || s.Sleeps(id) {
		return tree, err
	}
	ctx, cancel := context.WithTimeout(ctx, describing)
	defer cancel()
	err = page.inWorld(ctx, "layers", &tree, flip)
	return tree, err
}

// PointLayer is Point for an element of the tree.
func (s *Service) PointLayer(ctx context.Context, id, layer int, pick bool) (Element, error) {
	leader, err := s.page(id)
	if err != nil {
		return Element{}, err
	}
	return s.point(ctx, leader, pick, "pointLayer", layer, pick)
}
