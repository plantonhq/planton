package providerparity

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/ext/typeexpr"
	"github.com/hashicorp/hcl/v2/hclparse"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/pkg/errors"
	"github.com/zclconf/go-cty/cty"
)

// A module input declared `optional(T)` with no default is null when the
// manifest leaves it out. Three habits read such an input as if it could not
// be null, and each one drops the default the module means to apply:
//
//	try(var.spec.x, "a")                 try replaces an error, never a null
//	var.spec.x != "" ? var.spec.x : "a"  null is not the empty string
//	"${var.spec.x}", !var.spec.x, f(var.spec.x)
//	                                     null stops the plan
//
// Planton fills declared defaults in before the module runs, so its own
// deploys rarely show the fault; a person running the module on its own meets
// it at once. The catalog's idiom is coalesce:
//
//	coalesce(var.spec.x, "a")
//	coalesce(try(var.spec.parent.x, null), "a")   when the parent may be null
//
// The check reads each module as OpenTofu would: which inputs can be null
// comes from the variables' own types, a read is followed through locals, and
// a read behind a null check is fine. It does not follow each.value, dynamic
// block iterators or for variables, and it does not judge an input handed to
// a resource as it is: there null means the provider's own default.

// requiredInputs are inputs the spec requires, whose generated type still says
// optional: a manifest without one is refused before any module runs, and there
// is no default to apply.
var requiredInputs = map[string]string{
	"catalog/aws/awssesaccountsettings/iac/tf": "var.spec.vdm.enabled",
}

// ModuleNullDefaultFindings returns one sentence per place in the catalog's
// OpenTofu modules where an input left out loses its default or stops the plan.
func ModuleNullDefaultFindings(repoRoot string) ([]string, error) {
	modules, err := filepath.Glob(filepath.Join(repoRoot, "catalog", "*", "*", "iac", "tf"))
	if err != nil {
		return nil, err
	}
	var findings []string
	for _, dir := range modules {
		rel, _ := filepath.Rel(repoRoot, dir)
		f, err := moduleNullDefaultFindings(dir, requiredInputs[filepath.ToSlash(rel)])
		if err != nil {
			return nil, err
		}
		for _, line := range f {
			findings = append(findings, filepath.Join(rel, line))
		}
	}
	return findings, nil
}

func moduleNullDefaultFindings(dir string, required ...string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, errors.Wrapf(err, "reading module dir %s", dir)
	}
	m := &nullReader{nullable: map[string]bool{}, locals: map[string]hclsyntax.Expression{}, found: map[string]bool{}}
	parser := hclparse.NewParser()
	var bodies []*hclsyntax.Body
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".tf") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		file, diags := parser.ParseHCLFile(path)
		if diags.HasErrors() {
			return nil, errors.Errorf("parsing %s: %s", path, diags.Error())
		}
		body, ok := file.Body.(*hclsyntax.Body)
		if !ok {
			continue
		}
		for _, block := range body.Blocks {
			switch {
			case block.Type == "variable" && len(block.Labels) == 1:
				if err := m.readVariable(block); err != nil {
					return nil, errors.Wrapf(err, "reading %s", path)
				}
			case block.Type == "locals":
				for name, attr := range block.Body.Attributes {
					m.locals[name] = attr.Expr
				}
			}
			if block.Type != "variable" {
				bodies = append(bodies, block.Body)
			}
		}
	}
	for _, input := range required {
		delete(m.nullable, input)
	}
	for _, body := range bodies {
		m.body(body, nil)
	}
	findings := make([]string, 0, len(m.found))
	for line := range m.found {
		findings = append(findings, line)
	}
	sort.Strings(findings)
	return findings, nil
}

// nullReader holds one module: the scalar inputs that can be null, keyed by
// their path ("var.spec.x"), and the locals a read is followed through.
type nullReader struct {
	nullable map[string]bool
	locals   map[string]hclsyntax.Expression
	found    map[string]bool
}

