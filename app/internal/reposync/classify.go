// Package reposync watches an open repo's folder for changes made outside
// the app (a git pull, Syncthing, an editor) and says what each one
// means, so the service can bring its index and its clients up to date.
// It knows the repo's layout and nothing of the service.
package reposync

import (
	"path"
	"strings"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
)

// Kind is what sort of thing a change on disk touched.
type Kind string

const (
	// Card: a card's own file, cards/<id>.json, was written or removed.
	Card Kind = "card"
	// Comments: a card's comments, cards/<id>.comments.json.
	Comments Kind = "comments"
	// Pins: where a card is filed, pins/<id>/pins.json.
	Pins Kind = "pins"
	// Tree: a brand, stream, project or category, or a folder of them.
	Tree Kind = "tree"
	// ProjectTags: a project's tags, <project>/tags.json.
	ProjectTags Kind = "project-tags"
	// TagColors: the repo-wide tag colours, tags.json.
	TagColors Kind = "tag-colors"
	// CardTypes: the repo's card types and templates, card_types.json.
	CardTypes Kind = "card-types"
	// Lost: the operating system dropped events. Anything may have
	// changed; nothing says what.
	Lost Kind = "lost"
)

// Change is one thing that changed on disk. It is comparable: changes to
// one thing are the same Change, however many files or events it took.
type Change struct {
	Kind Kind
	// CardID is set for Card, Comments and Pins.
	CardID string
	// Brand, Stream and Project are the slugs of the project a
	// ProjectTags change belongs to.
	Brand, Stream, Project string
}

const (
	brandsDir       = "brands"
	cardsDir        = "cards"
	pinsDir         = "pins"
	streamsDir      = "streams"
	projectsDir     = "projects"
	categoriesDir   = "categories"
	templatesDir    = "templates"
	pinsFile        = "pins.json"
	tagsFile        = "tags.json"
	cardTypesFile   = "card_types.json"
	commentsFileExt = ".comments.json"
	tempFileExt     = ".tmp"
)

// Classify says what a change to the file or folder at rel means. rel is
// relative to the repo root and slash-separated. It answers false for
// what no client shows: atomic-write temps, hidden files and folders
// (.bruv, .git, a sync tool's own), agent state, attachment bytes,
// workspace state and anything BRUV did not put there.
func Classify(rel string) (Change, bool) {
	parts := strings.Split(path.Clean(rel), "/")
	for _, part := range parts {
		if strings.HasPrefix(part, ".") {
			return Change{}, false
		}
	}
	name := parts[len(parts)-1]
	if strings.HasSuffix(name, tempFileExt) {
		return Change{}, false
	}

	switch parts[0] {
	case tagsFile:
		return Change{Kind: TagColors}, len(parts) == 1
	case cardTypesFile:
		return Change{Kind: CardTypes}, len(parts) == 1
	case cardsDir:
		if len(parts) != 2 {
			return Change{}, false
		}
		if id, ok := core.CardIDFromFileName(name); ok {
			return Change{Kind: Card, CardID: id}, true
		}
		// Card ids hold no dot, so <id>.sync-conflict-….comments.json and
		// the like are not a card's comments.
		if id, ok := strings.CutSuffix(name, commentsFileExt); ok && id != "" && !strings.Contains(id, ".") {
			return Change{Kind: Comments, CardID: id}, true
		}
	case pinsDir:
		// The folder itself counts: removing the last pin removes it.
		if len(parts) == 2 || (len(parts) == 3 && name == pinsFile) {
			return Change{Kind: Pins, CardID: parts[1]}, true
		}
	case brandsDir:
		return classifyBrands(parts)
	}
	return Change{}, false
}

// classifyBrands classifies a path under brands/:
//
//	brands/<b>/brand.json
//	brands/<b>/streams/<s>/stream.json
//	brands/<b>/streams/<s>/projects/<p>/project.json
//	brands/<b>/streams/<s>/projects/<p>/tags.json
//	brands/<b>/streams/<s>/projects/<p>/categories/<c>.json
//
// The folders along the way count as the tree too: one renamed or
// removed from outside says so only by its own name.
func classifyBrands(parts []string) (Change, bool) {
	tree := Change{Kind: Tree}
	depth := len(parts)
	name := parts[depth-1]
	if depth > 3 && parts[2] != streamsDir {
		return Change{}, false
	}
	if depth > 5 && parts[4] != projectsDir {
		return Change{}, false
	}
	switch depth {
	case 1, 2, 4, 6: // brands, a brand, a stream, a project
		return tree, true
	case 3:
		return tree, name == "brand.json" || name == streamsDir
	case 5:
		return tree, name == "stream.json" || name == projectsDir
	case 7:
		if name == tagsFile {
			return Change{Kind: ProjectTags, Brand: parts[1], Stream: parts[3], Project: parts[5]}, true
		}
		return tree, name == "project.json" || name == categoriesDir
	case 8:
		return tree, parts[6] == categoriesDir && strings.HasSuffix(name, ".json")
	}
	return Change{}, false
}

// File is the one file a change is about, relative to the repo root and
// slash-separated, or "" for a change that is not about one file (Tree,
// Lost).
func (c Change) File() string {
	switch c.Kind {
	case Card:
		return path.Join(cardsDir, c.CardID+core.CardFileExt)
	case Comments:
		return path.Join(cardsDir, c.CardID+commentsFileExt)
	case Pins:
		return path.Join(pinsDir, c.CardID, pinsFile)
	case ProjectTags:
		return path.Join(brandsDir, c.Brand, streamsDir, c.Stream, projectsDir, c.Project, tagsFile)
	case TagColors:
		return tagsFile
	case CardTypes:
		return cardTypesFile
	}
	return ""
}

// watches reports whether the folder at rel (relative to the repo root,
// slash-separated, "." for the root) is one to watch: the root, cards/,
// pins/ and each card's folder in it, and the brands tree. Everything
// else is left alone: hidden folders (.bruv's index and locks, .git, a
// sync tool's versions), attachment bytes, the activity log, and the
// template stores, which can hold thousands of files and, on Windows,
// could not be renamed while watched.
func watches(rel string) bool {
	if rel == "." {
		return true
	}
	parts := strings.Split(rel, "/")
	for _, part := range parts {
		if strings.HasPrefix(part, ".") {
			return false
		}
	}
	switch parts[0] {
	case cardsDir:
		return len(parts) == 1
	case pinsDir:
		return len(parts) <= 2
	case brandsDir:
		// Nothing BRUV shows lies deeper than a project's own folders.
		return len(parts) <= 7 && !(len(parts) >= 3 && parts[2] == templatesDir)
	}
	return false
}
