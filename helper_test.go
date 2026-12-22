package handlebars

import "testing"

const (
	VERBOSE = false
)

//
// Helpers
//

func barHelper(options *Options) string { return "bar" }

func echoHelper(str string, nb int) string {
	result := ""
	for i := 0; i < nb; i++ {
		result += str
	}

	return result
}

func boolHelper(b bool) string {
	if b {
		return "yes it is"
	}

	return "absolutely not"
}

func gnakHelper(nb int) string {
	result := ""
	for i := 0; i < nb; i++ {
		result += "GnAK!"
	}

	return result
}

//
// Tests
//

var helperTests = []Test{
	{
		"simple helper",
		`{{foo}}`,
		nil, nil,
		map[string]interface{}{"foo": barHelper},
		nil,
		`bar`,
	},
	{
		"helper with literal string param",
		`{{echo "foo" 1}}`,
		nil, nil,
		map[string]interface{}{"echo": echoHelper},
		nil,
		`foo`,
	},
	{
		"helper with identifier param",
		`{{echo foo 1}}`,
		map[string]interface{}{"foo": "bar"},
		nil,
		map[string]interface{}{"echo": echoHelper},
		nil,
		`bar`,
	},
	{
		"helper with literal boolean param",
		`{{bool true}}`,
		nil, nil,
		map[string]interface{}{"bool": boolHelper},
		nil,
		`yes it is`,
	},
	{
		"helper with literal boolean param",
		`{{bool false}}`,
		nil, nil,
		map[string]interface{}{"bool": boolHelper},
		nil,
		`absolutely not`,
	},
	{
		"helper with literal boolean param",
		`{{gnak 5}}`,
		nil, nil,
		map[string]interface{}{"gnak": gnakHelper},
		nil,
		`GnAK!GnAK!GnAK!GnAK!GnAK!`,
	},
	{
		"helper with several parameters",
		`{{echo "GnAK!" 3}}`,
		nil, nil,
		map[string]interface{}{"echo": echoHelper},
		nil,
		`GnAK!GnAK!GnAK!`,
	},
	{
		"#if helper with true literal",
		`{{#if true}}YES MAN{{/if}}`,
		nil, nil, nil, nil,
		`YES MAN`,
	},
	{
		"#if helper with false literal",
		`{{#if false}}YES MAN{{/if}}`,
		nil, nil, nil, nil,
		``,
	},
	{
		"#if helper with truthy identifier",
		`{{#if ok}}YES MAN{{/if}}`,
		map[string]interface{}{"ok": true},
		nil, nil, nil,
		`YES MAN`,
	},
	{
		"#if helper with falsy identifier",
		`{{#if ok}}YES MAN{{/if}}`,
		map[string]interface{}{"ok": false},
		nil, nil, nil,
		``,
	},
	{
		"#unless helper with true literal",
		`{{#unless true}}YES MAN{{/unless}}`,
		nil, nil, nil, nil,
		``,
	},
	{
		"#unless helper with false literal",
		`{{#unless false}}YES MAN{{/unless}}`,
		nil, nil, nil, nil,
		`YES MAN`,
	},
	{
		"#unless helper with truthy identifier",
		`{{#unless ok}}YES MAN{{/unless}}`,
		map[string]interface{}{"ok": true},
		nil, nil, nil,
		``,
	},
	{
		"#unless helper with falsy identifier",
		`{{#unless ok}}YES MAN{{/unless}}`,
		map[string]interface{}{"ok": false},
		nil, nil, nil,
		`YES MAN`,
	},
	{
		"#equal helper with same string var",
		`{{#equal foo "bar"}}YES MAN{{/equal}}`,
		map[string]interface{}{"foo": "bar"},
		nil, nil, nil,
		`YES MAN`,
	},
	{
		"#equal helper with different string var",
		`{{#equal foo "baz"}}YES MAN{{/equal}}`,
		map[string]interface{}{"foo": "bar"},
		nil, nil, nil,
		``,
	},
	{
		"#equal helper with same string vars",
		`{{#equal foo bar}}YES MAN{{/equal}}`,
		map[string]interface{}{"foo": "baz", "bar": "baz"},
		nil, nil, nil,
		`YES MAN`,
	},
	{
		"#equal helper with different string vars",
		`{{#equal foo bar}}YES MAN{{/equal}}`,
		map[string]interface{}{"foo": "baz", "bar": "tag"},
		nil, nil, nil,
		``,
	},
	{
		"#equal helper with same integer var",
		`{{#equal foo 1}}YES MAN{{/equal}}`,
		map[string]interface{}{"foo": 1},
		nil, nil, nil,
		`YES MAN`,
	},
	{
		"#equal helper with different integer var",
		`{{#equal foo 0}}YES MAN{{/equal}}`,
		map[string]interface{}{"foo": 1},
		nil, nil, nil,
		``,
	},
	{
		"#equal helper inside HTML tag",
		`<option value="test" {{#equal value "test"}}selected{{/equal}}>Test</option>`,
		map[string]interface{}{"value": "test"},
		nil, nil, nil,
		`<option value="test" selected>Test</option>`,
	},
	{
		"#equal full example",
		`{{#equal foo "bar"}}foo is bar{{/equal}}
{{#equal foo baz}}foo is the same as baz{{/equal}}
{{#equal nb 0}}nothing{{/equal}}
{{#equal nb 1}}there is one{{/equal}}
{{#equal nb "1"}}everything is stringified before comparison{{/equal}}`,
		map[string]interface{}{
			"foo": "bar",
			"baz": "bar",
			"nb":  1,
		},
		nil, nil, nil,
		`foo is bar
foo is the same as baz

there is one
everything is stringified before comparison`,
	},
}