func (m *nullReader) readVariable(block *hclsyntax.Block) error {
	attr, ok := block.Body.Attributes["type"]
	if !ok {
		return nil
	}
	typ, defaults, diags := typeexpr.TypeConstraintWithDefaults(attr.Expr)
	if diags.HasErrors() {
		return errors.New(diags.Error())
	}
	m.readType("var."+block.Labels[0], typ, defaults)
	return nil
}

func (m *nullReader) readType(path string, typ cty.Type, defaults *typeexpr.Defaults) {
	if !typ.IsObjectType() {
		return
	}
	for name, attrType := range typ.AttributeTypes() {
		child := path + "." + name
		var childDefaults *typeexpr.Defaults
		hasDefault := false
		if defaults != nil {
			childDefaults = defaults.Children[name]
			_, hasDefault = defaults.DefaultValues[name]
		}
		if attrType.IsPrimitiveType() && typ.AttributeOptional(name) && !hasDefault {
			m.nullable[child] = true
		}
		m.readType(child, attrType, childDefaults)
	}
}

func (m *nullReader) body(body *hclsyntax.Body, k known) {
	// count = x != null ? 1 : 0 and for_each = x != null ? [1] : [] guard
	// everything beside them.
	inside := k
	for _, name := range []string{"count", "for_each"} {
		attr, ok := body.Attributes[name]
		if !ok {
			continue
		}
		if cond, ok := attr.Expr.(*hclsyntax.ConditionalExpr); ok && rendersNothing(cond.FalseResult) {
			whenTrue, _ := m.proves(cond.Condition, 0)
			inside = inside.with(whenTrue)
		}
	}
	for name, attr := range body.Attributes {
		if name == "count" || name == "for_each" {
			m.walk(attr.Expr, k, false)
			continue
		}
		m.walk(attr.Expr, inside, false)
	}
	for _, block := range body.Blocks {
		m.body(block.Body, inside)
	}
}

func rendersNothing(expr hclsyntax.Expression) bool {
	v, ok := literal(expr)
	if !ok || v.IsNull() {
		return false
	}
	return v.RawEquals(cty.Zero) || (v.CanIterateElements() && v.LengthInt() == 0)
}

// known is the set of inputs a surrounding condition has proven not null.
type known map[string]bool

func (k known) with(more known) known {
	if len(more) == 0 {
		return k
	}
	out := known{}
	for p := range k {
		out[p] = true
	}
	for p := range more {
		out[p] = true
	}
	return out
}

func (m *nullReader) report(expr hclsyntax.Expression, input, problem string) {
	r := expr.Range()
	m.found[fmt.Sprintf("%s:%d: %s can be null here, and %s", filepath.Base(r.Filename), r.Start.Line, input, problem)] = true
}

// nullFrom names the input that can make expr null, or "".
func (m *nullReader) nullFrom(expr hclsyntax.Expression, k known) string {
	return m.nullFromDepth(expr, k, 0)
}

func (m *nullReader) nullFromDepth(expr hclsyntax.Expression, k known, depth int) string {
	if depth > 8 {
		return ""
	}
	switch e := expr.(type) {
	case *hclsyntax.ParenthesesExpr:
		return m.nullFromDepth(e.Expression, k, depth)
	case *hclsyntax.ScopeTraversalExpr:
		path := m.inputPath(e)
		if k[path] {
			return ""
		}
		if m.nullable[path] {
			return path
		}
		if local, ok := m.localOf(e); ok {
			return m.nullFromDepth(local, k, depth+1)
		}
	case *hclsyntax.FunctionCallExpr:
		if e.Name == "try" && len(e.Args) > 0 {
			return m.nullFromDepth(e.Args[0], k, depth)
		}
	case *hclsyntax.ConditionalExpr:
		whenTrue, whenFalse := m.proves(e.Condition, 0)
		if p := m.nullFromDepth(e.TrueResult, k.with(whenTrue), depth); p != "" {
			return p
		}
		return m.nullFromDepth(e.FalseResult, k.with(whenFalse), depth)
	}
	return ""
}

