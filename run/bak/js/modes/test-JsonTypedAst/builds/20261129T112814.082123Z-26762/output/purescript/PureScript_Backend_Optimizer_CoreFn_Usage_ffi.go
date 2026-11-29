package purescript


 

// Native Go implementation of validateSourceUsageModule: the same traversal of
// the decoded module, the same scope/seen bookkeeping and the same first
// failure as the PureScript implementation, without StateT, Map/Set or
// Maybe/Either plumbing. The PureScript fallback argument is only used by the
// JavaScript backend.

import (
	"sync"
	"unsafe"

	"gopurs/output/gopurs_runtime"
)

// Constructor tags mirror the generated accessors.
const (
	vsTagJust            = 930809136
	vsTagLeft            = 3711209382
	vsTagRight           = 2465973597
	vsTagTypeMismatch    = 2887704423
	vsTagImport          = 2024897590
	vsTagNonRec          = 776125136
	vsTagRec             = 2111926015
	vsTagBinding         = 74370570
	vsTagExprVar         = 2055675025
	vsTagExprLit         = 232770309
	vsTagExprConstructor = 697214492
	vsTagExprAccessor    = 3638357773
	vsTagExprUpdate      = 2514985317
	vsTagExprAbs         = 2721098116
	vsTagExprApp         = 519619125
	vsTagExprCase        = 2509734720
	vsTagExprLet         = 2588226569
	vsTagExprTypeApp     = 3654600589
	vsTagCaseAlternative = 4007425008
	vsTagUnconditional   = 2417754510
	vsTagGuarded         = 1315856655
	vsTagBinderNull      = 3395565766
	vsTagBinderVar       = 1586641112
	vsTagBinderNamed     = 1365461886
	vsTagBinderCons      = 1517657301
	vsTagBinderLit       = 1587391820
	vsTagLitArray        = 2075623491
	vsTagLitRecord       = 3197411319
)

// Scopes are persistent: register prepends a frame instead of copying the map.
// Every binding registered inside a module shares c.moduleName, so embedding
// hasIdentity and bindingID avoids a separate heap vsIdentity allocation.
type vsScope struct {
	parent      *vsScope
	ident       string
	bindingID   int64
	hasIdentity bool
}

func (s *vsScope) lookup(ident string) (int64, bool, bool) {
	for current := s; current != nil; current = current.parent {
		if current.ident == ident {
			return current.bindingID, current.hasIdentity, true
		}
	}
	return 0, false, false
}

const vsBitsetWords = 1024 // covers bindingID in [0, 65536) without map allocation

type vsChecker struct {
	moduleName   string
	seenBits     [vsBitsetWords]uint64
	dirtyWords   []int
	seenOverflow map[int64]struct{}
	scopeSlab    []vsScope
}

var vsCheckerPool = sync.Pool{
	New: func() any {
		return &vsChecker{
			dirtyWords: make([]int, 0, 64),
			scopeSlab:  make([]vsScope, 0, 256),
		}
	},
}

func (c *vsChecker) reset() {
	for _, w := range c.dirtyWords {
		c.seenBits[w] = 0
	}
	c.dirtyWords = c.dirtyWords[:0]
	if len(c.seenOverflow) > 0 {
		clear(c.seenOverflow)
	}
	if cap(c.scopeSlab) <= 1<<17 {
		clear(c.scopeSlab)
		c.scopeSlab = c.scopeSlab[:0]
	} else {
		c.scopeSlab = nil
	}
	c.moduleName = ""
}

func (c *vsChecker) allocScope(parent *vsScope, ident string, hasIdentity bool, bindingID int64) *vsScope {
	if len(c.scopeSlab) == cap(c.scopeSlab) {
		newCap := cap(c.scopeSlab) * 2
		if newCap < 256 {
			newCap = 256
		}
		c.scopeSlab = make([]vsScope, 0, newCap)
	}
	idx := len(c.scopeSlab)
	c.scopeSlab = c.scopeSlab[:idx+1]
	s := &c.scopeSlab[idx]
	s.parent = parent
	s.ident = ident
	s.bindingID = bindingID
	s.hasIdentity = hasIdentity
	return s
}

