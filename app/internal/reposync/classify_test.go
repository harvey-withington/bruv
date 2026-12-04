package reposync

import "testing"

func TestClassify(t *testing.T) {
	tree := Change{Kind: Tree}
	none := Change{}
	for rel, want := range map[string]Change{
		// cards
		"cards/abc-123.json":                      {Kind: Card, CardID: "abc-123"},
		"cards/abc-123.comments.json":             {Kind: Comments, CardID: "abc-123"},
		"cards/abc-123.agent.json":                none, // run state: noisy, and no client shows it from here
		"cards/abc-123.messages.json":             none,
		"cards/abc-123.json.tmp":                  none,
		"cards/abc-123.json.1234.tmp":             none,
		"cards/abc-123.sync-conflict-2026.json":   none,
		"cards/abc.sync-conflict-1.comments.json": none,
		"cards/.syncthing.abc-123.json.tmp":       none,
		"cards/.comments.json":                    none,
		"cards/notes.txt":                         none,
		"cards/deeper/abc-123.json":               none,
		"cards":                                   none,

		// pins
		"pins/abc-123/pins.json":     {Kind: Pins, CardID: "abc-123"},
		"pins/abc-123":               {Kind: Pins, CardID: "abc-123"}, // the folder goes with the last pin
		"pins/abc-123/pins.json.tmp": none,
		"pins/abc-123/other.json":    none,
		"pins":                       none,

		// the root
		"tags.json":           {Kind: TagColors},
		"card_types.json":     {Kind: CardTypes},
		"card_types.json.tmp": none,
		"manifest.json":       none,
		"mcp_servers.json":    none,
		"capture_prefs.json":  none,
		".gitignore":          none,
		"tags.json/odd":       none,

		// the hierarchy
		"brands":                                                           tree,
		"brands/acme":                                                      tree,
		"brands/acme/brand.json":                                           tree,
		"brands/acme/streams":                                              tree,
		"brands/acme/logo.png":                                             none,
		"brands/acme/templates":                                            none,
		"brands/acme/templates/x/y.json":                                   none,
		"brands/acme/streams/apps":                                         tree,
		"brands/acme/streams/apps/stream.json":                             tree,
		"brands/acme/streams/apps/projects":                                tree,
		"brands/acme/streams/apps/projects/bruv":                           tree,
		"brands/acme/streams/apps/projects/bruv/project.json":              tree,
		"brands/acme/streams/apps/projects/bruv/categories":                tree,
		"brands/acme/streams/apps/projects/bruv/categories/to-do.json":     tree,
		"brands/acme/streams/apps/projects/bruv/categories/to-do.json.tmp": none,
		"brands/acme/streams/apps/projects/bruv/categories/notes.txt":      none,
		"brands/acme/streams/apps/projects/bruv/tags.json":                 {Kind: ProjectTags, Brand: "acme", Stream: "apps", Project: "bruv"},
		"brands/acme/streams/apps/projects/bruv/members.json":              none,
		"brands/acme/streams/apps/projects/bruv/workspace":                 none,
		"brands/acme/streams/apps/projects/bruv/workspace/workspace.json":  none,
		"brands/acme/streams/apps/projects/bruv/workspace/index.json":      none,
		"brands/acme/streams/apps/projects/bruv/categories/a/b.json":       none,
		// the right depth under the wrong folder
		"brands/acme/other/apps/stream.json":                      none,
		"brands/acme/streams/apps/other/bruv/project.json":        none,
		"brands/acme/streams/apps/other/bruv/tags.json":           none,
		"brands/acme/streams/apps/projects/bruv/other/to-do.json": none,
		"brands/acme/streams/apps/projects/bruv/.stfolder/x.json": none,

		// never BRUV's to report
		".bruv/index.db":           none,
		".bruv/instance.lock":      none,
		".git/HEAD":                none,
		".stversions/cards/a.json": none,
		"attachments/abc-123/f1":   none,
		"activity/someone.jsonl":   none,
		"templates/starter/a.json": none,
		"types/custom.json":        none,
		"somewhere/else.json":      none,
	} {
		got, ok := Classify(rel)
		if ok != (want != none) || (ok && got != want) {
			t.Errorf("Classify(%q) = %+v, %v; want %+v", rel, got, ok, want)
		}
	}
}

// File and Classify agree: the file a change names classifies as that
// change.
func TestFileIsTheFileThatClassifiesAsTheChange(t *testing.T) {
	for _, change := range []Change{
		{Kind: Card, CardID: "abc-123"},
		{Kind: Comments, CardID: "abc-123"},
		{Kind: Pins, CardID: "abc-123"},
		{Kind: ProjectTags, Brand: "acme", Stream: "apps", Project: "bruv"},
		{Kind: TagColors},
		{Kind: CardTypes},
	} {
		file := change.File()
		if got, ok := Classify(file); !ok || got != change {
			t.Errorf("%+v names %q, which classifies as %+v, %v", change, file, got, ok)
		}
	}
	for _, change := range []Change{{Kind: Tree}, {Kind: Lost}} {
		if file := change.File(); file != "" {
			t.Errorf("%+v is not about one file, yet names %q", change, file)
		}
	}
}

func TestWatches(t *testing.T) {
	for rel, want := range map[string]bool{
		".":                                      true,
		"cards":                                  true,
		"pins":                                   true,
		"pins/abc-123":                           true,
		"pins/abc-123/deeper":                    false,
		"brands":                                 true,
		"brands/acme":                            true,
		"brands/acme/streams":                    true,
		"brands/acme/streams/apps/projects":      true,
		"brands/acme/streams/apps/projects/bruv": true,
		"brands/acme/streams/apps/projects/bruv/categories":  true,
		"brands/acme/streams/apps/projects/bruv/workspace":   true, // unclassified for now, small, and wanted once workspaces land
		"brands/acme/streams/apps/projects/bruv/workspace/x": false,
		"brands/acme/templates":                              false,
		"brands/acme/templates/starter":                      false,
		"brands/acme/.stfolder":                              false,
		"templates":                                          false,
		"templates/starter":                                  false,
		"attachments":                                        false,
		"attachments/abc-123":                                false,
		"activity":                                           false,
		"types":                                              false,
		".bruv":                                              false,
		".bruv/cache":                                        false,
		".git":                                               false,
		".git/objects":                                       false,
		".stversions":                                        false,
		"cards/deeper":                                       false,
		"node_modules":                                       false,
	} {
		if got := watches(rel); got != want {
			t.Errorf("watches(%q) = %v, want %v", rel, got, want)
		}
	}
}