// inputPath spells a read by the input it reaches: a local that only renames
// an object of the spec (`hub = try(var.spec.hub, null)`) reads as that object.
func (m *nullReader) inputPath(e *hclsyntax.ScopeTraversalExpr) string {
	names := []string{e.Traversal.RootName()}
	for _, step := range e.Traversal[1:] {
		attr, ok := step.(hcl.TraverseAttr)
		if !ok {
			return ""
		}
		names = append(names, attr.Name)
	}
	for depth := 0; names[0] == "local" && len(names) > 1 && depth < 8; depth++ {
		expr := m.locals[names[1]]
		if call, ok := expr.(*hclsyntax.FunctionCallExpr); ok && call.Name == "try" && len(call.Args) > 0 {
			expr = call.Args[0]
		}
		target, ok := expr.(*hclsyntax.ScopeTraversalExpr)
		if !ok {
			break
		}
		resolved := []string{target.Traversal.RootName()}
		for _, step := range target.Traversal[1:] {
			attr, ok := step.(hcl.TraverseAttr)
			if !ok {
				return ""
			}
			resolved = append(resolved, attr.Name)
		}
		names = append(resolved, names[2:]...)
	}
	return strings.Join(names, ".")
}

func (m *nullReader) localOf(e *hclsyntax.ScopeTraversalExpr) (hclsyntax.Expression, bool) {
	if e.Traversal.RootName() != "local" || len(e.Traversal) != 2 {
		return nil, false
	}
	attr, ok := e.Traversal[1].(hcl.TraverseAttr)
	if !ok {
		return nil, false
	}
	expr, ok := m.locals[attr.Name]
	return expr, ok
}

// source is the input a plain read, or a try() around one, takes its value from.
func (m *nullReader) source(expr hclsyntax.Expression) string {
	switch e := expr.(type) {
	case *hclsyntax.ParenthesesExpr:
		return m.source(e.Expression)
	case *hclsyntax.ScopeTraversalExpr:
		return m.inputPath(e)
	case *hclsyntax.FunctionCallExpr:
		if e.Name == "try" && len(e.Args) > 0 {
			return m.source(e.Args[0])
		}
	}
	return ""
}

// coalesced is the input behind coalesce(x) or coalesce(x, ""), with or without
// a try() around it: forms that differ from null and from "" only when x was given.
func (m *nullReader) coalesced(expr hclsyntax.Expression) string {
	call, ok := expr.(*hclsyntax.FunctionCallExpr)
	if !ok || len(call.Args) == 0 {
		return ""
	}
	switch call.Name {
	case "try":
		if last, ok := literal(call.Args[len(call.Args)-1]); len(call.Args) == 2 && ok && (last.IsNull() || isZero(last)) {
			return m.coalesced(call.Args[0])
		}
	case "coalesce":
		for _, rest := range call.Args[1:] {
			if v, ok := literal(rest); !ok || !isZero(v) {
				return ""
			}
		}
		return m.source(call.Args[0])
	}
	return ""
}