func (c *vsChecker) markSeen(bindingID int64) bool {
	if uint64(bindingID) < uint64(vsBitsetWords*64) {
		word := int(uint64(bindingID) >> 6)
		mask := uint64(1) << (uint64(bindingID) & 63)
		prev := c.seenBits[word]
		if prev&mask != 0 {
			return false
		}
		if prev == 0 {
			c.dirtyWords = append(c.dirtyWords, word)
		}
		c.seenBits[word] = prev | mask
		return true
	}
	if c.seenOverflow == nil {
		c.seenOverflow = make(map[int64]struct{}, 8)
	}
	if _, exists := c.seenOverflow[bindingID]; exists {
		return false
	}
	c.seenOverflow[bindingID] = struct{}{}
	return true
}

type vsFailure struct {
	err gopurs_runtime.Value
}

func (c *vsChecker) fail(message string) {
	panic(vsFailure{err: vsTypeMismatch(message)})
}

func vsTypeMismatch(message string) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: vsTagTypeMismatch, UnsafePtr: unsafe.Pointer(&Constructor_Data_Argonaut_Decode_Error_TypeMismatch{1, message})}
}

func vsLeft(err gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: vsTagLeft, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{1, err})}
}

func vsRight(value gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: vsTagRight, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{1, value})}
}

func vsIsJust(value gopurs_runtime.Value) bool {
	return value.Type == 9 && value.IntVal == vsTagJust && value.UnsafePtr != nil
}

