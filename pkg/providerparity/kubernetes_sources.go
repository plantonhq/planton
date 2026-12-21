//go:build !codegen
// +build !codegen

// Kubernetes source census: for every Kubernetes kind, which upstream
// definition its module installs, read from the module itself -- the
// Kubernetes lane's twin of the module census, which reads which resources a
// Terraform module consumes.
//
// Four places say where a kind's definition comes from:
//
//   - Each `resource "helm_release"` block names a chart (repository, chart,
//     version). The census evaluates those three arguments the way Terraform
//     would for a manifest that leaves the version unset, and records a chart
//     pin per release.
//   - `local.helm_crds_args` (the contract helm_crds.tf documents) names the
//     chart or the upstream bundle the module derives its CRDs from, and the
//     version it derives them at.
//   - kind_meta's kubernetes_manifest_projection names the upstream kind a
//     projected kind renders, and its prerequisite names the kind that
//     installs the definition.
//   - Each typed resource that applies a built-in workload object
//     (kubernetes_deployment_v1, ..._stateful_set_v1, ..._daemon_set_v1,
//     ..._job_v1, ..._cron_job_v1) names the object, measured against its
//     spec in Kubernetes' published API (kubernetes_api.go).
//
// Evaluation is real HCL evaluation, never pattern matching on text:
// var.spec is the spec as the module receives it when the author sets nothing
// (the platform's proto defaults applied, then the module's own optional()
// defaults from variables.tf), and the module's locals are evaluated in
// dependency order. An argument that does not evaluate to a known string is
// recorded as Unresolved with the expression and the reason -- never guessed.
// A kind with none of the four sources carries NotMeasured with a reason a
// person can act on: nothing is skipped silently.

package providerparity

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/ext/tryfunc"
	"github.com/hashicorp/hcl/v2/ext/typeexpr"
	"github.com/hashicorp/hcl/v2/hclparse"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/pkg/errors"
	"github.com/plantonhq/planton/internal/manifest/protodefaults"
	"github.com/plantonhq/planton/pkg/catalogkindreflect"
	"github.com/plantonhq/planton/pkg/kubernetes/upstreamschemas"
	"github.com/plantonhq/planton/shared/catalogkind"
	"github.com/zclconf/go-cty/cty"
	"github.com/zclconf/go-cty/cty/convert"
	"github.com/zclconf/go-cty/cty/function"
	"github.com/zclconf/go-cty/cty/function/stdlib"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// ReleaseSource is one `resource "helm_release"` block of a module.
type ReleaseSource struct {
	// Label is the block's resource name, e.g. "istiod".
	Label string
	// Chart is the chart the release installs, at the version the module
	// installs when the spec leaves the version unset. When Unresolved is
	// set, Chart holds only what did resolve (its repository and name when
	// just the version is the user's choice) and is not a complete pin.
	Chart upstreamschemas.Pin
	// Unresolved says why the release's chart is not known from the module
	// alone, naming the expression; empty when Chart is complete.
	Unresolved string
}

// CRDInstall is one source local.helm_crds_args derives a module's CRDs
// from: the chart branch's chart, or one URL of the bundle branch.
type CRDInstall struct {
	// Pin is a chart pin (chart branch) or a bundle pin whose source is the
	// URL template with {{version}} (bundle branch), at the version the CRDs
	// derive at. Partial when Unresolved is set.
	Pin upstreamschemas.Pin
	// Unresolved says why the source is not known from the module alone.
	Unresolved string
}

// ProjectionSource is a kind's kubernetes_manifest_projection: the upstream
// kind it renders.
type ProjectionSource struct {
	// Group is the API group, "" for the core group.
	Group   string
	Version string
	Kind    string
	// Installer is the kind's prerequisite, the kind that installs the
	// definition; "" when the kind lists no prerequisite (a definition the
	// platform serves), and the prerequisites joined with "," in the
	// unexpected case of several.
	Installer string
}

// ObjectSource is one built-in Kubernetes object a module applies itself --
// through a typed resource (a kubernetes_deployment_v1 block), or, for a kind
// whose registry entry sets kubernetes_workload_object, as the object Planton
// renders from the spec and the module applies with kubectl_manifest:
// measured against the object's spec in Kubernetes' published API.
type ObjectSource struct {
	// Label is the block's resource name, e.g. "this" or "agent_reader".
	Label string
	// Resource is the typed resource, e.g. "kubernetes_deployment_v1".
	Resource string
	// APIVersion and Kind name the object ("apps/v1", "Deployment").
	APIVersion string
	Kind       string
}

// objectResources are the typed resources that apply one built-in workload
// object, by the object they apply. A module's other typed resources (a
// Service, a Secret, a namespace) are not measured yet: the workload's pod is
// where depth lives, and these are what the catalog's workload kinds are.
var objectResources = map[string]ObjectSource{
	"kubernetes_deployment_v1":   {APIVersion: "apps/v1", Kind: "Deployment"},
	"kubernetes_stateful_set_v1": {APIVersion: "apps/v1", Kind: "StatefulSet"},
	"kubernetes_daemon_set_v1":   {APIVersion: "apps/v1", Kind: "DaemonSet"},
	"kubernetes_job_v1":          {APIVersion: "batch/v1", Kind: "Job"},
	"kubernetes_cron_job_v1":     {APIVersion: "batch/v1", Kind: "CronJob"},
}

// KindSource is where one Kubernetes kind's upstream definitions come from.
type KindSource struct {
	// Kind is the registry name, e.g. "KubernetesOtelOperator".
	Kind        string
	Releases    []ReleaseSource
	CRDInstalls []CRDInstall
	Projection  *ProjectionSource
	// Objects are the built-in workload objects the module applies itself,
	// in file order.
	Objects []ObjectSource
	// NotMeasured is set, with the reason, when the kind has no release, no
	// CRD derivation and no projection: what a person would change to make
	// the kind measurable, or why it needs no upstream definition.
	NotMeasured string
	// Fetches is every URL the module's `data "http"` blocks read, for a
	// manifest that sets nothing: sorted, without duplicates. A block with
	// for_each or count contributes one URL per instance; a block whose
	// count or for_each is empty fetches nothing.
	Fetches []string
	// FetchesUnresolved names each `data "http"` URL that does not evaluate
	// to a known string, with the reason.
	FetchesUnresolved []string
}