// proves returns the inputs a condition shows are not null in each arm.
func (m *nullReader) proves(cond hclsyntax.Expression, depth int) (whenTrue, whenFalse known) {
	if depth > 8 {
		return nil, nil
	}
	switch e := cond.(type) {
	case *hclsyntax.ParenthesesExpr:
		return m.proves(e.Expression, depth)
	case *hclsyntax.UnaryOpExpr:
		if e.Op == hclsyntax.OpLogicalNot {
			t, f := m.proves(e.Val, depth)
			return f, t
		}
	case *hclsyntax.ScopeTraversalExpr:
		if local, ok := m.localOf(e); ok {
			return m.proves(local, depth+1)
		}
		if p := m.inputPath(e); p != "" {
			return known{p: true}, known{p: true}
		}
	case *hclsyntax.BinaryOpExpr:
		switch e.Op {
		case hclsyntax.OpLogicalAnd:
			lt, _ := m.proves(e.LHS, depth)
			rt, _ := m.proves(e.RHS, depth)
			return lt.with(rt), nil
		case hclsyntax.OpLogicalOr:
			_, lf := m.proves(e.LHS, depth)
			_, rf := m.proves(e.RHS, depth)
			return nil, lf.with(rf)
		case hclsyntax.OpEqual, hclsyntax.OpNotEqual:
			value, literal, ok := splitLiteral(e)
			if !ok {
				return nil, nil
			}
			// coalesce(x) != null, and coalesce(x, "") != "", hold only when x
			// was given; the modules write them inside a try().
			p, coalesced := m.source(value), false
			if p == "" {
				p, coalesced = m.coalesced(value), true
			}
			if p == "" {
				return nil, nil
			}
			same, different := known(nil), known(nil)
			if literal.IsNull() || (coalesced && isZero(literal)) {
				different = known{p: true}
			} else {
				same = known{p: true}
			}
			if e.Op == hclsyntax.OpEqual {
				return same, different
			}
			return different, same
		}
	}
	return nil, nil
}

func splitLiteral(e *hclsyntax.BinaryOpExpr) (hclsyntax.Expression, cty.Value, bool) {
	if v, ok := literal(e.RHS); ok {
		return e.LHS, v, true
	}
	if v, ok := literal(e.LHS); ok {
		return e.RHS, v, true
	}
	return nil, cty.NilVal, false
}

func literal(expr hclsyntax.Expression) (cty.Value, bool) {
	if len(expr.Variables()) > 0 {
		return cty.NilVal, false
	}
	v, diags := expr.Value(nil)
	return v, !diags.HasErrors()
}

func isNullLiteral(expr hclsyntax.Expression) bool {
	v, ok := literal(expr)
	return ok && v.IsNull()
}

// nullSafeFunctions accept a null argument and give back something sensible.
var nullSafeFunctions = map[string]bool{
	"can": true, "coalesce": true, "jsonencode": true, "yamlencode": true, "merge": true,
	"tobool": true, "tolist": true, "tomap": true, "tonumber": true, "toset": true, "tostring": true,
	"nonsensitive": true, "sensitive": true, "concat": true, "compact": true, "coalescelist": true, "one": true,
}

const (
	stopsPlan    = "OpenTofu stops on it; use coalesce to apply the default"
	losesDefault = "the fallback is skipped: only coalesce replaces a null"
)