func vsFromJust(value gopurs_runtime.Value) gopurs_runtime.Value {
	return (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(value.UnsafePtr).V0
}

func vsArray(value gopurs_runtime.Value) []gopurs_runtime.Value {
	if value.Type == gopurs_runtime.TypeArray && value.UnsafePtr != nil {
		return *(*[]gopurs_runtime.Value)(value.UnsafePtr)
	}
	return nil
}

// Fast record field accessors for the canonical shapes produced by the decoder,
// always falling back to RecordGet for any non-canonical record representation.
func vsGetSourceUsage(ann gopurs_runtime.Value) gopurs_runtime.Value {
	if ann.Type == gopurs_runtime.TypeRecord4 && ann.UnsafePtr != nil {
		r := (*gopurs_runtime.RecordData4)(ann.UnsafePtr)
		if r.K1 == "sourceUsage" {
			return r.V1
		}
	}
	return gopurs_runtime.RecordGet(ann, "sourceUsage")
}

func vsGetUsageFields(info gopurs_runtime.Value) (gopurs_runtime.Value, gopurs_runtime.Value) {
	if info.Type == gopurs_runtime.TypeRecord2 && info.UnsafePtr != nil {
		r := (*gopurs_runtime.RecordData2)(info.UnsafePtr)
		if r.K0 == "bindingUsage" && r.K1 == "variableUse" {
			return r.V0, r.V1
		}
	}
	return gopurs_runtime.RecordGet(info, "bindingUsage"), gopurs_runtime.RecordGet(info, "variableUse")
}

func vsGetBindingField(v gopurs_runtime.Value) gopurs_runtime.Value {
	if v.UnsafePtr != nil {
		switch v.Type {
		case gopurs_runtime.TypeRecord3:
			r := (*gopurs_runtime.RecordData3)(v.UnsafePtr)
			if r.K0 == "binding" {
				return r.V0
			}
		case gopurs_runtime.TypeRecord2:
			r := (*gopurs_runtime.RecordData2)(v.UnsafePtr)
			if r.K0 == "binding" {
				return r.V0
			}
		}
	}
	return gopurs_runtime.RecordGet(v, "binding")
}

func vsGetIdentityFields(identity gopurs_runtime.Value) (int64, string) {
	if identity.Type == gopurs_runtime.TypeRecord2 && identity.UnsafePtr != nil {
		r := (*gopurs_runtime.RecordData2)(identity.UnsafePtr)
		if r.K0 == "bindingId" && r.K1 == "moduleName" {
			return r.V0.IntVal, r.V1.StrVal()
		}
	}
	return gopurs_runtime.RecordGet(identity, "bindingId").IntVal, gopurs_runtime.RecordGet(identity, "moduleName").StrVal()
}

func (c *vsChecker) plain(ann gopurs_runtime.Value) {
	sourceUsage := vsGetSourceUsage(ann)
	if !vsIsJust(sourceUsage) {
		return
	}
	bu, vu := vsGetUsageFields(vsFromJust(sourceUsage))
	if !vsIsJust(bu) && !vsIsJust(vu) {
		return
	}
	c.fail("source usage facts on a nonlocal annotation")
}

// register returns the scope extended with ident. Scopes are persistent linked
// frames allocated from the checker's temporary slab.
func (c *vsChecker) register(moduleName string, scope *vsScope, ann gopurs_runtime.Value, ident string) *vsScope {
	sourceUsage := vsGetSourceUsage(ann)
	if !vsIsJust(sourceUsage) {
		return c.allocScope(scope, ident, false, 0)
	}
	bu, vu := vsGetUsageFields(vsFromJust(sourceUsage))
	if vsIsJust(vu) {
		c.fail("variableUse on a binding annotation")
	}
	if vsIsJust(bu) {
		identity := vsGetBindingField(vsFromJust(bu))
		bindingID, origin := vsGetIdentityFields(identity)
		if origin != moduleName {
			c.fail("source binding from another module")
		}
		if !c.markSeen(bindingID) {
			c.fail("duplicate source bindingId")
		}
		return c.allocScope(scope, ident, true, bindingID)
	}
	return c.allocScope(scope, ident, false, 0)
}

func (c *vsChecker) bindings(moduleName string, scope *vsScope, group []gopurs_runtime.Value) *vsScope {
	for _, item := range group {
		switch item.IntVal {
		case vsTagNonRec:
			binding := (*Constructor_PureScript_Backend_Optimizer_CoreFn_NonRec[gopurs_runtime.Value])(item.UnsafePtr).V0
			c.expression(moduleName, scope, binding.V2)
			scope = c.register(moduleName, scope, binding.V0, binding.V1)
		case vsTagRec:
			groupBindings := (*Constructor_PureScript_Backend_Optimizer_CoreFn_Rec[gopurs_runtime.Value])(item.UnsafePtr).V0
			recScope := scope
			for _, binding := range groupBindings {
				recScope = c.register(moduleName, recScope, binding.V0, binding.V1)
			}
			for _, binding := range groupBindings {
				c.expression(moduleName, recScope, binding.V2)
			}
			scope = recScope
		default:
			c.fail("Bind")
		}
	}
	return scope
}

func (c *vsChecker) expression(moduleName string, scope *vsScope, expr gopurs_runtime.Value) {
	switch expr.IntVal {
	case vsTagExprVar:
		value := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprVar[gopurs_runtime.Value])(expr.UnsafePtr)
		sourceUsage := vsGetSourceUsage(value.V0)
		if !vsIsJust(sourceUsage) {
			return
		}
		bu, vu := vsGetUsageFields(vsFromJust(sourceUsage))
		if vsIsJust(bu) {
			c.fail("bindingUsage on a variable occurrence")
		}
		if vsIsJust(vu) {
			use := vsFromJust(vu)
			qualified := value.V1
			var targetID int64
			hasTarget := false
			if qualified.V0 == nil {
				if id, hasID, found := scope.lookup(qualified.V1); found && hasID {
					targetID = id
					hasTarget = true
				}
			}
			expected := vsGetBindingField(use)
			expectedID, expectedMod := vsGetIdentityFields(expected)
			if !hasTarget || c.moduleName != expectedMod || targetID != expectedID {
				c.fail("variableUse outside its lexical binding")
			}
		}
	case vsTagExprLit:
		value := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprLit[gopurs_runtime.Value])(expr.UnsafePtr)
		c.plain(value.V0)
		switch value.V1.IntVal {
		case vsTagLitArray:
			lit := (*Constructor_PureScript_Backend_Optimizer_CoreFn_LitArray[gopurs_runtime.Value])(value.V1.UnsafePtr)
			for _, item := range lit.V0 {
				c.expression(moduleName, scope, item)
			}
		case vsTagLitRecord:
			lit := (*Constructor_PureScript_Backend_Optimizer_CoreFn_LitRecord[gopurs_runtime.Value])(value.V1.UnsafePtr)
			for _, prop := range lit.V0 {
				c.expression(moduleName, scope, prop.V1)
			}
		}
	case vsTagExprConstructor:
		value := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprConstructor[gopurs_runtime.Value])(expr.UnsafePtr)
		c.plain(value.V0)
	case vsTagExprAccessor:
		value := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprAccessor[gopurs_runtime.Value])(expr.UnsafePtr)
		c.plain(value.V0)
		c.expression(moduleName, scope, value.V1)
	case vsTagExprUpdate:
		value := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprUpdate[gopurs_runtime.Value])(expr.UnsafePtr)
		c.plain(value.V0)
		c.expression(moduleName, scope, value.V1)
		for _, prop := range value.V2 {
			c.expression(moduleName, scope, prop.V1)
		}
	case vsTagExprAbs:
		value := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprAbs[gopurs_runtime.Value])(expr.UnsafePtr)
		inner := c.register(moduleName, scope, value.V0, value.V1)
		c.expression(moduleName, inner, value.V2)
	case vsTagExprApp:
		value := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprApp[gopurs_runtime.Value])(expr.UnsafePtr)
		c.plain(value.V0)
		c.expression(moduleName, scope, value.V1)
		c.expression(moduleName, scope, value.V2)
	case vsTagExprCase:
		value := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprCase[gopurs_runtime.Value])(expr.UnsafePtr)
		c.plain(value.V0)
		for _, item := range value.V1 {
			c.expression(moduleName, scope, item)
		}
		for _, item := range value.V2 {
			c.alternative(moduleName, scope, item)
		}
	case vsTagExprLet:
		value := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprLet[gopurs_runtime.Value])(expr.UnsafePtr)
		c.plain(value.V0)
		inner := c.bindings(moduleName, scope, value.V1)
		c.expression(moduleName, inner, value.V2)
	case vsTagExprTypeApp:
		value := (*Constructor_PureScript_Backend_Optimizer_CoreFn_ExprTypeApp[gopurs_runtime.Value])(expr.UnsafePtr)
		c.plain(value.V0)
		c.expression(moduleName, scope, value.V1)
	default:
		c.fail("Expr")
	}
}

