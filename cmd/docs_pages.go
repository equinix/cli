package cmd

// The command reference that `equinix docs` writes: plain Markdown pages, in
// folders that follow the command tree.
//
//   - The root command is index.md, and every command with subcommands that
//     have subcommands of their own is a folder with an index.md.
//   - A command whose subcommands are all leaves (a resource, such as
//     "equinix fabric ports") is one page, fabric/ports.md, with each
//     subcommand as a section: fabric/ports.md#get-port-by-uuid.
//
// The pages carry no site-specific frontmatter or syntax, so they read the
// same on GitHub and on any documentation site that imports them.

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/spf13/cobra"
)

// Section headings a resource page writes besides its subcommands; a
// subcommand with the same anchor would make links to it ambiguous.
var reservedAnchors = map[string]bool{"commands": true, "global-options": true}

type docsTree struct {
	root *cobra.Command
}

func visibleChildren(cmd *cobra.Command) []*cobra.Command {
	var out []*cobra.Command
	for _, c := range cmd.Commands() {
		if c.IsAvailableCommand() && !c.IsAdditionalHelpTopicCommand() {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name() < out[j].Name() })
	return out
}

// isResource reports whether cmd gets one page that holds all its
// subcommands: it has subcommands, and none of them has subcommands.
func (t docsTree) isResource(cmd *cobra.Command) bool {
	if cmd == t.root {
		return false
	}
	children := visibleChildren(cmd)
	if len(children) == 0 {
		return false
	}
	for _, c := range children {
		if len(visibleChildren(c)) > 0 {
			return false
		}
	}
	return true
}

func segments(cmd *cobra.Command) []string {
	return strings.Fields(cmd.CommandPath())[1:]
}

// location returns the page that documents cmd and its anchor on that page;
// the anchor is empty when cmd has a page of its own.
func (t docsTree) location(cmd *cobra.Command) (page, anchor string) {
	if cmd.HasParent() && t.isResource(cmd.Parent()) {
		parentPage, _ := t.location(cmd.Parent())
		return parentPage, cmd.Name()
	}
	segs := segments(cmd)
	switch {
	case len(segs) == 0:
		return "index.md", ""
	case len(visibleChildren(cmd)) > 0 && !t.isResource(cmd):
		return path.Join(append(segs, "index.md")...), ""
	default:
		return path.Join(segs...) + ".md", ""
	}
}

// link returns a relative link from the page that documents from to to.
func (t docsTree) link(from, to *cobra.Command) string {
	fromPage, _ := t.location(from)
	toPage, anchor := t.location(to)
	rel, _ := filepath.Rel(path.Dir(fromPage), toPage)
	rel = filepath.ToSlash(rel)
	if anchor == "" {
		return rel
	}
	if toPage == fromPage {
		return "#" + anchor
	}
	return rel + "#" + anchor
}

var (
	betaSup       = regexp.MustCompile(`(?i)\s*<sup[^>]*>(.*?)</sup>`)
	fontTag       = regexp.MustCompile(`(?i)</?font[^>]*>`)
	anyTag        = regexp.MustCompile(`<[^>]+>`)
	headingLine   = regexp.MustCompile(`^(#{1,6})(\s.*)$`)
	operationRef  = regexp.MustCompile(`\[([^\]]*)\]\(#tag/[^)\s]*?/?operation/([A-Za-z0-9_]+)\)`)
	tagRef        = regexp.MustCompile(`\[([^\]]*)\]\(#tag/[^)\s]*\)`)
	camelBoundary = regexp.MustCompile(`([a-z0-9])([A-Z])`)
)

// cleanText replaces the API specs' beta markup (<font><sup>Beta</sup></font>,
// not always balanced) with "(Beta)", and moves headings that came from API
// descriptions to minLevel or below, so each page keeps a single H1.
func cleanText(text string, minLevel int) string {
	lines := strings.Split(text, "\n")
	inFence := false
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		if fontTag.MatchString(line) || betaSup.MatchString(line) {
			line = fontTag.ReplaceAllString(line, "")
			line = strings.TrimRight(betaSup.ReplaceAllString(line, " ($1)"), " ")
		}
		if m := headingLine.FindStringSubmatch(line); m != nil && len(m[1]) < minLevel {
			line = strings.Repeat("#", minLevel) + m[2]
		}
		lines[i] = line
	}
	return strings.Join(lines, "\n")
}

func plainText(text string) string {
	return strings.Join(strings.Fields(anyTag.ReplaceAllString(cleanText(text, 1), "")), " ")
}