// walk reports every read that loses a default or stops the plan. caught is
// true inside a try(), which turns a stop into its fallback.
func (m *nullReader) walk(expr hclsyntax.Expression, k known, caught bool) {
	needs := func(operand hclsyntax.Expression) {
		if p := m.nullFrom(operand, k); p != "" && !caught {
			m.report(operand, p, stopsPlan)
		}
	}
	switch e := expr.(type) {
	case *hclsyntax.ParenthesesExpr:
		m.walk(e.Expression, k, caught)
	case *hclsyntax.TemplateWrapExpr:
		m.walk(e.Wrapped, k, caught)
	case *hclsyntax.TemplateExpr:
		for _, part := range e.Parts {
			needs(part)
			m.walk(part, k, caught)
		}
	case *hclsyntax.UnaryOpExpr:
		needs(e.Val)
		m.walk(e.Val, k, caught)
	case *hclsyntax.BinaryOpExpr:
		m.binary(e, k, caught, needs)
	case *hclsyntax.ConditionalExpr:
		m.conditional(e, k, caught, needs)
	case *hclsyntax.FunctionCallExpr:
		m.call(e, k, caught, needs)
	case *hclsyntax.IndexExpr:
		needs(e.Key)
		m.walk(e.Collection, k, caught)
		m.walk(e.Key, k, caught)
	case *hclsyntax.TupleConsExpr:
		for _, item := range e.Exprs {
			m.walk(item, k, caught)
		}
	case *hclsyntax.ObjectConsExpr:
		for _, item := range e.Items {
			m.walk(item.KeyExpr, k, caught)
			m.walk(item.ValueExpr, k, caught)
		}
	case *hclsyntax.ObjectConsKeyExpr:
		if e.ForceNonLiteral {
			needs(e.Wrapped)
			m.walk(e.Wrapped, k, caught)
		}
	case *hclsyntax.ForExpr:
		m.walk(e.CollExpr, k, caught)
		inner := k
		if e.CondExpr != nil {
			needs(e.CondExpr)
			m.walk(e.CondExpr, k, caught)
			whenTrue, _ := m.proves(e.CondExpr, 0)
			inner = k.with(whenTrue)
		}
		if e.KeyExpr != nil {
			m.walk(e.KeyExpr, inner, caught)
		}
		m.walk(e.ValExpr, inner, caught)
	case *hclsyntax.RelativeTraversalExpr:
		m.walk(e.Source, k, caught)
	case *hclsyntax.SplatExpr:
		m.walk(e.Source, k, caught)
	}
}

func (m *nullReader) binary(e *hclsyntax.BinaryOpExpr, k known, caught bool, needs func(hclsyntax.Expression)) {
	switch e.Op {
	case hclsyntax.OpEqual, hclsyntax.OpNotEqual:
		// A null compares as a value of its own, so a comparison is safe
		// unless the fallback inside it is the very value compared with:
		// try(x, "a") == "a" is false when x is left out.
		for _, side := range []hclsyntax.Expression{e.LHS, e.RHS} {
			call, ok := side.(*hclsyntax.FunctionCallExpr)
			if !ok || call.Name != "try" {
				m.walk(side, k, caught)
				continue
			}
			for _, arg := range call.Args {
				m.walk(arg, k, true)
			}
			_, compared, ok := splitLiteral(e)
			fallback, isLiteral := literal(call.Args[len(call.Args)-1])
			if ok && isLiteral && !compared.IsNull() && !fallback.IsNull() && !isZero(fallback) && fallback.RawEquals(compared) {
				if p := m.nullFrom(call, k); p != "" {
					m.report(call, p, losesDefault)
				}
			}
		}
	case hclsyntax.OpLogicalAnd, hclsyntax.OpLogicalOr:
		needs(e.LHS)
		m.walk(e.LHS, k, caught)
		whenTrue, whenFalse := m.proves(e.LHS, 0)
		right := k.with(whenTrue)
		if e.Op == hclsyntax.OpLogicalOr {
			right = k.with(whenFalse)
		}
		if p := m.nullFrom(e.RHS, right); p != "" && !caught {
			m.report(e.RHS, p, stopsPlan)
		}
		m.walk(e.RHS, right, caught)
	default:
		needs(e.LHS)
		needs(e.RHS)
		m.walk(e.LHS, k, caught)
		m.walk(e.RHS, k, caught)
	}
}

// isZero says a fallback only stands for "unset" ("", 0, false), which a
// comparison with the same value reads the same way whether unset is null.
func isZero(v cty.Value) bool {
	return !v.IsNull() && (v.RawEquals(cty.StringVal("")) || v.RawEquals(cty.Zero) || v.RawEquals(cty.False))
}

