package mcp

import "github.com/harvey-withington/bruv-2.0/app/internal/app"

// effect is what a tool does to the vault. The zero value is a tool
// nobody classified, and fails safe: it counts as a write and is listed
// with no annotations, so a client assumes the worst.
type effect int

const (
	effectUnclassified effect = iota
	effectRead                // changes nothing
	effectAdd                 // only adds (a card, a comment); again adds again
	effectAddOnce             // only adds, and again changes nothing more (tags, pins)
	effectReplace             // overwrites or removes a value; again changes nothing more
	// effectRun starts something that runs on by itself and can reach
	// outside the vault (an agent's run, through the agent's own tools).
	effectRun
)

// tool is one tool: what it does to the vault, and how it runs. What run
// returns is the tool's answer as JSON, unless it is a Result, which is
// the answer whole (an embedded file); an error is the answer of a tool
// that failed.
type tool struct {
	effect effect
	run    func(v *app.Tools, a args) (any, error)
}

// registry is every tool this server offers, by name. Definitions holds
// what each is told to a client; the tests keep the two in step. The
// tools of 1.0 that are not here yet are in unported.go.
//
// Overwriting a value counts as destructive: the MCP spec keeps
// destructiveHint false for tools that only add, so set_* and update_card
// are effectReplace though nothing is deleted outright.
var registry = map[string]tool{
	// Finding and reading
	"list_brands":     {effectRead, listBrands},
	"list_streams":    {effectRead, listStreams},
	"list_projects":   {effectRead, listProjects},
	"list_categories": {effectRead, listCategories},
	"list_card_types": {effectRead, listCardTypes},
	"list_cards":      {effectRead, listCards},
	"search_cards":    {effectRead, searchCards},
	"recent_cards":    {effectRead, recentCards},
	"get_card":        {effectRead, getCard},
	// Creating
	"create_brand":     {effectAdd, createBrand},
	"create_stream":    {effectAdd, createStream},
	"create_project":   {effectAdd, createProject},
	"create_category":  {effectAdd, createCategory},
	"create_card":      {effectAdd, createCard},
	"create_card_type": {effectAdd, createCardType},
	// Changing a card
	"set_card_title":       {effectReplace, setCardTitle},
	"set_card_description": {effectReplace, setCardDescription},
	"set_card_type":        {effectReplace, setCardType},
	"set_card_due_date":    {effectReplace, setCardDueDate},
	"add_card_tags":        {effectAddOnce, addCardTags},
	"remove_card_tags":     {effectReplace, removeCardTags},
	"add_card_blocks":      {effectAdd, addCardBlocks},
	"add_checklist_items":  {effectAdd, addChecklistItems},
	"set_card_fields":      {effectReplace, setCardFields},
	"update_card":          {effectReplace, updateCard},
	// Filing
	"pin_card":   {effectAddOnce, pinCard},
	"unpin_card": {effectReplace, unpinCard}, // unpinning the last pin takes the card off every project
	"move_card":  {effectReplace, moveCard},
	// Projects, their tags and categories
	"update_project":     {effectReplace, updateProject},
	"create_project_tag": {effectAdd, createProjectTag},
	"update_project_tag": {effectReplace, updateProjectTag},
	"delete_project_tag": {effectReplace, deleteProjectTag},
	"update_category":    {effectReplace, updateCategory},
	"delete_category":    {effectReplace, deleteCategory},
	// Workspaces and folder templates
	"workspace_index":     {effectRead, workspaceIndex},
	"workspace_status":    {effectRead, workspaceStatus},
	"workspace_read_file": {effectRead, workspaceReadFile},
	"read_card_file":      {effectRead, readCardFile},
	"template_list":       {effectRead, templateList},
	"template_params":     {effectRead, templateParams},
	// Attachments and comments
	"add_card_attachment": {effectAdd, addCardAttachment},
	"get_card_attachment": {effectRead, getCardAttachment},
	"add_card_comment":    {effectAdd, addCardComment},
	"list_card_comments":  {effectRead, listCardComments},
	// Agents
	"get_card_agent":       {effectRead, getCardAgent},
	"configure_card_agent": {effectReplace, configureCardAgent},
	"run_card_agent":       {effectRun, runCardAgent},
}

// IsWrite reports whether a tool changes the vault. A chat whose changes
// are reviewed before they are made stages exactly these.
func IsWrite(name string) bool { return registry[name].effect != effectRead }

// annotations is a tool's effect as MCP annotations, every hint spelled
// out so no client falls back on a default; nil when unclassified.
func annotations(e effect) *Annotations {
	if e == effectUnclassified {
		return nil
	}
	readOnly := e == effectRead
	destructive := e == effectReplace || e == effectRun
	idempotent := e != effectAdd && e != effectRun
	openWorld := e == effectRun
	return &Annotations{
		ReadOnlyHint:    &readOnly,
		DestructiveHint: &destructive,
		IdempotentHint:  &idempotent,
		OpenWorldHint:   &openWorld,
	}
}