// resolveOperationRefs handles the API reference's in-page links, such as
// (#tag/Case/operation/modifyCaseById), which point nowhere on these pages.
// A link to an operation points at the sibling command named after its
// operation ID (modify-case-by-id); any other such link keeps only its text.
func (t docsTree) resolveOperationRefs(from, cmd *cobra.Command, text string) string {
	text = operationRef.ReplaceAllStringFunc(text, func(m string) string {
		sub := operationRef.FindStringSubmatch(m)
		name := strings.ToLower(camelBoundary.ReplaceAllString(sub[2], "$1-$2"))
		if cmd.HasParent() {
			for _, sib := range visibleChildren(cmd.Parent()) {
				if sib.Name() == name {
					return fmt.Sprintf("[%s](%s)", sub[1], t.link(from, sib))
				}
			}
		}
		return sub[1]
	})
	return tagRef.ReplaceAllString(text, "$1")
}

func flagBlock(title string, usages string) string {
	if strings.TrimSpace(usages) == "" {
		return ""
	}
	return fmt.Sprintf("%s\n\n```\n%s```\n\n", title, usages)
}

// sectionTitle is a heading for a page's own sections (level 2). Inside a
// subcommand's section of a resource page (level 3) it is a bold label: as
// headings, every subcommand's "Options" and "Examples" would crowd the
// page's table of contents and search results.
func sectionTitle(level int, title string) string {
	if level <= 2 {
		return strings.Repeat("#", level) + " " + title
	}
	return "**" + title + "**"
}

// body writes a command's description, usage, examples and options, as a
// page of its own (level 2) or as a section of a resource page (level 3).
func (t docsTree) body(b *strings.Builder, page, cmd *cobra.Command, level int, inherited bool) {
	if cmd.Long != "" && strings.TrimSpace(cmd.Long) != strings.TrimSpace(cmd.Short) {
		fmt.Fprintf(b, "%s\n\n", t.resolveOperationRefs(page, cmd, cleanText(strings.TrimSpace(cmd.Long), level+1)))
	}
	if cmd.Runnable() {
		fmt.Fprintf(b, "```\n%s\n```\n\n", cmd.UseLine())
	}
	if cmd.Example != "" {
		fmt.Fprintf(b, "%s\n\n```\n%s\n```\n\n", sectionTitle(level, "Examples"), cmd.Example)
	}
	// A command that only groups subcommands has no options but --help.
	if !cmd.Runnable() {
		return
	}
	b.WriteString(flagBlock(sectionTitle(level, "Options"), cmd.NonInheritedFlags().FlagUsages()))
	if inherited {
		b.WriteString(flagBlock(sectionTitle(level, "Global options"), cmd.InheritedFlags().FlagUsages()))
	}
}

func (t docsTree) commandTable(b *strings.Builder, page *cobra.Command, children []*cobra.Command) {
	if len(children) == 0 {
		return
	}
	b.WriteString("## Commands\n\n| Command | Description |\n| --- | --- |\n")
	for _, c := range children {
		desc := strings.ReplaceAll(plainText(c.Short), "|", `\|`)
		fmt.Fprintf(b, "| [%s](%s) | %s |\n", c.Name(), t.link(page, c), desc)
	}
	b.WriteString("\n")
}

func (t docsTree) render(cmd *cobra.Command) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n%s\n\n", cmd.CommandPath(), cleanText(cmd.Short, 2))
	children := visibleChildren(cmd)

	if t.isResource(cmd) {
		t.body(&b, cmd, cmd, 2, true)
		// Every subcommand inherits the same global options: list them once.
		b.WriteString(flagBlock("## Global options", children[0].InheritedFlags().FlagUsages()))
		t.commandTable(&b, cmd, children)
		for _, c := range children {
			// The page title already names the resource, so the heading is
			// the subcommand alone; its anchor (#get) is what links use.
			fmt.Fprintf(&b, "## %s\n\n%s\n\n", c.Name(), cleanText(c.Short, 3))
			t.body(&b, cmd, c, 3, false)
		}
	} else {
		t.body(&b, cmd, cmd, 2, true)
		t.commandTable(&b, cmd, children)
	}
	return strings.TrimRight(b.String(), "\n") + "\n"
}

// generate writes the pages under dir and returns how many it wrote.
func (t docsTree) generate(dir string) (int, error) {
	count := 0
	var walk func(cmd *cobra.Command) error
	walk = func(cmd *cobra.Command) error {
		cmd.InitDefaultHelpFlag()
		page, anchor := t.location(cmd)
		if anchor == "" {
			file := filepath.Join(dir, filepath.FromSlash(page))
			if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(file, []byte(t.render(cmd)), 0o644); err != nil {
				return err
			}
			count++
		} else if reservedAnchors[anchor] {
			return fmt.Errorf("%q: a subcommand named %q clashes with a section of the %s page", cmd.CommandPath(), anchor, page)
		}
		for _, c := range visibleChildren(cmd) {
			if err := walk(c); err != nil {
				return err
			}
		}
		return nil
	}
	t.root.InitDefaultHelpCmd()
	return count, walk(t.root)
}
