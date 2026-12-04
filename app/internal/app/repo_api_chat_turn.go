package app

import (
	"slices"
	"strings"
	"time"

	"github.com/harvey-withington/bruv-2.0/app/internal/chat"
	"github.com/harvey-withington/bruv-2.0/app/internal/core"
	"github.com/harvey-withington/bruv-2.0/app/internal/llm"
)

// What a turn is given: the prompt (what the model is told about the
// card or the project), its tools, and the model that answers. All of it
// is read before the turn starts, and none of the vault's locks are held
// while the model is waited on: a tool takes the lock it needs for the
// moment it runs.

const (
	// How many calls to the model a turn may make. Six covers a search,
	// a fetch and a summary, or a couple of rounds of card tools and a
	// closing message.
	cardChatCalls    = 6
	projectChatCalls = 5

	// What is said when the calls run out with the model still using
	// tools. It can't claim more: the model may have been reading, not
	// changing.
	cardChatFallback    = "I hit my tool-call limit before I could write a reply. The tools above show what ran — ask again or narrow the request if you'd like a summary."
	projectChatFallback = "I hit my tool-call limit before I could write a reply. The tools above show what ran in your project — ask again or narrow the request if you'd like a summary."
)

// prepareTurn builds the turn that answers history's last message.
func (a *RepoAPI) prepareTurn(engine *chat.Engine, ref chat.ChatRef, draft ChatMessageDraft, history []core.ChatMessage) (chat.Prepared, error) {
	host := a.v.chat
	config, err := host.svc.llm.Config()
	if err != nil {
		return chat.Prepared{}, core.Errorf(core.ErrUnavailable, "the AI's settings can't be read: %v", err)
	}
	task := llm.TaskCardChat
	switch {
	case ref.Kind == chat.KindProject:
		task = llm.TaskProjectChat
	case draft.Populate:
		// "Create with AI": the user never opened this chat, so its
		// changes are made, and by the model that task is given.
		task, config.AIMode = llm.TaskCardPopulate, llm.AIModeEdit
	}

	// The tools act as the model, once it is known which.
	acting := &Tools{RepoAPI: &RepoAPI{v: a.v, repos: a.repos, urls: a.urls}}
	request := ChatToolsRequest{
		Vault: acting, Chat: ref, Mode: config.AIMode, MinConfidence: config.MinConfidence,
		ContextLevel: chat.ContextLevel(draft.ContextLevel),
	}
	turn := chat.Turn{Stage: config.AIMode == llm.AIModeSuggest, Budget: chat.BudgetOf(config)}
	now := host.svc.now()
	if ref.Kind == chat.KindCard {
		request.ProjectID, turn.System, err = a.cardChatContext(ref.ID, config, now)
		turn.MaxIter, turn.Fallback = cardChatCalls, cardChatFallback
	} else {
		request.ProjectID = ref.ID
		turn.System, err = a.projectChatContext(ref.ID, config, request.ContextLevel, now)
		turn.MaxIter, turn.Fallback = projectChatCalls, projectChatFallback
	}
	if err != nil {
		return chat.Prepared{}, err
	}
	if tools := host.toolset(request); tools != nil {
		turn.Tools = tools
	}

	// The model is chosen last, so a router sees the turn as it is.
	choice := llm.ModelRef("")
	if !draft.Populate {
		if choice, err = engine.Store().ModelChoice(ref); err != nil {
			return chat.Prepared{}, err
		}
	}
	selected, err := host.selectModel(llm.SelectRequest{
		Task:          task,
		Choice:        choice,
		UserMessage:   history[len(history)-1].Content,
		ContextTokens: contextTokens(turn.System, history),
		ToolsOffered:  turn.Tools != nil && len(turn.Tools.Definitions()) > 0,
	})
	switch {
	case err != nil:
		return chat.Prepared{}, core.Errorf(core.ErrUnavailable, "the AI's setup can't be used: %v", err)
	case selected == nil:
		return chat.Prepared{}, core.Errorf(core.ErrUnavailable, "the AI isn't set up yet: add a provider and a model in Settings")
	}
	acting.llmActor = selected.Model
	turn.Provider, turn.Model, turn.Route, turn.Cost = selected.Provider, selected.Model, &selected.Decision, selected.Cost
	return chat.Prepared{Turn: turn}, nil
}

// contextTokens estimates what a turn sends: the prompt and everything
// said so far.
func contextTokens(system string, history []core.ChatMessage) int {
	tokens := llm.EstimateTokens(system)
	for _, message := range history {
		tokens += llm.EstimateTokens(message.Content)
	}
	return tokens
}