func (c *vsChecker) alternative(moduleName string, scope *vsScope, alternative *Constructor_PureScript_Backend_Optimizer_CoreFn_CaseAlternative[gopurs_runtime.Value]) {
	inner := scope
	for _, binder := range alternative.V0 {
		inner = c.binder(moduleName, inner, binder)
	}
	result := alternative.V1
	switch result.IntVal {
	case vsTagUnconditional:
		guard := (*Constructor_PureScript_Backend_Optimizer_CoreFn_Unconditional[gopurs_runtime.Value])(result.UnsafePtr)
		c.expression(moduleName, inner, guard.V0)
	case vsTagGuarded:
		guarded := (*Constructor_PureScript_Backend_Optimizer_CoreFn_Guarded[gopurs_runtime.Value])(result.UnsafePtr)
		for _, item := range guarded.V0 {
			c.expression(moduleName, inner, item.V0)
			c.expression(moduleName, inner, item.V1)
		}
	default:
		c.fail("CaseGuard")
	}
}

func (c *vsChecker) binder(moduleName string, scope *vsScope, binderValue gopurs_runtime.Value) *vsScope {
	switch binderValue.IntVal {
	case vsTagBinderNull:
		value := (*Constructor_PureScript_Backend_Optimizer_CoreFn_BinderNull[gopurs_runtime.Value])(binderValue.UnsafePtr)
		c.plain(value.V0)
		return scope
	case vsTagBinderVar:
		value := (*Constructor_PureScript_Backend_Optimizer_CoreFn_BinderVar[gopurs_runtime.Value])(binderValue.UnsafePtr)
		return c.register(moduleName, scope, value.V0, value.V1)
	case vsTagBinderNamed:
		value := (*Constructor_PureScript_Backend_Optimizer_CoreFn_BinderNamed[gopurs_runtime.Value])(binderValue.UnsafePtr)
		inner := c.register(moduleName, scope, value.V0, value.V1)
		return c.binder(moduleName, inner, value.V2)
	case vsTagBinderCons:
		value := (*Constructor_PureScript_Backend_Optimizer_CoreFn_BinderConstructor[gopurs_runtime.Value])(binderValue.UnsafePtr)
		c.plain(value.V0)
		inner := scope
		for _, item := range value.V3 {
			inner = c.binder(moduleName, inner, item)
		}
		return inner
	case vsTagBinderLit:
		value := (*Constructor_PureScript_Backend_Optimizer_CoreFn_BinderLit[gopurs_runtime.Value])(binderValue.UnsafePtr)
		c.plain(value.V0)
		inner := scope
		switch value.V1.IntVal {
		case vsTagLitArray:
			lit := (*Constructor_PureScript_Backend_Optimizer_CoreFn_LitArray[gopurs_runtime.Value])(value.V1.UnsafePtr)
			for _, item := range lit.V0 {
				inner = c.binder(moduleName, inner, item)
			}
		case vsTagLitRecord:
			lit := (*Constructor_PureScript_Backend_Optimizer_CoreFn_LitRecord[gopurs_runtime.Value])(value.V1.UnsafePtr)
			for _, prop := range lit.V0 {
				inner = c.binder(moduleName, inner, prop.V1)
			}
		}
		return inner
	default:
		c.fail("Binder")
		return scope
	}
}