// kubernetesCoreReason is the NotMeasured reason of a kind that renders only
// built-in Kubernetes objects.
const kubernetesCoreReason = "no upstream definition: the module renders core Kubernetes objects itself (no chart, no custom resource), and the Kubernetes API those objects belong to is not measured against yet"

// KubernetesSourceCensus reads, for every implemented Kubernetes kind, the
// upstream definitions its module installs, sorted by kind. A missing or
// unparseable module is a NotMeasured reason, never an error; an error means
// the registry itself could not be read (a proto default that does not
// convert to its field's type).
func KubernetesSourceCensus(repoRoot string) ([]KindSource, error) {
	provider := catalogkind.CatalogProvider_kubernetes
	var out []KindSource
	for _, kind := range catalogkindreflect.KindsList() {
		if catalogkindreflect.GetProvider(kind) != provider {
			continue
		}
		msg, err := catalogkindreflect.NewInstance(kind)
		if err != nil {
			continue // enum value exists but the kind is not implemented yet
		}
		ks := KindSource{Kind: kind.String(), Projection: projectionOf(kind)}
		moduleRel := filepath.Join(catalogRoot, catalogkindreflect.ProviderDirName(provider), strings.ToLower(kind.String()), "iac", "tf")
		moduleAbs := filepath.Join(repoRoot, moduleRel)
		if _, err := os.Stat(moduleAbs); os.IsNotExist(err) {
			if ks.Projection == nil {
				ks.NotMeasured = fmt.Sprintf("no Terraform module at %s to read an installed definition from", moduleRel)
			}
			out = append(out, ks)
			continue
		}
		specField := msg.ProtoReflect().Descriptor().Fields().ByName("spec")
		if specField == nil || specField.Kind() != protoreflect.MessageKind {
			return nil, errors.Errorf("kind %s has no spec message", kind)
		}
		spec, err := specInputValue(msg.ProtoReflect().Mutable(specField).Message())
		if err != nil {
			return nil, errors.Wrapf(err, "kind %s", kind)
		}
		module, err := loadTFModule(moduleAbs)
		if err != nil {
			if ks.Projection == nil {
				ks.NotMeasured = fmt.Sprintf("the module at %s does not parse, so what it installs cannot be read: %v", moduleRel, err)
			}
			out = append(out, ks)
			continue
		}
		eval := newModuleEval(module, spec)
		ks.Releases = eval.releases()
		ks.CRDInstalls = eval.crdInstalls()
		ks.Fetches, ks.FetchesUnresolved = eval.fetches()
		ks.Objects = module.objects
		if obj := workloadObjectOf(kind); obj != nil {
			// A workload-object kind's module applies the object Planton
			// renders from the spec (the registry's fact, never a name
			// inference); it is measured like a typed resource's object.
			if !module.appliesWorkloadObject() {
				return nil, errors.Errorf("kind %s declares kubernetes_workload_object, but its module at %s applies no var.%s", kind, moduleRel, workloadObjectVariable)
			}
			ks.Objects = append(ks.Objects, ObjectSource{Label: "this", Resource: "kubectl_manifest", APIVersion: obj.GetApiVersion(), Kind: obj.GetKind()})
		}
		if len(ks.Releases) == 0 && len(ks.CRDInstalls) == 0 && ks.Projection == nil && len(ks.Objects) == 0 {
			ks.NotMeasured = module.notMeasuredReason(catalogkindreflect.Prerequisites(kind))
		}
		out = append(out, ks)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Kind < out[j].Kind })
	return out, nil
}

// workloadObjectVariable is the module variable carrying a workload-object
// kind's rendered object (pkg/iac/tofu/generators.WorkloadObjectVariable).
const workloadObjectVariable = "workload_object"

// workloadObjectOf reads a kind's kubernetes_workload_object, nil when the
// kind declares none.
func workloadObjectOf(kind catalogkind.CatalogKind) *catalogkind.KubernetesWorkloadObject {
	meta, err := catalogkindreflect.KindMeta(kind)
	if err != nil {
		return nil
	}
	return meta.GetKubernetesWorkloadObject()
}

// appliesWorkloadObject reports whether the module applies the rendered
// workload object: a kubectl_manifest whose body reads var.workload_object.
func (m *tfModule) appliesWorkloadObject() bool {
	for _, src := range m.src {
		if strings.Contains(string(src), "var."+workloadObjectVariable) && m.resources["kubectl_manifest"] {
			return true
		}
	}
	return false
}

// projectionOf reads a kind's kubernetes_manifest_projection, nil when the
// kind declares none.
func projectionOf(kind catalogkind.CatalogKind) *ProjectionSource {
	meta, err := catalogkindreflect.KindMeta(kind)
	if err != nil || meta.GetKubernetesManifestProjection() == nil {
		return nil
	}
	p := meta.GetKubernetesManifestProjection()
	out := &ProjectionSource{Version: p.GetApiVersion(), Kind: p.GetKind()}
	if i := strings.LastIndex(p.GetApiVersion(), "/"); i >= 0 {
		out.Group, out.Version = p.GetApiVersion()[:i], p.GetApiVersion()[i+1:]
	}
	var installers []string
	for _, pre := range meta.GetPrerequisites() {
		installers = append(installers, pre.String())
	}
	out.Installer = strings.Join(installers, ",")
	return out
}

// ---------------------------------------------------------------------------
// var.spec: the spec as the module receives it
// ---------------------------------------------------------------------------

// specInputValue is the value of var.spec for a manifest that sets nothing:
// the platform's defaulting applied exactly as manifests are defaulted
// (internal/manifest/protodefaults: every scalar's
// (dev.planton.shared.options.default), while an unset nested message stays
// unset), then mirrored field for field. An unset field is null -- the
// value Terraform sees for an attribute the manifest omits -- so the module's
// own optional() defaults and try()/coalesce() fallbacks apply on top, as
// they do in a deployment. A nested message is therefore null, not an object
// of its defaults: a manifest that omits a block sends none, and modelling it
// as present would send try() down a branch no deployment takes.
func specInputValue(spec protoreflect.Message) (cty.Value, error) {
	if err := protodefaults.ApplyDefaults(spec.Interface()); err != nil {
		return cty.NilVal, errors.Wrap(err, "applying the spec's proto defaults")
	}
	return messageValue(spec), nil
}

