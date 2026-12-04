package foldertemplate

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func ptr(s string) *string { return &s }

func param(name string) Parameter {
	return Parameter{Name: name, Type: "text", Prompt: ptr(name + "?"), ReplaceInFileNames: true, ReplaceInFiles: true}
}

// makeTemplate builds a template folder named rootName holding files (a
// key ending in "/" is a folder).
func makeTemplate(t *testing.T, rootName string, tpl Template, files map[string]string) *Template {
	t.Helper()
	dir := filepath.Join(t.TempDir(), rootName)
	if err := Save(&tpl, dir); err != nil {
		t.Fatal(err)
	}
	for rel, content := range files {
		abs := filepath.Join(dir, filepath.FromSlash(rel))
		if strings.HasSuffix(rel, "/") {
			if err := os.MkdirAll(abs, 0o755); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(abs, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	loaded, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	return loaded
}

func read(t *testing.T, path ...string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(path...))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestLoadReadsTheCSharpAppsPascalCase(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ConfigDir), 0o755); err != nil {
		t.Fatal(err)
	}
	descriptor := `{"Name":"Video","Description":"d","DefaultTargetPath":"../Episodes","Parameters":[
		{"Name":"videoName","Type":"text","Prompt":"Name?","Match":"\\{videoName\\}","ReplaceInFileNames":true,"ReplaceInFiles":true},
		{"Name":"channel","Type":"text","Prompt":null,"DefaultValue":"OOP","ReplaceInFiles":true}]}`
	if err := os.WriteFile(filepath.Join(dir, ConfigDir, ConfigFile), []byte(descriptor), 0o644); err != nil {
		t.Fatal(err)
	}
	tpl, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if tpl.Name != "Video" || tpl.DefaultTargetPath != "../Episodes" || len(tpl.Parameters) != 2 {
		t.Fatalf("loaded %+v", tpl)
	}
	if p := tpl.Parameters[0]; p.Internal() || !p.ReplaceInFileNames || *p.Match != `\{videoName\}` {
		t.Errorf("videoName = %+v", p)
	}
	if p := tpl.Parameters[1]; !p.Internal() || *p.DefaultValue != "OOP" {
		t.Errorf("channel = %+v", p)
	}
	if issues := tpl.Validate(); len(issues) != 0 {
		t.Errorf("Validate = %v", issues)
	}
}

func TestLoadSaysWhenAFolderIsNotATemplate(t *testing.T) {
	if _, err := Load(t.TempDir()); !errors.Is(err, ErrNotATemplate) {
		t.Errorf("err = %v, want ErrNotATemplate", err)
	}
}

func TestSaveWritesCamelCaseAndLoadsBack(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "tpl")
	if err := Save(&Template{Name: "T", Parameters: []Parameter{param("x")}}, dir); err != nil {
		t.Fatal(err)
	}
	raw := read(t, dir, ConfigDir, ConfigFile)
	for _, want := range []string{`"name"`, `"defaultTargetPath"`, `"replaceInFileNames"`, `"defaultValue": null`} {
		if !strings.Contains(raw, want) {
			t.Errorf("descriptor lacks %s:\n%s", want, raw)
		}
	}
	if tpl, err := Load(dir); err != nil || tpl.Name != "T" || tpl.Dir() != dir {
		t.Errorf("Load = %+v, %v", tpl, err)
	}
}