func (c *vsChecker) top(bind gopurs_runtime.Value) {
	switch bind.IntVal {
	case vsTagNonRec:
		c.topBinding((*Constructor_PureScript_Backend_Optimizer_CoreFn_NonRec[gopurs_runtime.Value])(bind.UnsafePtr).V0)
	case vsTagRec:
		for _, binding := range (*Constructor_PureScript_Backend_Optimizer_CoreFn_Rec[gopurs_runtime.Value])(bind.UnsafePtr).V0 {
			c.topBinding(binding)
		}
	default:
		c.fail("Bind")
	}
}

func (c *vsChecker) topBinding(binding *Constructor_PureScript_Backend_Optimizer_CoreFn_Binding[gopurs_runtime.Value]) {
	c.plain(binding.V0)
	c.expression(c.moduleName, nil, binding.V2)
}

// ValidateSourceUsageModuleImpl mirrors Usage.validateSourceUsageModule.
func PureScript_Backend_Optimizer_CoreFn_Usage_ValidateSourceUsageModuleImpl(fallback gopurs_runtime.Value, moduleValue gopurs_runtime.Value) (result gopurs_runtime.Value) {
	_ = fallback
	defer func() {
		if recovered := recover(); recovered != nil {
			if failure, ok := recovered.(vsFailure); ok {
				result = vsLeft(failure.err)
				return
			}
			panic(recovered)
		}
	}()
	name := gopurs_runtime.RecordGet(moduleValue, "name").StrVal()
	checker := vsCheckerPool.Get().(*vsChecker)
	checker.moduleName = name
	defer func() {
		checker.reset()
		vsCheckerPool.Put(checker)
	}()
	for _, importValue := range vsArray(gopurs_runtime.RecordGet(moduleValue, "imports")) {
		imported := (*Constructor_PureScript_Backend_Optimizer_CoreFn_Import[gopurs_runtime.Value])(importValue.UnsafePtr)
		checker.plain(imported.V0)
	}
	for _, bind := range vsArray(gopurs_runtime.RecordGet(moduleValue, "decls")) {
		checker.top(bind)
	}
	return vsRight(Get_Data_Unit_unit())
}


