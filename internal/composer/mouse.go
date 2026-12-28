package composer

import (
	"image"
	"time"

	tea "charm.land/bubbletea/v2"
	"termkit.local/gallery/internal/layout"
)

type pointer struct {
	original       *layout.Split
	percent        int
	active         bool
	source, target int
	start          image.Point
	last           time.Time
	root, divider  *layout.Split
	bounds         image.Rectangle
}

func bounds(cells []image.Rectangle) image.Rectangle {
	var r image.Rectangle
	for _, c := range cells {
		r = r.Union(c)
	}
	return r
}

// The two facing borders and any intervening gap share a drag handle.
func dividerAt(s *layout.Split, cells []image.Rectangle, p image.Point) (*layout.Split, image.Rectangle) {
	if s == nil {
		return nil, image.Rectangle{}
	}
	n := s.First.Count()
	left, right := bounds(cells[:n]), bounds(cells[n:])
	if !left.Empty() && !right.Empty() {
		area := left.Union(right)
		seam := area
		if s.Across {
			seam.Min.X, seam.Max.X = left.Max.X-1, right.Min.X+1
		} else {
			seam.Min.Y, seam.Max.Y = left.Max.Y-1, right.Min.Y+1
		}
		if p.In(seam) {
			return s, area
		}
	}
	if p.In(left) {
		return dividerAt(s.First, cells[:n], p)
	}
	return dividerAt(s.Second, cells[n:], p)
}

func (e *editor) handleMouse(msg tea.MouseMsg, now time.Time) {
	m := msg.Mouse()
	d := &e.mouse
	a := &e.app
	p := image.Pt(m.X, m.Y)
	switch msg.(type) {
	case tea.MouseClickMsg:
		if m.Button != tea.MouseLeft {
			return
		}
	case tea.MouseMotionMsg, tea.MouseReleaseMsg:
		if !d.active {
			return
		}
	default:
		return
	}
	cells := make([]image.Rectangle, len(a.Blocks))
	e.renderView(cells)
	hit := -1
	for i, r := range cells {
		if p.In(r) {
			hit = i
			break
		}
	}
	if _, press := msg.(tea.MouseClickMsg); press {
		root := a.Root
		if root == nil {
			root = initial(len(cells), a.Grid && a.Width >= 78)
		}
		split, area := dividerAt(root, cells, p)
		if split == nil && hit < 0 {
			*d = pointer{}
			return
		}
		if hit < 0 {
			hit = a.Focus
		}
		if split == nil && !d.last.IsZero() && now.Sub(d.last) < 400*time.Millisecond && d.source == hit && d.start == p {
			e.editing = true
			e.draft = e.props[a.Blocks[hit].Name]
			*d = pointer{}
			return
		}
		e.notice = ""
		a.Focus = hit
		e.level = 0
		*d = pointer{active: true, start: p, source: hit, target: -1, root: root, divider: split, bounds: area}
		if split != nil {
			d.original = a.Root
			d.percent = split.Percent
			// A flat grid expands to the full canvas on the first resize.
			probe := *e
			probe.app.Root = root
			if a.Root == nil {
				probe.renderView(cells)
				d.bounds = splitBounds(root, split, cells)
			}
			for j := 0; j < len(cells); j++ {
				probe.level = e.level
				s, _ := probe.target()
				if s == split || s == nil {
					break
				}
				e.level++
			}
		}
		return
	}
	_, release := msg.(tea.MouseReleaseMsg)
	if p != d.start {
		if s := d.divider; s != nil {
			pos, size := p.Y-d.bounds.Min.Y, d.bounds.Dy()-a.Gap
			if s.Across {
				pos, size = p.X-d.bounds.Min.X, d.bounds.Dx()-a.Gap
			}
			if (s.Across && p.X == d.start.X) || (!s.Across && p.Y == d.start.Y) {
				e.undoResize()
			} else if size > 0 {
				a.Root = d.root
				s.Percent = max(10, min(90, (pos*100+size/2)/size))
			}
		} else {
			d.target = hit
			if release && hit >= 0 && hit != d.source {
				a.Blocks[hit], a.Blocks[d.source] = a.Blocks[d.source], a.Blocks[hit]
				a.Focus = hit
			}
		}
	} else {
		e.undoResize()
		d.target = -1
	}
	if release {
		if p == d.start && d.divider == nil {
			d.last = now
		}
		d.active = false
	}
}

func (e *editor) undoResize() {
	d := e.mouse
	if d.divider != nil {
		d.divider.Percent = d.percent
		e.app.Root = d.original
	}
}

func splitBounds(s, target *layout.Split, cells []image.Rectangle) image.Rectangle {
	if s == nil {
		return image.Rectangle{}
	}
	if s == target {
		return bounds(cells)
	}
	n := s.First.Count()
	return splitBounds(s.First, target, cells[:n]).Union(splitBounds(s.Second, target, cells[n:]))
}