func messageValue(m protoreflect.Message) cty.Value {
	fields := m.Descriptor().Fields()
	attrs := make(map[string]cty.Value, fields.Len())
	for i := 0; i < fields.Len(); i++ {
		fd := fields.Get(i)
		if !m.Has(fd) {
			attrs[string(fd.Name())] = cty.NullVal(cty.DynamicPseudoType)
			continue
		}
		attrs[string(fd.Name())] = fieldValue(fd, m.Get(fd))
	}
	return cty.ObjectVal(attrs)
}

func fieldValue(fd protoreflect.FieldDescriptor, v protoreflect.Value) cty.Value {
	switch {
	case fd.IsList():
		list := v.List()
		elems := make([]cty.Value, list.Len())
		for i := range elems {
			elems[i] = singularValue(fd, list.Get(i))
		}
		return cty.TupleVal(elems)
	case fd.IsMap():
		attrs := map[string]cty.Value{}
		v.Map().Range(func(k protoreflect.MapKey, mv protoreflect.Value) bool {
			attrs[k.String()] = singularValue(fd.MapValue(), mv)
			return true
		})
		return cty.ObjectVal(attrs)
	}
	return singularValue(fd, v)
}

func singularValue(fd protoreflect.FieldDescriptor, v protoreflect.Value) cty.Value {
	switch fd.Kind() {
	case protoreflect.MessageKind, protoreflect.GroupKind:
		msg := v.Message()
		switch string(fd.Message().FullName()) {
		case stringValueOrRefFullName:
			// The runner hands the module the resolved string; a literal is
			// that string, a reference is resolved only at deploy.
			if lit := msg.Descriptor().Fields().ByName("value"); lit != nil && msg.Has(lit) {
				return cty.StringVal(msg.Get(lit).String())
			}
			return cty.NullVal(cty.String)
		}
		if wellKnownValueLeafFullNames[string(fd.Message().FullName())] {
			return cty.DynamicVal // free-form data, never a chart coordinate
		}
		return messageValue(msg)
	case protoreflect.BoolKind:
		return cty.BoolVal(v.Bool())
	case protoreflect.StringKind:
		return cty.StringVal(v.String())
	case protoreflect.BytesKind:
		return cty.StringVal(string(v.Bytes()))
	case protoreflect.EnumKind:
		if ev := fd.Enum().Values().ByNumber(v.Enum()); ev != nil {
			return cty.StringVal(string(ev.Name()))
		}
		return cty.NumberIntVal(int64(v.Enum()))
	case protoreflect.Uint32Kind, protoreflect.Fixed32Kind, protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		return cty.NumberUIntVal(v.Uint())
	case protoreflect.FloatKind, protoreflect.DoubleKind:
		return cty.NumberFloatVal(v.Float())
	default:
		return cty.NumberIntVal(v.Int())
	}
}

// ---------------------------------------------------------------------------
// The module
// ---------------------------------------------------------------------------

// tfModule is one module's parsed top-level declarations.
type tfModule struct {
	src       map[string][]byte
	locals    map[string]hclsyntax.Expression
	variables map[string]*hclsyntax.Block
	releases  []*hclsyntax.Block
	// resources and dataSources are the declared block types, e.g.
	// "kubectl_manifest" and "http".
	resources   map[string]bool
	dataSources map[string]bool
	// httpFetches are the `data "http"` blocks, in file order.
	httpFetches []*hclsyntax.Block
	// objects are the built-in workload objects the module applies through
	// typed resources, in file order.
	objects []ObjectSource
}

// loadTFModule HCL-parses every top-level *.tf file of a module, in file
// name order (so releases keep a stable order).
func loadTFModule(dir string) (*tfModule, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, errors.Wrapf(err, "reading module dir %s", dir)
	}
	m := &tfModule{
		src:         map[string][]byte{},
		locals:      map[string]hclsyntax.Expression{},
		variables:   map[string]*hclsyntax.Block{},
		resources:   map[string]bool{},
		dataSources: map[string]bool{},
	}
	parser := hclparse.NewParser()
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".tf") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		content, err := os.ReadFile(path)
		if err != nil {
			return nil, errors.Wrapf(err, "reading %s", entry.Name())
		}
		file, diags := parser.ParseHCL(content, path)
		if diags.HasErrors() {
			return nil, errors.Errorf("parsing %s: %s", entry.Name(), diags.Error())
		}
		m.src[path] = content
		body, ok := file.Body.(*hclsyntax.Body)
		if !ok {
			return nil, errors.Errorf("parsing %s: unexpected body type %T", entry.Name(), file.Body)
		}
		for _, block := range body.Blocks {
			switch {
			case block.Type == "locals":
				for name, attr := range block.Body.Attributes {
					if _, dup := m.locals[name]; !dup {
						m.locals[name] = attr.Expr
					}
				}
			case block.Type == "variable" && len(block.Labels) == 1:
				m.variables[block.Labels[0]] = block
			case block.Type == "resource" && len(block.Labels) == 2:
				m.resources[block.Labels[0]] = true
				if block.Labels[0] == "helm_release" {
					m.releases = append(m.releases, block)
				}
				if o, ok := objectResources[block.Labels[0]]; ok {
					o.Label, o.Resource = block.Labels[1], block.Labels[0]
					m.objects = append(m.objects, o)
				}
			case block.Type == "data" && len(block.Labels) == 2:
				m.dataSources[block.Labels[0]] = true
				if block.Labels[0] == "http" {
					m.httpFetches = append(m.httpFetches, block)
				}
			}
		}
	}
	return m, nil
}

// apiVersionLiteralRe finds apiVersion values the module writes literally,
// in HCL (`apiVersion = "kafka.strimzi.io/v1beta2"`, or the
// `api_version = "..."` local a manifest reads), or in embedded YAML
// (`apiVersion: apps/v1`). Used only to word a NotMeasured reason, never to
// measure.
var apiVersionLiteralRe = regexp.MustCompile(`(?:apiVersion|api_version)"?\s*[=:]\s*"?([a-z0-9][a-z0-9.\-]*/)?(v[0-9][a-z0-9]*)\b`)