// --- Auto-generated FFI wrappers ---
var _Gopurs_PureScript_Backend_Optimizer_CoreFn_Usage_ValidateSourceUsageModuleImpl = // TAST: (Func [(Func [(Record (Row [name: String, path: String, span: (Record (Row [path: String, start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), imports: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","Import"] [(Record (Row [span: (Record (Row [path: String, start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), meta: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","Meta"] [])]), type: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])]), sourceUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [bindingUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), maxUses: (ADT ["Data","Maybe","Maybe"] [Int]), hasEscapingUseContext: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))]), variableUse: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), lastLocalUse: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))])] Empty))])] Empty))])), exports: (Array String), reExports: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","ReExport"] [])), dataDecls: (Array (Record (Row [name: String, vars: (Array String), constructors: (Array (Record (Row [name: String, fields: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] []))] Empty)))] Empty))), classDecls: (Array (Record (Row [name: String, vars: (Array String), superclasses: (Array (ADT ["Data","Tuple","Tuple"] [(Array String), (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] []))])), methods: (Array (ADT ["Data","Tuple","Tuple"] [String, (ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])]))] Empty))), decls: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","Bind"] [(Record (Row [span: (Record (Row [path: String, start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), meta: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","Meta"] [])]), type: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])]), sourceUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [bindingUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), maxUses: (ADT ["Data","Maybe","Maybe"] [Int]), hasEscapingUseContext: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))]), variableUse: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), lastLocalUse: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))])] Empty))])] Empty))])), foreign: (ADT ["Data","Map","Internal","Map"] [String, (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])])]), comments: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","Comment"] []))] Empty))] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), Unit])), (Record (Row [name: String, path: String, span: (Record (Row [path: String, start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), imports: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","Import"] [(Record (Row [span: (Record (Row [path: String, start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), meta: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","Meta"] [])]), type: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])]), sourceUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [bindingUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), maxUses: (ADT ["Data","Maybe","Maybe"] [Int]), hasEscapingUseContext: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))]), variableUse: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), lastLocalUse: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))])] Empty))])] Empty))])), exports: (Array String), reExports: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","ReExport"] [])), dataDecls: (Array (Record (Row [name: String, vars: (Array String), constructors: (Array (Record (Row [name: String, fields: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] []))] Empty)))] Empty))), classDecls: (Array (Record (Row [name: String, vars: (Array String), superclasses: (Array (ADT ["Data","Tuple","Tuple"] [(Array String), (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] []))])), methods: (Array (ADT ["Data","Tuple","Tuple"] [String, (ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])]))] Empty))), decls: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","Bind"] [(Record (Row [span: (Record (Row [path: String, start: (Record (Row [line: Int, column: Int] Empty)), end: (Record (Row [line: Int, column: Int] Empty))] Empty)), meta: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","Meta"] [])]), type: (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])]), sourceUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [bindingUsage: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), maxUses: (ADT ["Data","Maybe","Maybe"] [Int]), hasEscapingUseContext: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))]), variableUse: (ADT ["Data","Maybe","Maybe"] [(Record (Row [binding: (Record (Row [moduleName: String, bindingId: Int] Empty)), lastLocalUse: (ADT ["Data","Maybe","Maybe"] [Boolean])] Empty))])] Empty))])] Empty))])), foreign: (ADT ["Data","Map","Internal","Map"] [String, (ADT ["Data","Maybe","Maybe"] [(ADT ["PureScript","Backend","Optimizer","CoreFn","ExprType"] [])])]), comments: (Array (ADT ["PureScript","Backend","Optimizer","CoreFn","Comment"] []))] Empty))] (ADT ["Data","Either","Either"] [(ADT ["Data","Argonaut","Decode","Error","JsonDecodeError"] []), Unit]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := PureScript_Backend_Optimizer_CoreFn_Usage_ValidateSourceUsageModuleImpl(go_arg0, go_arg1)
	return go_res
})