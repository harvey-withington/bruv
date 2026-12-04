package importer

import (
	"cmp"
	"slices"
	"strings"

	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/repo"
)

// ArchiveMode says what becomes of a board's closed (archived) lists and
// cards.
type ArchiveMode string

const (
	// ArchiveSeparate keeps them apart: a closed list becomes a category
	// named "Archive: <list>", and a closed card of an open list goes to
	// one "Archive" category at the end.
	ArchiveSeparate ArchiveMode = "archive"
	// ArchiveSkip leaves them out.
	ArchiveSkip ArchiveMode = "skip"
	// ArchiveInline imports them where they were, as if open.
	ArchiveInline ArchiveMode = "inline"
)

// ParseArchiveMode reads an archive mode; none given means
// ArchiveSeparate.
func ParseArchiveMode(mode string) (ArchiveMode, error) {
	switch ArchiveMode(strings.ToLower(strings.TrimSpace(mode))) {
	case "", ArchiveSeparate:
		return ArchiveSeparate, nil
	case ArchiveSkip:
		return ArchiveSkip, nil
	case ArchiveInline:
		return ArchiveInline, nil
	}
	return "", core.Errorf(core.ErrInvalid, "%q is not a way to treat archived cards: use archive, skip or inline", mode)
}

const (
	// archiveCategory is the category closed cards of open lists go to.
	archiveCategory = "Archive"
	// archivePrefix goes before the name of a closed list's category.
	archivePrefix = "Archive: "
	// fallbackProject and fallbackList stand in for a name the vault
	// can't make a folder name of (one with no Latin letter or digit).
	fallbackProject = "Trello board"
	fallbackList    = "List"
	// fallbackFirstCategory is the one category of a project whose board
	// brought none.
	fallbackFirstCategory = "Ideas"
)

// BoardOptions tunes a board import.
type BoardOptions struct {
	Archive ArchiveMode
	Access  Access
	// FirstCategory names the category the project is given when the
	// board brings none: a project always has one.
	FirstCategory string
}

// BoardResult says what importing a board did.
type BoardResult struct {
	Project *core.Project
	// CategoryIDs are the project's categories, in order.
	CategoryIDs []string
	Cards       int
	Tags        int
	Comments    int
	// Attachments counts the uploads downloaded; LinkedAttachments, those
	// that couldn't be and were kept as links.
	Attachments       int
	LinkedAttachments int
	// Archived counts the closed cards, and cards of closed lists, that
	// were imported; SkippedClosed, the cards that were left out.
	Archived      int
	SkippedClosed int
}

// ImportBoard writes a Trello board into a stream as a new project, or
// writes nothing: a failure part-way takes the project and its cards
// away again. Nothing that was in the vault is changed, but for tags
// that had no colour being given their Trello one.
func ImportBoard(r *repo.Repository, brandSlug, streamSlug string, board *Board, opts BoardOptions) (*BoardResult, error) {
	in := &boardImport{
		r: r, brand: brandSlug, stream: streamSlug, board: board, opts: opts,
		result:   &BoardResult{CategoryIDs: []string{}},
		category: map[string]string{},
		archived: map[string]bool{},
		tagID:    map[string]string{},
		tagName:  map[string]string{},
	}
	if err := in.run(); err != nil {
		in.undo()
		return nil, err
	}
	return in.result, nil
}

// boardImport is one board import in flight.
type boardImport struct {
	r             *repo.Repository
	brand, stream string
	board         *Board
	opts          BoardOptions
	result        *BoardResult

	project string // slug; "" until the project is made
	cards   []string
	// category is the category each list became, by the list's id;
	// archived marks the lists that were closed.
	category map[string]string
	archived map[string]bool
	// catchAll is the category for closed cards of open lists, once one
	// has been needed.
	catchAll string
	// tagID and tagName are the project tag each label became, by the
	// label's id.
	tagID, tagName map[string]string
}

func (in *boardImport) run() error {
	if err := in.createProject(); err != nil {
		return err
	}
	if err := in.createTags(); err != nil {
		return err
	}
	if err := in.createCategories(); err != nil {
		return err
	}
	if err := in.createCards(); err != nil {
		return err
	}
	if len(in.result.CategoryIDs) == 0 {
		_, err := in.addCategory(cmp.Or(clean(in.opts.FirstCategory), fallbackFirstCategory))
		return err
	}
	return nil
}

// undo takes away what a failed import made.
func (in *boardImport) undo() {
	for _, id := range in.cards {
		_ = in.r.DeleteCard(id)
	}
	if in.project != "" {
		_ = in.r.DeleteProject(in.brand, in.stream, in.project)
	}
}

func (in *boardImport) createProject() error {
	name := clean(in.board.Name)
	project, err := in.r.CreateProject(in.brand, in.stream, sluggable(name, fallbackProject))
	if err != nil {
		return err
	}
	in.project = project.Slug
	project, err = in.r.UpdateProject(in.brand, in.stream, in.project, func(p *core.Project) {
		p.Name = name
		p.Description = strings.TrimSpace(repo.SanitizeText(in.board.Desc))
	})
	if err != nil {
		return err
	}
	in.result.Project = project

	members := make([]core.ProjectMember, 0, len(in.board.Members))
	for _, member := range in.board.Members {
		members = append(members, core.ProjectMember{ID: member.ID, FullName: clean(member.FullName), Username: clean(member.Username)})
	}
	if len(members) == 0 {
		return nil
	}
	return in.r.SaveProjectMembers(in.brand, in.stream, in.project, members)
}

