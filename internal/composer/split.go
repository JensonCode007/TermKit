package composer

import (
	"fmt"
	"slices"

	"termkit.local/gallery/internal/layout"
)

func initial(n int, grid bool) *layout.Split {
	if n <= 1 {
		return nil
	}
	if grid && n == 2 {
		return &layout.Split{Across: true, Percent: 50}
	}
	first := 1
	if grid {
		first = 2
	}
	return &layout.Split{First: initial(first, grid), Second: initial(n-first, grid), Percent: max(10, 100*first/n)}
}

func remove(s *layout.Split, i int) *layout.Split {
	if s == nil {
		return nil
	}
	n := s.First.Count()
	if i < n {
		if s.First == nil {
			return s.Second
		}
		s.First = remove(s.First, i)
	} else {
		if s.Second == nil {
			return s.First
		}
		s.Second = remove(s.Second, i-n)
	}
	return s
}

func insert(s *layout.Split, i int, across bool) *layout.Split {
	if s == nil {
		return &layout.Split{Across: across, Percent: 50}
	}
	n := s.First.Count()
	if i < n {
		s.First = insert(s.First, i, across)
	} else {
		s.Second = insert(s.Second, i-n, across)
	}
	return s
}

// A split can relocate an existing component without losing its properties.
func (e *editor) split(id string, across bool) {
	a := &e.app
	i := a.Focus
	if a.Blocks[i].Name == id {
		e.notice = "Choose a different component."
		return
	}
	if a.Root == nil {
		a.Root = initial(len(a.Blocks), a.Grid)
	}
	before := len(a.Blocks)
	e.add(id)
	j := a.Focus
	b := a.Blocks[j]
	if len(a.Blocks) == before {
		a.Root = remove(a.Root, j)
		if j < i {
			i--
		}
	}
	a.Blocks = slices.Delete(a.Blocks, j, j+1)
	a.Blocks = slices.Insert(a.Blocks, i+1, b)
	a.Root = insert(a.Root, i, across)
	a.Focus = i + 1
	e.level = 0
}

func (e editor) target() (*layout.Split, int) {
	var path []*layout.Split
	i := e.app.Focus
	for s := e.app.Root; s != nil; {
		path = append(path, s)
		n := s.First.Count()
		if i < n {
			s = s.First
		} else {
			i -= n
			s = s.Second
		}
	}
	if len(path) == 0 {
		return nil, 0
	}
	return path[len(path)-1-e.level%len(path)], len(path)
}

func (e editor) splitLabel() string {
	s, n := e.target()
	axis := "Top / bottom"
	if s.Across {
		axis = "Left / right"
	}
	return fmt.Sprintf("%s %d:%d   Level %d/%d", axis, s.Percent, 100-s.Percent, n-e.level%n, n)
}

func literal(s *layout.Split) string {
	if s == nil {
		return "nil"
	}
	return fmt.Sprintf("&layout.Split{Across:%t,Percent:%d,First:%s,Second:%s}", s.Across, s.Percent, literal(s.First), literal(s.Second))
}
