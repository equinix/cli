package cmd

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func noop(*cobra.Command, []string) error { return nil }

// testTree builds:
//
//	equinix
//	├── init                      leaf at the top level
//	├── fabric                    service: resources below it
//	│   └── ports                 resource: get, get-ports
//	└── orders                    service whose resource is also named orders
//	    └── orders                resource: get
func testTree() *cobra.Command {
	root := &cobra.Command{Use: "equinix", Short: "Equinix CLI"}
	root.PersistentFlags().String("format", "json", "output format")
	root.AddCommand(&cobra.Command{Use: "init", Short: "Configure API credentials", RunE: noop})

	fabric := &cobra.Command{Use: "fabric", Short: "Manage fabric"}
	ports := &cobra.Command{Use: "ports", Short: "Manage ports"}
	get := &cobra.Command{
		Use:   "get",
		Short: "Get Port by ID <font><sup>Beta</sup></font>",
		Long:  "Returns a port.\n\n# Notes\n\nSee [list ports](#tag/Ports/operation/getPorts) and [the API](#tag/Ports).",
		RunE:  noop,
	}
	get.Flags().String("port-id", "", "Port UUID")
	ports.AddCommand(get, &cobra.Command{Use: "get-ports", Short: "List ports", RunE: noop})
	fabric.AddCommand(ports)

	orders := &cobra.Command{Use: "orders", Short: "Manage orders service"}
	ordersRes := &cobra.Command{Use: "orders", Short: "Manage orders"}
	ordersRes.AddCommand(&cobra.Command{Use: "get", Short: "Get an order", RunE: noop})
	orders.AddCommand(ordersRes)

	root.AddCommand(fabric, orders)
	return root
}

func generateTestDocs(t *testing.T) (dir string, pages []string) {
	t.Helper()
	dir = t.TempDir()
	n, err := docsTree{root: testTree()}.generate(dir)
	if err != nil {
		t.Fatal(err)
	}
	err = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(dir, p)
			pages = append(pages, filepath.ToSlash(rel))
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(pages)
	if n != len(pages) {
		t.Fatalf("generate reported %d pages, wrote %d", n, len(pages))
	}
	return dir, pages
}

func readPage(t *testing.T, dir, page string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(page)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestDocsPagesLayout(t *testing.T) {
	_, pages := generateTestDocs(t)
	want := []string{
		"fabric/index.md",
		"fabric/ports.md",
		"index.md",
		"init.md",
		"orders/index.md",
		"orders/orders.md",
	}
	if strings.Join(pages, " ") != strings.Join(want, " ") {
		t.Fatalf("pages = %v, want %v", pages, want)
	}
}

func TestDocsPagesArePlainMarkdown(t *testing.T) {
	dir, pages := generateTestDocs(t)
	for _, page := range pages {
		content := readPage(t, dir, page)
		if strings.HasPrefix(content, "---") {
			t.Errorf("%s: starts with frontmatter", page)
		}
		if strings.Contains(content, "{#") {
			t.Errorf("%s: has an explicit heading ID", page)
		}
		if strings.Contains(content, "<font") || strings.Contains(content, "<sup") {
			t.Errorf("%s: keeps beta HTML markup", page)
		}
		h1 := 0
		for _, line := range strings.Split(content, "\n") {
			if strings.HasPrefix(line, "# ") {
				h1++
			}
		}
		if h1 != 1 {
			t.Errorf("%s: %d H1 headings, want 1", page, h1)
		}
	}
}

func TestDocsResourcePage(t *testing.T) {
	dir, _ := generateTestDocs(t)
	page := readPage(t, dir, "fabric/ports.md")
	for _, want := range []string{
		"# equinix fabric ports\n",
		"## Global options\n",
		"| [get](#get) | Get Port by ID (Beta) |",
		"## get\n\nGet Port by ID (Beta)\n",
		"### Notes",                                 // a description heading stays under its command
		"See [list ports](#get-ports) and the API.", // operation link resolved, tag link unwrapped
		"**Options**\n",
		"## get-ports\n",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("fabric/ports.md is missing %q:\n%s", want, page)
		}
	}
	if strings.Contains(page, "### Options") || strings.Contains(page, "**Global options**") {
		t.Errorf("fabric/ports.md: options must be bold labels, and global options listed once:\n%s", page)
	}
}

func TestDocsLinksBetweenPages(t *testing.T) {
	dir, _ := generateTestDocs(t)
	for page, want := range map[string]string{
		"index.md":         "| [fabric](fabric/index.md) | Manage fabric |",
		"fabric/index.md":  "| [ports](ports.md) | Manage ports |",
		"orders/index.md":  "| [orders](orders.md) | Manage orders |",
		"orders/orders.md": "| [get](#get) | Get an order |",
	} {
		if content := readPage(t, dir, page); !strings.Contains(content, want) {
			t.Errorf("%s is missing %q:\n%s", page, want, content)
		}
	}
}

func TestDocsRejectsSubcommandNamedLikeASection(t *testing.T) {
	root := testTree()
	for _, c := range root.Commands() {
		if c.Name() == "fabric" {
			c.Commands()[0].AddCommand(&cobra.Command{Use: "commands", Short: "clash", RunE: noop})
		}
	}
	_, err := docsTree{root: root}.generate(t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "clashes") {
		t.Fatalf("err = %v, want a clash error", err)
	}
}