// builtinAPIGroups are the API groups Kubernetes serves itself; any other
// group is a custom resource some installer defines.
var builtinAPIGroups = map[string]bool{
	"": true, "apps": true, "batch": true, "autoscaling": true, "policy": true,
	"networking.k8s.io": true, "rbac.authorization.k8s.io": true, "storage.k8s.io": true,
	"scheduling.k8s.io": true, "admissionregistration.k8s.io": true, "coordination.k8s.io": true,
	"discovery.k8s.io": true, "certificates.k8s.io": true, "node.k8s.io": true,
	"apiextensions.k8s.io": true, "flowcontrol.apiserver.k8s.io": true,
}

// notMeasuredReason words why a module with no release, no CRD derivation
// and no projection is not measured against an upstream definition.
func (m *tfModule) notMeasuredReason(prerequisites []catalogkind.CatalogKind) string {
	if m.dataSources["http"] {
		return `installs upstream's release manifests, which it downloads (data "http"): the definitions they carry are measured where they are used, by the kinds that render them, and the kind's own settings configure the manifests, which publish no schema to measure them against`
	}
	custom := map[string]bool{}
	literal, core, decodes := false, false, false
	for _, content := range m.src {
		decodes = decodes || strings.Contains(string(content), "yamldecode(")
		for _, match := range apiVersionLiteralRe.FindAllStringSubmatch(string(content), -1) {
			literal = true
			group := strings.TrimSuffix(match[1], "/")
			if builtinAPIGroups[group] {
				core = true
			} else {
				custom[group+"/"+match[2]] = true
			}
		}
	}
	for resource := range m.resources {
		if strings.HasPrefix(resource, "kubernetes_") {
			core = true
		}
	}
	if len(custom) > 0 {
		var versions []string
		for v := range custom {
			versions = append(versions, v)
		}
		sort.Strings(versions)
		reason := fmt.Sprintf("the module renders custom resources (%s) but the kind declares no kubernetes_manifest_projection, so no upstream definition is tied to it", strings.Join(versions, ", "))
		if core {
			reason = fmt.Sprintf("the module renders core Kubernetes objects itself (whose Kubernetes API is not measured against yet) and custom resources (%s) that no kubernetes_manifest_projection ties to an upstream definition", strings.Join(versions, ", "))
		}
		if len(prerequisites) > 0 {
			var names []string
			for _, p := range prerequisites {
				names = append(names, p.String())
			}
			reason += fmt.Sprintf("; its prerequisites (%s) install them", strings.Join(names, ", "))
		}
		return reason
	}
	if m.resources["kubectl_manifest"] && (!literal || decodes) {
		return "the module applies manifests the spec supplies (or whose apiVersion it computes), so which definitions they use is the user's choice and none can be read from the module"
	}
	return kubernetesCoreReason
}

// ---------------------------------------------------------------------------
// Evaluation
// ---------------------------------------------------------------------------

const (
	localPending uint8 = iota
	localEvaluating
	localDone
)

// moduleEval evaluates a module's locals and arguments against one var.spec.
type moduleEval struct {
	m          *tfModule
	vars       map[string]cty.Value
	varReasons map[string]string
	locals     map[string]cty.Value
	state      map[string]uint8
	// reasons maps "local.<name>[.<key>...]" to why that value (or object
	// attribute) did not evaluate.
	reasons map[string]string
	// instance binds each or count while one instance of a repeated block
	// is evaluated; nil otherwise.
	instance map[string]cty.Value
}

func newModuleEval(m *tfModule, spec cty.Value) *moduleEval {
	e := &moduleEval{
		m:          m,
		vars:       map[string]cty.Value{},
		varReasons: map[string]string{},
		locals:     map[string]cty.Value{},
		state:      map[string]uint8{},
		reasons:    map[string]string{},
	}
	inputs := map[string]cty.Value{
		"spec": spec,
		"metadata": cty.ObjectVal(map[string]cty.Value{
			"name": cty.StringVal("example"),
			"id":   cty.NullVal(cty.String),
			"org":  cty.NullVal(cty.String),
			"env":  cty.NullVal(cty.String),
		}),
	}
	for name, block := range m.variables {
		raw, given := inputs[name]
		if !given {
			if def := block.Body.Attributes["default"]; def != nil {
				if v, diags := def.Expr.Value(nil); !diags.HasErrors() {
					raw, given = v, true
				}
			}
		}
		if !given {
			e.vars[name] = cty.DynamicVal
			e.varReasons[name] = fmt.Sprintf("var.%s has no default; the runner sets it", name)
			continue
		}
		e.vars[name] = typedInput(block, raw)
	}
	for name, v := range inputs {
		if _, declared := e.vars[name]; !declared {
			e.vars[name] = v
		}
	}
	names := make([]string, 0, len(m.locals))
	for name := range m.locals {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		e.local(name)
	}
	return e
}

// typedInput is what Terraform makes of an input: the variable's optional()
// defaults applied, then the value converted to its declared type. A value
// that does not convert keeps its defaults-applied form.
func typedInput(block *hclsyntax.Block, raw cty.Value) cty.Value {
	typeAttr := block.Body.Attributes["type"]
	if typeAttr == nil {
		return raw
	}
	ty, defaults, diags := typeexpr.TypeConstraintWithDefaults(typeAttr.Expr)
	if diags.HasErrors() {
		return raw
	}
	v := raw
	if defaults != nil && !v.IsNull() {
		v = defaults.Apply(v)
	}
	if converted, err := convert.Convert(v, ty); err == nil {
		return converted
	}
	return v
}

// local evaluates one local after the locals it references (dependency
// order, with a cycle read as unknown). A local that does not evaluate stays
// unknown with its reason recorded; an object literal that partly evaluates
// keeps the attributes that did.
func (e *moduleEval) local(name string) cty.Value {
	switch e.state[name] {
	case localDone:
		return e.locals[name]
	case localEvaluating:
		e.reasons["local."+name] = "it is part of a reference cycle"
		return cty.DynamicVal
	}
	expr := e.m.locals[name]
	e.state[name] = localEvaluating
	for _, t := range expr.Variables() {
		if dep := traversalAttr(t, 1); t.RootName() == "local" && dep != "" {
			if _, declared := e.m.locals[dep]; declared {
				e.local(dep)
			}
		}
	}
	v := e.partial(expr, "local."+name)
	e.locals[name] = v
	e.state[name] = localDone
	return v
}