func (m *nullReader) conditional(e *hclsyntax.ConditionalExpr, k known, caught bool, needs func(hclsyntax.Expression)) {
	needs(e.Condition)
	m.walk(e.Condition, k, caught)
	whenTrue, whenFalse := m.proves(e.Condition, 0)

	// x != "" ? <uses x> : <default>: null passes the test and lands where
	// the default belongs. With null as the other arm nothing is lost.
	for _, arm := range []struct {
		op         *hclsyntax.Operation
		used, rest hclsyntax.Expression
	}{{hclsyntax.OpNotEqual, e.TrueResult, e.FalseResult}, {hclsyntax.OpEqual, e.FalseResult, e.TrueResult}} {
		p := m.emptyTested(e.Condition, arm.op)
		if p == "" || k[p] || !m.nullable[p] || isNullLiteral(arm.rest) || !m.reads(arm.used, p) {
			continue
		}
		m.report(e, p, losesDefault)
		m.walk(arm.rest, k, caught)
		return
	}
	// x != "OFF" ? x : "a": null is not the sentinel either, so it goes on
	// as it is, past the default the other arm names.
	if v, ok := literal(e.FalseResult); ok && !v.IsNull() && !isZero(v) {
		if p := m.nullFrom(e.TrueResult, k.with(whenTrue)); p != "" && p == m.testedAgainst(e.Condition, hclsyntax.OpNotEqual) {
			m.report(e, p, losesDefault)
		}
	}
	m.walk(e.TrueResult, k.with(whenTrue), caught)
	m.walk(e.FalseResult, k.with(whenFalse), caught)
}

// testedAgainst returns the input a condition compares with a literal.
func (m *nullReader) testedAgainst(cond hclsyntax.Expression, op *hclsyntax.Operation) string {
	e, ok := cond.(*hclsyntax.BinaryOpExpr)
	if !ok || e.Op != op {
		return ""
	}
	value, lit, ok := splitLiteral(e)
	if !ok || lit.IsNull() {
		return ""
	}
	return m.source(value)
}

// emptyTested returns the input a condition compares with a zero value.
func (m *nullReader) emptyTested(cond hclsyntax.Expression, op *hclsyntax.Operation) string {
	for {
		paren, ok := cond.(*hclsyntax.ParenthesesExpr)
		if !ok {
			break
		}
		cond = paren.Expression
	}
	e, ok := cond.(*hclsyntax.BinaryOpExpr)
	if !ok || e.Op != op {
		return ""
	}
	value, lit, ok := splitLiteral(e)
	if !ok || lit.IsNull() || !isZero(lit) {
		return ""
	}
	return m.source(value)
}

func (m *nullReader) reads(expr hclsyntax.Expression, path string) bool {
	for _, t := range expr.Variables() {
		if m.inputPath(&hclsyntax.ScopeTraversalExpr{Traversal: t}) == path {
			return true
		}
	}
	return false
}

func (m *nullReader) call(e *hclsyntax.FunctionCallExpr, k known, caught bool, needs func(hclsyntax.Expression)) {
	switch {
	case e.Name == "try" && len(e.Args) > 1:
		// A fallback of "", 0 or false only stands for "unset". What reads
		// the result is what decides, and that is checked where it is read.
		fallback, isLiteral := literal(e.Args[len(e.Args)-1])
		unset := isLiteral && (fallback.IsNull() || isZero(fallback))
		if p := m.nullFrom(e.Args[0], k); p != "" && !unset {
			m.report(e, p, losesDefault)
		}
		for i, arg := range e.Args {
			m.walk(arg, k, caught || i < len(e.Args)-1)
		}
		return
	case e.Name == "coalesce":
		// coalesce is what replaces a null, so a try() directly inside it
		// may hand one on.
		for _, arg := range e.Args {
			if call, ok := arg.(*hclsyntax.FunctionCallExpr); ok && call.Name == "try" {
				for _, inner := range call.Args {
					m.walk(inner, k, true)
				}
				continue
			}
			m.walk(arg, k, caught)
		}
		return
	}
	for _, arg := range e.Args {
		if !nullSafeFunctions[e.Name] {
			needs(arg)
		}
		m.walk(arg, k, caught)
	}
}
