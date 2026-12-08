package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fixture is a provider schema with every case the split decides: a type one
// resource uses, a type two resources share, a type named like a resource, a
// function that reads a resource, a function that reads none, a type that
// shares its token with a function, and an alias of a retired resource.
const fixture = `{
  "name": "acme",
  "version": "1.2.3",
  "language": {"go": {"importBasePath": "github.com/acme/sdk/go/acme"}},
  "resources": {
    "acme:index/list:List": {
      "inputProperties": {
        "items": {"type": "array", "items": {"$ref": "#/types/acme:index%2FListItem:ListItem"}},
        "tags": {"$ref": "#/types/acme:index/Tags:Tags"}
      },
      "aliases": [{"type": "acme:index/oldList:OldList"}]
    },
    "acme:index/listItem:ListItem": {
      "inputProperties": {"tags": {"$ref": "#/types/acme:index/Tags:Tags"}}
    },
    "acme:index/zone:Zone": {
      "inputProperties": {"settings": {"$ref": "#/types/acme:index/ZoneSettings:ZoneSettings"}}
    }
  },
  "functions": {
    "acme:index/getZone:getZone": {"outputs": {"$ref": "#/types/acme:index/ZoneSettings:ZoneSettings"}},
    "acme:index/getAccount:getAccount": {"outputs": {"$ref": "#/types/acme:index/getAccount:getAccount"}},
    "acme:index/getZones:getZones": {"outputs": {}},
    "acme:index/getListItemCount:getListItemCount": {"outputs": {}},
    "acme:index/getZonesetting:getZonesetting": {"outputs": {}}
  },
  "types": {
    "acme:index/ListItem:ListItem": {"properties": {"value": {"$ref": "#/types/acme:index/ListItemValue:ListItemValue"}}},
    "acme:index/ListItemValue:ListItemValue": {"properties": {}},
    "acme:index/Tags:Tags": {"properties": {}},
    "acme:index/ZoneSettings:ZoneSettings": {"properties": {}},
    "acme:index/getAccount:getAccount": {"properties": {}}
  }
}`

func TestPlanSplitPlacesEveryMember(t *testing.T) {
	plan, err := planSplit([]byte(fixture))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"list":             "list",
		"listItem":         "listitem",
		"zone":             "zone",
		"getZone":          "zone",      // reads the Zone resource
		"getAccount":       "functions", // reads no resource; its result type shares the token
		"getZones":         "zone",      // a list of zones
		"getListItemCount": "listitem",  // the longest resource name it starts with
		"getZonesetting":   "functions", // "setting" is not a word boundary after Zone
		"ListItem":         "listitem",  // named like the ListItem resource
		"ListItemValue":    "shared",    // reached by list (through ListItem) and by listitem
		"Tags":             "shared",    // List and ListItem both use it
		"ZoneSettings":     "zone",      // Zone and getZone, one package
	}
	for name, pkg := range want {
		if got := plan.packageOf[name]; got != pkg {
			t.Errorf("%s: got package %q, want %q", name, got, pkg)
		}
	}
	if plan.resources != 3 || plan.functions != 5 {
		t.Errorf("counted %d resources and %d functions, want 3 and 5", plan.resources, plan.functions)
	}
}

func TestSplitSchemaMovesTokensAndKeepsUnknownAliases(t *testing.T) {
	plan, err := planSplit([]byte(fixture))
	if err != nil {
		t.Fatal(err)
	}
	out, err := plan.splitSchema([]byte(fixture), "github.com/acme/split")
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, want := range []string{
		`acme:list/list:List`,
		`acme:listitem%2FListItem:ListItem`, // a $ref keeps its encoding
		`acme:shared/Tags:Tags`,
		`acme:functions/getAccount:getAccount`,
		`acme:index/oldList:OldList`, // an alias of a retired resource stays
		`"importBasePath":"github.com/acme/split"`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("split schema lacks %s", want)
		}
	}
	if strings.Contains(s, "acme:index/list:") || strings.Contains(s, "acme:index/Tags:") {
		t.Errorf("split schema still holds a moved index token")
	}
}

func TestRestoreTokensPutsBackIndexTokensAndModules(t *testing.T) {
	plan, err := planSplit([]byte(fixture))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	file := filepath.Join(dir, "init.go")
	src := `package listitem

// $ pulumi import acme:listitem/listItem:ListItem example id
func init() {
	pulumi.RegisterResourceModule(
		"acme",
		"listitem/listItem",
		&module{version},
	)
}

func (m *module) Construct(typ string) {
	switch typ {
	case "acme:listitem/listItem:ListItem":
	}
	_ = "pulumi:providers:acme"
}
`
	if err := os.WriteFile(file, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := plan.restoreTokens(dir); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`pulumi import acme:index/listItem:ListItem`,
		`"index/listItem",`,
		`case "acme:index/listItem:ListItem":`,
		`"pulumi:providers:acme"`,
	} {
		if !strings.Contains(string(got), want) {
			t.Errorf("restored file lacks %s:\n%s", want, got)
		}
	}
}

func TestPlanSplitRefusesAReservedPackage(t *testing.T) {
	schema := `{"name":"acme","resources":{"acme:index/internal:Internal":{}}}`
	if _, err := planSplit([]byte(schema)); err == nil || !strings.Contains(err.Error(), "reserved") {
		t.Fatalf("want a reserved-name refusal, got %v", err)
	}
}