func (e *moduleEval) partial(expr hclsyntax.Expression, path string) cty.Value {
	v, diags := expr.Value(e.ctx(expr))
	if !diags.HasErrors() {
		return v
	}
	if obj, ok := expr.(*hclsyntax.ObjectConsExpr); ok {
		attrs := map[string]cty.Value{}
		for _, item := range obj.Items {
			key, ok := staticKey(item.KeyExpr)
			if !ok {
				attrs = nil
				break
			}
			attrs[key] = e.partial(item.ValueExpr, path+"."+key)
		}
		if attrs != nil {
			return cty.ObjectVal(attrs)
		}
	}
	e.reasons[path] = diagText(diags)
	return cty.DynamicVal
}

// ctx is the evaluation context for one expression: var, the locals it
// references (unknown until evaluated), and every other root it reads --
// resources, data sources, path, each -- as unknown, because those are
// known only when Terraform applies the module.
func (e *moduleEval) ctx(expr hcl.Expression) *hcl.EvalContext {
	vars := map[string]cty.Value{"var": cty.ObjectVal(e.vars)}
	localVals := map[string]cty.Value{}
	for _, t := range expr.Variables() {
		switch root := t.RootName(); root {
		case "var":
		case "local":
			name := traversalAttr(t, 1)
			if _, declared := e.m.locals[name]; !declared || name == "" {
				continue
			}
			if e.state[name] == localDone {
				localVals[name] = e.locals[name]
			} else {
				localVals[name] = cty.DynamicVal
			}
		default:
			vars[root] = cty.DynamicVal
		}
	}
	vars["local"] = cty.ObjectVal(localVals)
	for name, v := range e.instance {
		vars[name] = v
	}
	return &hcl.EvalContext{Variables: vars, Functions: tfFunctions}
}

// str evaluates an argument that must be a known, non-empty string; the
// second result is why it is not, naming the expression.
func (e *moduleEval) str(expr hcl.Expression, what string) (string, string) {
	src := e.text(expr.Range())
	v, diags := expr.Value(e.ctx(expr))
	if diags.HasErrors() {
		return "", fmt.Sprintf("`%s` does not evaluate: %s", src, diagText(diags))
	}
	if !v.IsWhollyKnown() {
		return "", fmt.Sprintf("`%s` is not known: %s", src, e.whyUnknown(expr))
	}
	if v.IsNull() || (v.Type() == cty.String && strings.TrimSpace(v.AsString()) == "") {
		if unset := e.unsetSpecRefs(expr, map[string]bool{}); len(unset) > 0 {
			return "", fmt.Sprintf("the %s is the user's choice: %s has no default", what, strings.Join(unset, ", "))
		}
		if v.IsNull() {
			return "", fmt.Sprintf("`%s` evaluates to null", src)
		}
		return "", fmt.Sprintf("`%s` evaluates to an empty string", src)
	}
	s, err := convert.Convert(v, cty.String)
	if err != nil {
		return "", fmt.Sprintf("`%s` is %s, not a string", src, v.Type().FriendlyName())
	}
	return strings.TrimSpace(s.AsString()), ""
}

// strList evaluates an argument that must be a known list of strings.
func (e *moduleEval) strList(expr hcl.Expression, what string) ([]string, string) {
	src := e.text(expr.Range())
	v, diags := expr.Value(e.ctx(expr))
	if diags.HasErrors() {
		return nil, fmt.Sprintf("`%s` does not evaluate: %s", src, diagText(diags))
	}
	if !v.IsWhollyKnown() {
		return nil, fmt.Sprintf("`%s` is not known: %s", src, e.whyUnknown(expr))
	}
	if v.IsNull() || !(v.Type().IsListType() || v.Type().IsTupleType() || v.Type().IsSetType()) {
		return nil, fmt.Sprintf("`%s` is not a list of %s", src, what)
	}
	var out []string
	for it := v.ElementIterator(); it.Next(); {
		_, ev := it.Element()
		s, err := convert.Convert(ev, cty.String)
		if err != nil || s.IsNull() {
			return nil, fmt.Sprintf("`%s` holds an element that is not a string", src)
		}
		out = append(out, s.AsString())
	}
	if len(out) == 0 {
		return nil, fmt.Sprintf("`%s` names no %s", src, what)
	}
	return out, ""
}

// whyUnknown names each reference that makes an expression unknown, through
// the locals it reads, down to the root cause.
func (e *moduleEval) whyUnknown(expr hcl.Expression) string {
	var out []string
	seen := map[string]bool{}
	e.collectUnknown(expr, map[string]bool{}, func(r string) {
		if !seen[r] {
			seen[r] = true
			out = append(out, r)
		}
	})
	if len(out) == 0 {
		return "a value it reads is not known"
	}
	return strings.Join(out, "; ")
}

func (e *moduleEval) collectUnknown(expr hcl.Expression, visited map[string]bool, emit func(string)) {
	ctx := e.ctx(expr)
	for _, t := range expr.Variables() {
		v, diags := t.TraverseAbs(ctx)
		if diags.HasErrors() || v.IsWhollyKnown() {
			continue
		}
		text := e.text(t.SourceRange())
		switch root := t.RootName(); root {
		case "local":
			name := traversalAttr(t, 1)
			path := traversalPath(t)
			found := false
			for _, key := range e.reasonKeys() {
				if key == path || strings.HasPrefix(path, key+".") || strings.HasPrefix(key, path+".") {
					emit(fmt.Sprintf("`%s` does not evaluate (%s)", key, e.reasons[key]))
					found = true
				}
			}
			if found || visited[name] {
				continue
			}
			visited[name] = true
			if inner, ok := e.m.locals[name]; ok {
				e.collectUnknown(inner, visited, emit)
			}
		case "var":
			if r := e.varReasons[traversalAttr(t, 1)]; r != "" {
				emit(r)
			} else {
				emit(fmt.Sprintf("`%s` is not known", text))
			}
		case "each", "count":
			emit(fmt.Sprintf("`%s` differs per instance of the block", text))
		default:
			emit(fmt.Sprintf("`%s` is known only when Terraform applies the module", text))
		}
	}
}

