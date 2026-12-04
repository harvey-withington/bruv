package app

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// nullLists walks a value an API returned and names every list or map in
// it that would reach a client as null: nil, and not left out when empty.
// The generated contract types those as arrays and records, so a client
// that trusts it would fall over on the first one.
func nullLists(v reflect.Value, path string, found *[]string) {
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			nullLists(v.Elem(), path, found)
		}
	case reflect.Struct:
		t := v.Type()
		for i := range t.NumField() {
			field := t.Field(i)
			tag := field.Tag.Get("json")
			if !field.IsExported() || tag == "-" {
				continue
			}
			name, opts, _ := strings.Cut(tag, ",")
			if name == "" {
				name = field.Name
			}
			value := v.Field(i)
			if (value.Kind() == reflect.Slice || value.Kind() == reflect.Map) && value.IsNil() {
				if !strings.Contains(opts, "omitempty") && !strings.Contains(opts, "omitzero") {
					*found = append(*found, path+"."+name)
				}
				continue
			}
			if field.Anonymous && tag == "" {
				nullLists(value, path, found)
				continue
			}
			nullLists(value, path+"."+name, found)
		}
	case reflect.Slice, reflect.Array:
		for i := range v.Len() {
			nullLists(v.Index(i), path+"[]", found)
		}
	case reflect.Map:
		for _, key := range v.MapKeys() {
			nullLists(v.MapIndex(key), path+"{}", found)
		}
	}
}

func wantNoNullLists(t *testing.T, name string, result any) {
	t.Helper()
	var found []string
	nullLists(reflect.ValueOf(result), name, &found)
	if len(found) > 0 {
		t.Errorf("%s would send null where the contract says a list: %v", name, found)
	}
}

func TestNullListsAreFound(t *testing.T) {
	type inner struct {
		Tags []string `json:"tags"`
		Skip []string `json:"skip,omitempty"`
	}
	type outer struct {
		Items  []inner        `json:"items"`
		Colors map[string]int `json:"colors"`
		Full   []string       `json:"full"`
	}
	var found []string
	nullLists(reflect.ValueOf(outer{Items: []inner{{}}, Full: []string{}}), "outer", &found)
	same(t, found, "outer.items[].tags", "outer.colors")
}

// With nothing in them yet, a machine, a vault, a project and a card
// still answer with lists.
func TestNothingYetIsAnEmptyListNotNull(t *testing.T) {
	svc, _ := newService(t)
	server := svc.Server()
	wantNoNullLists(t, "ListRepos", server.ListRepos())
	wantNoNullLists(t, "ListNotifications", must(server.ListNotifications())(t))
	wantNoNullLists(t, "GetPreferences", must(server.GetPreferences())(t))
	wantNoNullLists(t, "GetNotifyConfig", must(server.GetNotifyConfig())(t))
	wantNoNullLists(t, "ListPairingRequests", server.ListPairingRequests())

	info := must(server.CreateRepo(RepoDraft{Path: filepath.Join(t.TempDir(), "vault"), Name: "Vault"}))(t)
	wantNoNullLists(t, "CreateRepo", info)
	api := must(svc.Repo(info.ID))(t)
	wantNoNullLists(t, "GetTree (empty vault)", must(api.GetTree())(t))
	wantNoNullLists(t, "ListUnfiledCards", must(api.ListUnfiledCards())(t))
	wantNoNullLists(t, "ListRecentCards", must(api.ListRecentCards(0))(t))
	wantNoNullLists(t, "ListActivity", must(api.ListActivity(0))(t))
	wantNoNullLists(t, "ListCardTypes", must(api.ListCardTypes())(t))
	wantNoNullLists(t, "ListCardTemplates", must(api.ListCardTemplates())(t))
	wantNoNullLists(t, "GetTagColors", must(api.GetTagColors())(t))
	wantNoNullLists(t, "SearchCards", must(api.SearchCards("nothing", 0))(t))

	brand := must(api.CreateBrand("Brand"))(t)
	wantNoNullLists(t, "CreateBrand", brand)
	wantNoNullLists(t, "GetTree (a brand)", must(api.GetTree())(t))
	stream := must(api.CreateStream(brand.ID, "Stream"))(t)
	wantNoNullLists(t, "CreateStream", stream)
	wantNoNullLists(t, "GetTree (a stream)", must(api.GetTree())(t))
	project := must(api.CreateProject(stream.ID, "Project"))(t)
	wantNoNullLists(t, "CreateProject", project)
	view := must(api.GetProjectView(project.ID))(t)
	wantNoNullLists(t, "GetProjectView", view)
	wantNoNullLists(t, "GetTree (a project)", must(api.GetTree())(t))

	card := must(api.CreateCard(CardDraft{Title: "Card", CategoryID: view.Categories[0].ID}))(t)
	wantNoNullLists(t, "CreateCard", card)
	wantNoNullLists(t, "GetCard", must(api.GetCard(card.ID))(t))
	wantNoNullLists(t, "ListCardComments", must(api.ListCardComments(card.ID))(t))
	wantNoNullLists(t, "GetProjectView (a card)", must(api.GetProjectView(project.ID))(t))
	wantNoNullLists(t, "ListRecentCards (a card)", must(api.ListRecentCards(0))(t))
	wantNoNullLists(t, "ListActivity (a card)", must(api.ListActivity(0))(t))
	unfiled := must(api.CreateCard(CardDraft{Title: "Loose"}))(t)
	wantNoNullLists(t, "GetCard (unfiled)", must(api.GetCard(unfiled.ID))(t))
	wantNoNullLists(t, "ListRecentCards (unfiled)", must(api.ListRecentCards(0))(t))
}
