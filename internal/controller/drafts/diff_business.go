package drafts

import (
	"encoding/json"
	"reflect"

	"github.com/wcyws/xui/internal/controller/clients"
)

func compareBusiness(before, after FrozenCompilation) ([]BusinessChange, error) {
	changes := make([]BusinessChange, 0)
	for _, group := range []struct {
		section       string
		before, after any
	}{
		{"core", before.Draft.Document.Core, after.Draft.Document.Core},
		{"raw_patch", before.Draft.Document.RawPatch, after.Draft.Document.RawPatch},
	} {
		if err := appendBusiness(group.section, "", group.before, true, group.after, true, &changes); err != nil {
			return nil, err
		}
	}
	for _, group := range []struct {
		section       string
		before, after []diffObject
		ordered       bool
	}{
		{"inbounds", inboundDiffObjects(before.Draft.Document.Inbounds), inboundDiffObjects(after.Draft.Document.Inbounds), true},
		{"outbounds", outboundDiffObjects(before.Draft.Document.Outbounds), outboundDiffObjects(after.Draft.Document.Outbounds), true},
		{"bindings", bindingDiffObjects(before.Bindings), bindingDiffObjects(after.Bindings), false},
		{"clients", clientDiffObjects(before.Clients), clientDiffObjects(after.Clients), false},
	} {
		if err := compareBusinessObjects(group.section, group.before, group.after, group.ordered, &changes); err != nil {
			return nil, err
		}
	}
	return changes, nil
}

type diffObject struct {
	id    string
	value any
}

func inboundDiffObjects(inputs []InboundConfig) []diffObject {
	out := make([]diffObject, 0, len(inputs))
	for _, input := range inputs {
		out = append(out, diffObject{input.ID, input})
	}
	return out
}
func outboundDiffObjects(inputs []OutboundConfig) []diffObject {
	out := make([]diffObject, 0, len(inputs))
	for _, input := range inputs {
		out = append(out, diffObject{input.ID, input})
	}
	return out
}
func bindingDiffObjects(inputs []clients.NodeClientBinding) []diffObject {
	out := make([]diffObject, 0, len(inputs))
	for _, input := range inputs {
		value := struct {
			NodeID, ClientID string
			InboundIDs       []string
			Enabled          bool
		}{input.NodeID, input.ClientID, input.InboundIDs, input.Enabled}
		out = append(out, diffObject{input.ClientID, value})
	}
	return out
}
func clientDiffObjects(inputs []clients.GlobalClient) []diffObject {
	out := make([]diffObject, 0, len(inputs))
	for _, input := range inputs {
		value := struct{ Name, Email, VLESSUUID, HY2Auth, XrayUserStatIdentity string }{input.Name, input.Email, input.VLESSUUID, input.HY2Auth, input.XrayUserStatIdentity}
		out = append(out, diffObject{input.ID, value})
	}
	return out
}

func compareBusinessObjects(section string, before, after []diffObject, ordered bool, changes *[]BusinessChange) error {
	oldObjects, newObjects := make(map[string]any, len(before)), make(map[string]any, len(after))
	oldOrder, newOrder := make([]string, 0, len(before)), make([]string, 0, len(after))
	for _, object := range before {
		oldObjects[object.id] = object.value
		oldOrder = append(oldOrder, object.id)
	}
	for _, object := range after {
		newObjects[object.id] = object.value
		newOrder = append(newOrder, object.id)
	}
	for _, id := range sortedKeys(oldObjects, newObjects) {
		oldValue, hadBefore := oldObjects[id]
		newValue, hasAfter := newObjects[id]
		if err := appendBusiness(section, id, oldValue, hadBefore, newValue, hasAfter, changes); err != nil {
			return err
		}
	}
	if ordered && !reflect.DeepEqual(oldOrder, newOrder) {
		oldRaw, _ := json.Marshal(oldOrder)
		newRaw, _ := json.Marshal(newOrder)
		*changes = append(*changes, BusinessChange{Section: section, Change: Change{Operation: "replace", Path: "/order", Before: oldRaw, After: newRaw}})
	}
	return nil
}

func appendBusiness(section, id string, before any, hadBefore bool, after any, hasAfter bool, changes *[]BusinessChange) error {
	var oldValue, newValue any
	if hadBefore {
		value, err := businessJSON(before)
		if err != nil {
			return err
		}
		oldValue = value
	}
	if hasAfter {
		value, err := businessJSON(after)
		if err != nil {
			return err
		}
		newValue = value
	}
	fields := make([]Change, 0)
	compareValue("", oldValue, hadBefore, newValue, hasAfter, &fields)
	for _, field := range fields {
		*changes = append(*changes, BusinessChange{Section: section, ObjectID: id, Change: field})
	}
	return nil
}

func businessJSON(value any) (any, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	return decodeDiffJSON(raw)
}