func (e *moduleEval) reasonKeys() []string {
	keys := make([]string, 0, len(e.reasons))
	for k := range e.reasons {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// unsetSpecRefs names the var.spec fields an expression reads, directly or
// through locals, that are null for a manifest that sets nothing.
func (e *moduleEval) unsetSpecRefs(expr hcl.Expression, visited map[string]bool) []string {
	var out []string
	ctx := e.ctx(expr)
	for _, t := range expr.Variables() {
		switch t.RootName() {
		case "var":
			if traversalAttr(t, 1) != "spec" || len(t) < 3 {
				continue
			}
			if v, diags := t.TraverseAbs(ctx); !diags.HasErrors() && v.IsKnown() && v.IsNull() {
				ref := "`" + traversalPath(t) + "`"
				if !contains(out, ref) {
					out = append(out, ref)
				}
			}
		case "local":
			name := traversalAttr(t, 1)
			if inner, ok := e.m.locals[name]; ok && !visited[name] {
				visited[name] = true
				for _, ref := range e.unsetSpecRefs(inner, visited) {
					if !contains(out, ref) {
						out = append(out, ref)
					}
				}
			}
		}
	}
	return out
}

// text is an expression's source, on one line.
func (e *moduleEval) text(rng hcl.Range) string {
	content := e.m.src[rng.Filename]
	if content == nil || rng.End.Byte > len(content) || rng.Start.Byte > rng.End.Byte {
		return rng.String()
	}
	s := strings.Join(strings.Fields(string(content[rng.Start.Byte:rng.End.Byte])), " ")
	if len(s) > 160 {
		s = s[:157] + "..."
	}
	return s
}

// ---------------------------------------------------------------------------
// Releases and CRD derivations
// ---------------------------------------------------------------------------

func (e *moduleEval) releases() []ReleaseSource {
	var out []ReleaseSource
	for _, block := range e.m.releases {
		out = append(out, e.release(block))
	}
	return out
}

func (e *moduleEval) release(block *hclsyntax.Block) ReleaseSource {
	rs := ReleaseSource{Label: block.Labels[1]}
	attrs := block.Body.Attributes
	chartAttr := attrs["chart"]
	if chartAttr == nil {
		rs.Unresolved = "the release sets no chart"
		return rs
	}
	chart, why := e.str(chartAttr.Expr, "chart")
	if why != "" {
		rs.Unresolved = why
		return rs
	}
	source := ""
	switch {
	case strings.Contains(chart, "://"):
		// A chart given as a full oci:// or https:// reference carries its
		// own location; Helm ignores the repository.
		source = strings.TrimSuffix(chart, "/")
	case attrs["repository"] == nil:
		rs.Unresolved = fmt.Sprintf("the release sets no repository, so chart %q is a path the runner reads locally", chart)
		return rs
	default:
		repo, why := e.str(attrs["repository"].Expr, "repository")
		if why != "" {
			rs.Unresolved = why
			return rs
		}
		source = strings.TrimSuffix(repo, "/") + "/" + chart
	}
	rs.Chart = upstreamschemas.Pin{Kind: upstreamschemas.PinChart, Source: source}
	versionAttr := attrs["version"]
	if versionAttr == nil {
		rs.Unresolved = "the release pins no version, so Helm installs the repository's newest chart"
		return rs
	}
	version, why := e.str(versionAttr.Expr, "version")
	if why != "" {
		rs.Unresolved = why
		return rs
	}
	rs.Chart.Version = version
	return rs
}

// fetches evaluates the url of every `data "http"` block, once per instance
// when the block repeats through for_each or count.
func (e *moduleEval) fetches() ([]string, []string) {
	urls := map[string]bool{}
	var unresolved []string
	note := func(reason string) {
		if !contains(unresolved, reason) {
			unresolved = append(unresolved, reason)
		}
	}
	for _, block := range e.m.httpFetches {
		label := "data.http." + block.Labels[1]
		urlAttr := block.Body.Attributes["url"]
		if urlAttr == nil {
			note(label + ": the block sets no url")
			continue
		}
		instances, why := e.instances(block)
		if why != "" {
			note(label + ": " + why)
			continue
		}
		for _, instance := range instances {
			e.instance = instance
			url, why := e.str(urlAttr.Expr, "fetch URL")
			e.instance = nil
			if why != "" {
				note(label + ": " + why)
				continue
			}
			urls[url] = true
		}
	}
	var out []string
	for url := range urls {
		out = append(out, url)
	}
	sort.Strings(out)
	return out, unresolved
}

// instances are the each/count bindings of a block's instances: one nil
// binding for a block that does not repeat, none for an empty for_each or a
// zero count. The second result is why the instances are not known.
func (e *moduleEval) instances(block *hclsyntax.Block) ([]map[string]cty.Value, string) {
	if attr := block.Body.Attributes["for_each"]; attr != nil {
		src := e.text(attr.Expr.Range())
		v, diags := attr.Expr.Value(e.ctx(attr.Expr))
		switch {
		case diags.HasErrors():
			return nil, fmt.Sprintf("for_each `%s` does not evaluate: %s", src, diagText(diags))
		case !v.IsWhollyKnown():
			return nil, fmt.Sprintf("for_each `%s` is not known: %s", src, e.whyUnknown(attr.Expr))
		case v.IsNull() || !v.CanIterateElements():
			return nil, fmt.Sprintf("for_each `%s` is not a map or a set", src)
		}
		var out []map[string]cty.Value
		for it := v.ElementIterator(); it.Next(); {
			key, value := it.Element()
			if v.Type().IsSetType() || v.Type().IsListType() || v.Type().IsTupleType() {
				key = value // a set's each.key is its element
			}
			out = append(out, map[string]cty.Value{"each": cty.ObjectVal(map[string]cty.Value{"key": key, "value": value})})
		}
		return out, ""
	}
	if attr := block.Body.Attributes["count"]; attr != nil {
		src := e.text(attr.Expr.Range())
		v, diags := attr.Expr.Value(e.ctx(attr.Expr))
		switch {
		case diags.HasErrors():
			return nil, fmt.Sprintf("count `%s` does not evaluate: %s", src, diagText(diags))
		case !v.IsWhollyKnown():
			return nil, fmt.Sprintf("count `%s` is not known: %s", src, e.whyUnknown(attr.Expr))
		}
		n, err := convert.Convert(v, cty.Number)
		if err != nil || n.IsNull() {
			return nil, fmt.Sprintf("count `%s` is not a number", src)
		}
		count, _ := n.AsBigFloat().Int64()
		var out []map[string]cty.Value
		for i := int64(0); i < count; i++ {
			out = append(out, map[string]cty.Value{"count": cty.ObjectVal(map[string]cty.Value{"index": cty.NumberIntVal(i)})})
		}
		return out, ""
	}
	return []map[string]cty.Value{nil}, ""
}

// crdInstalls reads local.helm_crds_args: the version, and exactly one of
// the chart and bundle branches (helm_crds.tf's locals contract).
func (e *moduleEval) crdInstalls() []CRDInstall {
	expr, ok := e.m.locals["helm_crds_args"]
	if !ok {
		return nil
	}
	unresolved := func(reason string) []CRDInstall {
		return []CRDInstall{{Unresolved: reason}}
	}
	obj, ok := expr.(*hclsyntax.ObjectConsExpr)
	if !ok {
		return unresolved("local.helm_crds_args is not an object literal, so its chart and bundle branches cannot be read")
	}
	items := objectItems(obj)
	version, versionWhy := "", "local.helm_crds_args sets no version"
	if v := items["version"]; v != nil {
		version, versionWhy = e.str(v, "CRD version")
	}
	chartExpr, bundleExpr := items["chart"], items["bundle"]
	chartSet, bundleSet := e.branchSet(chartExpr), e.branchSet(bundleExpr)
	switch {
	case chartSet == bundleSet:
		return unresolved("local.helm_crds_args must set exactly one of chart and bundle")
	case chartSet:
		branch, ok := chartExpr.(*hclsyntax.ObjectConsExpr)
		if !ok {
			return unresolved("local.helm_crds_args.chart is not an object literal")
		}
		ci := objectItems(branch)
		if ci["repository"] == nil || ci["name"] == nil {
			return unresolved("local.helm_crds_args.chart sets no repository or name")
		}
		repo, why := e.str(ci["repository"], "CRD chart repository")
		if why != "" {
			return unresolved(why)
		}
		name, why := e.str(ci["name"], "CRD chart")
		if why != "" {
			return unresolved(why)
		}
		source := strings.TrimSuffix(repo, "/") + "/" + name
		if strings.Contains(name, "://") {
			source = strings.TrimSuffix(name, "/")
		}
		install := CRDInstall{Pin: upstreamschemas.Pin{Kind: upstreamschemas.PinChart, Source: source, Version: version}}
		if versionWhy != "" {
			install.Pin.Version, install.Unresolved = "", versionWhy
		}
		return []CRDInstall{install}
	default:
		branch, ok := bundleExpr.(*hclsyntax.ObjectConsExpr)
		if !ok {
			return unresolved("local.helm_crds_args.bundle is not an object literal")
		}
		urlsExpr := objectItems(branch)["urls"]
		if urlsExpr == nil {
			return unresolved("local.helm_crds_args.bundle sets no urls")
		}
		urls, why := e.strList(urlsExpr, "bundle URLs")
		if why != "" {
			return unresolved(why)
		}
		var out []CRDInstall
		for _, url := range urls {
			install := CRDInstall{Pin: upstreamschemas.Pin{Kind: upstreamschemas.PinBundle, Source: url, Version: version}}
			switch {
			case !strings.Contains(url, "{{version}}"):
				install.Unresolved = fmt.Sprintf("bundle URL %q does not name {{version}}, so it is not a template of the release", url)
			case versionWhy != "":
				install.Pin.Version, install.Unresolved = "", versionWhy
			}
			out = append(out, install)
		}
		return out
	}
}

// branchSet reports whether a helm_crds_args branch is set: an object
// literal, or any expression that does not evaluate to null.
func (e *moduleEval) branchSet(expr hclsyntax.Expression) bool {
	if expr == nil {
		return false
	}
	if _, ok := expr.(*hclsyntax.ObjectConsExpr); ok {
		return true
	}
	v, diags := expr.Value(e.ctx(expr))
	return diags.HasErrors() || !v.IsKnown() || !v.IsNull()
}

// ---------------------------------------------------------------------------
// HCL helpers
// ---------------------------------------------------------------------------

func objectItems(obj *hclsyntax.ObjectConsExpr) map[string]hclsyntax.Expression {
	out := map[string]hclsyntax.Expression{}
	for _, item := range obj.Items {
		if key, ok := staticKey(item.KeyExpr); ok {
			out[key] = item.ValueExpr
		}
	}
	return out
}

func staticKey(expr hclsyntax.Expression) (string, bool) {
	v, diags := expr.Value(nil)
	if diags.HasErrors() || !v.IsKnown() || v.IsNull() || v.Type() != cty.String {
		return "", false
	}
	return v.AsString(), true
}

// traversalAttr is the attribute name at step i of a traversal, "" when
// that step is not an attribute.
func traversalAttr(t hcl.Traversal, i int) string {
	if i >= len(t) {
		return ""
	}
	switch step := t[i].(type) {
	case hcl.TraverseRoot:
		return step.Name
	case hcl.TraverseAttr:
		return step.Name
	}
	return ""
}

// traversalPath is a traversal's static dotted path, stopping at the first
// step that is not an attribute or a string key.
func traversalPath(t hcl.Traversal) string {
	parts := []string{t.RootName()}
	for _, step := range t[1:] {
		switch s := step.(type) {
		case hcl.TraverseAttr:
			parts = append(parts, s.Name)
		case hcl.TraverseIndex:
			if s.Key.Type() != cty.String {
				return strings.Join(parts, ".")
			}
			parts = append(parts, s.Key.AsString())
		default:
			return strings.Join(parts, ".")
		}
	}
	return strings.Join(parts, ".")
}

func diagText(diags hcl.Diagnostics) string {
	for _, d := range diags {
		if d.Severity == hcl.DiagError {
			text := d.Summary
			if d.Detail != "" {
				text += ": " + d.Detail
			}
			return strings.Join(strings.Fields(text), " ")
		}
	}
	return diags.Error()
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// Functions: the subset of Terraform's the catalog's modules use in these
// expressions, with Terraform's semantics where they differ from cty's.
// ---------------------------------------------------------------------------

var tfFunctions = map[string]function.Function{
	"can":          tryfunc.CanFunc,
	"chomp":        stdlib.ChompFunc,
	"coalesce":     coalesceFunc,
	"coalescelist": stdlib.CoalesceListFunc,
	"compact":      stdlib.CompactFunc,
	"concat":       stdlib.ConcatFunc,
	"contains":     stdlib.ContainsFunc,
	"distinct":     stdlib.DistinctFunc,
	"element":      stdlib.ElementFunc,
	"endswith":     endsWithFunc,
	"flatten":      stdlib.FlattenFunc,
	"format":       stdlib.FormatFunc,
	"formatlist":   stdlib.FormatListFunc,
	"indent":       stdlib.IndentFunc,
	"join":         stdlib.JoinFunc,
	"jsondecode":   stdlib.JSONDecodeFunc,
	"jsonencode":   stdlib.JSONEncodeFunc,
	"keys":         stdlib.KeysFunc,
	"length":       lengthFunc,
	"lookup":       stdlib.LookupFunc,
	"lower":        stdlib.LowerFunc,
	"max":          stdlib.MaxFunc,
	"merge":        stdlib.MergeFunc,
	"min":          stdlib.MinFunc,
	"regex":        stdlib.RegexFunc,
	"regexall":     stdlib.RegexAllFunc,
	"replace":      replaceFunc,
	"reverse":      stdlib.ReverseListFunc,
	"slice":        stdlib.SliceFunc,
	"sort":         stdlib.SortFunc,
	"split":        stdlib.SplitFunc,
	"startswith":   startsWithFunc,
	"substr":       stdlib.SubstrFunc,
	"title":        stdlib.TitleFunc,
	"tobool":       stdlib.MakeToFunc(cty.Bool),
	"tolist":       stdlib.MakeToFunc(cty.List(cty.DynamicPseudoType)),
	"tomap":        stdlib.MakeToFunc(cty.Map(cty.DynamicPseudoType)),
	"tonumber":     stdlib.MakeToFunc(cty.Number),
	"toset":        stdlib.MakeToFunc(cty.Set(cty.DynamicPseudoType)),
	"tostring":     stdlib.MakeToFunc(cty.String),
	"trim":         stdlib.TrimFunc,
	"trimprefix":   stdlib.TrimPrefixFunc,
	"trimspace":    stdlib.TrimSpaceFunc,
	"trimsuffix":   stdlib.TrimSuffixFunc,
	"try":          tryfunc.TryFunc,
	"upper":        stdlib.UpperFunc,
	"values":       stdlib.ValuesFunc,
	"zipmap":       stdlib.ZipmapFunc,
}

// coalesceFunc is Terraform's coalesce: the first argument that is neither
// null nor, for strings, empty. (cty's skips only null.)
var coalesceFunc = function.New(&function.Spec{
	VarParam: &function.Parameter{
		Name:             "vals",
		Type:             cty.DynamicPseudoType,
		AllowUnknown:     true,
		AllowDynamicType: true,
		AllowNull:        true,
	},
	Type: func(args []cty.Value) (cty.Type, error) {
		types := make([]cty.Type, len(args))
		for i, a := range args {
			types[i] = a.Type()
		}
		ty, _ := convert.UnifyUnsafe(types)
		if ty == cty.NilType {
			return cty.NilType, errors.New("all arguments must have the same type")
		}
		return ty, nil
	},
	Impl: func(args []cty.Value, retType cty.Type) (cty.Value, error) {
		for _, a := range args {
			a, _ = convert.Convert(a, retType)
			if !a.IsKnown() {
				return cty.UnknownVal(retType), nil
			}
			if a.IsNull() {
				continue
			}
			if retType == cty.String && a.RawEquals(cty.StringVal("")) {
				continue
			}
			return a, nil
		}
		return cty.NilVal, errors.New("no non-null, non-empty-string arguments")
	},
})

// lengthFunc is Terraform's length, which also counts a string's characters.
var lengthFunc = function.New(&function.Spec{
	Params: []function.Parameter{{Name: "value", Type: cty.DynamicPseudoType, AllowDynamicType: true, AllowUnknown: true}},
	Type:   function.StaticReturnType(cty.Number),
	Impl: func(args []cty.Value, _ cty.Type) (cty.Value, error) {
		if args[0].Type() == cty.String {
			return stdlib.Strlen(args[0])
		}
		return stdlib.Length(args[0])
	},
})

// replaceFunc is Terraform's replace: a substring wrapped in slashes is a
// regular expression.
var replaceFunc = function.New(&function.Spec{
	Params: []function.Parameter{
		{Name: "str", Type: cty.String},
		{Name: "substr", Type: cty.String},
		{Name: "replace", Type: cty.String},
	},
	Type: function.StaticReturnType(cty.String),
	Impl: func(args []cty.Value, _ cty.Type) (cty.Value, error) {
		sub := args[1].AsString()
		if len(sub) > 1 && strings.HasPrefix(sub, "/") && strings.HasSuffix(sub, "/") {
			return stdlib.RegexReplace(args[0], cty.StringVal(sub[1:len(sub)-1]), args[2])
		}
		return stdlib.Replace(args[0], args[1], args[2])
	},
})

var startsWithFunc = stringPredicate("prefix", strings.HasPrefix)
var endsWithFunc = stringPredicate("suffix", strings.HasSuffix)

func stringPredicate(name string, pred func(s, affix string) bool) function.Function {
	return function.New(&function.Spec{
		Params: []function.Parameter{{Name: "str", Type: cty.String}, {Name: name, Type: cty.String}},
		Type:   function.StaticReturnType(cty.Bool),
		Impl: func(args []cty.Value, _ cty.Type) (cty.Value, error) {
			return cty.BoolVal(pred(args[0].AsString(), args[1].AsString())), nil
		},
	})
}