// sluggable is the name, or the stand-in when the vault can't make a
// folder name of it. What is made under the stand-in is given its real
// name straight after.
func sluggable(name, standIn string) string {
	if repo.Slugify(name) == "" {
		return standIn
	}
	return name
}

// createTags makes a project tag of every label that has a name or a
// colour. Labels that come to the same name share one tag: Trello allows
// two of a name, a project doesn't.
func (in *boardImport) createTags() error {
	made := map[string]core.ProjectTag{} // by lower-cased name
	for _, label := range in.board.Labels {
		name := tagName(label)
		if name == "" {
			continue
		}
		tag, ok := made[strings.ToLower(name)]
		if !ok {
			tags, err := in.r.CreateProjectTag(in.brand, in.stream, in.project, name, tagColor(label.Color))
			if err != nil {
				return err
			}
			tag = tags[len(tags)-1]
			made[strings.ToLower(name)] = tag
			in.result.Tags++
		}
		in.tagID[label.ID], in.tagName[label.ID] = tag.ID, tag.Name
	}
	carryTagColors(in.r, in.board.Labels)
	return nil
}

// createCategories makes a category of each open list, in Trello's
// order, then of each closed list if the mode keeps them.
func (in *boardImport) createCategories() error {
	lists := slices.Clone(in.board.Lists)
	slices.SortStableFunc(lists, func(a, b List) int {
		return cmp.Or(compareBool(a.Closed, b.Closed), cmp.Compare(a.Pos, b.Pos))
	})
	for _, list := range lists {
		name := clean(list.Name)
		if list.Closed {
			in.archived[list.ID] = true
			switch in.opts.Archive {
			case ArchiveSkip:
				continue
			case ArchiveSeparate:
				name = archivePrefix + name
			}
		}
		id, err := in.addCategory(name)
		if err != nil {
			return err
		}
		in.category[list.ID] = id
	}
	return nil
}

// compareBool orders false before true.
func compareBool(a, b bool) int {
	switch {
	case a == b:
		return 0
	case b:
		return -1
	}
	return 1
}

// addCategory adds a category at the end of the project.
func (in *boardImport) addCategory(name string) (string, error) {
	position := len(in.result.CategoryIDs)
	category, err := in.r.CreateCategory(in.brand, in.stream, in.project, sluggable(name, fallbackList), position)
	if err != nil {
		return "", err
	}
	if name != "" && category.Name != name {
		if _, err := in.r.UpdateCategory(in.brand, in.stream, in.project, category.Slug, func(c *core.Category) { c.Name = name }); err != nil {
			return "", err
		}
	}
	in.result.CategoryIDs = append(in.result.CategoryIDs, category.ID)
	return category.ID, nil
}

// createCards writes the board's cards, each list's in Trello's order.
func (in *boardImport) createCards() error {
	cards := slices.Clone(in.board.Cards)
	slices.SortStableFunc(cards, func(a, b Card) int {
		return cmp.Or(cmp.Compare(a.IDList, b.IDList), cmp.Compare(a.Pos, b.Pos))
	})
	history := newHistory(in.board.Actions, "")
	next := map[string]int{} // the next free position in each category
	for _, card := range cards {
		categoryID, archived, err := in.categoryFor(card)
		if err != nil {
			return err
		}
		if categoryID == "" {
			in.result.SkippedClosed++
			continue
		}
		write := cardWrite{
			card:       card,
			checklists: in.board.Checklists,
			history:    history,
			tags:       []string{},
			tagIDs:     []string{},
			categoryID: categoryID,
			position:   next[categoryID],
		}
		for _, labelID := range card.IDLabels {
			if id, ok := in.tagID[labelID]; ok && !slices.Contains(write.tagIDs, id) {
				write.tagIDs = append(write.tagIDs, id)
				write.tags = append(write.tags, in.tagName[labelID])
			}
		}
		written, err := writeCard(in.r, write, in.opts.Access)
		if err != nil {
			return err
		}
		in.cards = append(in.cards, written.Card.ID)
		next[categoryID]++
		in.result.Cards++
		in.result.Comments += written.Comments
		in.result.Attachments += written.Attachments
		in.result.LinkedAttachments += len(written.LinkedAttachments)
		if archived {
			in.result.Archived++
		}
	}
	return nil
}

// categoryFor is the category a card goes in ("" to leave it out), and
// whether it comes in as archived: closed itself, or of a closed list.
func (in *boardImport) categoryFor(card Card) (categoryID string, archived bool, err error) {
	listCategory, listKnown := in.category[card.IDList]
	archived = card.Closed || in.archived[card.IDList]
	switch {
	case !listKnown:
		// The list was left out, or the export doesn't have it.
		return "", false, nil
	case !card.Closed:
		return listCategory, archived, nil
	case in.opts.Archive == ArchiveSkip:
		return "", false, nil
	case in.opts.Archive == ArchiveSeparate && !in.archived[card.IDList]:
		if in.catchAll == "" {
			if in.catchAll, err = in.addCategory(archiveCategory); err != nil {
				return "", false, err
			}
		}
		return in.catchAll, true, nil
	}
	return listCategory, true, nil
}
