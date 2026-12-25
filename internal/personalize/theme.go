package personalize

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/tailscale/hujson"
)

const managedScheme = "TermKit (managed)"

type settings struct {
	Default  string `json:"defaultProfile"`
	Profiles struct {
		List []struct {
			GUID        string
			ColorScheme any
		}
	}
	Schemes []map[string]any
}

func parseSettings(raw []byte) (hujson.Value, settings, error) {
	var s settings
	v, err := hujson.Parse(bytes.TrimPrefix(raw, bom))
	if err != nil {
		return v, s, err
	}
	plain := v.Clone()
	plain.Standardize()
	err = json.Unmarshal(plain.Pack(), &s)
	return v, s, err
}

func (s settings) profile(id string) (int, any, error) {
	for i, p := range s.Profiles.List {
		if id != "" && strings.EqualFold(p.GUID, id) {
			return i, p.ColorScheme, nil
		}
	}
	return -1, nil, errors.New("cannot find Windows Terminal default profile by GUID")
}

func (s settings) scheme() (int, map[string]any) {
	for i, v := range s.Schemes {
		if name, _ := v["name"].(string); strings.EqualFold(name, managedScheme) {
			return i, v
		}
	}
	return -1, nil
}

func themeEdit(raw []byte, prev snapshot, d *Design) ([]byte, error) {
	v, current, err := parseSettings(raw)
	if err != nil {
		return nil, err
	}
	index, existing := current.scheme()
	original := current
	if prev.Applied != nil {
		_, original, err = parseSettings(prev.Original)
		if err != nil {
			return nil, err
		}
		_, last, err := parseSettings(prev.Applied)
		if err != nil {
			return nil, err
		}
		_, expected := last.scheme()
		if existing == nil || !reflect.DeepEqual(existing, expected) {
			return nil, conflict
		}
	} else if existing != nil {
		return nil, conflict
	}
	i, color, err := current.profile(original.Default)
	if err != nil {
		return nil, err
	}
	if prev.Applied != nil && color != managedScheme {
		return nil, conflict
	}
	if d != nil && !strings.EqualFold(current.Default, original.Default) {
		return nil, errors.New("default profile changed. Restore the theme first")
	}
	colorPath := fmt.Sprintf("/profiles/list/%d/colorScheme", i)
	schemePath := fmt.Sprintf("/schemes/%d", index)
	patch := func(op, path string, value any) error {
		data, err := json.Marshal([]map[string]any{{"op": op, "path": path, "value": value}})
		if err != nil {
			return err
		}
		return v.Patch(data)
	}
	if d == nil {
		_, prior, err := original.profile(original.Default)
		if err != nil {
			return nil, err
		}
		op := "add"
		if prior == nil {
			op = "remove"
		}
		if err = patch(op, colorPath, prior); err != nil {
			return nil, err
		}
		if original.Schemes == nil && len(current.Schemes) == 1 {
			schemePath = "/schemes"
		}
		if err = patch("remove", schemePath, nil); err != nil {
			return nil, err
		}
	} else {
		scheme := d.palette().scheme()
		scheme["name"] = managedScheme
		if err = patch("add", colorPath, managedScheme); err != nil {
			return nil, err
		}
		switch {
		case index >= 0:
			err = patch("replace", schemePath, scheme)
		case v.Find("/schemes") == nil:
			err = patch("add", "/schemes", []any{scheme})
		default:
			err = patch("add", "/schemes/-", scheme)
		}
		if err != nil {
			return nil, err
		}
	}
	v.Format()
	out := v.Pack()
	if bytes.HasPrefix(raw, bom) {
		out = append(bytes.Clone(bom), out...)
	}
	return out, nil
}
