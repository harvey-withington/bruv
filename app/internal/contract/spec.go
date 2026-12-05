// Package contract generates the TypeScript side of BRUV's API from the Go
// side, so the two cannot drift: the types, one interface per scope, and
// the list of method names the client and its mock are built from.
// contract_test.go fails when the generated file is out of date.
package contract

const module = "github.com/harvey-withington/bruv-2.0/app"

// Output is the generated file, relative to the app folder.
const Output = "frontend/src/lib/api/contract.gen.ts"

// Scope is one API type: its exported methods become one TypeScript
// interface, reached the way the scope's name says.
type Scope struct {
	Name    string // "server": names the interface (ServerApi) and the method list
	Package string
	Type    string
}

// TypeRef names a type to declare even though no method mentions it.
type TypeRef struct {
	Package string
	Type    string
}

// Feed is one event feed: the topics of its sources together.
type Feed struct {
	Name    string // "repo": names the interface (RepoEvents)
	Sources []TopicSource
}

// TopicSource is the topics one package gives a feed: every string
// constant whose name starts with Prefix is a topic, and the type named
// by the rest (TopicCardUpdated, CardUpdated) is what it carries.
type TopicSource struct {
	Package string
	Prefix  string // "Topic" when empty
}

// Spec is what to generate.
type Spec struct {
	Scopes []Scope
	Extra  []TypeRef
	Events []Feed
}

// BRUV is the app's contract. A new API type is added here once; a new
// method on an existing one needs nothing but `npm run generate`.
var BRUV = Spec{
	Scopes: []Scope{
		{Name: "server", Package: module + "/internal/app", Type: "ServerAPI"},
		{Name: "repo", Package: module + "/internal/app", Type: "RepoAPI"},
		{Name: "shell", Package: module + "/internal/bridge", Type: "Shell"},
	},
	Events: []Feed{
		{Name: "repo", Sources: []TopicSource{{Package: module + "/internal/app"}}},
		{Name: "server", Sources: []TopicSource{
			{Package: module + "/internal/devices"},
			{Package: module + "/internal/app", Prefix: "ServerTopic"},
		}},
	},
	Extra: []TypeRef{
		{Package: module + "/internal/core", Type: "ErrorCode"},
	},
}

// Verbs are the words a method name may start with, so the same act has
// the same name everywhere (List, never Fetch or Load; Delete, never
// Remove). Add one only when none of these says it.
var Verbs = []string{"List", "Get", "Create", "Update", "Delete", "Copy", "Move", "Reorder", "Pin", "Unpin", "Export", "Import", "Apply", "Search"}