// chatTypes is the vault's card types as a prompt lists them.
func (a *RepoAPI) chatTypes() []chat.TypeInfo {
	types := a.v.types.ListTypes()
	out := make([]chat.TypeInfo, 0, len(types))
	for _, t := range types {
		info := chat.TypeInfo{ID: t.ID, Label: t.Label, About: strings.TrimSpace(strings.TrimSpace(t.Description) + " " + strings.TrimSpace(t.AIHint))}
		for _, block := range a.v.types.TemplateBlocks(t.ID) {
			if block.Key != "" {
				info.Fields = append(info.Fields, block.Key)
			}
		}
		out = append(out, info)
	}
	return out
}

// cardChatContext is the prompt of a chat about a card, and the project
// the card is filed in ("" when it is filed nowhere).
func (a *RepoAPI) cardChatContext(cardID string, config llm.LLMConfig, now time.Time) (projectID, prompt string, err error) {
	card, err := a.v.repo.GetCard(cardID)
	if err != nil {
		return "", "", err
	}
	h, err := a.v.loaded()
	if err != nil {
		return "", "", err
	}
	c := chat.CardContext{
		Now: now, Mode: config.AIMode, Web: a.v.chat.offersWeb(), UserContext: config.Context,
		Types: a.chatTypes(), Card: *card, MinConfidence: config.MinConfidence,
		VaultName: a.v.repo.Manifest.Name, VaultDescription: a.v.repo.Manifest.Description,
	}
	if filed, ok := h.categories[a.firstCategory(cardID)]; ok {
		c.Filed, projectID = true, filed.ProjectID
		c.BrandInstructions = h.brands[h.projects[filed.ProjectID].BrandID].SystemPrompt
	}
	for _, brand := range h.tree.Brands {
		for _, stream := range brand.Streams {
			for _, project := range stream.Projects {
				path := []string{brand.Name, stream.Name, project.Name}
				for _, category := range project.Categories {
					c.Places = append(c.Places, chat.Place{
						CategoryID: category.ID, Breadcrumb: strings.Join(append(slices.Clone(path), category.Name), " / "),
						Brand: brand.Name, Stream: stream.Name, Project: project.Name, Category: category.Name,
						BrandAbout: brand.Description, StreamAbout: stream.Description, ProjectAbout: project.Description, CatAbout: category.Description,
						AcceptedTypes: category.AcceptedTypes,
					})
				}
				tags, _ := a.v.repo.ListProjectTags(brand.Slug, stream.Slug, project.Slug)
				if len(tags) > 0 && len(project.Categories) > 0 {
					list := chat.TagList{Project: strings.Join(path, " / ")}
					for _, tag := range tags {
						list.Tags = append(list.Tags, tag.Name)
					}
					c.ProjectTags = append(c.ProjectTags, list)
				}
			}
		}
	}
	return projectID, chat.CardPrompt(c), nil
}

// projectChatContext is the prompt of a chat about a project.
func (a *RepoAPI) projectChatContext(projectID string, config llm.LLMConfig, level core.ProjectChatContextLevel, now time.Time) (string, error) {
	project, err := a.v.project(projectID)
	if err != nil {
		return "", err
	}
	h, err := a.v.loaded()
	if err != nil {
		return "", err
	}
	view, err := a.GetProjectView(projectID)
	if err != nil {
		return "", err
	}
	p := chat.ProjectContext{
		Now: now, Mode: config.AIMode, Web: a.v.chat.offersWeb(), UserContext: config.Context,
		Types:     a.chatTypes(),
		VaultName: a.v.repo.Manifest.Name, VaultDescription: a.v.repo.Manifest.Description,
		Brand: h.brands[project.BrandID], Stream: h.streams[project.StreamID].Stream, Project: project.Project,
		Level: level,
	}
	if state, err := a.GetWorkspace(projectID); err == nil && state.Attached {
		p.Workspace = &chat.WorkspaceInfo{Origin: string(state.Workspace.Origin.Kind), Adapter: state.Workspace.Adapter}
		if state.Index != nil {
			p.Workspace.Summary = state.Index.Summary
		}
	}

	// Each card once, however many of the project's categories hold it.
	cards := map[string]*core.Card{}
	for _, category := range view.Categories {
		entry := chat.CategoryCards{Category: category.Category}
		for _, tile := range category.Cards {
			card, seen := cards[tile.ID]
			if !seen {
				if card, err = a.v.repo.GetCard(tile.ID); err != nil {
					continue // gone since the view was read
				}
				cards[tile.ID] = card
			}
			entry.Cards = append(entry.Cards, *card)
		}
		p.Categories = append(p.Categories, entry)
	}
	for _, tag := range view.Tags {
		use := chat.TagUse{ProjectTag: tag}
		for _, card := range cards {
			if slices.Contains(card.ProjectTagIDs, tag.ID) || slices.ContainsFunc(card.Tags, func(name string) bool { return strings.EqualFold(name, tag.Name) }) {
				use.Used++
			}
		}
		p.Tags = append(p.Tags, use)
	}
	return chat.ProjectPrompt(p), nil
}