//
// Let's go
//

func TestHelper(t *testing.T) {
	t.Parallel()

	launchTests(t, helperTests)
}

func TestRemoveHelper(t *testing.T) {
	RegisterHelper("testremovehelper", func() string { return "" })
	if _, ok := helpers["testremovehelper"]; !ok {
		t.Error("Failed to register global helper")
	}

	RemoveHelper("testremovehelper")
	if _, ok := helpers["testremovehelper"]; ok {
		t.Error("Failed to remove global helper")
	}
}

//
// Fixes: https://github.com/aymerick/raymond/issues/2
//

type Author struct {
	FirstName string
	LastName  string
}

func TestHelperCtx(t *testing.T) {
	RegisterHelper("template", func(name string, options *Options) SafeString {
		context := options.Ctx()

		template := name + " - {{ firstName }} {{ lastName }}"
		result, _ := Render(template, context)

		return SafeString(result)
	})

	template := `By {{ template "namefile" }}`
	context := Author{"Alan", "Johnson"}

	result, _ := Render(template, context)
	if result != "By namefile - Alan Johnson" {
		t.Errorf("Failed to render template in helper: %q", result)
	}
}

//
// Block helpers called inline or as subexpressions
//

func fnHelper(options *Options) string      { return options.Fn() }
func inverseHelper(options *Options) string { return options.Inverse() }
func wrapHelper(str string) string          { return "(" + str + ")" }

type blockCallCtx struct {
	Ok    bool
	Items []int
}

// Body is a context function that renders its block.
func (blockCallCtx) Body(options *Options) string { return options.Fn() }

var blockCallHelpers = map[string]interface{}{
	"fn":   fnHelper,
	"inv":  inverseHelper,
	"wrap": wrapHelper,
}

// Fn and Inverse render the block a helper was called on. A helper called inline ({{fn}}) or as a
// subexpression ((fn)) has no block, so both render nothing, wherever the call sits. Before this,
// they rendered whichever block was being evaluated: inside a block that is the enclosing block,
// which holds the call itself, so evaluation recursed until the Go stack overflowed.
var blockCallTests = []Test{
	{
		"inline call at top level renders nothing",
		`[{{fn}}][{{inv}}]`,
		nil, nil, blockCallHelpers, nil,
		`[][]`,
	},
	{
		"inline call inside a block renders nothing",
		`{{#if Ok}}[{{fn}}]{{/if}}`,
		blockCallCtx{Ok: true}, nil, blockCallHelpers, nil,
		`[]`,
	},
	{
		"inline call inside an else block renders nothing",
		`{{#if Ok}}x{{else}}[{{inv}}]{{/if}}`,
		blockCallCtx{Ok: false}, nil, blockCallHelpers, nil,
		`[]`,
	},
	{
		"inline call inside each renders nothing",
		`{{#each Items}}[{{fn}}]{{/each}}`,
		blockCallCtx{Items: []int{1, 2}}, nil, blockCallHelpers, nil,
		`[][]`,
	},
	{
		"subexpression call inside a block renders nothing",
		`{{#if Ok}}[{{wrap (fn)}}]{{/if}}`,
		blockCallCtx{Ok: true}, nil, blockCallHelpers, nil,
		`[()]`,
	},
	{
		"subexpression call as a block's param does not render that block",
		`{{#if (fn)}}yes{{else}}no{{/if}}|{{#if (inv)}}yes{{else}}no{{/if}}`,
		nil, nil, blockCallHelpers, nil,
		`no|no`,
	},
	{
		"inline context function inside a block renders nothing",
		`{{#if Ok}}[{{Body}}]{{/if}}`,
		blockCallCtx{Ok: true}, nil, blockCallHelpers, nil,
		`[]`,
	},
	{
		"block call renders its own block",
		`{{#fn}}a{{else}}b{{/fn}}|{{#inv}}a{{else}}b{{/inv}}|{{#Body}}c{{/Body}}`,
		blockCallCtx{}, nil, blockCallHelpers, nil,
		`a|b|c`,
	},
	{
		"nested block calls each render their own block",
		`{{#fn}}<{{#inv}}a{{else}}b{{/inv}}>{{/fn}}`,
		nil, nil, blockCallHelpers, nil,
		`<b>`,
	},
	{
		"block call inside each renders its own block per item",
		`{{#each Items}}{{#fn}}{{this}}{{/fn}}{{/each}}`,
		blockCallCtx{Items: []int{1, 2}}, nil, blockCallHelpers, nil,
		`12`,
	},
}

func TestBlockHelperCallSite(t *testing.T) {
	launchTests(t, blockCallTests)
}