func TestGenerateRenamesAndReplaces(t *testing.T) {
	channel := Parameter{Name: "channel", DefaultValue: ptr("OOP"), ReplaceInFiles: true}
	tpl := makeTemplate(t, "{name} project", Template{Parameters: []Parameter{param("name"), channel}}, map[string]string{
		"{name} assets/b-roll/keep.txt": "x",
		"notes {name}.md":               "left alone: {{$name}}",
		"script.md.ft$":                 "\ufeff# {{$NAME}}\nChannel: {{$channel}}\nDate: {{$bruvDate}}\nUnknown: {{$nope}}\n",
		"data.bin":                      "\x00\x01{{$name}}",
		"empty/":                        "",
	})
	target := filepath.Join(t.TempDir(), "made", "here")
	res, err := Generate(tpl, target, map[string]string{"NAME": "ep 42"}, map[string]string{"bruvDate": "2026-07-04"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.RootPath != filepath.Join(target, "ep 42 project") || res.FilesWritten != 4 {
		t.Errorf("result = %+v", res)
	}
	if _, err := os.Stat(filepath.Join(res.RootPath, ConfigDir)); !os.IsNotExist(err) {
		t.Error("the config folder was copied to the output")
	}
	if info, err := os.Stat(filepath.Join(res.RootPath, "empty")); err != nil || !info.IsDir() {
		t.Errorf("empty folder: %v", err)
	}
	if got := read(t, res.RootPath, "ep 42 assets", "b-roll", "keep.txt"); got != "x" {
		t.Errorf("keep.txt = %q", got)
	}
	if got := read(t, res.RootPath, "notes ep 42.md"); got != "left alone: {{$name}}" {
		t.Errorf("a file without the content extension was changed: %q", got)
	}
	if got := read(t, res.RootPath, "data.bin"); got != "\x00\x01{{$name}}" {
		t.Errorf("a binary file was changed: %q", got)
	}
	want := "\ufeff# ep 42\nChannel: OOP\nDate: 2026-07-04\nUnknown: {{$nope}}\n"
	if got := read(t, res.RootPath, "script.md"); got != want {
		t.Errorf("script.md = %q, want %q", got, want)
	}
}

func TestPreviewIsWhatGenerateMakes(t *testing.T) {
	tpl := makeTemplate(t, "{p}", Template{Parameters: []Parameter{param("p")}}, map[string]string{
		"a/{p}.txt.ft$": "{{$p}}",
		"b.txt":         "",
	})
	entries, warnings, err := Preview(tpl, map[string]string{"p": "One"}, nil, nil)
	if err != nil || len(warnings) != 0 {
		t.Fatal(err, warnings)
	}
	var got []string
	for _, e := range entries {
		line := e.OutputPath
		if e.IsDir {
			line += "/"
		}
		if e.Processed {
			line += " (processed)"
		}
		got = append(got, line)
	}
	want := []string{"One/", "One/a/", "One/a/One.txt (processed)", "One/b.txt"}
	if !slices.Equal(got, want) {
		t.Errorf("preview = %v, want %v", got, want)
	}
	if entries[2].SourcePath != "a/{p}.txt.ft$" {
		t.Errorf("source = %q", entries[2].SourcePath)
	}
}

// A value is typed into a form: it must not be able to steer the output
// out of the target folder.
func TestAValueCannotPutFilesOutsideTheTarget(t *testing.T) {
	for _, value := range []string{"../escaped", `..\escaped`, "a/b", "..", ".", "", `C:\escaped`, "/escaped"} {
		tpl := makeTemplate(t, "{p}", Template{Parameters: []Parameter{param("p")}}, map[string]string{"f.txt": ""})
		parent := t.TempDir()
		target := filepath.Join(parent, "target")
		if _, err := Generate(tpl, target, map[string]string{"p": value}, nil, nil); err == nil {
			t.Errorf("value %q: generated, want a refusal", value)
		}
		if _, _, err := Preview(tpl, map[string]string{"p": value}, nil, nil); err == nil {
			t.Errorf("value %q: previewed, want a refusal", value)
		}
		if items, _ := os.ReadDir(parent); len(items) > 1 {
			t.Errorf("value %q: wrote beside the target: %v", value, items)
		}
	}
	// The same for a file inside the template.
	tpl := makeTemplate(t, "root", Template{Parameters: []Parameter{param("p")}}, map[string]string{"{p}.txt": ""})
	if _, err := Generate(tpl, t.TempDir(), map[string]string{"p": "../../up"}, nil, nil); err == nil || !strings.Contains(err.Error(), "not a plain file name") {
		t.Errorf("err = %v", err)
	}
}

func TestGenerateRefusals(t *testing.T) {
	t.Run("into the template itself", func(t *testing.T) {
		tpl := makeTemplate(t, "tpl", Template{}, map[string]string{"sub/": ""})
		if _, err := Generate(tpl, filepath.Join(tpl.Dir(), "sub"), nil, nil, nil); err == nil || !strings.Contains(err.Error(), "inside the template folder") {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("over a folder that exists", func(t *testing.T) {
		tpl := makeTemplate(t, "tpl", Template{}, map[string]string{"a.txt": "new"})
		target := t.TempDir()
		if _, err := Generate(tpl, target, nil, nil, nil); err != nil {
			t.Fatal(err)
		}
		if _, err := Generate(tpl, target, nil, nil, nil); err == nil || !strings.Contains(err.Error(), "already exists") {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("names that differ only by case", func(t *testing.T) {
		tpl := makeTemplate(t, "tpl", Template{Parameters: []Parameter{param("p")}}, map[string]string{"{p}.txt": "", "readme.txt": ""})
		target := t.TempDir()
		if _, err := Generate(tpl, target, map[string]string{"p": "README"}, nil, nil); err == nil || !strings.Contains(err.Error(), "collide") {
			t.Errorf("err = %v", err)
		}
		if items, _ := os.ReadDir(target); len(items) != 0 {
			t.Errorf("something was written before the refusal: %v", items)
		}
	})
	t.Run("a binary file marked for replacement", func(t *testing.T) {
		tpl := makeTemplate(t, "tpl", Template{}, map[string]string{"blob.ft$": "a\x00b"})
		if _, err := Generate(tpl, t.TempDir(), nil, nil, nil); !errors.Is(err, ErrBinaryContent) {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("a file over the size limit", func(t *testing.T) {
		tpl := makeTemplate(t, "tpl", Template{}, map[string]string{"big.ft$": "0123456789"})
		if _, err := Generate(tpl, t.TempDir(), nil, nil, &Options{ContentSizeLimit: 5}); !errors.Is(err, ErrContentTooLarge) {
			t.Errorf("err = %v", err)
		}
	})
}

func TestAnAnonymousParameterIsARenamingRule(t *testing.T) {
	strip := Parameter{Match: ptr(`^_Template - (.*)$`), DefaultValue: ptr("$1"), ReplaceInFileNames: true}
	tpl := makeTemplate(t, "_Template - Episode", Template{Parameters: []Parameter{strip}}, nil)
	if issues := tpl.Validate(); len(issues) != 0 {
		t.Fatalf("Validate = %v", issues)
	}
	res, err := Generate(tpl, t.TempDir(), nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := filepath.Base(res.RootPath); got != "Episode" {
		t.Errorf("root = %q, want Episode", got)
	}
}

func TestADeclaredParameterWinsOverAnExtra(t *testing.T) {
	tpl := makeTemplate(t, "tpl", Template{Parameters: []Parameter{param("bruvProject")}}, map[string]string{"a.ft$": "{{$bruvProject}}"})
	res, err := Generate(tpl, t.TempDir(), map[string]string{"bruvproject": "Mine"}, map[string]string{"bruvProject": "Theirs"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := read(t, res.RootPath, "a"); got != "Mine" {
		t.Errorf("content = %q, want Mine", got)
	}
}

func TestValidateNamesEachFault(t *testing.T) {
	tpl := &Template{Parameters: []Parameter{
		param("a"), param("A"),
		{Name: "bad", Match: ptr("("), ReplaceInFileNames: true},
		{},
	}}
	var got []string
	for _, issue := range tpl.Validate() {
		got = append(got, issue.Error())
	}
	text := strings.Join(got, "\n")
	for _, want := range []string{"duplicate parameter name", "invalid match pattern", "anonymous parameter needs a match pattern"} {
		if !strings.Contains(text, want) {
			t.Errorf("issues lack %q:\n%s", want, text)
		}
	}
	if _, _, err := Preview(tpl, nil, nil, nil); err == nil {
		t.Error("a bad pattern previewed")
	}
}

func TestSymlinksAreLeftOutWithAWarning(t *testing.T) {
	tpl := makeTemplate(t, "tpl", Template{}, map[string]string{"real.txt": "x"})
	if err := os.Symlink(filepath.Join(tpl.Dir(), "real.txt"), filepath.Join(tpl.Dir(), "link.txt")); err != nil {
		t.Skipf("this machine can't make symlinks: %v", err)
	}
	res, err := Generate(tpl, t.TempDir(), nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "link.txt") {
		t.Errorf("warnings = %v", res.Warnings)
	}
	if _, err := os.Lstat(filepath.Join(res.RootPath, "link.txt")); !os.IsNotExist(err) {
		t.Error("the symlink was copied")
	}
}
