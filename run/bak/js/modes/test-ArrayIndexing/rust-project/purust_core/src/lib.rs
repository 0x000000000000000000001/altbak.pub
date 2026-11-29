#![allow(warnings)]

use perceus_ptr::PerceusPtr;

#[derive(Clone)]
pub enum Void {}

#[derive(Clone)]
pub enum Value {
    Unit,
    Null,
    Int(i64),
    Number(f64),
    Bool(bool),
    String(String),
    Char(char),
    Array(std::rc::Rc<Vec<UnknownType>>),
    IntArray(std::rc::Rc<Vec<i64>>),
    Func1(Func1<UnknownType, UnknownType>),
    Func2(Func2<UnknownType, UnknownType, UnknownType>),
    Func3(Func3<UnknownType, UnknownType, UnknownType, UnknownType>),
    Func4(Func4<UnknownType, UnknownType, UnknownType, UnknownType, UnknownType>),
    Func5(Func5<UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType>),
    Func6(Func6<UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType>),
    Func7(Func7<UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType>),
    Func8(Func8<UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType>),
    Func9(Func9<UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType>),
    Func10(Func10<UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType>),
    Func11(Func11<UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType>),
    Func12(Func12<UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType>),
    Class(std::rc::Rc<dyn std::any::Any>),
    ClassShared(std::rc::Rc<dyn std::any::Any>),
    Thunk(perceus_ptr::PerceusPtr<Thunk>),
    Record_a(perceus_ptr::PerceusPtr<Record_a>),
    DynamicRecord(perceus_ptr::PerceusPtr<RecordFields>),
    NativeRecord(std::rc::Rc<dyn NativeRecord>),
    NativeArray(std::rc::Rc<NativeArrayOwner>),
    NativeElement(std::rc::Rc<NativeArrayOwner>, usize),
    Record_Alt0_empty(perceus_ptr::PerceusPtr<Record_Alt0_empty>),
    Record_Alternative1_Monad0(perceus_ptr::PerceusPtr<Record_Alternative1_Monad0>),
    Record_Applicative0_Bind1(perceus_ptr::PerceusPtr<Record_Applicative0_Bind1>),
    Record_Applicative0_Plus1(perceus_ptr::PerceusPtr<Record_Applicative0_Plus1>),
    Record_Apply0_bind(perceus_ptr::PerceusPtr<Record_Apply0_bind>),
    Record_Apply0_pure(perceus_ptr::PerceusPtr<Record_Apply0_pure>),
    Record_Coercible0(perceus_ptr::PerceusPtr<Record_Coercible0>),
    Record_CommutativeRing0_degree_div_mod_kw(perceus_ptr::PerceusPtr<Record_CommutativeRing0_degree_div_mod_kw>),
    Record_DivisionRing1_EuclideanRing0(perceus_ptr::PerceusPtr<Record_DivisionRing1_EuclideanRing0>),
    Record_Eq0_compare(perceus_ptr::PerceusPtr<Record_Eq0_compare>),
    Record_Eq10_compare1(perceus_ptr::PerceusPtr<Record_Eq10_compare1>),
    Record_EqRecord0_compareRecord(perceus_ptr::PerceusPtr<Record_EqRecord0_compareRecord>),
    Record_Extend0_extract(perceus_ptr::PerceusPtr<Record_Extend0_extract>),
    Record_Foldable0_foldMap1_foldl1_foldr1(perceus_ptr::PerceusPtr<Record_Foldable0_foldMap1_foldl1_foldr1>),
    Record_Foldable0_foldMapWithIndex_foldlWithIndex_foldrWithIndex(perceus_ptr::PerceusPtr<Record_Foldable0_foldMapWithIndex_foldlWithIndex_foldrWithIndex>),
    Record_Foldable1_Functor0_sequence_traverse(perceus_ptr::PerceusPtr<Record_Foldable1_Functor0_sequence_traverse>),
    Record_Foldable10_Traversable1_sequence1_traverse1(perceus_ptr::PerceusPtr<Record_Foldable10_Traversable1_sequence1_traverse1>),
    Record_FoldableWithIndex1_FunctorWithIndex0_Traversable2_traverseWithIndex(perceus_ptr::PerceusPtr<Record_FoldableWithIndex1_FunctorWithIndex0_Traversable2_traverseWithIndex>),
    Record_Functor0_alt(perceus_ptr::PerceusPtr<Record_Functor0_alt>),
    Record_Functor0_apply(perceus_ptr::PerceusPtr<Record_Functor0_apply>),
    Record_Functor0_extend(perceus_ptr::PerceusPtr<Record_Functor0_extend>),
    Record_Functor0_mapWithIndex(perceus_ptr::PerceusPtr<Record_Functor0_mapWithIndex>),
    Record_HeytingAlgebra0(perceus_ptr::PerceusPtr<Record_HeytingAlgebra0>),
    Record_HeytingAlgebraRecord0(perceus_ptr::PerceusPtr<Record_HeytingAlgebraRecord0>),
    Record_Monad0_tailRecM(perceus_ptr::PerceusPtr<Record_Monad0_tailRecM>),
    Record_Ord0_bottom_top(perceus_ptr::PerceusPtr<Record_Ord0_bottom_top>),
    Record_OrdRecord0_bottomRecord_topRecord(perceus_ptr::PerceusPtr<Record_OrdRecord0_bottomRecord_topRecord>),
    Record_Ring0(perceus_ptr::PerceusPtr<Record_Ring0>),
    Record_Ring0_recip(perceus_ptr::PerceusPtr<Record_Ring0_recip>),
    Record_RingRecord0(perceus_ptr::PerceusPtr<Record_RingRecord0>),
    Record_Semigroup0_mempty(perceus_ptr::PerceusPtr<Record_Semigroup0_mempty>),
    Record_SemigroupRecord0_memptyRecord(perceus_ptr::PerceusPtr<Record_SemigroupRecord0_memptyRecord>),
    Record_Semigroupoid0_identity(perceus_ptr::PerceusPtr<Record_Semigroupoid0_identity>),
    Record_Semiring0_sub(perceus_ptr::PerceusPtr<Record_Semiring0_sub>),
    Record_SemiringRecord0_subRecord(perceus_ptr::PerceusPtr<Record_SemiringRecord0_subRecord>),
    Record_Unfoldable10_unfoldr(perceus_ptr::PerceusPtr<Record_Unfoldable10_unfoldr>),
    Record_a_b(perceus_ptr::PerceusPtr<Record_a_b>),
    Record_a_b_c(perceus_ptr::PerceusPtr<Record_a_b_c>),
    Record_acc(perceus_ptr::PerceusPtr<Record_acc>),
    Record_acc_init(perceus_ptr::PerceusPtr<Record_acc_init>),
    Record_accum_value(perceus_ptr::PerceusPtr<Record_accum_value>),
    Record_add_mul_one_zero(perceus_ptr::PerceusPtr<Record_add_mul_one_zero>),
    Record_addRecord_mulRecord_oneRecord_zeroRecord(perceus_ptr::PerceusPtr<Record_addRecord_mulRecord_oneRecord_zeroRecord>),
    Record_after_before(perceus_ptr::PerceusPtr<Record_after_before>),
    Record_append(perceus_ptr::PerceusPtr<Record_append>),
    Record_appendRecord(perceus_ptr::PerceusPtr<Record_appendRecord>),
    Record_bimap(perceus_ptr::PerceusPtr<Record_bimap>),
    Record_compose(perceus_ptr::PerceusPtr<Record_compose>),
    Record_conj_disj_ff_implies_not_tt(perceus_ptr::PerceusPtr<Record_conj_disj_ff_implies_not_tt>),
    Record_conjRecord_disjRecord_ffRecord_impliesRecord_notRecord_ttRecord(perceus_ptr::PerceusPtr<Record_conjRecord_disjRecord_ffRecord_impliesRecord_notRecord_ttRecord>),
    Record_defer(perceus_ptr::PerceusPtr<Record_defer>),
    Record_discard(perceus_ptr::PerceusPtr<Record_discard>),
    Record_elem_pos(perceus_ptr::PerceusPtr<Record_elem_pos>),
    Record_eq(perceus_ptr::PerceusPtr<Record_eq>),
    Record_eq1(perceus_ptr::PerceusPtr<Record_eq1>),
    Record_eqRecord(perceus_ptr::PerceusPtr<Record_eqRecord>),
    Record_foldMap_foldl_foldr(perceus_ptr::PerceusPtr<Record_foldMap_foldl_foldr>),
    Record_from_to(perceus_ptr::PerceusPtr<Record_from_to>),
    Record_head_tail(perceus_ptr::PerceusPtr<Record_head_tail>),
    Record_imap(perceus_ptr::PerceusPtr<Record_imap>),
    Record_index_value(perceus_ptr::PerceusPtr<Record_index_value>),
    Record_init(perceus_ptr::PerceusPtr<Record_init>),
    Record_init_last(perceus_ptr::PerceusPtr<Record_init_last>),
    Record_init_rest(perceus_ptr::PerceusPtr<Record_init_rest>),
    Record_map(perceus_ptr::PerceusPtr<Record_map>),
    Record_no_yes(perceus_ptr::PerceusPtr<Record_no_yes>),
    Record_reflectSymbol(perceus_ptr::PerceusPtr<Record_reflectSymbol>),
    Record_show(perceus_ptr::PerceusPtr<Record_show>),
    Record_showRecordFields(perceus_ptr::PerceusPtr<Record_showRecordFields>),
    Record_state_value(perceus_ptr::PerceusPtr<Record_state_value>),
    Record_unfoldr1(perceus_ptr::PerceusPtr<Record_unfoldr1>),
}

impl Value {
    #[inline(always)]
    pub fn resolve(&self) -> &Self {
        let mut value = self;
        while let Value::Thunk(thunk) = value {
            value = thunk.value.get().expect("recursive value used before initialization");
        }
        value
    }
    pub fn unwrap_unit(&self) {
        if !matches!(self.resolve(), Value::Unit) { panic!("Expected Unit"); }
    }
    #[inline(always)]
    pub fn unwrap_int(&self) -> i64 {
        if let Value::Int(v) = self.resolve() { *v } else { panic!("Expected Int"); }
    }
    #[inline(always)]
    pub fn unwrap_number(&self) -> f64 {
        // Foreign numbers can originate from a native PureScript Int.
        match self.resolve() { Value::Number(v) => *v, Value::Int(v) => *v as f64, _ => panic!("Expected Number") }
    }
    #[inline(always)]
    pub fn unwrap_bool(&self) -> bool {
        if let Value::Bool(v) = self.resolve() { *v } else { panic!("Expected Bool"); }
    }
    pub fn unwrap_string(&self) -> String {
        if let Value::String(v) = self.resolve() { v.clone() } else { panic!("Expected String"); }
    }
    pub fn unwrap_char(&self) -> char {
        if let Value::Char(v) = self.resolve() { *v } else { panic!("Expected Char"); }
    }
    pub fn unwrap_array(&self) -> std::rc::Rc<Vec<UnknownType>> {
        match self.resolve() {
            Value::Array(v) => v.clone(),
            Value::IntArray(v) => std::rc::Rc::new(v.iter().map(|x| Value::Int(*x)).collect()),
            Value::NativeArray(v) => std::rc::Rc::new((0..v.len()).map(|index| native_array_item(v, index)).collect()),
            _ => panic!("Expected Array"),
        }
    }
    #[inline(always)]
    pub fn is_array(&self) -> bool {
        matches!(self.resolve(), Value::Array(_) | Value::IntArray(_) | Value::NativeArray(_))
    }
    #[inline(always)]
    pub fn int_array(&self) -> Option<std::rc::Rc<Vec<i64>>> {
        match self.resolve() { Value::IntArray(v) => Some(v.clone()), _ => None }
    }
    #[inline(always)]
    pub fn int_array_now(&self) -> Option<std::rc::Rc<Vec<i64>>> {
        match self { Value::IntArray(v) => Some(v.clone()), _ => None }
    }
    pub fn boxed_array_view(&self) -> Option<std::rc::Rc<Vec<UnknownType>>> {
        match self.resolve() {
            Value::Array(v) => Some(v.clone()),
            Value::IntArray(v) => Some(std::rc::Rc::new(v.iter().map(|x| Value::Int(*x)).collect())),
            Value::NativeArray(_) => Some(self.unwrap_array()),
            _ => None,
        }
    }
    #[inline(always)]
    pub fn array_len(&self) -> usize {
        match self.resolve() { Value::Array(v) => v.len(), Value::IntArray(v) => v.len(), Value::NativeArray(v) => v.len(), _ => panic!("Expected Array") }
    }
    #[inline(always)]
    pub fn array_get(&self, index: usize) -> UnknownType {
        match self.resolve() {
            Value::Array(v) => v[index].clone(),
            Value::IntArray(v) => Value::Int(v[index]),
            Value::NativeArray(v) => native_array_item(v, index),
            _ => panic!("Expected Array"),
        }
    }
    #[inline(always)]
    pub fn array_get_int(&self, index: usize) -> i64 {
        match self.resolve() {
            Value::Array(v) => if let Value::Int(x) = &v[index] { *x } else { panic!("Expected Int element"); },
            Value::IntArray(v) => v[index],
            Value::NativeArray(v) => native_array_item(v, index).unwrap_int(),
            _ => panic!("Expected Array"),
        }
    }
    pub fn unwrap_func1(&self) -> Func1<UnknownType, UnknownType> {
        let value = self.resolve();
        if let Value::Func1(v) = value { v.clone() } else if let Value::Record_a(v) = value { v.call.clone().unwrap() } else if let Value::Func2(v) = value { let f = v.clone(); Func1::Shared(std::rc::Rc::new(move |a0: UnknownType| -> UnknownType { crate::Value::Func1(Func1::Shared(std::rc::Rc::new({ let f2 = f.clone(); move |mut a1: UnknownType| -> UnknownType { f2(a0.clone(), a1) } }))) })) } else if let Value::Func3(v) = value { let f = v.clone(); Func1::Shared(std::rc::Rc::new(move |a0: UnknownType| -> UnknownType { crate::Value::Func2(Func2::Shared(std::rc::Rc::new({ let f2 = f.clone(); move |mut a1: UnknownType, mut a2: UnknownType| -> UnknownType { f2(a0.clone(), a1, a2) } }))) })) } else if let Value::Func4(v) = value { let f = v.clone(); Func1::Shared(std::rc::Rc::new(move |a0: UnknownType| -> UnknownType { crate::Value::Func3(Func3::Shared(std::rc::Rc::new({ let f2 = f.clone(); move |mut a1: UnknownType, mut a2: UnknownType, mut a3: UnknownType| -> UnknownType { f2(a0.clone(), a1, a2, a3) } }))) })) } else if let Value::Func5(v) = value { let f = v.clone(); Func1::Shared(std::rc::Rc::new(move |a0: UnknownType| -> UnknownType { crate::Value::Func4(Func4::Shared(std::rc::Rc::new({ let f2 = f.clone(); move |mut a1: UnknownType, mut a2: UnknownType, mut a3: UnknownType, mut a4: UnknownType| -> UnknownType { f2(a0.clone(), a1, a2, a3, a4) } }))) })) } else if let Value::Func6(v) = value { let f = v.clone(); Func1::Shared(std::rc::Rc::new(move |a0: UnknownType| -> UnknownType { crate::Value::Func5(Func5::Shared(std::rc::Rc::new({ let f2 = f.clone(); move |mut a1: UnknownType, mut a2: UnknownType, mut a3: UnknownType, mut a4: UnknownType, mut a5: UnknownType| -> UnknownType { f2(a0.clone(), a1, a2, a3, a4, a5) } }))) })) } else if let Value::Func7(v) = value { let f = v.clone(); Func1::Shared(std::rc::Rc::new(move |a0: UnknownType| -> UnknownType { crate::Value::Func6(Func6::Shared(std::rc::Rc::new({ let f2 = f.clone(); move |mut a1: UnknownType, mut a2: UnknownType, mut a3: UnknownType, mut a4: UnknownType, mut a5: UnknownType, mut a6: UnknownType| -> UnknownType { f2(a0.clone(), a1, a2, a3, a4, a5, a6) } }))) })) } else if let Value::Func8(v) = value { let f = v.clone(); Func1::Shared(std::rc::Rc::new(move |a0: UnknownType| -> UnknownType { crate::Value::Func7(Func7::Shared(std::rc::Rc::new({ let f2 = f.clone(); move |mut a1: UnknownType, mut a2: UnknownType, mut a3: UnknownType, mut a4: UnknownType, mut a5: UnknownType, mut a6: UnknownType, mut a7: UnknownType| -> UnknownType { f2(a0.clone(), a1, a2, a3, a4, a5, a6, a7) } }))) })) } else if let Value::Func9(v) = value { let f = v.clone(); Func1::Shared(std::rc::Rc::new(move |a0: UnknownType| -> UnknownType { crate::Value::Func8(Func8::Shared(std::rc::Rc::new({ let f2 = f.clone(); move |mut a1: UnknownType, mut a2: UnknownType, mut a3: UnknownType, mut a4: UnknownType, mut a5: UnknownType, mut a6: UnknownType, mut a7: UnknownType, mut a8: UnknownType| -> UnknownType { f2(a0.clone(), a1, a2, a3, a4, a5, a6, a7, a8) } }))) })) } else if let Value::Func10(v) = value { let f = v.clone(); Func1::Shared(std::rc::Rc::new(move |a0: UnknownType| -> UnknownType { crate::Value::Func9(Func9::Shared(std::rc::Rc::new({ let f2 = f.clone(); move |mut a1: UnknownType, mut a2: UnknownType, mut a3: UnknownType, mut a4: UnknownType, mut a5: UnknownType, mut a6: UnknownType, mut a7: UnknownType, mut a8: UnknownType, mut a9: UnknownType| -> UnknownType { f2(a0.clone(), a1, a2, a3, a4, a5, a6, a7, a8, a9) } }))) })) } else if let Value::Func11(v) = value { let f = v.clone(); Func1::Shared(std::rc::Rc::new(move |a0: UnknownType| -> UnknownType { crate::Value::Func10(Func10::Shared(std::rc::Rc::new({ let f2 = f.clone(); move |mut a1: UnknownType, mut a2: UnknownType, mut a3: UnknownType, mut a4: UnknownType, mut a5: UnknownType, mut a6: UnknownType, mut a7: UnknownType, mut a8: UnknownType, mut a9: UnknownType, mut a10: UnknownType| -> UnknownType { f2(a0.clone(), a1, a2, a3, a4, a5, a6, a7, a8, a9, a10) } }))) })) } else if let Value::Func12(v) = value { let f = v.clone(); Func1::Shared(std::rc::Rc::new(move |a0: UnknownType| -> UnknownType { crate::Value::Func11(Func11::Shared(std::rc::Rc::new({ let f2 = f.clone(); move |mut a1: UnknownType, mut a2: UnknownType, mut a3: UnknownType, mut a4: UnknownType, mut a5: UnknownType, mut a6: UnknownType, mut a7: UnknownType, mut a8: UnknownType, mut a9: UnknownType, mut a10: UnknownType, mut a11: UnknownType| -> UnknownType { f2(a0.clone(), a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11) } }))) })) } else { panic!("Expected Func1"); }
    }
    pub fn unwrap_func2(&self) -> Func2<UnknownType, UnknownType, UnknownType> {
        let value = self.resolve();
        if let Value::Func2(v) = value { v.clone() } else if let Value::Func1(v) = value { let f = v.clone(); Func2::Shared(std::rc::Rc::new(move |mut a0: UnknownType, mut a1: UnknownType| -> UnknownType { f(a0).unwrap_func1()(a1) })) } else { panic!("Expected Func2 or Func1 (curried) - got something else"); }
    }
    pub fn unwrap_func3(&self) -> Func3<UnknownType, UnknownType, UnknownType, UnknownType> {
        let value = self.resolve();
        if let Value::Func3(v) = value { v.clone() } else if let Value::Func1(v) = value { let f = v.clone(); Func3::Shared(std::rc::Rc::new(move |mut a0: UnknownType, mut a1: UnknownType, mut a2: UnknownType| -> UnknownType { f(a0).unwrap_func1()(a1).unwrap_func1()(a2) })) } else { panic!("Expected Func3 or Func1 (curried) - got something else"); }
    }
    pub fn unwrap_func4(&self) -> Func4<UnknownType, UnknownType, UnknownType, UnknownType, UnknownType> {
        let value = self.resolve();
        if let Value::Func4(v) = value { v.clone() } else if let Value::Func1(v) = value { let f = v.clone(); Func4::Shared(std::rc::Rc::new(move |mut a0: UnknownType, mut a1: UnknownType, mut a2: UnknownType, mut a3: UnknownType| -> UnknownType { f(a0).unwrap_func1()(a1).unwrap_func1()(a2).unwrap_func1()(a3) })) } else { panic!("Expected Func4 or Func1 (curried) - got something else"); }
    }
    pub fn unwrap_func5(&self) -> Func5<UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType> {
        let value = self.resolve();
        if let Value::Func5(v) = value { v.clone() } else if let Value::Func1(v) = value { let f = v.clone(); Func5::Shared(std::rc::Rc::new(move |mut a0: UnknownType, mut a1: UnknownType, mut a2: UnknownType, mut a3: UnknownType, mut a4: UnknownType| -> UnknownType { f(a0).unwrap_func1()(a1).unwrap_func1()(a2).unwrap_func1()(a3).unwrap_func1()(a4) })) } else { panic!("Expected Func5 or Func1 (curried) - got something else"); }
    }
    pub fn unwrap_func6(&self) -> Func6<UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType> {
        let value = self.resolve();
        if let Value::Func6(v) = value { v.clone() } else if let Value::Func1(v) = value { let f = v.clone(); Func6::Shared(std::rc::Rc::new(move |mut a0: UnknownType, mut a1: UnknownType, mut a2: UnknownType, mut a3: UnknownType, mut a4: UnknownType, mut a5: UnknownType| -> UnknownType { f(a0).unwrap_func1()(a1).unwrap_func1()(a2).unwrap_func1()(a3).unwrap_func1()(a4).unwrap_func1()(a5) })) } else { panic!("Expected Func6 or Func1 (curried) - got something else"); }
    }
    pub fn unwrap_func7(&self) -> Func7<UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType> {
        let value = self.resolve();
        if let Value::Func7(v) = value { v.clone() } else if let Value::Func1(v) = value { let f = v.clone(); Func7::Shared(std::rc::Rc::new(move |mut a0: UnknownType, mut a1: UnknownType, mut a2: UnknownType, mut a3: UnknownType, mut a4: UnknownType, mut a5: UnknownType, mut a6: UnknownType| -> UnknownType { f(a0).unwrap_func1()(a1).unwrap_func1()(a2).unwrap_func1()(a3).unwrap_func1()(a4).unwrap_func1()(a5).unwrap_func1()(a6) })) } else { panic!("Expected Func7 or Func1 (curried) - got something else"); }
    }
    pub fn unwrap_func8(&self) -> Func8<UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType> {
        let value = self.resolve();
        if let Value::Func8(v) = value { v.clone() } else if let Value::Func1(v) = value { let f = v.clone(); Func8::Shared(std::rc::Rc::new(move |mut a0: UnknownType, mut a1: UnknownType, mut a2: UnknownType, mut a3: UnknownType, mut a4: UnknownType, mut a5: UnknownType, mut a6: UnknownType, mut a7: UnknownType| -> UnknownType { f(a0).unwrap_func1()(a1).unwrap_func1()(a2).unwrap_func1()(a3).unwrap_func1()(a4).unwrap_func1()(a5).unwrap_func1()(a6).unwrap_func1()(a7) })) } else { panic!("Expected Func8 or Func1 (curried) - got something else"); }
    }
    pub fn unwrap_func9(&self) -> Func9<UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType> {
        let value = self.resolve();
        if let Value::Func9(v) = value { v.clone() } else if let Value::Func1(v) = value { let f = v.clone(); Func9::Shared(std::rc::Rc::new(move |mut a0: UnknownType, mut a1: UnknownType, mut a2: UnknownType, mut a3: UnknownType, mut a4: UnknownType, mut a5: UnknownType, mut a6: UnknownType, mut a7: UnknownType, mut a8: UnknownType| -> UnknownType { f(a0).unwrap_func1()(a1).unwrap_func1()(a2).unwrap_func1()(a3).unwrap_func1()(a4).unwrap_func1()(a5).unwrap_func1()(a6).unwrap_func1()(a7).unwrap_func1()(a8) })) } else { panic!("Expected Func9 or Func1 (curried) - got something else"); }
    }
    pub fn unwrap_func10(&self) -> Func10<UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType> {
        let value = self.resolve();
        if let Value::Func10(v) = value { v.clone() } else if let Value::Func1(v) = value { let f = v.clone(); Func10::Shared(std::rc::Rc::new(move |mut a0: UnknownType, mut a1: UnknownType, mut a2: UnknownType, mut a3: UnknownType, mut a4: UnknownType, mut a5: UnknownType, mut a6: UnknownType, mut a7: UnknownType, mut a8: UnknownType, mut a9: UnknownType| -> UnknownType { f(a0).unwrap_func1()(a1).unwrap_func1()(a2).unwrap_func1()(a3).unwrap_func1()(a4).unwrap_func1()(a5).unwrap_func1()(a6).unwrap_func1()(a7).unwrap_func1()(a8).unwrap_func1()(a9) })) } else { panic!("Expected Func10 or Func1 (curried) - got something else"); }
    }
    pub fn unwrap_func11(&self) -> Func11<UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType> {
        let value = self.resolve();
        if let Value::Func11(v) = value { v.clone() } else if let Value::Func1(v) = value { let f = v.clone(); Func11::Shared(std::rc::Rc::new(move |mut a0: UnknownType, mut a1: UnknownType, mut a2: UnknownType, mut a3: UnknownType, mut a4: UnknownType, mut a5: UnknownType, mut a6: UnknownType, mut a7: UnknownType, mut a8: UnknownType, mut a9: UnknownType, mut a10: UnknownType| -> UnknownType { f(a0).unwrap_func1()(a1).unwrap_func1()(a2).unwrap_func1()(a3).unwrap_func1()(a4).unwrap_func1()(a5).unwrap_func1()(a6).unwrap_func1()(a7).unwrap_func1()(a8).unwrap_func1()(a9).unwrap_func1()(a10) })) } else { panic!("Expected Func11 or Func1 (curried) - got something else"); }
    }
    pub fn unwrap_func12(&self) -> Func12<UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType, UnknownType> {
        let value = self.resolve();
        if let Value::Func12(v) = value { v.clone() } else if let Value::Func1(v) = value { let f = v.clone(); Func12::Shared(std::rc::Rc::new(move |mut a0: UnknownType, mut a1: UnknownType, mut a2: UnknownType, mut a3: UnknownType, mut a4: UnknownType, mut a5: UnknownType, mut a6: UnknownType, mut a7: UnknownType, mut a8: UnknownType, mut a9: UnknownType, mut a10: UnknownType, mut a11: UnknownType| -> UnknownType { f(a0).unwrap_func1()(a1).unwrap_func1()(a2).unwrap_func1()(a3).unwrap_func1()(a4).unwrap_func1()(a5).unwrap_func1()(a6).unwrap_func1()(a7).unwrap_func1()(a8).unwrap_func1()(a9).unwrap_func1()(a10).unwrap_func1()(a11) })) } else { panic!("Expected Func12 or Func1 (curried) - got something else"); }
    }
    pub fn unwrap_class<T: 'static>(&self) -> &T {
        match self.resolve() { Value::Class(v) => v.downcast_ref::<T>().unwrap(), Value::ClassShared(v) => v.downcast_ref::<T>().unwrap(), Value::NativeElement(v, index) => v.class(*index).downcast_ref::<T>().unwrap(), _ => panic!("Expected Class") }
    }
    pub fn unwrap_class_shared<T: std::any::Any + 'static>(&self) -> std::rc::Rc<T> {
        match self.resolve() {
            Value::ClassShared(v) => v.clone().downcast::<T>().unwrap_or_else(|_| panic!("Expected ClassShared")),
            Value::Class(v) => match v.downcast_ref::<std::rc::Rc<T>>() { Some(shared) => shared.clone(), None => v.clone().downcast::<T>().unwrap_or_else(|_| panic!("Expected Class")) },
            Value::NativeElement(v, index) => v.class(*index).downcast_ref::<std::rc::Rc<T>>().expect("Expected shared Class element").clone(),
            _ => panic!("Expected Class"),
        }
    }
    pub fn drop_explicit(self) {
    }
    pub fn __purust_ctor_tag(&self) -> &'static str {
        if let Value::Record_a(r) = self.resolve() { r.tag } else { panic!("Expected Record_a for tag"); }
    }
    pub fn get_Alt0(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Alt0_empty(r) => r.Alt0.clone().unwrap(),
            Value::Record_a(r) => r.get_field("Alt0").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("Alt0").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("Alt0").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "Alt0").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field Alt0"),
        }
    }
    pub fn get_Alternative1(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Alternative1_Monad0(r) => r.Alternative1.clone().unwrap(),
            Value::Record_a(r) => r.get_field("Alternative1").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("Alternative1").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("Alternative1").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "Alternative1").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field Alternative1"),
        }
    }
    pub fn get_Applicative0(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Applicative0_Bind1(r) => r.Applicative0.clone().unwrap(),
            Value::Record_Applicative0_Plus1(r) => r.Applicative0.clone().unwrap(),
            Value::Record_a(r) => r.get_field("Applicative0").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("Applicative0").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("Applicative0").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "Applicative0").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field Applicative0"),
        }
    }
    pub fn get_Apply0(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Apply0_bind(r) => r.Apply0.clone().unwrap(),
            Value::Record_Apply0_pure(r) => r.Apply0.clone().unwrap(),
            Value::Record_a(r) => r.get_field("Apply0").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("Apply0").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("Apply0").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "Apply0").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field Apply0"),
        }
    }
    pub fn get_Bind1(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Applicative0_Bind1(r) => r.Bind1.clone().unwrap(),
            Value::Record_a(r) => r.get_field("Bind1").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("Bind1").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("Bind1").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "Bind1").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field Bind1"),
        }
    }
    pub fn get_Coercible0(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Coercible0(r) => r.Coercible0.clone().unwrap(),
            Value::Record_a(r) => r.get_field("Coercible0").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("Coercible0").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("Coercible0").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "Coercible0").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field Coercible0"),
        }
    }
    pub fn get_CommutativeRing0(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_CommutativeRing0_degree_div_mod_kw(r) => r.CommutativeRing0.clone().unwrap(),
            Value::Record_a(r) => r.get_field("CommutativeRing0").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("CommutativeRing0").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("CommutativeRing0").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "CommutativeRing0").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field CommutativeRing0"),
        }
    }
    pub fn get_DivisionRing1(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_DivisionRing1_EuclideanRing0(r) => r.DivisionRing1.clone().unwrap(),
            Value::Record_a(r) => r.get_field("DivisionRing1").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("DivisionRing1").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("DivisionRing1").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "DivisionRing1").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field DivisionRing1"),
        }
    }
    pub fn get_Eq0(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Eq0_compare(r) => r.Eq0.clone().unwrap(),
            Value::Record_a(r) => r.get_field("Eq0").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("Eq0").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("Eq0").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "Eq0").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field Eq0"),
        }
    }
    pub fn get_Eq10(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Eq10_compare1(r) => r.Eq10.clone().unwrap(),
            Value::Record_a(r) => r.get_field("Eq10").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("Eq10").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("Eq10").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "Eq10").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field Eq10"),
        }
    }
    pub fn get_EqRecord0(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_EqRecord0_compareRecord(r) => r.EqRecord0.clone().unwrap(),
            Value::Record_a(r) => r.get_field("EqRecord0").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("EqRecord0").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("EqRecord0").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "EqRecord0").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field EqRecord0"),
        }
    }
    pub fn get_EuclideanRing0(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_DivisionRing1_EuclideanRing0(r) => r.EuclideanRing0.clone().unwrap(),
            Value::Record_a(r) => r.get_field("EuclideanRing0").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("EuclideanRing0").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("EuclideanRing0").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "EuclideanRing0").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field EuclideanRing0"),
        }
    }
    pub fn get_Extend0(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Extend0_extract(r) => r.Extend0.clone().unwrap(),
            Value::Record_a(r) => r.get_field("Extend0").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("Extend0").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("Extend0").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "Extend0").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field Extend0"),
        }
    }
    pub fn get_Foldable0(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Foldable0_foldMap1_foldl1_foldr1(r) => r.Foldable0.clone().unwrap(),
            Value::Record_Foldable0_foldMapWithIndex_foldlWithIndex_foldrWithIndex(r) => r.Foldable0.clone().unwrap(),
            Value::Record_a(r) => r.get_field("Foldable0").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("Foldable0").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("Foldable0").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "Foldable0").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field Foldable0"),
        }
    }
    pub fn get_Foldable1(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Foldable1_Functor0_sequence_traverse(r) => r.Foldable1.clone().unwrap(),
            Value::Record_a(r) => r.get_field("Foldable1").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("Foldable1").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("Foldable1").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "Foldable1").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field Foldable1"),
        }
    }
    pub fn get_Foldable10(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Foldable10_Traversable1_sequence1_traverse1(r) => r.Foldable10.clone().unwrap(),
            Value::Record_a(r) => r.get_field("Foldable10").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("Foldable10").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("Foldable10").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "Foldable10").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field Foldable10"),
        }
    }
    pub fn get_FoldableWithIndex1(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_FoldableWithIndex1_FunctorWithIndex0_Traversable2_traverseWithIndex(r) => r.FoldableWithIndex1.clone().unwrap(),
            Value::Record_a(r) => r.get_field("FoldableWithIndex1").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("FoldableWithIndex1").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("FoldableWithIndex1").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "FoldableWithIndex1").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field FoldableWithIndex1"),
        }
    }
    pub fn get_Functor0(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Foldable1_Functor0_sequence_traverse(r) => r.Functor0.clone().unwrap(),
            Value::Record_Functor0_alt(r) => r.Functor0.clone().unwrap(),
            Value::Record_Functor0_apply(r) => r.Functor0.clone().unwrap(),
            Value::Record_Functor0_extend(r) => r.Functor0.clone().unwrap(),
            Value::Record_Functor0_mapWithIndex(r) => r.Functor0.clone().unwrap(),
            Value::Record_a(r) => r.get_field("Functor0").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("Functor0").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("Functor0").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "Functor0").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field Functor0"),
        }
    }
    pub fn get_FunctorWithIndex0(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_FoldableWithIndex1_FunctorWithIndex0_Traversable2_traverseWithIndex(r) => r.FunctorWithIndex0.clone().unwrap(),
            Value::Record_a(r) => r.get_field("FunctorWithIndex0").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("FunctorWithIndex0").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("FunctorWithIndex0").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "FunctorWithIndex0").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field FunctorWithIndex0"),
        }
    }
    pub fn get_HeytingAlgebra0(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_HeytingAlgebra0(r) => r.HeytingAlgebra0.clone().unwrap(),
            Value::Record_a(r) => r.get_field("HeytingAlgebra0").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("HeytingAlgebra0").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("HeytingAlgebra0").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "HeytingAlgebra0").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field HeytingAlgebra0"),
        }
    }
    pub fn get_HeytingAlgebraRecord0(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_HeytingAlgebraRecord0(r) => r.HeytingAlgebraRecord0.clone().unwrap(),
            Value::Record_a(r) => r.get_field("HeytingAlgebraRecord0").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("HeytingAlgebraRecord0").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("HeytingAlgebraRecord0").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "HeytingAlgebraRecord0").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field HeytingAlgebraRecord0"),
        }
    }
    pub fn get_Monad0(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Alternative1_Monad0(r) => r.Monad0.clone().unwrap(),
            Value::Record_Monad0_tailRecM(r) => r.Monad0.clone().unwrap(),
            Value::Record_a(r) => r.get_field("Monad0").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("Monad0").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("Monad0").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "Monad0").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field Monad0"),
        }
    }
    pub fn get_Ord0(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Ord0_bottom_top(r) => r.Ord0.clone().unwrap(),
            Value::Record_a(r) => r.get_field("Ord0").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("Ord0").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("Ord0").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "Ord0").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field Ord0"),
        }
    }
    pub fn get_OrdRecord0(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_OrdRecord0_bottomRecord_topRecord(r) => r.OrdRecord0.clone().unwrap(),
            Value::Record_a(r) => r.get_field("OrdRecord0").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("OrdRecord0").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("OrdRecord0").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "OrdRecord0").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field OrdRecord0"),
        }
    }
    pub fn get_Plus1(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Applicative0_Plus1(r) => r.Plus1.clone().unwrap(),
            Value::Record_a(r) => r.get_field("Plus1").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("Plus1").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("Plus1").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "Plus1").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field Plus1"),
        }
    }
    pub fn get_Ring0(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Ring0(r) => r.Ring0.clone().unwrap(),
            Value::Record_Ring0_recip(r) => r.Ring0.clone().unwrap(),
            Value::Record_a(r) => r.get_field("Ring0").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("Ring0").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("Ring0").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "Ring0").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field Ring0"),
        }
    }
    pub fn get_RingRecord0(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_RingRecord0(r) => r.RingRecord0.clone().unwrap(),
            Value::Record_a(r) => r.get_field("RingRecord0").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("RingRecord0").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("RingRecord0").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "RingRecord0").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field RingRecord0"),
        }
    }
    pub fn get_Semigroup0(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Semigroup0_mempty(r) => r.Semigroup0.clone().unwrap(),
            Value::Record_a(r) => r.get_field("Semigroup0").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("Semigroup0").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("Semigroup0").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "Semigroup0").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field Semigroup0"),
        }
    }
    pub fn get_SemigroupRecord0(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_SemigroupRecord0_memptyRecord(r) => r.SemigroupRecord0.clone().unwrap(),
            Value::Record_a(r) => r.get_field("SemigroupRecord0").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("SemigroupRecord0").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("SemigroupRecord0").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "SemigroupRecord0").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field SemigroupRecord0"),
        }
    }
    pub fn get_Semigroupoid0(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Semigroupoid0_identity(r) => r.Semigroupoid0.clone().unwrap(),
            Value::Record_a(r) => r.get_field("Semigroupoid0").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("Semigroupoid0").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("Semigroupoid0").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "Semigroupoid0").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field Semigroupoid0"),
        }
    }
    pub fn get_Semiring0(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Semiring0_sub(r) => r.Semiring0.clone().unwrap(),
            Value::Record_a(r) => r.get_field("Semiring0").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("Semiring0").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("Semiring0").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "Semiring0").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field Semiring0"),
        }
    }
    pub fn get_SemiringRecord0(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_SemiringRecord0_subRecord(r) => r.SemiringRecord0.clone().unwrap(),
            Value::Record_a(r) => r.get_field("SemiringRecord0").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("SemiringRecord0").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("SemiringRecord0").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "SemiringRecord0").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field SemiringRecord0"),
        }
    }
    pub fn get_Traversable1(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Foldable10_Traversable1_sequence1_traverse1(r) => r.Traversable1.clone().unwrap(),
            Value::Record_a(r) => r.get_field("Traversable1").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("Traversable1").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("Traversable1").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "Traversable1").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field Traversable1"),
        }
    }
    pub fn get_Traversable2(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_FoldableWithIndex1_FunctorWithIndex0_Traversable2_traverseWithIndex(r) => r.Traversable2.clone().unwrap(),
            Value::Record_a(r) => r.get_field("Traversable2").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("Traversable2").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("Traversable2").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "Traversable2").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field Traversable2"),
        }
    }
    pub fn get_Unfoldable10(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Unfoldable10_unfoldr(r) => r.Unfoldable10.clone().unwrap(),
            Value::Record_a(r) => r.get_field("Unfoldable10").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("Unfoldable10").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("Unfoldable10").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "Unfoldable10").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field Unfoldable10"),
        }
    }
    pub fn get_a(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_a_b(r) => r.a.clone().unwrap(),
            Value::Record_a_b_c(r) => r.a.clone().unwrap(),
            Value::Record_a(r) => r.get_field("a").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("a").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("a").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "a").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field a"),
        }
    }
    pub fn get_acc(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_acc(r) => r.acc.clone().unwrap(),
            Value::Record_acc_init(r) => r.acc.clone().unwrap(),
            Value::Record_a(r) => r.get_field("acc").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("acc").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("acc").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "acc").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field acc"),
        }
    }
    pub fn get_accum(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_accum_value(r) => r.accum.clone().unwrap(),
            Value::Record_a(r) => r.get_field("accum").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("accum").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("accum").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "accum").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field accum"),
        }
    }
    pub fn get_add(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_add_mul_one_zero(r) => r.add.clone().unwrap(),
            Value::Record_a(r) => r.get_field("add").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("add").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("add").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "add").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field add"),
        }
    }
    pub fn get_addRecord(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_addRecord_mulRecord_oneRecord_zeroRecord(r) => r.addRecord.clone().unwrap(),
            Value::Record_a(r) => r.get_field("addRecord").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("addRecord").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("addRecord").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "addRecord").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field addRecord"),
        }
    }
    pub fn get_after(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_after_before(r) => r.after.clone().unwrap(),
            Value::Record_a(r) => r.get_field("after").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("after").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("after").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "after").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field after"),
        }
    }
    pub fn get_alt(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Functor0_alt(r) => r.alt.clone().unwrap(),
            Value::Record_a(r) => r.get_field("alt").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("alt").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("alt").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "alt").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field alt"),
        }
    }
    pub fn get_append(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_append(r) => r.append.clone().unwrap(),
            Value::Record_a(r) => r.get_field("append").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("append").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("append").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "append").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field append"),
        }
    }
    pub fn get_appendRecord(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_appendRecord(r) => r.appendRecord.clone().unwrap(),
            Value::Record_a(r) => r.get_field("appendRecord").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("appendRecord").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("appendRecord").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "appendRecord").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field appendRecord"),
        }
    }
    pub fn get_apply(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Functor0_apply(r) => r.apply.clone().unwrap(),
            Value::Record_a(r) => r.get_field("apply").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("apply").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("apply").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "apply").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field apply"),
        }
    }
    pub fn get_b(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_a_b(r) => r.b.clone().unwrap(),
            Value::Record_a_b_c(r) => r.b.clone().unwrap(),
            Value::Record_a(r) => r.get_field("b").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("b").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("b").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "b").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field b"),
        }
    }
    pub fn get_before(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_after_before(r) => r.before.clone().unwrap(),
            Value::Record_a(r) => r.get_field("before").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("before").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("before").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "before").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field before"),
        }
    }
    pub fn get_bimap(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_bimap(r) => r.bimap.clone().unwrap(),
            Value::Record_a(r) => r.get_field("bimap").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("bimap").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("bimap").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "bimap").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field bimap"),
        }
    }
    pub fn get_bind(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Apply0_bind(r) => r.bind.clone().unwrap(),
            Value::Record_a(r) => r.get_field("bind").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("bind").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("bind").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "bind").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field bind"),
        }
    }
    pub fn get_bottom(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Ord0_bottom_top(r) => r.bottom.clone().unwrap(),
            Value::Record_a(r) => r.get_field("bottom").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("bottom").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("bottom").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "bottom").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field bottom"),
        }
    }
    pub fn get_bottomRecord(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_OrdRecord0_bottomRecord_topRecord(r) => r.bottomRecord.clone().unwrap(),
            Value::Record_a(r) => r.get_field("bottomRecord").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("bottomRecord").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("bottomRecord").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "bottomRecord").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field bottomRecord"),
        }
    }
    pub fn get_c(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_a_b_c(r) => r.c.clone().unwrap(),
            Value::Record_a(r) => r.get_field("c").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("c").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("c").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "c").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field c"),
        }
    }
    pub fn get_compare(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Eq0_compare(r) => r.compare.clone().unwrap(),
            Value::Record_a(r) => r.get_field("compare").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("compare").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("compare").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "compare").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field compare"),
        }
    }
    pub fn get_compare1(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Eq10_compare1(r) => r.compare1.clone().unwrap(),
            Value::Record_a(r) => r.get_field("compare1").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("compare1").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("compare1").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "compare1").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field compare1"),
        }
    }
    pub fn get_compareRecord(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_EqRecord0_compareRecord(r) => r.compareRecord.clone().unwrap(),
            Value::Record_a(r) => r.get_field("compareRecord").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("compareRecord").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("compareRecord").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "compareRecord").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field compareRecord"),
        }
    }
    pub fn get_compose(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_compose(r) => r.compose.clone().unwrap(),
            Value::Record_a(r) => r.get_field("compose").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("compose").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("compose").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "compose").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field compose"),
        }
    }
    pub fn get_conj(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_conj_disj_ff_implies_not_tt(r) => r.conj.clone().unwrap(),
            Value::Record_a(r) => r.get_field("conj").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("conj").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("conj").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "conj").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field conj"),
        }
    }
    pub fn get_conjRecord(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_conjRecord_disjRecord_ffRecord_impliesRecord_notRecord_ttRecord(r) => r.conjRecord.clone().unwrap(),
            Value::Record_a(r) => r.get_field("conjRecord").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("conjRecord").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("conjRecord").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "conjRecord").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field conjRecord"),
        }
    }
    pub fn get_defer(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_defer(r) => r.defer.clone().unwrap(),
            Value::Record_a(r) => r.get_field("defer").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("defer").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("defer").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "defer").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field defer"),
        }
    }
    pub fn get_degree(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_CommutativeRing0_degree_div_mod_kw(r) => r.degree.clone().unwrap(),
            Value::Record_a(r) => r.get_field("degree").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("degree").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("degree").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "degree").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field degree"),
        }
    }
    pub fn get_discard(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_discard(r) => r.discard.clone().unwrap(),
            Value::Record_a(r) => r.get_field("discard").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("discard").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("discard").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "discard").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field discard"),
        }
    }
    pub fn get_disj(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_conj_disj_ff_implies_not_tt(r) => r.disj.clone().unwrap(),
            Value::Record_a(r) => r.get_field("disj").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("disj").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("disj").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "disj").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field disj"),
        }
    }
    pub fn get_disjRecord(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_conjRecord_disjRecord_ffRecord_impliesRecord_notRecord_ttRecord(r) => r.disjRecord.clone().unwrap(),
            Value::Record_a(r) => r.get_field("disjRecord").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("disjRecord").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("disjRecord").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "disjRecord").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field disjRecord"),
        }
    }
    pub fn get_div(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_CommutativeRing0_degree_div_mod_kw(r) => r.div.clone().unwrap(),
            Value::Record_a(r) => r.get_field("div").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("div").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("div").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "div").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field div"),
        }
    }
    pub fn get_elem(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_elem_pos(r) => r.elem.clone().unwrap(),
            Value::Record_a(r) => r.get_field("elem").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("elem").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("elem").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "elem").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field elem"),
        }
    }
    pub fn get_empty(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Alt0_empty(r) => r.empty.clone().unwrap(),
            Value::Record_a(r) => r.get_field("empty").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("empty").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("empty").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "empty").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field empty"),
        }
    }
    pub fn get_eq(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_eq(r) => r.eq.clone().unwrap(),
            Value::Record_a(r) => r.get_field("eq").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("eq").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("eq").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "eq").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field eq"),
        }
    }
    pub fn get_eq1(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_eq1(r) => r.eq1.clone().unwrap(),
            Value::Record_a(r) => r.get_field("eq1").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("eq1").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("eq1").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "eq1").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field eq1"),
        }
    }
    pub fn get_eqRecord(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_eqRecord(r) => r.eqRecord.clone().unwrap(),
            Value::Record_a(r) => r.get_field("eqRecord").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("eqRecord").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("eqRecord").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "eqRecord").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field eqRecord"),
        }
    }
    pub fn get_extend(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Functor0_extend(r) => r.extend.clone().unwrap(),
            Value::Record_a(r) => r.get_field("extend").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("extend").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("extend").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "extend").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field extend"),
        }
    }
    pub fn get_extract(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Extend0_extract(r) => r.extract.clone().unwrap(),
            Value::Record_a(r) => r.get_field("extract").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("extract").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("extract").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "extract").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field extract"),
        }
    }
    pub fn get_ff(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_conj_disj_ff_implies_not_tt(r) => r.ff.clone().unwrap(),
            Value::Record_a(r) => r.get_field("ff").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("ff").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("ff").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "ff").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field ff"),
        }
    }
    pub fn get_ffRecord(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_conjRecord_disjRecord_ffRecord_impliesRecord_notRecord_ttRecord(r) => r.ffRecord.clone().unwrap(),
            Value::Record_a(r) => r.get_field("ffRecord").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("ffRecord").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("ffRecord").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "ffRecord").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field ffRecord"),
        }
    }
    pub fn get_foldMap(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_foldMap_foldl_foldr(r) => r.foldMap.clone().unwrap(),
            Value::Record_a(r) => r.get_field("foldMap").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("foldMap").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("foldMap").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "foldMap").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field foldMap"),
        }
    }
    pub fn get_foldMap1(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Foldable0_foldMap1_foldl1_foldr1(r) => r.foldMap1.clone().unwrap(),
            Value::Record_a(r) => r.get_field("foldMap1").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("foldMap1").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("foldMap1").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "foldMap1").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field foldMap1"),
        }
    }
    pub fn get_foldMapWithIndex(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Foldable0_foldMapWithIndex_foldlWithIndex_foldrWithIndex(r) => r.foldMapWithIndex.clone().unwrap(),
            Value::Record_a(r) => r.get_field("foldMapWithIndex").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("foldMapWithIndex").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("foldMapWithIndex").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "foldMapWithIndex").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field foldMapWithIndex"),
        }
    }
    pub fn get_foldl(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_foldMap_foldl_foldr(r) => r.foldl.clone().unwrap(),
            Value::Record_a(r) => r.get_field("foldl").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("foldl").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("foldl").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "foldl").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field foldl"),
        }
    }
    pub fn get_foldl1(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Foldable0_foldMap1_foldl1_foldr1(r) => r.foldl1.clone().unwrap(),
            Value::Record_a(r) => r.get_field("foldl1").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("foldl1").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("foldl1").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "foldl1").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field foldl1"),
        }
    }
    pub fn get_foldlWithIndex(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Foldable0_foldMapWithIndex_foldlWithIndex_foldrWithIndex(r) => r.foldlWithIndex.clone().unwrap(),
            Value::Record_a(r) => r.get_field("foldlWithIndex").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("foldlWithIndex").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("foldlWithIndex").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "foldlWithIndex").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field foldlWithIndex"),
        }
    }
    pub fn get_foldr(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_foldMap_foldl_foldr(r) => r.foldr.clone().unwrap(),
            Value::Record_a(r) => r.get_field("foldr").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("foldr").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("foldr").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "foldr").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field foldr"),
        }
    }
    pub fn get_foldr1(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Foldable0_foldMap1_foldl1_foldr1(r) => r.foldr1.clone().unwrap(),
            Value::Record_a(r) => r.get_field("foldr1").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("foldr1").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("foldr1").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "foldr1").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field foldr1"),
        }
    }
    pub fn get_foldrWithIndex(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Foldable0_foldMapWithIndex_foldlWithIndex_foldrWithIndex(r) => r.foldrWithIndex.clone().unwrap(),
            Value::Record_a(r) => r.get_field("foldrWithIndex").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("foldrWithIndex").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("foldrWithIndex").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "foldrWithIndex").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field foldrWithIndex"),
        }
    }
    pub fn get_from(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_from_to(r) => r.from.clone().unwrap(),
            Value::Record_a(r) => r.get_field("from").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("from").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("from").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "from").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field from"),
        }
    }
    pub fn get_head(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_head_tail(r) => r.head.clone().unwrap(),
            Value::Record_a(r) => r.get_field("head").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("head").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("head").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "head").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field head"),
        }
    }
    pub fn get_identity(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Semigroupoid0_identity(r) => r.identity.clone().unwrap(),
            Value::Record_a(r) => r.get_field("identity").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("identity").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("identity").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "identity").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field identity"),
        }
    }
    pub fn get_imap(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_imap(r) => r.imap.clone().unwrap(),
            Value::Record_a(r) => r.get_field("imap").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("imap").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("imap").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "imap").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field imap"),
        }
    }
    pub fn get_implies(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_conj_disj_ff_implies_not_tt(r) => r.implies.clone().unwrap(),
            Value::Record_a(r) => r.get_field("implies").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("implies").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("implies").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "implies").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field implies"),
        }
    }
    pub fn get_impliesRecord(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_conjRecord_disjRecord_ffRecord_impliesRecord_notRecord_ttRecord(r) => r.impliesRecord.clone().unwrap(),
            Value::Record_a(r) => r.get_field("impliesRecord").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("impliesRecord").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("impliesRecord").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "impliesRecord").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field impliesRecord"),
        }
    }
    pub fn get_index(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_index_value(r) => r.index.clone().unwrap(),
            Value::Record_a(r) => r.get_field("index").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("index").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("index").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "index").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field index"),
        }
    }
    pub fn get_init(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_acc_init(r) => r.init.clone().unwrap(),
            Value::Record_init(r) => r.init.clone().unwrap(),
            Value::Record_init_last(r) => r.init.clone().unwrap(),
            Value::Record_init_rest(r) => r.init.clone().unwrap(),
            Value::Record_a(r) => r.get_field("init").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("init").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("init").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "init").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field init"),
        }
    }
    pub fn get_last(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_init_last(r) => r.last.clone().unwrap(),
            Value::Record_a(r) => r.get_field("last").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("last").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("last").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "last").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field last"),
        }
    }
    pub fn get_map(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_map(r) => r.map.clone().unwrap(),
            Value::Record_a(r) => r.get_field("map").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("map").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("map").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "map").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field map"),
        }
    }
    pub fn get_mapWithIndex(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Functor0_mapWithIndex(r) => r.mapWithIndex.clone().unwrap(),
            Value::Record_a(r) => r.get_field("mapWithIndex").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("mapWithIndex").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("mapWithIndex").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "mapWithIndex").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field mapWithIndex"),
        }
    }
    pub fn get_mempty(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Semigroup0_mempty(r) => r.mempty.clone().unwrap(),
            Value::Record_a(r) => r.get_field("mempty").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("mempty").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("mempty").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "mempty").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field mempty"),
        }
    }
    pub fn get_memptyRecord(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_SemigroupRecord0_memptyRecord(r) => r.memptyRecord.clone().unwrap(),
            Value::Record_a(r) => r.get_field("memptyRecord").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("memptyRecord").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("memptyRecord").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "memptyRecord").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field memptyRecord"),
        }
    }
    pub fn get_mod_kw(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_CommutativeRing0_degree_div_mod_kw(r) => r.mod_kw.clone().unwrap(),
            Value::Record_a(r) => r.get_field("mod").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("mod").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("mod").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "mod").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field mod_kw"),
        }
    }
    pub fn get_mul(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_add_mul_one_zero(r) => r.mul.clone().unwrap(),
            Value::Record_a(r) => r.get_field("mul").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("mul").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("mul").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "mul").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field mul"),
        }
    }
    pub fn get_mulRecord(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_addRecord_mulRecord_oneRecord_zeroRecord(r) => r.mulRecord.clone().unwrap(),
            Value::Record_a(r) => r.get_field("mulRecord").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("mulRecord").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("mulRecord").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "mulRecord").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field mulRecord"),
        }
    }
    pub fn get_no(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_no_yes(r) => r.no.clone().unwrap(),
            Value::Record_a(r) => r.get_field("no").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("no").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("no").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "no").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field no"),
        }
    }
    pub fn get_not(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_conj_disj_ff_implies_not_tt(r) => r.not.clone().unwrap(),
            Value::Record_a(r) => r.get_field("not").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("not").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("not").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "not").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field not"),
        }
    }
    pub fn get_notRecord(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_conjRecord_disjRecord_ffRecord_impliesRecord_notRecord_ttRecord(r) => r.notRecord.clone().unwrap(),
            Value::Record_a(r) => r.get_field("notRecord").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("notRecord").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("notRecord").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "notRecord").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field notRecord"),
        }
    }
    pub fn get_one(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_add_mul_one_zero(r) => r.one.clone().unwrap(),
            Value::Record_a(r) => r.get_field("one").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("one").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("one").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "one").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field one"),
        }
    }
    pub fn get_oneRecord(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_addRecord_mulRecord_oneRecord_zeroRecord(r) => r.oneRecord.clone().unwrap(),
            Value::Record_a(r) => r.get_field("oneRecord").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("oneRecord").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("oneRecord").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "oneRecord").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field oneRecord"),
        }
    }
    pub fn get_pos(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_elem_pos(r) => r.pos.clone().unwrap(),
            Value::Record_a(r) => r.get_field("pos").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("pos").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("pos").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "pos").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field pos"),
        }
    }
    pub fn get_pure(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Apply0_pure(r) => r.pure.clone().unwrap(),
            Value::Record_a(r) => r.get_field("pure").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("pure").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("pure").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "pure").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field pure"),
        }
    }
    pub fn get_recip(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Ring0_recip(r) => r.recip.clone().unwrap(),
            Value::Record_a(r) => r.get_field("recip").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("recip").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("recip").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "recip").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field recip"),
        }
    }
    pub fn get_reflectSymbol(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_reflectSymbol(r) => r.reflectSymbol.clone().unwrap(),
            Value::Record_a(r) => r.get_field("reflectSymbol").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("reflectSymbol").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("reflectSymbol").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "reflectSymbol").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field reflectSymbol"),
        }
    }
    pub fn get_rest(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_init_rest(r) => r.rest.clone().unwrap(),
            Value::Record_a(r) => r.get_field("rest").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("rest").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("rest").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "rest").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field rest"),
        }
    }
    pub fn get_sequence(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Foldable1_Functor0_sequence_traverse(r) => r.sequence.clone().unwrap(),
            Value::Record_a(r) => r.get_field("sequence").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("sequence").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("sequence").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "sequence").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field sequence"),
        }
    }
    pub fn get_sequence1(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Foldable10_Traversable1_sequence1_traverse1(r) => r.sequence1.clone().unwrap(),
            Value::Record_a(r) => r.get_field("sequence1").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("sequence1").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("sequence1").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "sequence1").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field sequence1"),
        }
    }
    pub fn get_show(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_show(r) => r.show.clone().unwrap(),
            Value::Record_a(r) => r.get_field("show").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("show").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("show").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "show").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field show"),
        }
    }
    pub fn get_showRecordFields(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_showRecordFields(r) => r.showRecordFields.clone().unwrap(),
            Value::Record_a(r) => r.get_field("showRecordFields").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("showRecordFields").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("showRecordFields").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "showRecordFields").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field showRecordFields"),
        }
    }
    pub fn get_state(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_state_value(r) => r.state.clone().unwrap(),
            Value::Record_a(r) => r.get_field("state").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("state").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("state").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "state").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field state"),
        }
    }
    pub fn get_sub(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Semiring0_sub(r) => r.sub.clone().unwrap(),
            Value::Record_a(r) => r.get_field("sub").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("sub").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("sub").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "sub").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field sub"),
        }
    }
    pub fn get_subRecord(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_SemiringRecord0_subRecord(r) => r.subRecord.clone().unwrap(),
            Value::Record_a(r) => r.get_field("subRecord").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("subRecord").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("subRecord").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "subRecord").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field subRecord"),
        }
    }
    pub fn get_tail(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_head_tail(r) => r.tail.clone().unwrap(),
            Value::Record_a(r) => r.get_field("tail").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("tail").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("tail").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "tail").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field tail"),
        }
    }
    pub fn get_tailRecM(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Monad0_tailRecM(r) => r.tailRecM.clone().unwrap(),
            Value::Record_a(r) => r.get_field("tailRecM").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("tailRecM").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("tailRecM").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "tailRecM").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field tailRecM"),
        }
    }
    pub fn get_to(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_from_to(r) => r.to.clone().unwrap(),
            Value::Record_a(r) => r.get_field("to").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("to").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("to").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "to").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field to"),
        }
    }
    pub fn get_top(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Ord0_bottom_top(r) => r.top.clone().unwrap(),
            Value::Record_a(r) => r.get_field("top").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("top").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("top").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "top").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field top"),
        }
    }
    pub fn get_topRecord(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_OrdRecord0_bottomRecord_topRecord(r) => r.topRecord.clone().unwrap(),
            Value::Record_a(r) => r.get_field("topRecord").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("topRecord").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("topRecord").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "topRecord").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field topRecord"),
        }
    }
    pub fn get_traverse(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Foldable1_Functor0_sequence_traverse(r) => r.traverse.clone().unwrap(),
            Value::Record_a(r) => r.get_field("traverse").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("traverse").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("traverse").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "traverse").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field traverse"),
        }
    }
    pub fn get_traverse1(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Foldable10_Traversable1_sequence1_traverse1(r) => r.traverse1.clone().unwrap(),
            Value::Record_a(r) => r.get_field("traverse1").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("traverse1").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("traverse1").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "traverse1").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field traverse1"),
        }
    }
    pub fn get_traverseWithIndex(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_FoldableWithIndex1_FunctorWithIndex0_Traversable2_traverseWithIndex(r) => r.traverseWithIndex.clone().unwrap(),
            Value::Record_a(r) => r.get_field("traverseWithIndex").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("traverseWithIndex").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("traverseWithIndex").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "traverseWithIndex").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field traverseWithIndex"),
        }
    }
    pub fn get_tt(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_conj_disj_ff_implies_not_tt(r) => r.tt.clone().unwrap(),
            Value::Record_a(r) => r.get_field("tt").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("tt").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("tt").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "tt").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field tt"),
        }
    }
    pub fn get_ttRecord(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_conjRecord_disjRecord_ffRecord_impliesRecord_notRecord_ttRecord(r) => r.ttRecord.clone().unwrap(),
            Value::Record_a(r) => r.get_field("ttRecord").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("ttRecord").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("ttRecord").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "ttRecord").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field ttRecord"),
        }
    }
    pub fn get_unfoldr(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_Unfoldable10_unfoldr(r) => r.unfoldr.clone().unwrap(),
            Value::Record_a(r) => r.get_field("unfoldr").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("unfoldr").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("unfoldr").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "unfoldr").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field unfoldr"),
        }
    }
    pub fn get_unfoldr1(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_unfoldr1(r) => r.unfoldr1.clone().unwrap(),
            Value::Record_a(r) => r.get_field("unfoldr1").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("unfoldr1").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("unfoldr1").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "unfoldr1").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field unfoldr1"),
        }
    }
    pub fn get_value(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_accum_value(r) => r.value.clone().unwrap(),
            Value::Record_index_value(r) => r.value.clone().unwrap(),
            Value::Record_state_value(r) => r.value.clone().unwrap(),
            Value::Record_a(r) => r.get_field("value").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("value").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("value").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "value").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field value"),
        }
    }
    pub fn get_yes(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_no_yes(r) => r.yes.clone().unwrap(),
            Value::Record_a(r) => r.get_field("yes").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("yes").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("yes").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "yes").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field yes"),
        }
    }
    pub fn get_zero(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_add_mul_one_zero(r) => r.zero.clone().unwrap(),
            Value::Record_a(r) => r.get_field("zero").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("zero").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("zero").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "zero").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field zero"),
        }
    }
    pub fn get_zeroRecord(&self) -> UnknownType {
        match self.resolve() {
            Value::Record_addRecord_mulRecord_oneRecord_zeroRecord(r) => r.zeroRecord.clone().unwrap(),
            Value::Record_a(r) => r.get_field("zeroRecord").cloned().unwrap(),
            Value::DynamicRecord(r) => r.get("zeroRecord").cloned().expect("Missing record field"),
            Value::NativeRecord(r) => r.get("zeroRecord").expect("Missing record field").into_owned(),
            Value::NativeElement(r, index) => r.field(*index, "zeroRecord").expect("Missing record field").into_owned(),
            _ => panic!("Expected record with field zeroRecord"),
        }
    }
    pub fn __purust_get_field(&self, name: &str) -> Option<Value> {
        match self.resolve() {
            Value::Record_Alt0_empty(r) => match name {
                "empty" => r.empty.clone(),
                "Alt0" => r.Alt0.clone(),
                _ => None,
            },
            Value::Record_Alternative1_Monad0(r) => match name {
                "Monad0" => r.Monad0.clone(),
                "Alternative1" => r.Alternative1.clone(),
                _ => None,
            },
            Value::Record_Applicative0_Bind1(r) => match name {
                "Applicative0" => r.Applicative0.clone(),
                "Bind1" => r.Bind1.clone(),
                _ => None,
            },
            Value::Record_Applicative0_Plus1(r) => match name {
                "Applicative0" => r.Applicative0.clone(),
                "Plus1" => r.Plus1.clone(),
                _ => None,
            },
            Value::Record_Apply0_bind(r) => match name {
                "bind" => r.bind.clone(),
                "Apply0" => r.Apply0.clone(),
                _ => None,
            },
            Value::Record_Apply0_pure(r) => match name {
                "pure" => r.pure.clone(),
                "Apply0" => r.Apply0.clone(),
                _ => None,
            },
            Value::Record_Coercible0(r) => match name {
                "Coercible0" => r.Coercible0.clone(),
                _ => None,
            },
            Value::Record_CommutativeRing0_degree_div_mod_kw(r) => match name {
                "degree" => r.degree.clone(),
                "div" => r.div.clone(),
                "mod" => r.mod_kw.clone(),
                "CommutativeRing0" => r.CommutativeRing0.clone(),
                _ => None,
            },
            Value::Record_DivisionRing1_EuclideanRing0(r) => match name {
                "EuclideanRing0" => r.EuclideanRing0.clone(),
                "DivisionRing1" => r.DivisionRing1.clone(),
                _ => None,
            },
            Value::Record_Eq0_compare(r) => match name {
                "compare" => r.compare.clone(),
                "Eq0" => r.Eq0.clone(),
                _ => None,
            },
            Value::Record_Eq10_compare1(r) => match name {
                "compare1" => r.compare1.clone(),
                "Eq10" => r.Eq10.clone(),
                _ => None,
            },
            Value::Record_EqRecord0_compareRecord(r) => match name {
                "compareRecord" => r.compareRecord.clone(),
                "EqRecord0" => r.EqRecord0.clone(),
                _ => None,
            },
            Value::Record_Extend0_extract(r) => match name {
                "extract" => r.extract.clone(),
                "Extend0" => r.Extend0.clone(),
                _ => None,
            },
            Value::Record_Foldable0_foldMap1_foldl1_foldr1(r) => match name {
                "Foldable0" => r.Foldable0.clone(),
                "foldMap1" => r.foldMap1.clone(),
                "foldl1" => r.foldl1.clone(),
                "foldr1" => r.foldr1.clone(),
                _ => None,
            },
            Value::Record_Foldable0_foldMapWithIndex_foldlWithIndex_foldrWithIndex(r) => match name {
                "foldrWithIndex" => r.foldrWithIndex.clone(),
                "foldlWithIndex" => r.foldlWithIndex.clone(),
                "foldMapWithIndex" => r.foldMapWithIndex.clone(),
                "Foldable0" => r.Foldable0.clone(),
                _ => None,
            },
            Value::Record_Foldable1_Functor0_sequence_traverse(r) => match name {
                "traverse" => r.traverse.clone(),
                "sequence" => r.sequence.clone(),
                "Functor0" => r.Functor0.clone(),
                "Foldable1" => r.Foldable1.clone(),
                _ => None,
            },
            Value::Record_Foldable10_Traversable1_sequence1_traverse1(r) => match name {
                "traverse1" => r.traverse1.clone(),
                "sequence1" => r.sequence1.clone(),
                "Foldable10" => r.Foldable10.clone(),
                "Traversable1" => r.Traversable1.clone(),
                _ => None,
            },
            Value::Record_FoldableWithIndex1_FunctorWithIndex0_Traversable2_traverseWithIndex(r) => match name {
                "traverseWithIndex" => r.traverseWithIndex.clone(),
                "FunctorWithIndex0" => r.FunctorWithIndex0.clone(),
                "FoldableWithIndex1" => r.FoldableWithIndex1.clone(),
                "Traversable2" => r.Traversable2.clone(),
                _ => None,
            },
            Value::Record_Functor0_alt(r) => match name {
                "alt" => r.alt.clone(),
                "Functor0" => r.Functor0.clone(),
                _ => None,
            },
            Value::Record_Functor0_apply(r) => match name {
                "apply" => r.apply.clone(),
                "Functor0" => r.Functor0.clone(),
                _ => None,
            },
            Value::Record_Functor0_extend(r) => match name {
                "extend" => r.extend.clone(),
                "Functor0" => r.Functor0.clone(),
                _ => None,
            },
            Value::Record_Functor0_mapWithIndex(r) => match name {
                "mapWithIndex" => r.mapWithIndex.clone(),
                "Functor0" => r.Functor0.clone(),
                _ => None,
            },
            Value::Record_HeytingAlgebra0(r) => match name {
                "HeytingAlgebra0" => r.HeytingAlgebra0.clone(),
                _ => None,
            },
            Value::Record_HeytingAlgebraRecord0(r) => match name {
                "HeytingAlgebraRecord0" => r.HeytingAlgebraRecord0.clone(),
                _ => None,
            },
            Value::Record_Monad0_tailRecM(r) => match name {
                "tailRecM" => r.tailRecM.clone(),
                "Monad0" => r.Monad0.clone(),
                _ => None,
            },
            Value::Record_Ord0_bottom_top(r) => match name {
                "Ord0" => r.Ord0.clone(),
                "bottom" => r.bottom.clone(),
                "top" => r.top.clone(),
                _ => None,
            },
            Value::Record_OrdRecord0_bottomRecord_topRecord(r) => match name {
                "topRecord" => r.topRecord.clone(),
                "bottomRecord" => r.bottomRecord.clone(),
                "OrdRecord0" => r.OrdRecord0.clone(),
                _ => None,
            },
            Value::Record_Ring0(r) => match name {
                "Ring0" => r.Ring0.clone(),
                _ => None,
            },
            Value::Record_Ring0_recip(r) => match name {
                "recip" => r.recip.clone(),
                "Ring0" => r.Ring0.clone(),
                _ => None,
            },
            Value::Record_RingRecord0(r) => match name {
                "RingRecord0" => r.RingRecord0.clone(),
                _ => None,
            },
            Value::Record_Semigroup0_mempty(r) => match name {
                "mempty" => r.mempty.clone(),
                "Semigroup0" => r.Semigroup0.clone(),
                _ => None,
            },
            Value::Record_SemigroupRecord0_memptyRecord(r) => match name {
                "memptyRecord" => r.memptyRecord.clone(),
                "SemigroupRecord0" => r.SemigroupRecord0.clone(),
                _ => None,
            },
            Value::Record_Semigroupoid0_identity(r) => match name {
                "identity" => r.identity.clone(),
                "Semigroupoid0" => r.Semigroupoid0.clone(),
                _ => None,
            },
            Value::Record_Semiring0_sub(r) => match name {
                "sub" => r.sub.clone(),
                "Semiring0" => r.Semiring0.clone(),
                _ => None,
            },
            Value::Record_SemiringRecord0_subRecord(r) => match name {
                "subRecord" => r.subRecord.clone(),
                "SemiringRecord0" => r.SemiringRecord0.clone(),
                _ => None,
            },
            Value::Record_Unfoldable10_unfoldr(r) => match name {
                "unfoldr" => r.unfoldr.clone(),
                "Unfoldable10" => r.Unfoldable10.clone(),
                _ => None,
            },
            Value::Record_a_b(r) => match name {
                "a" => r.a.clone(),
                "b" => r.b.clone(),
                _ => None,
            },
            Value::Record_a_b_c(r) => match name {
                "a" => r.a.clone(),
                "b" => r.b.clone(),
                "c" => r.c.clone(),
                _ => None,
            },
            Value::Record_acc(r) => match name {
                "acc" => r.acc.clone(),
                _ => None,
            },
            Value::Record_acc_init(r) => match name {
                "init" => r.init.clone(),
                "acc" => r.acc.clone(),
                _ => None,
            },
            Value::Record_accum_value(r) => match name {
                "accum" => r.accum.clone(),
                "value" => r.value.clone(),
                _ => None,
            },
            Value::Record_add_mul_one_zero(r) => match name {
                "add" => r.add.clone(),
                "mul" => r.mul.clone(),
                "one" => r.one.clone(),
                "zero" => r.zero.clone(),
                _ => None,
            },
            Value::Record_addRecord_mulRecord_oneRecord_zeroRecord(r) => match name {
                "addRecord" => r.addRecord.clone(),
                "mulRecord" => r.mulRecord.clone(),
                "oneRecord" => r.oneRecord.clone(),
                "zeroRecord" => r.zeroRecord.clone(),
                _ => None,
            },
            Value::Record_after_before(r) => match name {
                "before" => r.before.clone(),
                "after" => r.after.clone(),
                _ => None,
            },
            Value::Record_append(r) => match name {
                "append" => r.append.clone(),
                _ => None,
            },
            Value::Record_appendRecord(r) => match name {
                "appendRecord" => r.appendRecord.clone(),
                _ => None,
            },
            Value::Record_bimap(r) => match name {
                "bimap" => r.bimap.clone(),
                _ => None,
            },
            Value::Record_compose(r) => match name {
                "compose" => r.compose.clone(),
                _ => None,
            },
            Value::Record_conj_disj_ff_implies_not_tt(r) => match name {
                "conj" => r.conj.clone(),
                "disj" => r.disj.clone(),
                "ff" => r.ff.clone(),
                "implies" => r.implies.clone(),
                "not" => r.not.clone(),
                "tt" => r.tt.clone(),
                _ => None,
            },
            Value::Record_conjRecord_disjRecord_ffRecord_impliesRecord_notRecord_ttRecord(r) => match name {
                "conjRecord" => r.conjRecord.clone(),
                "disjRecord" => r.disjRecord.clone(),
                "ffRecord" => r.ffRecord.clone(),
                "impliesRecord" => r.impliesRecord.clone(),
                "notRecord" => r.notRecord.clone(),
                "ttRecord" => r.ttRecord.clone(),
                _ => None,
            },
            Value::Record_defer(r) => match name {
                "defer" => r.defer.clone(),
                _ => None,
            },
            Value::Record_discard(r) => match name {
                "discard" => r.discard.clone(),
                _ => None,
            },
            Value::Record_elem_pos(r) => match name {
                "elem" => r.elem.clone(),
                "pos" => r.pos.clone(),
                _ => None,
            },
            Value::Record_eq(r) => match name {
                "eq" => r.eq.clone(),
                _ => None,
            },
            Value::Record_eq1(r) => match name {
                "eq1" => r.eq1.clone(),
                _ => None,
            },
            Value::Record_eqRecord(r) => match name {
                "eqRecord" => r.eqRecord.clone(),
                _ => None,
            },
            Value::Record_foldMap_foldl_foldr(r) => match name {
                "foldMap" => r.foldMap.clone(),
                "foldl" => r.foldl.clone(),
                "foldr" => r.foldr.clone(),
                _ => None,
            },
            Value::Record_from_to(r) => match name {
                "to" => r.to.clone(),
                "from" => r.from.clone(),
                _ => None,
            },
            Value::Record_head_tail(r) => match name {
                "head" => r.head.clone(),
                "tail" => r.tail.clone(),
                _ => None,
            },
            Value::Record_imap(r) => match name {
                "imap" => r.imap.clone(),
                _ => None,
            },
            Value::Record_index_value(r) => match name {
                "index" => r.index.clone(),
                "value" => r.value.clone(),
                _ => None,
            },
            Value::Record_init(r) => match name {
                "init" => r.init.clone(),
                _ => None,
            },
            Value::Record_init_last(r) => match name {
                "init" => r.init.clone(),
                "last" => r.last.clone(),
                _ => None,
            },
            Value::Record_init_rest(r) => match name {
                "init" => r.init.clone(),
                "rest" => r.rest.clone(),
                _ => None,
            },
            Value::Record_map(r) => match name {
                "map" => r.map.clone(),
                _ => None,
            },
            Value::Record_no_yes(r) => match name {
                "yes" => r.yes.clone(),
                "no" => r.no.clone(),
                _ => None,
            },
            Value::Record_reflectSymbol(r) => match name {
                "reflectSymbol" => r.reflectSymbol.clone(),
                _ => None,
            },
            Value::Record_show(r) => match name {
                "show" => r.show.clone(),
                _ => None,
            },
            Value::Record_showRecordFields(r) => match name {
                "showRecordFields" => r.showRecordFields.clone(),
                _ => None,
            },
            Value::Record_state_value(r) => match name {
                "state" => r.state.clone(),
                "value" => r.value.clone(),
                _ => None,
            },
            Value::Record_unfoldr1(r) => match name {
                "unfoldr1" => r.unfoldr1.clone(),
                _ => None,
            },
            Value::Record_a(r) => r.get_field(name).cloned(),
            Value::DynamicRecord(r) => r.get(name).cloned(),
            Value::NativeRecord(r) => r.get(name).map(|value| value.into_owned()),
            Value::NativeElement(r, index) => r.field(*index, name).map(|value| value.into_owned()),
            _ => panic!("Expected record"),
        }
    }
    pub fn __purust_set_field(mut self, name: &str, value: Value) -> Value {
        if matches!(self, Value::Thunk(_)) { self = self.resolve().clone(); }
        match &mut self {
            Value::Record_Alt0_empty(r) => match name {
                "empty" => { perceus_ptr::PerceusPtr::make_mut(r).empty = Some(value); return self; },
                "Alt0" => { perceus_ptr::PerceusPtr::make_mut(r).Alt0 = Some(value); return self; },
                _ => {},
            },
            Value::Record_Alternative1_Monad0(r) => match name {
                "Monad0" => { perceus_ptr::PerceusPtr::make_mut(r).Monad0 = Some(value); return self; },
                "Alternative1" => { perceus_ptr::PerceusPtr::make_mut(r).Alternative1 = Some(value); return self; },
                _ => {},
            },
            Value::Record_Applicative0_Bind1(r) => match name {
                "Applicative0" => { perceus_ptr::PerceusPtr::make_mut(r).Applicative0 = Some(value); return self; },
                "Bind1" => { perceus_ptr::PerceusPtr::make_mut(r).Bind1 = Some(value); return self; },
                _ => {},
            },
            Value::Record_Applicative0_Plus1(r) => match name {
                "Applicative0" => { perceus_ptr::PerceusPtr::make_mut(r).Applicative0 = Some(value); return self; },
                "Plus1" => { perceus_ptr::PerceusPtr::make_mut(r).Plus1 = Some(value); return self; },
                _ => {},
            },
            Value::Record_Apply0_bind(r) => match name {
                "bind" => { perceus_ptr::PerceusPtr::make_mut(r).bind = Some(value); return self; },
                "Apply0" => { perceus_ptr::PerceusPtr::make_mut(r).Apply0 = Some(value); return self; },
                _ => {},
            },
            Value::Record_Apply0_pure(r) => match name {
                "pure" => { perceus_ptr::PerceusPtr::make_mut(r).pure = Some(value); return self; },
                "Apply0" => { perceus_ptr::PerceusPtr::make_mut(r).Apply0 = Some(value); return self; },
                _ => {},
            },
            Value::Record_Coercible0(r) => match name {
                "Coercible0" => { perceus_ptr::PerceusPtr::make_mut(r).Coercible0 = Some(value); return self; },
                _ => {},
            },
            Value::Record_CommutativeRing0_degree_div_mod_kw(r) => match name {
                "degree" => { perceus_ptr::PerceusPtr::make_mut(r).degree = Some(value); return self; },
                "div" => { perceus_ptr::PerceusPtr::make_mut(r).div = Some(value); return self; },
                "mod" => { perceus_ptr::PerceusPtr::make_mut(r).mod_kw = Some(value); return self; },
                "CommutativeRing0" => { perceus_ptr::PerceusPtr::make_mut(r).CommutativeRing0 = Some(value); return self; },
                _ => {},
            },
            Value::Record_DivisionRing1_EuclideanRing0(r) => match name {
                "EuclideanRing0" => { perceus_ptr::PerceusPtr::make_mut(r).EuclideanRing0 = Some(value); return self; },
                "DivisionRing1" => { perceus_ptr::PerceusPtr::make_mut(r).DivisionRing1 = Some(value); return self; },
                _ => {},
            },
            Value::Record_Eq0_compare(r) => match name {
                "compare" => { perceus_ptr::PerceusPtr::make_mut(r).compare = Some(value); return self; },
                "Eq0" => { perceus_ptr::PerceusPtr::make_mut(r).Eq0 = Some(value); return self; },
                _ => {},
            },
            Value::Record_Eq10_compare1(r) => match name {
                "compare1" => { perceus_ptr::PerceusPtr::make_mut(r).compare1 = Some(value); return self; },
                "Eq10" => { perceus_ptr::PerceusPtr::make_mut(r).Eq10 = Some(value); return self; },
                _ => {},
            },
            Value::Record_EqRecord0_compareRecord(r) => match name {
                "compareRecord" => { perceus_ptr::PerceusPtr::make_mut(r).compareRecord = Some(value); return self; },
                "EqRecord0" => { perceus_ptr::PerceusPtr::make_mut(r).EqRecord0 = Some(value); return self; },
                _ => {},
            },
            Value::Record_Extend0_extract(r) => match name {
                "extract" => { perceus_ptr::PerceusPtr::make_mut(r).extract = Some(value); return self; },
                "Extend0" => { perceus_ptr::PerceusPtr::make_mut(r).Extend0 = Some(value); return self; },
                _ => {},
            },
            Value::Record_Foldable0_foldMap1_foldl1_foldr1(r) => match name {
                "Foldable0" => { perceus_ptr::PerceusPtr::make_mut(r).Foldable0 = Some(value); return self; },
                "foldMap1" => { perceus_ptr::PerceusPtr::make_mut(r).foldMap1 = Some(value); return self; },
                "foldl1" => { perceus_ptr::PerceusPtr::make_mut(r).foldl1 = Some(value); return self; },
                "foldr1" => { perceus_ptr::PerceusPtr::make_mut(r).foldr1 = Some(value); return self; },
                _ => {},
            },
            Value::Record_Foldable0_foldMapWithIndex_foldlWithIndex_foldrWithIndex(r) => match name {
                "foldrWithIndex" => { perceus_ptr::PerceusPtr::make_mut(r).foldrWithIndex = Some(value); return self; },
                "foldlWithIndex" => { perceus_ptr::PerceusPtr::make_mut(r).foldlWithIndex = Some(value); return self; },
                "foldMapWithIndex" => { perceus_ptr::PerceusPtr::make_mut(r).foldMapWithIndex = Some(value); return self; },
                "Foldable0" => { perceus_ptr::PerceusPtr::make_mut(r).Foldable0 = Some(value); return self; },
                _ => {},
            },
            Value::Record_Foldable1_Functor0_sequence_traverse(r) => match name {
                "traverse" => { perceus_ptr::PerceusPtr::make_mut(r).traverse = Some(value); return self; },
                "sequence" => { perceus_ptr::PerceusPtr::make_mut(r).sequence = Some(value); return self; },
                "Functor0" => { perceus_ptr::PerceusPtr::make_mut(r).Functor0 = Some(value); return self; },
                "Foldable1" => { perceus_ptr::PerceusPtr::make_mut(r).Foldable1 = Some(value); return self; },
                _ => {},
            },
            Value::Record_Foldable10_Traversable1_sequence1_traverse1(r) => match name {
                "traverse1" => { perceus_ptr::PerceusPtr::make_mut(r).traverse1 = Some(value); return self; },
                "sequence1" => { perceus_ptr::PerceusPtr::make_mut(r).sequence1 = Some(value); return self; },
                "Foldable10" => { perceus_ptr::PerceusPtr::make_mut(r).Foldable10 = Some(value); return self; },
                "Traversable1" => { perceus_ptr::PerceusPtr::make_mut(r).Traversable1 = Some(value); return self; },
                _ => {},
            },
            Value::Record_FoldableWithIndex1_FunctorWithIndex0_Traversable2_traverseWithIndex(r) => match name {
                "traverseWithIndex" => { perceus_ptr::PerceusPtr::make_mut(r).traverseWithIndex = Some(value); return self; },
                "FunctorWithIndex0" => { perceus_ptr::PerceusPtr::make_mut(r).FunctorWithIndex0 = Some(value); return self; },
                "FoldableWithIndex1" => { perceus_ptr::PerceusPtr::make_mut(r).FoldableWithIndex1 = Some(value); return self; },
                "Traversable2" => { perceus_ptr::PerceusPtr::make_mut(r).Traversable2 = Some(value); return self; },
                _ => {},
            },
            Value::Record_Functor0_alt(r) => match name {
                "alt" => { perceus_ptr::PerceusPtr::make_mut(r).alt = Some(value); return self; },
                "Functor0" => { perceus_ptr::PerceusPtr::make_mut(r).Functor0 = Some(value); return self; },
                _ => {},
            },
            Value::Record_Functor0_apply(r) => match name {
                "apply" => { perceus_ptr::PerceusPtr::make_mut(r).apply = Some(value); return self; },
                "Functor0" => { perceus_ptr::PerceusPtr::make_mut(r).Functor0 = Some(value); return self; },
                _ => {},
            },
            Value::Record_Functor0_extend(r) => match name {
                "extend" => { perceus_ptr::PerceusPtr::make_mut(r).extend = Some(value); return self; },
                "Functor0" => { perceus_ptr::PerceusPtr::make_mut(r).Functor0 = Some(value); return self; },
                _ => {},
            },
            Value::Record_Functor0_mapWithIndex(r) => match name {
                "mapWithIndex" => { perceus_ptr::PerceusPtr::make_mut(r).mapWithIndex = Some(value); return self; },
                "Functor0" => { perceus_ptr::PerceusPtr::make_mut(r).Functor0 = Some(value); return self; },
                _ => {},
            },
            Value::Record_HeytingAlgebra0(r) => match name {
                "HeytingAlgebra0" => { perceus_ptr::PerceusPtr::make_mut(r).HeytingAlgebra0 = Some(value); return self; },
                _ => {},
            },
            Value::Record_HeytingAlgebraRecord0(r) => match name {
                "HeytingAlgebraRecord0" => { perceus_ptr::PerceusPtr::make_mut(r).HeytingAlgebraRecord0 = Some(value); return self; },
                _ => {},
            },
            Value::Record_Monad0_tailRecM(r) => match name {
                "tailRecM" => { perceus_ptr::PerceusPtr::make_mut(r).tailRecM = Some(value); return self; },
                "Monad0" => { perceus_ptr::PerceusPtr::make_mut(r).Monad0 = Some(value); return self; },
                _ => {},
            },
            Value::Record_Ord0_bottom_top(r) => match name {
                "Ord0" => { perceus_ptr::PerceusPtr::make_mut(r).Ord0 = Some(value); return self; },
                "bottom" => { perceus_ptr::PerceusPtr::make_mut(r).bottom = Some(value); return self; },
                "top" => { perceus_ptr::PerceusPtr::make_mut(r).top = Some(value); return self; },
                _ => {},
            },
            Value::Record_OrdRecord0_bottomRecord_topRecord(r) => match name {
                "topRecord" => { perceus_ptr::PerceusPtr::make_mut(r).topRecord = Some(value); return self; },
                "bottomRecord" => { perceus_ptr::PerceusPtr::make_mut(r).bottomRecord = Some(value); return self; },
                "OrdRecord0" => { perceus_ptr::PerceusPtr::make_mut(r).OrdRecord0 = Some(value); return self; },
                _ => {},
            },
            Value::Record_Ring0(r) => match name {
                "Ring0" => { perceus_ptr::PerceusPtr::make_mut(r).Ring0 = Some(value); return self; },
                _ => {},
            },
            Value::Record_Ring0_recip(r) => match name {
                "recip" => { perceus_ptr::PerceusPtr::make_mut(r).recip = Some(value); return self; },
                "Ring0" => { perceus_ptr::PerceusPtr::make_mut(r).Ring0 = Some(value); return self; },
                _ => {},
            },
            Value::Record_RingRecord0(r) => match name {
                "RingRecord0" => { perceus_ptr::PerceusPtr::make_mut(r).RingRecord0 = Some(value); return self; },
                _ => {},
            },
            Value::Record_Semigroup0_mempty(r) => match name {
                "mempty" => { perceus_ptr::PerceusPtr::make_mut(r).mempty = Some(value); return self; },
                "Semigroup0" => { perceus_ptr::PerceusPtr::make_mut(r).Semigroup0 = Some(value); return self; },
                _ => {},
            },
            Value::Record_SemigroupRecord0_memptyRecord(r) => match name {
                "memptyRecord" => { perceus_ptr::PerceusPtr::make_mut(r).memptyRecord = Some(value); return self; },
                "SemigroupRecord0" => { perceus_ptr::PerceusPtr::make_mut(r).SemigroupRecord0 = Some(value); return self; },
                _ => {},
            },
            Value::Record_Semigroupoid0_identity(r) => match name {
                "identity" => { perceus_ptr::PerceusPtr::make_mut(r).identity = Some(value); return self; },
                "Semigroupoid0" => { perceus_ptr::PerceusPtr::make_mut(r).Semigroupoid0 = Some(value); return self; },
                _ => {},
            },
            Value::Record_Semiring0_sub(r) => match name {
                "sub" => { perceus_ptr::PerceusPtr::make_mut(r).sub = Some(value); return self; },
                "Semiring0" => { perceus_ptr::PerceusPtr::make_mut(r).Semiring0 = Some(value); return self; },
                _ => {},
            },
            Value::Record_SemiringRecord0_subRecord(r) => match name {
                "subRecord" => { perceus_ptr::PerceusPtr::make_mut(r).subRecord = Some(value); return self; },
                "SemiringRecord0" => { perceus_ptr::PerceusPtr::make_mut(r).SemiringRecord0 = Some(value); return self; },
                _ => {},
            },
            Value::Record_Unfoldable10_unfoldr(r) => match name {
                "unfoldr" => { perceus_ptr::PerceusPtr::make_mut(r).unfoldr = Some(value); return self; },
                "Unfoldable10" => { perceus_ptr::PerceusPtr::make_mut(r).Unfoldable10 = Some(value); return self; },
                _ => {},
            },
            Value::Record_a_b(r) => match name {
                "a" => { perceus_ptr::PerceusPtr::make_mut(r).a = Some(value); return self; },
                "b" => { perceus_ptr::PerceusPtr::make_mut(r).b = Some(value); return self; },
                _ => {},
            },
            Value::Record_a_b_c(r) => match name {
                "a" => { perceus_ptr::PerceusPtr::make_mut(r).a = Some(value); return self; },
                "b" => { perceus_ptr::PerceusPtr::make_mut(r).b = Some(value); return self; },
                "c" => { perceus_ptr::PerceusPtr::make_mut(r).c = Some(value); return self; },
                _ => {},
            },
            Value::Record_acc(r) => match name {
                "acc" => { perceus_ptr::PerceusPtr::make_mut(r).acc = Some(value); return self; },
                _ => {},
            },
            Value::Record_acc_init(r) => match name {
                "init" => { perceus_ptr::PerceusPtr::make_mut(r).init = Some(value); return self; },
                "acc" => { perceus_ptr::PerceusPtr::make_mut(r).acc = Some(value); return self; },
                _ => {},
            },
            Value::Record_accum_value(r) => match name {
                "accum" => { perceus_ptr::PerceusPtr::make_mut(r).accum = Some(value); return self; },
                "value" => { perceus_ptr::PerceusPtr::make_mut(r).value = Some(value); return self; },
                _ => {},
            },
            Value::Record_add_mul_one_zero(r) => match name {
                "add" => { perceus_ptr::PerceusPtr::make_mut(r).add = Some(value); return self; },
                "mul" => { perceus_ptr::PerceusPtr::make_mut(r).mul = Some(value); return self; },
                "one" => { perceus_ptr::PerceusPtr::make_mut(r).one = Some(value); return self; },
                "zero" => { perceus_ptr::PerceusPtr::make_mut(r).zero = Some(value); return self; },
                _ => {},
            },
            Value::Record_addRecord_mulRecord_oneRecord_zeroRecord(r) => match name {
                "addRecord" => { perceus_ptr::PerceusPtr::make_mut(r).addRecord = Some(value); return self; },
                "mulRecord" => { perceus_ptr::PerceusPtr::make_mut(r).mulRecord = Some(value); return self; },
                "oneRecord" => { perceus_ptr::PerceusPtr::make_mut(r).oneRecord = Some(value); return self; },
                "zeroRecord" => { perceus_ptr::PerceusPtr::make_mut(r).zeroRecord = Some(value); return self; },
                _ => {},
            },
            Value::Record_after_before(r) => match name {
                "before" => { perceus_ptr::PerceusPtr::make_mut(r).before = Some(value); return self; },
                "after" => { perceus_ptr::PerceusPtr::make_mut(r).after = Some(value); return self; },
                _ => {},
            },
            Value::Record_append(r) => match name {
                "append" => { perceus_ptr::PerceusPtr::make_mut(r).append = Some(value); return self; },
                _ => {},
            },
            Value::Record_appendRecord(r) => match name {
                "appendRecord" => { perceus_ptr::PerceusPtr::make_mut(r).appendRecord = Some(value); return self; },
                _ => {},
            },
            Value::Record_bimap(r) => match name {
                "bimap" => { perceus_ptr::PerceusPtr::make_mut(r).bimap = Some(value); return self; },
                _ => {},
            },
            Value::Record_compose(r) => match name {
                "compose" => { perceus_ptr::PerceusPtr::make_mut(r).compose = Some(value); return self; },
                _ => {},
            },
            Value::Record_conj_disj_ff_implies_not_tt(r) => match name {
                "conj" => { perceus_ptr::PerceusPtr::make_mut(r).conj = Some(value); return self; },
                "disj" => { perceus_ptr::PerceusPtr::make_mut(r).disj = Some(value); return self; },
                "ff" => { perceus_ptr::PerceusPtr::make_mut(r).ff = Some(value); return self; },
                "implies" => { perceus_ptr::PerceusPtr::make_mut(r).implies = Some(value); return self; },
                "not" => { perceus_ptr::PerceusPtr::make_mut(r).not = Some(value); return self; },
                "tt" => { perceus_ptr::PerceusPtr::make_mut(r).tt = Some(value); return self; },
                _ => {},
            },
            Value::Record_conjRecord_disjRecord_ffRecord_impliesRecord_notRecord_ttRecord(r) => match name {
                "conjRecord" => { perceus_ptr::PerceusPtr::make_mut(r).conjRecord = Some(value); return self; },
                "disjRecord" => { perceus_ptr::PerceusPtr::make_mut(r).disjRecord = Some(value); return self; },
                "ffRecord" => { perceus_ptr::PerceusPtr::make_mut(r).ffRecord = Some(value); return self; },
                "impliesRecord" => { perceus_ptr::PerceusPtr::make_mut(r).impliesRecord = Some(value); return self; },
                "notRecord" => { perceus_ptr::PerceusPtr::make_mut(r).notRecord = Some(value); return self; },
                "ttRecord" => { perceus_ptr::PerceusPtr::make_mut(r).ttRecord = Some(value); return self; },
                _ => {},
            },
            Value::Record_defer(r) => match name {
                "defer" => { perceus_ptr::PerceusPtr::make_mut(r).defer = Some(value); return self; },
                _ => {},
            },
            Value::Record_discard(r) => match name {
                "discard" => { perceus_ptr::PerceusPtr::make_mut(r).discard = Some(value); return self; },
                _ => {},
            },
            Value::Record_elem_pos(r) => match name {
                "elem" => { perceus_ptr::PerceusPtr::make_mut(r).elem = Some(value); return self; },
                "pos" => { perceus_ptr::PerceusPtr::make_mut(r).pos = Some(value); return self; },
                _ => {},
            },
            Value::Record_eq(r) => match name {
                "eq" => { perceus_ptr::PerceusPtr::make_mut(r).eq = Some(value); return self; },
                _ => {},
            },
            Value::Record_eq1(r) => match name {
                "eq1" => { perceus_ptr::PerceusPtr::make_mut(r).eq1 = Some(value); return self; },
                _ => {},
            },
            Value::Record_eqRecord(r) => match name {
                "eqRecord" => { perceus_ptr::PerceusPtr::make_mut(r).eqRecord = Some(value); return self; },
                _ => {},
            },
            Value::Record_foldMap_foldl_foldr(r) => match name {
                "foldMap" => { perceus_ptr::PerceusPtr::make_mut(r).foldMap = Some(value); return self; },
                "foldl" => { perceus_ptr::PerceusPtr::make_mut(r).foldl = Some(value); return self; },
                "foldr" => { perceus_ptr::PerceusPtr::make_mut(r).foldr = Some(value); return self; },
                _ => {},
            },
            Value::Record_from_to(r) => match name {
                "to" => { perceus_ptr::PerceusPtr::make_mut(r).to = Some(value); return self; },
                "from" => { perceus_ptr::PerceusPtr::make_mut(r).from = Some(value); return self; },
                _ => {},
            },
            Value::Record_head_tail(r) => match name {
                "head" => { perceus_ptr::PerceusPtr::make_mut(r).head = Some(value); return self; },
                "tail" => { perceus_ptr::PerceusPtr::make_mut(r).tail = Some(value); return self; },
                _ => {},
            },
            Value::Record_imap(r) => match name {
                "imap" => { perceus_ptr::PerceusPtr::make_mut(r).imap = Some(value); return self; },
                _ => {},
            },
            Value::Record_index_value(r) => match name {
                "index" => { perceus_ptr::PerceusPtr::make_mut(r).index = Some(value); return self; },
                "value" => { perceus_ptr::PerceusPtr::make_mut(r).value = Some(value); return self; },
                _ => {},
            },
            Value::Record_init(r) => match name {
                "init" => { perceus_ptr::PerceusPtr::make_mut(r).init = Some(value); return self; },
                _ => {},
            },
            Value::Record_init_last(r) => match name {
                "init" => { perceus_ptr::PerceusPtr::make_mut(r).init = Some(value); return self; },
                "last" => { perceus_ptr::PerceusPtr::make_mut(r).last = Some(value); return self; },
                _ => {},
            },
            Value::Record_init_rest(r) => match name {
                "init" => { perceus_ptr::PerceusPtr::make_mut(r).init = Some(value); return self; },
                "rest" => { perceus_ptr::PerceusPtr::make_mut(r).rest = Some(value); return self; },
                _ => {},
            },
            Value::Record_map(r) => match name {
                "map" => { perceus_ptr::PerceusPtr::make_mut(r).map = Some(value); return self; },
                _ => {},
            },
            Value::Record_no_yes(r) => match name {
                "yes" => { perceus_ptr::PerceusPtr::make_mut(r).yes = Some(value); return self; },
                "no" => { perceus_ptr::PerceusPtr::make_mut(r).no = Some(value); return self; },
                _ => {},
            },
            Value::Record_reflectSymbol(r) => match name {
                "reflectSymbol" => { perceus_ptr::PerceusPtr::make_mut(r).reflectSymbol = Some(value); return self; },
                _ => {},
            },
            Value::Record_show(r) => match name {
                "show" => { perceus_ptr::PerceusPtr::make_mut(r).show = Some(value); return self; },
                _ => {},
            },
            Value::Record_showRecordFields(r) => match name {
                "showRecordFields" => { perceus_ptr::PerceusPtr::make_mut(r).showRecordFields = Some(value); return self; },
                _ => {},
            },
            Value::Record_state_value(r) => match name {
                "state" => { perceus_ptr::PerceusPtr::make_mut(r).state = Some(value); return self; },
                "value" => { perceus_ptr::PerceusPtr::make_mut(r).value = Some(value); return self; },
                _ => {},
            },
            Value::Record_unfoldr1(r) => match name {
                "unfoldr1" => { perceus_ptr::PerceusPtr::make_mut(r).unfoldr1 = Some(value); return self; },
                _ => {},
            },
            Value::Record_a(r) => match name {
                "Alt0" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("Alt0", value); return self; },
                "Alternative1" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("Alternative1", value); return self; },
                "Applicative0" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("Applicative0", value); return self; },
                "Apply0" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("Apply0", value); return self; },
                "Bind1" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("Bind1", value); return self; },
                "Coercible0" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("Coercible0", value); return self; },
                "CommutativeRing0" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("CommutativeRing0", value); return self; },
                "DivisionRing1" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("DivisionRing1", value); return self; },
                "Eq0" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("Eq0", value); return self; },
                "Eq10" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("Eq10", value); return self; },
                "EqRecord0" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("EqRecord0", value); return self; },
                "EuclideanRing0" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("EuclideanRing0", value); return self; },
                "Extend0" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("Extend0", value); return self; },
                "Foldable0" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("Foldable0", value); return self; },
                "Foldable1" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("Foldable1", value); return self; },
                "Foldable10" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("Foldable10", value); return self; },
                "FoldableWithIndex1" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("FoldableWithIndex1", value); return self; },
                "Functor0" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("Functor0", value); return self; },
                "FunctorWithIndex0" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("FunctorWithIndex0", value); return self; },
                "HeytingAlgebra0" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("HeytingAlgebra0", value); return self; },
                "HeytingAlgebraRecord0" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("HeytingAlgebraRecord0", value); return self; },
                "Monad0" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("Monad0", value); return self; },
                "Ord0" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("Ord0", value); return self; },
                "OrdRecord0" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("OrdRecord0", value); return self; },
                "Plus1" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("Plus1", value); return self; },
                "Ring0" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("Ring0", value); return self; },
                "RingRecord0" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("RingRecord0", value); return self; },
                "Semigroup0" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("Semigroup0", value); return self; },
                "SemigroupRecord0" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("SemigroupRecord0", value); return self; },
                "Semigroupoid0" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("Semigroupoid0", value); return self; },
                "Semiring0" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("Semiring0", value); return self; },
                "SemiringRecord0" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("SemiringRecord0", value); return self; },
                "Traversable1" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("Traversable1", value); return self; },
                "Traversable2" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("Traversable2", value); return self; },
                "Unfoldable10" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("Unfoldable10", value); return self; },
                "a" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("a", value); return self; },
                "acc" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("acc", value); return self; },
                "accum" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("accum", value); return self; },
                "add" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("add", value); return self; },
                "addRecord" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("addRecord", value); return self; },
                "after" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("after", value); return self; },
                "alt" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("alt", value); return self; },
                "append" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("append", value); return self; },
                "appendRecord" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("appendRecord", value); return self; },
                "apply" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("apply", value); return self; },
                "b" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("b", value); return self; },
                "before" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("before", value); return self; },
                "bimap" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("bimap", value); return self; },
                "bind" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("bind", value); return self; },
                "bottom" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("bottom", value); return self; },
                "bottomRecord" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("bottomRecord", value); return self; },
                "c" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("c", value); return self; },
                "compare" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("compare", value); return self; },
                "compare1" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("compare1", value); return self; },
                "compareRecord" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("compareRecord", value); return self; },
                "compose" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("compose", value); return self; },
                "conj" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("conj", value); return self; },
                "conjRecord" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("conjRecord", value); return self; },
                "defer" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("defer", value); return self; },
                "degree" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("degree", value); return self; },
                "discard" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("discard", value); return self; },
                "disj" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("disj", value); return self; },
                "disjRecord" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("disjRecord", value); return self; },
                "div" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("div", value); return self; },
                "elem" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("elem", value); return self; },
                "empty" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("empty", value); return self; },
                "eq" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("eq", value); return self; },
                "eq1" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("eq1", value); return self; },
                "eqRecord" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("eqRecord", value); return self; },
                "extend" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("extend", value); return self; },
                "extract" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("extract", value); return self; },
                "ff" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("ff", value); return self; },
                "ffRecord" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("ffRecord", value); return self; },
                "foldMap" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("foldMap", value); return self; },
                "foldMap1" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("foldMap1", value); return self; },
                "foldMapWithIndex" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("foldMapWithIndex", value); return self; },
                "foldl" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("foldl", value); return self; },
                "foldl1" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("foldl1", value); return self; },
                "foldlWithIndex" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("foldlWithIndex", value); return self; },
                "foldr" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("foldr", value); return self; },
                "foldr1" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("foldr1", value); return self; },
                "foldrWithIndex" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("foldrWithIndex", value); return self; },
                "from" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("from", value); return self; },
                "head" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("head", value); return self; },
                "identity" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("identity", value); return self; },
                "imap" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("imap", value); return self; },
                "implies" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("implies", value); return self; },
                "impliesRecord" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("impliesRecord", value); return self; },
                "index" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("index", value); return self; },
                "init" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("init", value); return self; },
                "last" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("last", value); return self; },
                "map" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("map", value); return self; },
                "mapWithIndex" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("mapWithIndex", value); return self; },
                "mempty" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("mempty", value); return self; },
                "memptyRecord" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("memptyRecord", value); return self; },
                "mod" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("mod", value); return self; },
                "mul" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("mul", value); return self; },
                "mulRecord" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("mulRecord", value); return self; },
                "no" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("no", value); return self; },
                "not" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("not", value); return self; },
                "notRecord" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("notRecord", value); return self; },
                "one" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("one", value); return self; },
                "oneRecord" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("oneRecord", value); return self; },
                "pos" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("pos", value); return self; },
                "pure" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("pure", value); return self; },
                "recip" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("recip", value); return self; },
                "reflectSymbol" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("reflectSymbol", value); return self; },
                "rest" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("rest", value); return self; },
                "sequence" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("sequence", value); return self; },
                "sequence1" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("sequence1", value); return self; },
                "show" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("show", value); return self; },
                "showRecordFields" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("showRecordFields", value); return self; },
                "state" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("state", value); return self; },
                "sub" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("sub", value); return self; },
                "subRecord" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("subRecord", value); return self; },
                "tail" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("tail", value); return self; },
                "tailRecM" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("tailRecM", value); return self; },
                "to" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("to", value); return self; },
                "top" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("top", value); return self; },
                "topRecord" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("topRecord", value); return self; },
                "traverse" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("traverse", value); return self; },
                "traverse1" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("traverse1", value); return self; },
                "traverseWithIndex" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("traverseWithIndex", value); return self; },
                "tt" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("tt", value); return self; },
                "ttRecord" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("ttRecord", value); return self; },
                "unfoldr" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("unfoldr", value); return self; },
                "unfoldr1" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("unfoldr1", value); return self; },
                "value" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("value", value); return self; },
                "yes" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("yes", value); return self; },
                "zero" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("zero", value); return self; },
                "zeroRecord" => { perceus_ptr::PerceusPtr::make_mut(r).set_field("zeroRecord", value); return self; },
                _ => {},
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert(name.to_owned(), value); return self; },
            Value::NativeRecord(r) => { let mut fields = r.fields(); fields.insert(name.to_owned(), value); return Value::DynamicRecord(perceus_ptr::PerceusPtr::new(fields)); },
            Value::NativeElement(r, index) => { let mut fields = r.record(*index).expect("Expected record").fields(); fields.insert(name.to_owned(), value); return Value::DynamicRecord(perceus_ptr::PerceusPtr::new(fields)); },
            _ => panic!("Expected record"),
        }
        let mut fields = RecordFields::new();
        match &self {
            Value::Record_Alt0_empty(r) => {
                if let Some(value) = &r.empty { fields.insert("empty".to_owned(), value.clone()); }
                if let Some(value) = &r.Alt0 { fields.insert("Alt0".to_owned(), value.clone()); }
            },
            Value::Record_Alternative1_Monad0(r) => {
                if let Some(value) = &r.Monad0 { fields.insert("Monad0".to_owned(), value.clone()); }
                if let Some(value) = &r.Alternative1 { fields.insert("Alternative1".to_owned(), value.clone()); }
            },
            Value::Record_Applicative0_Bind1(r) => {
                if let Some(value) = &r.Applicative0 { fields.insert("Applicative0".to_owned(), value.clone()); }
                if let Some(value) = &r.Bind1 { fields.insert("Bind1".to_owned(), value.clone()); }
            },
            Value::Record_Applicative0_Plus1(r) => {
                if let Some(value) = &r.Applicative0 { fields.insert("Applicative0".to_owned(), value.clone()); }
                if let Some(value) = &r.Plus1 { fields.insert("Plus1".to_owned(), value.clone()); }
            },
            Value::Record_Apply0_bind(r) => {
                if let Some(value) = &r.bind { fields.insert("bind".to_owned(), value.clone()); }
                if let Some(value) = &r.Apply0 { fields.insert("Apply0".to_owned(), value.clone()); }
            },
            Value::Record_Apply0_pure(r) => {
                if let Some(value) = &r.pure { fields.insert("pure".to_owned(), value.clone()); }
                if let Some(value) = &r.Apply0 { fields.insert("Apply0".to_owned(), value.clone()); }
            },
            Value::Record_Coercible0(r) => {
                if let Some(value) = &r.Coercible0 { fields.insert("Coercible0".to_owned(), value.clone()); }
            },
            Value::Record_CommutativeRing0_degree_div_mod_kw(r) => {
                if let Some(value) = &r.degree { fields.insert("degree".to_owned(), value.clone()); }
                if let Some(value) = &r.div { fields.insert("div".to_owned(), value.clone()); }
                if let Some(value) = &r.mod_kw { fields.insert("mod".to_owned(), value.clone()); }
                if let Some(value) = &r.CommutativeRing0 { fields.insert("CommutativeRing0".to_owned(), value.clone()); }
            },
            Value::Record_DivisionRing1_EuclideanRing0(r) => {
                if let Some(value) = &r.EuclideanRing0 { fields.insert("EuclideanRing0".to_owned(), value.clone()); }
                if let Some(value) = &r.DivisionRing1 { fields.insert("DivisionRing1".to_owned(), value.clone()); }
            },
            Value::Record_Eq0_compare(r) => {
                if let Some(value) = &r.compare { fields.insert("compare".to_owned(), value.clone()); }
                if let Some(value) = &r.Eq0 { fields.insert("Eq0".to_owned(), value.clone()); }
            },
            Value::Record_Eq10_compare1(r) => {
                if let Some(value) = &r.compare1 { fields.insert("compare1".to_owned(), value.clone()); }
                if let Some(value) = &r.Eq10 { fields.insert("Eq10".to_owned(), value.clone()); }
            },
            Value::Record_EqRecord0_compareRecord(r) => {
                if let Some(value) = &r.compareRecord { fields.insert("compareRecord".to_owned(), value.clone()); }
                if let Some(value) = &r.EqRecord0 { fields.insert("EqRecord0".to_owned(), value.clone()); }
            },
            Value::Record_Extend0_extract(r) => {
                if let Some(value) = &r.extract { fields.insert("extract".to_owned(), value.clone()); }
                if let Some(value) = &r.Extend0 { fields.insert("Extend0".to_owned(), value.clone()); }
            },
            Value::Record_Foldable0_foldMap1_foldl1_foldr1(r) => {
                if let Some(value) = &r.Foldable0 { fields.insert("Foldable0".to_owned(), value.clone()); }
                if let Some(value) = &r.foldMap1 { fields.insert("foldMap1".to_owned(), value.clone()); }
                if let Some(value) = &r.foldl1 { fields.insert("foldl1".to_owned(), value.clone()); }
                if let Some(value) = &r.foldr1 { fields.insert("foldr1".to_owned(), value.clone()); }
            },
            Value::Record_Foldable0_foldMapWithIndex_foldlWithIndex_foldrWithIndex(r) => {
                if let Some(value) = &r.foldrWithIndex { fields.insert("foldrWithIndex".to_owned(), value.clone()); }
                if let Some(value) = &r.foldlWithIndex { fields.insert("foldlWithIndex".to_owned(), value.clone()); }
                if let Some(value) = &r.foldMapWithIndex { fields.insert("foldMapWithIndex".to_owned(), value.clone()); }
                if let Some(value) = &r.Foldable0 { fields.insert("Foldable0".to_owned(), value.clone()); }
            },
            Value::Record_Foldable1_Functor0_sequence_traverse(r) => {
                if let Some(value) = &r.traverse { fields.insert("traverse".to_owned(), value.clone()); }
                if let Some(value) = &r.sequence { fields.insert("sequence".to_owned(), value.clone()); }
                if let Some(value) = &r.Functor0 { fields.insert("Functor0".to_owned(), value.clone()); }
                if let Some(value) = &r.Foldable1 { fields.insert("Foldable1".to_owned(), value.clone()); }
            },
            Value::Record_Foldable10_Traversable1_sequence1_traverse1(r) => {
                if let Some(value) = &r.traverse1 { fields.insert("traverse1".to_owned(), value.clone()); }
                if let Some(value) = &r.sequence1 { fields.insert("sequence1".to_owned(), value.clone()); }
                if let Some(value) = &r.Foldable10 { fields.insert("Foldable10".to_owned(), value.clone()); }
                if let Some(value) = &r.Traversable1 { fields.insert("Traversable1".to_owned(), value.clone()); }
            },
            Value::Record_FoldableWithIndex1_FunctorWithIndex0_Traversable2_traverseWithIndex(r) => {
                if let Some(value) = &r.traverseWithIndex { fields.insert("traverseWithIndex".to_owned(), value.clone()); }
                if let Some(value) = &r.FunctorWithIndex0 { fields.insert("FunctorWithIndex0".to_owned(), value.clone()); }
                if let Some(value) = &r.FoldableWithIndex1 { fields.insert("FoldableWithIndex1".to_owned(), value.clone()); }
                if let Some(value) = &r.Traversable2 { fields.insert("Traversable2".to_owned(), value.clone()); }
            },
            Value::Record_Functor0_alt(r) => {
                if let Some(value) = &r.alt { fields.insert("alt".to_owned(), value.clone()); }
                if let Some(value) = &r.Functor0 { fields.insert("Functor0".to_owned(), value.clone()); }
            },
            Value::Record_Functor0_apply(r) => {
                if let Some(value) = &r.apply { fields.insert("apply".to_owned(), value.clone()); }
                if let Some(value) = &r.Functor0 { fields.insert("Functor0".to_owned(), value.clone()); }
            },
            Value::Record_Functor0_extend(r) => {
                if let Some(value) = &r.extend { fields.insert("extend".to_owned(), value.clone()); }
                if let Some(value) = &r.Functor0 { fields.insert("Functor0".to_owned(), value.clone()); }
            },
            Value::Record_Functor0_mapWithIndex(r) => {
                if let Some(value) = &r.mapWithIndex { fields.insert("mapWithIndex".to_owned(), value.clone()); }
                if let Some(value) = &r.Functor0 { fields.insert("Functor0".to_owned(), value.clone()); }
            },
            Value::Record_HeytingAlgebra0(r) => {
                if let Some(value) = &r.HeytingAlgebra0 { fields.insert("HeytingAlgebra0".to_owned(), value.clone()); }
            },
            Value::Record_HeytingAlgebraRecord0(r) => {
                if let Some(value) = &r.HeytingAlgebraRecord0 { fields.insert("HeytingAlgebraRecord0".to_owned(), value.clone()); }
            },
            Value::Record_Monad0_tailRecM(r) => {
                if let Some(value) = &r.tailRecM { fields.insert("tailRecM".to_owned(), value.clone()); }
                if let Some(value) = &r.Monad0 { fields.insert("Monad0".to_owned(), value.clone()); }
            },
            Value::Record_Ord0_bottom_top(r) => {
                if let Some(value) = &r.Ord0 { fields.insert("Ord0".to_owned(), value.clone()); }
                if let Some(value) = &r.bottom { fields.insert("bottom".to_owned(), value.clone()); }
                if let Some(value) = &r.top { fields.insert("top".to_owned(), value.clone()); }
            },
            Value::Record_OrdRecord0_bottomRecord_topRecord(r) => {
                if let Some(value) = &r.topRecord { fields.insert("topRecord".to_owned(), value.clone()); }
                if let Some(value) = &r.bottomRecord { fields.insert("bottomRecord".to_owned(), value.clone()); }
                if let Some(value) = &r.OrdRecord0 { fields.insert("OrdRecord0".to_owned(), value.clone()); }
            },
            Value::Record_Ring0(r) => {
                if let Some(value) = &r.Ring0 { fields.insert("Ring0".to_owned(), value.clone()); }
            },
            Value::Record_Ring0_recip(r) => {
                if let Some(value) = &r.recip { fields.insert("recip".to_owned(), value.clone()); }
                if let Some(value) = &r.Ring0 { fields.insert("Ring0".to_owned(), value.clone()); }
            },
            Value::Record_RingRecord0(r) => {
                if let Some(value) = &r.RingRecord0 { fields.insert("RingRecord0".to_owned(), value.clone()); }
            },
            Value::Record_Semigroup0_mempty(r) => {
                if let Some(value) = &r.mempty { fields.insert("mempty".to_owned(), value.clone()); }
                if let Some(value) = &r.Semigroup0 { fields.insert("Semigroup0".to_owned(), value.clone()); }
            },
            Value::Record_SemigroupRecord0_memptyRecord(r) => {
                if let Some(value) = &r.memptyRecord { fields.insert("memptyRecord".to_owned(), value.clone()); }
                if let Some(value) = &r.SemigroupRecord0 { fields.insert("SemigroupRecord0".to_owned(), value.clone()); }
            },
            Value::Record_Semigroupoid0_identity(r) => {
                if let Some(value) = &r.identity { fields.insert("identity".to_owned(), value.clone()); }
                if let Some(value) = &r.Semigroupoid0 { fields.insert("Semigroupoid0".to_owned(), value.clone()); }
            },
            Value::Record_Semiring0_sub(r) => {
                if let Some(value) = &r.sub { fields.insert("sub".to_owned(), value.clone()); }
                if let Some(value) = &r.Semiring0 { fields.insert("Semiring0".to_owned(), value.clone()); }
            },
            Value::Record_SemiringRecord0_subRecord(r) => {
                if let Some(value) = &r.subRecord { fields.insert("subRecord".to_owned(), value.clone()); }
                if let Some(value) = &r.SemiringRecord0 { fields.insert("SemiringRecord0".to_owned(), value.clone()); }
            },
            Value::Record_Unfoldable10_unfoldr(r) => {
                if let Some(value) = &r.unfoldr { fields.insert("unfoldr".to_owned(), value.clone()); }
                if let Some(value) = &r.Unfoldable10 { fields.insert("Unfoldable10".to_owned(), value.clone()); }
            },
            Value::Record_a_b(r) => {
                if let Some(value) = &r.a { fields.insert("a".to_owned(), value.clone()); }
                if let Some(value) = &r.b { fields.insert("b".to_owned(), value.clone()); }
            },
            Value::Record_a_b_c(r) => {
                if let Some(value) = &r.a { fields.insert("a".to_owned(), value.clone()); }
                if let Some(value) = &r.b { fields.insert("b".to_owned(), value.clone()); }
                if let Some(value) = &r.c { fields.insert("c".to_owned(), value.clone()); }
            },
            Value::Record_acc(r) => {
                if let Some(value) = &r.acc { fields.insert("acc".to_owned(), value.clone()); }
            },
            Value::Record_acc_init(r) => {
                if let Some(value) = &r.init { fields.insert("init".to_owned(), value.clone()); }
                if let Some(value) = &r.acc { fields.insert("acc".to_owned(), value.clone()); }
            },
            Value::Record_accum_value(r) => {
                if let Some(value) = &r.accum { fields.insert("accum".to_owned(), value.clone()); }
                if let Some(value) = &r.value { fields.insert("value".to_owned(), value.clone()); }
            },
            Value::Record_add_mul_one_zero(r) => {
                if let Some(value) = &r.add { fields.insert("add".to_owned(), value.clone()); }
                if let Some(value) = &r.mul { fields.insert("mul".to_owned(), value.clone()); }
                if let Some(value) = &r.one { fields.insert("one".to_owned(), value.clone()); }
                if let Some(value) = &r.zero { fields.insert("zero".to_owned(), value.clone()); }
            },
            Value::Record_addRecord_mulRecord_oneRecord_zeroRecord(r) => {
                if let Some(value) = &r.addRecord { fields.insert("addRecord".to_owned(), value.clone()); }
                if let Some(value) = &r.mulRecord { fields.insert("mulRecord".to_owned(), value.clone()); }
                if let Some(value) = &r.oneRecord { fields.insert("oneRecord".to_owned(), value.clone()); }
                if let Some(value) = &r.zeroRecord { fields.insert("zeroRecord".to_owned(), value.clone()); }
            },
            Value::Record_after_before(r) => {
                if let Some(value) = &r.before { fields.insert("before".to_owned(), value.clone()); }
                if let Some(value) = &r.after { fields.insert("after".to_owned(), value.clone()); }
            },
            Value::Record_append(r) => {
                if let Some(value) = &r.append { fields.insert("append".to_owned(), value.clone()); }
            },
            Value::Record_appendRecord(r) => {
                if let Some(value) = &r.appendRecord { fields.insert("appendRecord".to_owned(), value.clone()); }
            },
            Value::Record_bimap(r) => {
                if let Some(value) = &r.bimap { fields.insert("bimap".to_owned(), value.clone()); }
            },
            Value::Record_compose(r) => {
                if let Some(value) = &r.compose { fields.insert("compose".to_owned(), value.clone()); }
            },
            Value::Record_conj_disj_ff_implies_not_tt(r) => {
                if let Some(value) = &r.conj { fields.insert("conj".to_owned(), value.clone()); }
                if let Some(value) = &r.disj { fields.insert("disj".to_owned(), value.clone()); }
                if let Some(value) = &r.ff { fields.insert("ff".to_owned(), value.clone()); }
                if let Some(value) = &r.implies { fields.insert("implies".to_owned(), value.clone()); }
                if let Some(value) = &r.not { fields.insert("not".to_owned(), value.clone()); }
                if let Some(value) = &r.tt { fields.insert("tt".to_owned(), value.clone()); }
            },
            Value::Record_conjRecord_disjRecord_ffRecord_impliesRecord_notRecord_ttRecord(r) => {
                if let Some(value) = &r.conjRecord { fields.insert("conjRecord".to_owned(), value.clone()); }
                if let Some(value) = &r.disjRecord { fields.insert("disjRecord".to_owned(), value.clone()); }
                if let Some(value) = &r.ffRecord { fields.insert("ffRecord".to_owned(), value.clone()); }
                if let Some(value) = &r.impliesRecord { fields.insert("impliesRecord".to_owned(), value.clone()); }
                if let Some(value) = &r.notRecord { fields.insert("notRecord".to_owned(), value.clone()); }
                if let Some(value) = &r.ttRecord { fields.insert("ttRecord".to_owned(), value.clone()); }
            },
            Value::Record_defer(r) => {
                if let Some(value) = &r.defer { fields.insert("defer".to_owned(), value.clone()); }
            },
            Value::Record_discard(r) => {
                if let Some(value) = &r.discard { fields.insert("discard".to_owned(), value.clone()); }
            },
            Value::Record_elem_pos(r) => {
                if let Some(value) = &r.elem { fields.insert("elem".to_owned(), value.clone()); }
                if let Some(value) = &r.pos { fields.insert("pos".to_owned(), value.clone()); }
            },
            Value::Record_eq(r) => {
                if let Some(value) = &r.eq { fields.insert("eq".to_owned(), value.clone()); }
            },
            Value::Record_eq1(r) => {
                if let Some(value) = &r.eq1 { fields.insert("eq1".to_owned(), value.clone()); }
            },
            Value::Record_eqRecord(r) => {
                if let Some(value) = &r.eqRecord { fields.insert("eqRecord".to_owned(), value.clone()); }
            },
            Value::Record_foldMap_foldl_foldr(r) => {
                if let Some(value) = &r.foldMap { fields.insert("foldMap".to_owned(), value.clone()); }
                if let Some(value) = &r.foldl { fields.insert("foldl".to_owned(), value.clone()); }
                if let Some(value) = &r.foldr { fields.insert("foldr".to_owned(), value.clone()); }
            },
            Value::Record_from_to(r) => {
                if let Some(value) = &r.to { fields.insert("to".to_owned(), value.clone()); }
                if let Some(value) = &r.from { fields.insert("from".to_owned(), value.clone()); }
            },
            Value::Record_head_tail(r) => {
                if let Some(value) = &r.head { fields.insert("head".to_owned(), value.clone()); }
                if let Some(value) = &r.tail { fields.insert("tail".to_owned(), value.clone()); }
            },
            Value::Record_imap(r) => {
                if let Some(value) = &r.imap { fields.insert("imap".to_owned(), value.clone()); }
            },
            Value::Record_index_value(r) => {
                if let Some(value) = &r.index { fields.insert("index".to_owned(), value.clone()); }
                if let Some(value) = &r.value { fields.insert("value".to_owned(), value.clone()); }
            },
            Value::Record_init(r) => {
                if let Some(value) = &r.init { fields.insert("init".to_owned(), value.clone()); }
            },
            Value::Record_init_last(r) => {
                if let Some(value) = &r.init { fields.insert("init".to_owned(), value.clone()); }
                if let Some(value) = &r.last { fields.insert("last".to_owned(), value.clone()); }
            },
            Value::Record_init_rest(r) => {
                if let Some(value) = &r.init { fields.insert("init".to_owned(), value.clone()); }
                if let Some(value) = &r.rest { fields.insert("rest".to_owned(), value.clone()); }
            },
            Value::Record_map(r) => {
                if let Some(value) = &r.map { fields.insert("map".to_owned(), value.clone()); }
            },
            Value::Record_no_yes(r) => {
                if let Some(value) = &r.yes { fields.insert("yes".to_owned(), value.clone()); }
                if let Some(value) = &r.no { fields.insert("no".to_owned(), value.clone()); }
            },
            Value::Record_reflectSymbol(r) => {
                if let Some(value) = &r.reflectSymbol { fields.insert("reflectSymbol".to_owned(), value.clone()); }
            },
            Value::Record_show(r) => {
                if let Some(value) = &r.show { fields.insert("show".to_owned(), value.clone()); }
            },
            Value::Record_showRecordFields(r) => {
                if let Some(value) = &r.showRecordFields { fields.insert("showRecordFields".to_owned(), value.clone()); }
            },
            Value::Record_state_value(r) => {
                if let Some(value) = &r.state { fields.insert("state".to_owned(), value.clone()); }
                if let Some(value) = &r.value { fields.insert("value".to_owned(), value.clone()); }
            },
            Value::Record_unfoldr1(r) => {
                if let Some(value) = &r.unfoldr1 { fields.insert("unfoldr1".to_owned(), value.clone()); }
            },
            Value::Record_a(r) => { for (key, value) in &r.fields { fields.insert(key.clone(), value.clone()); } },
            _ => unreachable!(),
        }
        fields.insert(name.to_owned(), value);
        Value::DynamicRecord(perceus_ptr::PerceusPtr::new(fields))
    }
    pub fn __purust_record_fields(&self) -> Option<RecordFields> {
        let mut fields = RecordFields::new();
        match self.resolve() {
            Value::Record_Alt0_empty(r) => {
                if let Some(value) = &r.empty { fields.insert("empty".to_owned(), value.clone()); }
                if let Some(value) = &r.Alt0 { fields.insert("Alt0".to_owned(), value.clone()); }
            },
            Value::Record_Alternative1_Monad0(r) => {
                if let Some(value) = &r.Monad0 { fields.insert("Monad0".to_owned(), value.clone()); }
                if let Some(value) = &r.Alternative1 { fields.insert("Alternative1".to_owned(), value.clone()); }
            },
            Value::Record_Applicative0_Bind1(r) => {
                if let Some(value) = &r.Applicative0 { fields.insert("Applicative0".to_owned(), value.clone()); }
                if let Some(value) = &r.Bind1 { fields.insert("Bind1".to_owned(), value.clone()); }
            },
            Value::Record_Applicative0_Plus1(r) => {
                if let Some(value) = &r.Applicative0 { fields.insert("Applicative0".to_owned(), value.clone()); }
                if let Some(value) = &r.Plus1 { fields.insert("Plus1".to_owned(), value.clone()); }
            },
            Value::Record_Apply0_bind(r) => {
                if let Some(value) = &r.bind { fields.insert("bind".to_owned(), value.clone()); }
                if let Some(value) = &r.Apply0 { fields.insert("Apply0".to_owned(), value.clone()); }
            },
            Value::Record_Apply0_pure(r) => {
                if let Some(value) = &r.pure { fields.insert("pure".to_owned(), value.clone()); }
                if let Some(value) = &r.Apply0 { fields.insert("Apply0".to_owned(), value.clone()); }
            },
            Value::Record_Coercible0(r) => {
                if let Some(value) = &r.Coercible0 { fields.insert("Coercible0".to_owned(), value.clone()); }
            },
            Value::Record_CommutativeRing0_degree_div_mod_kw(r) => {
                if let Some(value) = &r.degree { fields.insert("degree".to_owned(), value.clone()); }
                if let Some(value) = &r.div { fields.insert("div".to_owned(), value.clone()); }
                if let Some(value) = &r.mod_kw { fields.insert("mod".to_owned(), value.clone()); }
                if let Some(value) = &r.CommutativeRing0 { fields.insert("CommutativeRing0".to_owned(), value.clone()); }
            },
            Value::Record_DivisionRing1_EuclideanRing0(r) => {
                if let Some(value) = &r.EuclideanRing0 { fields.insert("EuclideanRing0".to_owned(), value.clone()); }
                if let Some(value) = &r.DivisionRing1 { fields.insert("DivisionRing1".to_owned(), value.clone()); }
            },
            Value::Record_Eq0_compare(r) => {
                if let Some(value) = &r.compare { fields.insert("compare".to_owned(), value.clone()); }
                if let Some(value) = &r.Eq0 { fields.insert("Eq0".to_owned(), value.clone()); }
            },
            Value::Record_Eq10_compare1(r) => {
                if let Some(value) = &r.compare1 { fields.insert("compare1".to_owned(), value.clone()); }
                if let Some(value) = &r.Eq10 { fields.insert("Eq10".to_owned(), value.clone()); }
            },
            Value::Record_EqRecord0_compareRecord(r) => {
                if let Some(value) = &r.compareRecord { fields.insert("compareRecord".to_owned(), value.clone()); }
                if let Some(value) = &r.EqRecord0 { fields.insert("EqRecord0".to_owned(), value.clone()); }
            },
            Value::Record_Extend0_extract(r) => {
                if let Some(value) = &r.extract { fields.insert("extract".to_owned(), value.clone()); }
                if let Some(value) = &r.Extend0 { fields.insert("Extend0".to_owned(), value.clone()); }
            },
            Value::Record_Foldable0_foldMap1_foldl1_foldr1(r) => {
                if let Some(value) = &r.Foldable0 { fields.insert("Foldable0".to_owned(), value.clone()); }
                if let Some(value) = &r.foldMap1 { fields.insert("foldMap1".to_owned(), value.clone()); }
                if let Some(value) = &r.foldl1 { fields.insert("foldl1".to_owned(), value.clone()); }
                if let Some(value) = &r.foldr1 { fields.insert("foldr1".to_owned(), value.clone()); }
            },
            Value::Record_Foldable0_foldMapWithIndex_foldlWithIndex_foldrWithIndex(r) => {
                if let Some(value) = &r.foldrWithIndex { fields.insert("foldrWithIndex".to_owned(), value.clone()); }
                if let Some(value) = &r.foldlWithIndex { fields.insert("foldlWithIndex".to_owned(), value.clone()); }
                if let Some(value) = &r.foldMapWithIndex { fields.insert("foldMapWithIndex".to_owned(), value.clone()); }
                if let Some(value) = &r.Foldable0 { fields.insert("Foldable0".to_owned(), value.clone()); }
            },
            Value::Record_Foldable1_Functor0_sequence_traverse(r) => {
                if let Some(value) = &r.traverse { fields.insert("traverse".to_owned(), value.clone()); }
                if let Some(value) = &r.sequence { fields.insert("sequence".to_owned(), value.clone()); }
                if let Some(value) = &r.Functor0 { fields.insert("Functor0".to_owned(), value.clone()); }
                if let Some(value) = &r.Foldable1 { fields.insert("Foldable1".to_owned(), value.clone()); }
            },
            Value::Record_Foldable10_Traversable1_sequence1_traverse1(r) => {
                if let Some(value) = &r.traverse1 { fields.insert("traverse1".to_owned(), value.clone()); }
                if let Some(value) = &r.sequence1 { fields.insert("sequence1".to_owned(), value.clone()); }
                if let Some(value) = &r.Foldable10 { fields.insert("Foldable10".to_owned(), value.clone()); }
                if let Some(value) = &r.Traversable1 { fields.insert("Traversable1".to_owned(), value.clone()); }
            },
            Value::Record_FoldableWithIndex1_FunctorWithIndex0_Traversable2_traverseWithIndex(r) => {
                if let Some(value) = &r.traverseWithIndex { fields.insert("traverseWithIndex".to_owned(), value.clone()); }
                if let Some(value) = &r.FunctorWithIndex0 { fields.insert("FunctorWithIndex0".to_owned(), value.clone()); }
                if let Some(value) = &r.FoldableWithIndex1 { fields.insert("FoldableWithIndex1".to_owned(), value.clone()); }
                if let Some(value) = &r.Traversable2 { fields.insert("Traversable2".to_owned(), value.clone()); }
            },
            Value::Record_Functor0_alt(r) => {
                if let Some(value) = &r.alt { fields.insert("alt".to_owned(), value.clone()); }
                if let Some(value) = &r.Functor0 { fields.insert("Functor0".to_owned(), value.clone()); }
            },
            Value::Record_Functor0_apply(r) => {
                if let Some(value) = &r.apply { fields.insert("apply".to_owned(), value.clone()); }
                if let Some(value) = &r.Functor0 { fields.insert("Functor0".to_owned(), value.clone()); }
            },
            Value::Record_Functor0_extend(r) => {
                if let Some(value) = &r.extend { fields.insert("extend".to_owned(), value.clone()); }
                if let Some(value) = &r.Functor0 { fields.insert("Functor0".to_owned(), value.clone()); }
            },
            Value::Record_Functor0_mapWithIndex(r) => {
                if let Some(value) = &r.mapWithIndex { fields.insert("mapWithIndex".to_owned(), value.clone()); }
                if let Some(value) = &r.Functor0 { fields.insert("Functor0".to_owned(), value.clone()); }
            },
            Value::Record_HeytingAlgebra0(r) => {
                if let Some(value) = &r.HeytingAlgebra0 { fields.insert("HeytingAlgebra0".to_owned(), value.clone()); }
            },
            Value::Record_HeytingAlgebraRecord0(r) => {
                if let Some(value) = &r.HeytingAlgebraRecord0 { fields.insert("HeytingAlgebraRecord0".to_owned(), value.clone()); }
            },
            Value::Record_Monad0_tailRecM(r) => {
                if let Some(value) = &r.tailRecM { fields.insert("tailRecM".to_owned(), value.clone()); }
                if let Some(value) = &r.Monad0 { fields.insert("Monad0".to_owned(), value.clone()); }
            },
            Value::Record_Ord0_bottom_top(r) => {
                if let Some(value) = &r.Ord0 { fields.insert("Ord0".to_owned(), value.clone()); }
                if let Some(value) = &r.bottom { fields.insert("bottom".to_owned(), value.clone()); }
                if let Some(value) = &r.top { fields.insert("top".to_owned(), value.clone()); }
            },
            Value::Record_OrdRecord0_bottomRecord_topRecord(r) => {
                if let Some(value) = &r.topRecord { fields.insert("topRecord".to_owned(), value.clone()); }
                if let Some(value) = &r.bottomRecord { fields.insert("bottomRecord".to_owned(), value.clone()); }
                if let Some(value) = &r.OrdRecord0 { fields.insert("OrdRecord0".to_owned(), value.clone()); }
            },
            Value::Record_Ring0(r) => {
                if let Some(value) = &r.Ring0 { fields.insert("Ring0".to_owned(), value.clone()); }
            },
            Value::Record_Ring0_recip(r) => {
                if let Some(value) = &r.recip { fields.insert("recip".to_owned(), value.clone()); }
                if let Some(value) = &r.Ring0 { fields.insert("Ring0".to_owned(), value.clone()); }
            },
            Value::Record_RingRecord0(r) => {
                if let Some(value) = &r.RingRecord0 { fields.insert("RingRecord0".to_owned(), value.clone()); }
            },
            Value::Record_Semigroup0_mempty(r) => {
                if let Some(value) = &r.mempty { fields.insert("mempty".to_owned(), value.clone()); }
                if let Some(value) = &r.Semigroup0 { fields.insert("Semigroup0".to_owned(), value.clone()); }
            },
            Value::Record_SemigroupRecord0_memptyRecord(r) => {
                if let Some(value) = &r.memptyRecord { fields.insert("memptyRecord".to_owned(), value.clone()); }
                if let Some(value) = &r.SemigroupRecord0 { fields.insert("SemigroupRecord0".to_owned(), value.clone()); }
            },
            Value::Record_Semigroupoid0_identity(r) => {
                if let Some(value) = &r.identity { fields.insert("identity".to_owned(), value.clone()); }
                if let Some(value) = &r.Semigroupoid0 { fields.insert("Semigroupoid0".to_owned(), value.clone()); }
            },
            Value::Record_Semiring0_sub(r) => {
                if let Some(value) = &r.sub { fields.insert("sub".to_owned(), value.clone()); }
                if let Some(value) = &r.Semiring0 { fields.insert("Semiring0".to_owned(), value.clone()); }
            },
            Value::Record_SemiringRecord0_subRecord(r) => {
                if let Some(value) = &r.subRecord { fields.insert("subRecord".to_owned(), value.clone()); }
                if let Some(value) = &r.SemiringRecord0 { fields.insert("SemiringRecord0".to_owned(), value.clone()); }
            },
            Value::Record_Unfoldable10_unfoldr(r) => {
                if let Some(value) = &r.unfoldr { fields.insert("unfoldr".to_owned(), value.clone()); }
                if let Some(value) = &r.Unfoldable10 { fields.insert("Unfoldable10".to_owned(), value.clone()); }
            },
            Value::Record_a_b(r) => {
                if let Some(value) = &r.a { fields.insert("a".to_owned(), value.clone()); }
                if let Some(value) = &r.b { fields.insert("b".to_owned(), value.clone()); }
            },
            Value::Record_a_b_c(r) => {
                if let Some(value) = &r.a { fields.insert("a".to_owned(), value.clone()); }
                if let Some(value) = &r.b { fields.insert("b".to_owned(), value.clone()); }
                if let Some(value) = &r.c { fields.insert("c".to_owned(), value.clone()); }
            },
            Value::Record_acc(r) => {
                if let Some(value) = &r.acc { fields.insert("acc".to_owned(), value.clone()); }
            },
            Value::Record_acc_init(r) => {
                if let Some(value) = &r.init { fields.insert("init".to_owned(), value.clone()); }
                if let Some(value) = &r.acc { fields.insert("acc".to_owned(), value.clone()); }
            },
            Value::Record_accum_value(r) => {
                if let Some(value) = &r.accum { fields.insert("accum".to_owned(), value.clone()); }
                if let Some(value) = &r.value { fields.insert("value".to_owned(), value.clone()); }
            },
            Value::Record_add_mul_one_zero(r) => {
                if let Some(value) = &r.add { fields.insert("add".to_owned(), value.clone()); }
                if let Some(value) = &r.mul { fields.insert("mul".to_owned(), value.clone()); }
                if let Some(value) = &r.one { fields.insert("one".to_owned(), value.clone()); }
                if let Some(value) = &r.zero { fields.insert("zero".to_owned(), value.clone()); }
            },
            Value::Record_addRecord_mulRecord_oneRecord_zeroRecord(r) => {
                if let Some(value) = &r.addRecord { fields.insert("addRecord".to_owned(), value.clone()); }
                if let Some(value) = &r.mulRecord { fields.insert("mulRecord".to_owned(), value.clone()); }
                if let Some(value) = &r.oneRecord { fields.insert("oneRecord".to_owned(), value.clone()); }
                if let Some(value) = &r.zeroRecord { fields.insert("zeroRecord".to_owned(), value.clone()); }
            },
            Value::Record_after_before(r) => {
                if let Some(value) = &r.before { fields.insert("before".to_owned(), value.clone()); }
                if let Some(value) = &r.after { fields.insert("after".to_owned(), value.clone()); }
            },
            Value::Record_append(r) => {
                if let Some(value) = &r.append { fields.insert("append".to_owned(), value.clone()); }
            },
            Value::Record_appendRecord(r) => {
                if let Some(value) = &r.appendRecord { fields.insert("appendRecord".to_owned(), value.clone()); }
            },
            Value::Record_bimap(r) => {
                if let Some(value) = &r.bimap { fields.insert("bimap".to_owned(), value.clone()); }
            },
            Value::Record_compose(r) => {
                if let Some(value) = &r.compose { fields.insert("compose".to_owned(), value.clone()); }
            },
            Value::Record_conj_disj_ff_implies_not_tt(r) => {
                if let Some(value) = &r.conj { fields.insert("conj".to_owned(), value.clone()); }
                if let Some(value) = &r.disj { fields.insert("disj".to_owned(), value.clone()); }
                if let Some(value) = &r.ff { fields.insert("ff".to_owned(), value.clone()); }
                if let Some(value) = &r.implies { fields.insert("implies".to_owned(), value.clone()); }
                if let Some(value) = &r.not { fields.insert("not".to_owned(), value.clone()); }
                if let Some(value) = &r.tt { fields.insert("tt".to_owned(), value.clone()); }
            },
            Value::Record_conjRecord_disjRecord_ffRecord_impliesRecord_notRecord_ttRecord(r) => {
                if let Some(value) = &r.conjRecord { fields.insert("conjRecord".to_owned(), value.clone()); }
                if let Some(value) = &r.disjRecord { fields.insert("disjRecord".to_owned(), value.clone()); }
                if let Some(value) = &r.ffRecord { fields.insert("ffRecord".to_owned(), value.clone()); }
                if let Some(value) = &r.impliesRecord { fields.insert("impliesRecord".to_owned(), value.clone()); }
                if let Some(value) = &r.notRecord { fields.insert("notRecord".to_owned(), value.clone()); }
                if let Some(value) = &r.ttRecord { fields.insert("ttRecord".to_owned(), value.clone()); }
            },
            Value::Record_defer(r) => {
                if let Some(value) = &r.defer { fields.insert("defer".to_owned(), value.clone()); }
            },
            Value::Record_discard(r) => {
                if let Some(value) = &r.discard { fields.insert("discard".to_owned(), value.clone()); }
            },
            Value::Record_elem_pos(r) => {
                if let Some(value) = &r.elem { fields.insert("elem".to_owned(), value.clone()); }
                if let Some(value) = &r.pos { fields.insert("pos".to_owned(), value.clone()); }
            },
            Value::Record_eq(r) => {
                if let Some(value) = &r.eq { fields.insert("eq".to_owned(), value.clone()); }
            },
            Value::Record_eq1(r) => {
                if let Some(value) = &r.eq1 { fields.insert("eq1".to_owned(), value.clone()); }
            },
            Value::Record_eqRecord(r) => {
                if let Some(value) = &r.eqRecord { fields.insert("eqRecord".to_owned(), value.clone()); }
            },
            Value::Record_foldMap_foldl_foldr(r) => {
                if let Some(value) = &r.foldMap { fields.insert("foldMap".to_owned(), value.clone()); }
                if let Some(value) = &r.foldl { fields.insert("foldl".to_owned(), value.clone()); }
                if let Some(value) = &r.foldr { fields.insert("foldr".to_owned(), value.clone()); }
            },
            Value::Record_from_to(r) => {
                if let Some(value) = &r.to { fields.insert("to".to_owned(), value.clone()); }
                if let Some(value) = &r.from { fields.insert("from".to_owned(), value.clone()); }
            },
            Value::Record_head_tail(r) => {
                if let Some(value) = &r.head { fields.insert("head".to_owned(), value.clone()); }
                if let Some(value) = &r.tail { fields.insert("tail".to_owned(), value.clone()); }
            },
            Value::Record_imap(r) => {
                if let Some(value) = &r.imap { fields.insert("imap".to_owned(), value.clone()); }
            },
            Value::Record_index_value(r) => {
                if let Some(value) = &r.index { fields.insert("index".to_owned(), value.clone()); }
                if let Some(value) = &r.value { fields.insert("value".to_owned(), value.clone()); }
            },
            Value::Record_init(r) => {
                if let Some(value) = &r.init { fields.insert("init".to_owned(), value.clone()); }
            },
            Value::Record_init_last(r) => {
                if let Some(value) = &r.init { fields.insert("init".to_owned(), value.clone()); }
                if let Some(value) = &r.last { fields.insert("last".to_owned(), value.clone()); }
            },
            Value::Record_init_rest(r) => {
                if let Some(value) = &r.init { fields.insert("init".to_owned(), value.clone()); }
                if let Some(value) = &r.rest { fields.insert("rest".to_owned(), value.clone()); }
            },
            Value::Record_map(r) => {
                if let Some(value) = &r.map { fields.insert("map".to_owned(), value.clone()); }
            },
            Value::Record_no_yes(r) => {
                if let Some(value) = &r.yes { fields.insert("yes".to_owned(), value.clone()); }
                if let Some(value) = &r.no { fields.insert("no".to_owned(), value.clone()); }
            },
            Value::Record_reflectSymbol(r) => {
                if let Some(value) = &r.reflectSymbol { fields.insert("reflectSymbol".to_owned(), value.clone()); }
            },
            Value::Record_show(r) => {
                if let Some(value) = &r.show { fields.insert("show".to_owned(), value.clone()); }
            },
            Value::Record_showRecordFields(r) => {
                if let Some(value) = &r.showRecordFields { fields.insert("showRecordFields".to_owned(), value.clone()); }
            },
            Value::Record_state_value(r) => {
                if let Some(value) = &r.state { fields.insert("state".to_owned(), value.clone()); }
                if let Some(value) = &r.value { fields.insert("value".to_owned(), value.clone()); }
            },
            Value::Record_unfoldr1(r) => {
                if let Some(value) = &r.unfoldr1 { fields.insert("unfoldr1".to_owned(), value.clone()); }
            },
            Value::Record_a(r) => { for (key, value) in &r.fields { fields.insert(key.clone(), value.clone()); } },
            Value::DynamicRecord(r) => return Some((**r).clone()),
            Value::NativeRecord(r) => return Some(r.fields()),
            Value::NativeElement(r, index) => return r.record(*index).map(|record| record.fields()),
            _ => return None,
        }
        Some(fields)
    }
    pub fn __purust_borrow_Alt0(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Alt0_empty(r) => r.Alt0.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("Alt0").unwrap(),
            Value::DynamicRecord(r) => r.get("Alt0").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("Alt0").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "Alt0").expect("Missing record field"),
            _ => panic!("Expected record with field Alt0"),
        })
    }
    pub fn __purust_borrow_Alternative1(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Alternative1_Monad0(r) => r.Alternative1.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("Alternative1").unwrap(),
            Value::DynamicRecord(r) => r.get("Alternative1").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("Alternative1").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "Alternative1").expect("Missing record field"),
            _ => panic!("Expected record with field Alternative1"),
        })
    }
    pub fn __purust_borrow_Applicative0(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Applicative0_Bind1(r) => r.Applicative0.as_ref().unwrap(),
            Value::Record_Applicative0_Plus1(r) => r.Applicative0.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("Applicative0").unwrap(),
            Value::DynamicRecord(r) => r.get("Applicative0").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("Applicative0").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "Applicative0").expect("Missing record field"),
            _ => panic!("Expected record with field Applicative0"),
        })
    }
    pub fn __purust_borrow_Apply0(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Apply0_bind(r) => r.Apply0.as_ref().unwrap(),
            Value::Record_Apply0_pure(r) => r.Apply0.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("Apply0").unwrap(),
            Value::DynamicRecord(r) => r.get("Apply0").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("Apply0").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "Apply0").expect("Missing record field"),
            _ => panic!("Expected record with field Apply0"),
        })
    }
    pub fn __purust_borrow_Bind1(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Applicative0_Bind1(r) => r.Bind1.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("Bind1").unwrap(),
            Value::DynamicRecord(r) => r.get("Bind1").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("Bind1").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "Bind1").expect("Missing record field"),
            _ => panic!("Expected record with field Bind1"),
        })
    }
    pub fn __purust_borrow_Coercible0(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Coercible0(r) => r.Coercible0.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("Coercible0").unwrap(),
            Value::DynamicRecord(r) => r.get("Coercible0").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("Coercible0").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "Coercible0").expect("Missing record field"),
            _ => panic!("Expected record with field Coercible0"),
        })
    }
    pub fn __purust_borrow_CommutativeRing0(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_CommutativeRing0_degree_div_mod_kw(r) => r.CommutativeRing0.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("CommutativeRing0").unwrap(),
            Value::DynamicRecord(r) => r.get("CommutativeRing0").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("CommutativeRing0").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "CommutativeRing0").expect("Missing record field"),
            _ => panic!("Expected record with field CommutativeRing0"),
        })
    }
    pub fn __purust_borrow_DivisionRing1(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_DivisionRing1_EuclideanRing0(r) => r.DivisionRing1.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("DivisionRing1").unwrap(),
            Value::DynamicRecord(r) => r.get("DivisionRing1").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("DivisionRing1").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "DivisionRing1").expect("Missing record field"),
            _ => panic!("Expected record with field DivisionRing1"),
        })
    }
    pub fn __purust_borrow_Eq0(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Eq0_compare(r) => r.Eq0.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("Eq0").unwrap(),
            Value::DynamicRecord(r) => r.get("Eq0").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("Eq0").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "Eq0").expect("Missing record field"),
            _ => panic!("Expected record with field Eq0"),
        })
    }
    pub fn __purust_borrow_Eq10(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Eq10_compare1(r) => r.Eq10.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("Eq10").unwrap(),
            Value::DynamicRecord(r) => r.get("Eq10").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("Eq10").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "Eq10").expect("Missing record field"),
            _ => panic!("Expected record with field Eq10"),
        })
    }
    pub fn __purust_borrow_EqRecord0(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_EqRecord0_compareRecord(r) => r.EqRecord0.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("EqRecord0").unwrap(),
            Value::DynamicRecord(r) => r.get("EqRecord0").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("EqRecord0").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "EqRecord0").expect("Missing record field"),
            _ => panic!("Expected record with field EqRecord0"),
        })
    }
    pub fn __purust_borrow_EuclideanRing0(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_DivisionRing1_EuclideanRing0(r) => r.EuclideanRing0.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("EuclideanRing0").unwrap(),
            Value::DynamicRecord(r) => r.get("EuclideanRing0").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("EuclideanRing0").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "EuclideanRing0").expect("Missing record field"),
            _ => panic!("Expected record with field EuclideanRing0"),
        })
    }
    pub fn __purust_borrow_Extend0(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Extend0_extract(r) => r.Extend0.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("Extend0").unwrap(),
            Value::DynamicRecord(r) => r.get("Extend0").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("Extend0").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "Extend0").expect("Missing record field"),
            _ => panic!("Expected record with field Extend0"),
        })
    }
    pub fn __purust_borrow_Foldable0(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Foldable0_foldMap1_foldl1_foldr1(r) => r.Foldable0.as_ref().unwrap(),
            Value::Record_Foldable0_foldMapWithIndex_foldlWithIndex_foldrWithIndex(r) => r.Foldable0.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("Foldable0").unwrap(),
            Value::DynamicRecord(r) => r.get("Foldable0").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("Foldable0").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "Foldable0").expect("Missing record field"),
            _ => panic!("Expected record with field Foldable0"),
        })
    }
    pub fn __purust_borrow_Foldable1(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Foldable1_Functor0_sequence_traverse(r) => r.Foldable1.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("Foldable1").unwrap(),
            Value::DynamicRecord(r) => r.get("Foldable1").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("Foldable1").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "Foldable1").expect("Missing record field"),
            _ => panic!("Expected record with field Foldable1"),
        })
    }
    pub fn __purust_borrow_Foldable10(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Foldable10_Traversable1_sequence1_traverse1(r) => r.Foldable10.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("Foldable10").unwrap(),
            Value::DynamicRecord(r) => r.get("Foldable10").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("Foldable10").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "Foldable10").expect("Missing record field"),
            _ => panic!("Expected record with field Foldable10"),
        })
    }
    pub fn __purust_borrow_FoldableWithIndex1(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_FoldableWithIndex1_FunctorWithIndex0_Traversable2_traverseWithIndex(r) => r.FoldableWithIndex1.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("FoldableWithIndex1").unwrap(),
            Value::DynamicRecord(r) => r.get("FoldableWithIndex1").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("FoldableWithIndex1").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "FoldableWithIndex1").expect("Missing record field"),
            _ => panic!("Expected record with field FoldableWithIndex1"),
        })
    }
    pub fn __purust_borrow_Functor0(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Foldable1_Functor0_sequence_traverse(r) => r.Functor0.as_ref().unwrap(),
            Value::Record_Functor0_alt(r) => r.Functor0.as_ref().unwrap(),
            Value::Record_Functor0_apply(r) => r.Functor0.as_ref().unwrap(),
            Value::Record_Functor0_extend(r) => r.Functor0.as_ref().unwrap(),
            Value::Record_Functor0_mapWithIndex(r) => r.Functor0.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("Functor0").unwrap(),
            Value::DynamicRecord(r) => r.get("Functor0").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("Functor0").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "Functor0").expect("Missing record field"),
            _ => panic!("Expected record with field Functor0"),
        })
    }
    pub fn __purust_borrow_FunctorWithIndex0(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_FoldableWithIndex1_FunctorWithIndex0_Traversable2_traverseWithIndex(r) => r.FunctorWithIndex0.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("FunctorWithIndex0").unwrap(),
            Value::DynamicRecord(r) => r.get("FunctorWithIndex0").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("FunctorWithIndex0").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "FunctorWithIndex0").expect("Missing record field"),
            _ => panic!("Expected record with field FunctorWithIndex0"),
        })
    }
    pub fn __purust_borrow_HeytingAlgebra0(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_HeytingAlgebra0(r) => r.HeytingAlgebra0.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("HeytingAlgebra0").unwrap(),
            Value::DynamicRecord(r) => r.get("HeytingAlgebra0").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("HeytingAlgebra0").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "HeytingAlgebra0").expect("Missing record field"),
            _ => panic!("Expected record with field HeytingAlgebra0"),
        })
    }
    pub fn __purust_borrow_HeytingAlgebraRecord0(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_HeytingAlgebraRecord0(r) => r.HeytingAlgebraRecord0.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("HeytingAlgebraRecord0").unwrap(),
            Value::DynamicRecord(r) => r.get("HeytingAlgebraRecord0").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("HeytingAlgebraRecord0").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "HeytingAlgebraRecord0").expect("Missing record field"),
            _ => panic!("Expected record with field HeytingAlgebraRecord0"),
        })
    }
    pub fn __purust_borrow_Monad0(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Alternative1_Monad0(r) => r.Monad0.as_ref().unwrap(),
            Value::Record_Monad0_tailRecM(r) => r.Monad0.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("Monad0").unwrap(),
            Value::DynamicRecord(r) => r.get("Monad0").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("Monad0").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "Monad0").expect("Missing record field"),
            _ => panic!("Expected record with field Monad0"),
        })
    }
    pub fn __purust_borrow_Ord0(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Ord0_bottom_top(r) => r.Ord0.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("Ord0").unwrap(),
            Value::DynamicRecord(r) => r.get("Ord0").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("Ord0").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "Ord0").expect("Missing record field"),
            _ => panic!("Expected record with field Ord0"),
        })
    }
    pub fn __purust_borrow_OrdRecord0(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_OrdRecord0_bottomRecord_topRecord(r) => r.OrdRecord0.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("OrdRecord0").unwrap(),
            Value::DynamicRecord(r) => r.get("OrdRecord0").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("OrdRecord0").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "OrdRecord0").expect("Missing record field"),
            _ => panic!("Expected record with field OrdRecord0"),
        })
    }
    pub fn __purust_borrow_Plus1(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Applicative0_Plus1(r) => r.Plus1.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("Plus1").unwrap(),
            Value::DynamicRecord(r) => r.get("Plus1").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("Plus1").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "Plus1").expect("Missing record field"),
            _ => panic!("Expected record with field Plus1"),
        })
    }
    pub fn __purust_borrow_Ring0(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Ring0(r) => r.Ring0.as_ref().unwrap(),
            Value::Record_Ring0_recip(r) => r.Ring0.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("Ring0").unwrap(),
            Value::DynamicRecord(r) => r.get("Ring0").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("Ring0").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "Ring0").expect("Missing record field"),
            _ => panic!("Expected record with field Ring0"),
        })
    }
    pub fn __purust_borrow_RingRecord0(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_RingRecord0(r) => r.RingRecord0.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("RingRecord0").unwrap(),
            Value::DynamicRecord(r) => r.get("RingRecord0").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("RingRecord0").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "RingRecord0").expect("Missing record field"),
            _ => panic!("Expected record with field RingRecord0"),
        })
    }
    pub fn __purust_borrow_Semigroup0(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Semigroup0_mempty(r) => r.Semigroup0.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("Semigroup0").unwrap(),
            Value::DynamicRecord(r) => r.get("Semigroup0").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("Semigroup0").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "Semigroup0").expect("Missing record field"),
            _ => panic!("Expected record with field Semigroup0"),
        })
    }
    pub fn __purust_borrow_SemigroupRecord0(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_SemigroupRecord0_memptyRecord(r) => r.SemigroupRecord0.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("SemigroupRecord0").unwrap(),
            Value::DynamicRecord(r) => r.get("SemigroupRecord0").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("SemigroupRecord0").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "SemigroupRecord0").expect("Missing record field"),
            _ => panic!("Expected record with field SemigroupRecord0"),
        })
    }
    pub fn __purust_borrow_Semigroupoid0(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Semigroupoid0_identity(r) => r.Semigroupoid0.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("Semigroupoid0").unwrap(),
            Value::DynamicRecord(r) => r.get("Semigroupoid0").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("Semigroupoid0").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "Semigroupoid0").expect("Missing record field"),
            _ => panic!("Expected record with field Semigroupoid0"),
        })
    }
    pub fn __purust_borrow_Semiring0(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Semiring0_sub(r) => r.Semiring0.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("Semiring0").unwrap(),
            Value::DynamicRecord(r) => r.get("Semiring0").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("Semiring0").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "Semiring0").expect("Missing record field"),
            _ => panic!("Expected record with field Semiring0"),
        })
    }
    pub fn __purust_borrow_SemiringRecord0(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_SemiringRecord0_subRecord(r) => r.SemiringRecord0.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("SemiringRecord0").unwrap(),
            Value::DynamicRecord(r) => r.get("SemiringRecord0").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("SemiringRecord0").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "SemiringRecord0").expect("Missing record field"),
            _ => panic!("Expected record with field SemiringRecord0"),
        })
    }
    pub fn __purust_borrow_Traversable1(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Foldable10_Traversable1_sequence1_traverse1(r) => r.Traversable1.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("Traversable1").unwrap(),
            Value::DynamicRecord(r) => r.get("Traversable1").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("Traversable1").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "Traversable1").expect("Missing record field"),
            _ => panic!("Expected record with field Traversable1"),
        })
    }
    pub fn __purust_borrow_Traversable2(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_FoldableWithIndex1_FunctorWithIndex0_Traversable2_traverseWithIndex(r) => r.Traversable2.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("Traversable2").unwrap(),
            Value::DynamicRecord(r) => r.get("Traversable2").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("Traversable2").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "Traversable2").expect("Missing record field"),
            _ => panic!("Expected record with field Traversable2"),
        })
    }
    pub fn __purust_borrow_Unfoldable10(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Unfoldable10_unfoldr(r) => r.Unfoldable10.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("Unfoldable10").unwrap(),
            Value::DynamicRecord(r) => r.get("Unfoldable10").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("Unfoldable10").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "Unfoldable10").expect("Missing record field"),
            _ => panic!("Expected record with field Unfoldable10"),
        })
    }
    pub fn __purust_borrow_a(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_a_b(r) => r.a.as_ref().unwrap(),
            Value::Record_a_b_c(r) => r.a.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("a").unwrap(),
            Value::DynamicRecord(r) => r.get("a").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("a").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "a").expect("Missing record field"),
            _ => panic!("Expected record with field a"),
        })
    }
    pub fn __purust_borrow_acc(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_acc(r) => r.acc.as_ref().unwrap(),
            Value::Record_acc_init(r) => r.acc.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("acc").unwrap(),
            Value::DynamicRecord(r) => r.get("acc").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("acc").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "acc").expect("Missing record field"),
            _ => panic!("Expected record with field acc"),
        })
    }
    pub fn __purust_borrow_accum(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_accum_value(r) => r.accum.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("accum").unwrap(),
            Value::DynamicRecord(r) => r.get("accum").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("accum").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "accum").expect("Missing record field"),
            _ => panic!("Expected record with field accum"),
        })
    }
    pub fn __purust_borrow_add(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_add_mul_one_zero(r) => r.add.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("add").unwrap(),
            Value::DynamicRecord(r) => r.get("add").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("add").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "add").expect("Missing record field"),
            _ => panic!("Expected record with field add"),
        })
    }
    pub fn __purust_borrow_addRecord(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_addRecord_mulRecord_oneRecord_zeroRecord(r) => r.addRecord.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("addRecord").unwrap(),
            Value::DynamicRecord(r) => r.get("addRecord").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("addRecord").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "addRecord").expect("Missing record field"),
            _ => panic!("Expected record with field addRecord"),
        })
    }
    pub fn __purust_borrow_after(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_after_before(r) => r.after.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("after").unwrap(),
            Value::DynamicRecord(r) => r.get("after").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("after").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "after").expect("Missing record field"),
            _ => panic!("Expected record with field after"),
        })
    }
    pub fn __purust_borrow_alt(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Functor0_alt(r) => r.alt.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("alt").unwrap(),
            Value::DynamicRecord(r) => r.get("alt").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("alt").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "alt").expect("Missing record field"),
            _ => panic!("Expected record with field alt"),
        })
    }
    pub fn __purust_borrow_append(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_append(r) => r.append.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("append").unwrap(),
            Value::DynamicRecord(r) => r.get("append").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("append").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "append").expect("Missing record field"),
            _ => panic!("Expected record with field append"),
        })
    }
    pub fn __purust_borrow_appendRecord(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_appendRecord(r) => r.appendRecord.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("appendRecord").unwrap(),
            Value::DynamicRecord(r) => r.get("appendRecord").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("appendRecord").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "appendRecord").expect("Missing record field"),
            _ => panic!("Expected record with field appendRecord"),
        })
    }
    pub fn __purust_borrow_apply(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Functor0_apply(r) => r.apply.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("apply").unwrap(),
            Value::DynamicRecord(r) => r.get("apply").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("apply").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "apply").expect("Missing record field"),
            _ => panic!("Expected record with field apply"),
        })
    }
    pub fn __purust_borrow_b(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_a_b(r) => r.b.as_ref().unwrap(),
            Value::Record_a_b_c(r) => r.b.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("b").unwrap(),
            Value::DynamicRecord(r) => r.get("b").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("b").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "b").expect("Missing record field"),
            _ => panic!("Expected record with field b"),
        })
    }
    pub fn __purust_borrow_before(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_after_before(r) => r.before.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("before").unwrap(),
            Value::DynamicRecord(r) => r.get("before").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("before").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "before").expect("Missing record field"),
            _ => panic!("Expected record with field before"),
        })
    }
    pub fn __purust_borrow_bimap(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_bimap(r) => r.bimap.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("bimap").unwrap(),
            Value::DynamicRecord(r) => r.get("bimap").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("bimap").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "bimap").expect("Missing record field"),
            _ => panic!("Expected record with field bimap"),
        })
    }
    pub fn __purust_borrow_bind(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Apply0_bind(r) => r.bind.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("bind").unwrap(),
            Value::DynamicRecord(r) => r.get("bind").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("bind").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "bind").expect("Missing record field"),
            _ => panic!("Expected record with field bind"),
        })
    }
    pub fn __purust_borrow_bottom(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Ord0_bottom_top(r) => r.bottom.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("bottom").unwrap(),
            Value::DynamicRecord(r) => r.get("bottom").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("bottom").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "bottom").expect("Missing record field"),
            _ => panic!("Expected record with field bottom"),
        })
    }
    pub fn __purust_borrow_bottomRecord(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_OrdRecord0_bottomRecord_topRecord(r) => r.bottomRecord.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("bottomRecord").unwrap(),
            Value::DynamicRecord(r) => r.get("bottomRecord").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("bottomRecord").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "bottomRecord").expect("Missing record field"),
            _ => panic!("Expected record with field bottomRecord"),
        })
    }
    pub fn __purust_borrow_c(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_a_b_c(r) => r.c.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("c").unwrap(),
            Value::DynamicRecord(r) => r.get("c").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("c").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "c").expect("Missing record field"),
            _ => panic!("Expected record with field c"),
        })
    }
    pub fn __purust_borrow_compare(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Eq0_compare(r) => r.compare.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("compare").unwrap(),
            Value::DynamicRecord(r) => r.get("compare").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("compare").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "compare").expect("Missing record field"),
            _ => panic!("Expected record with field compare"),
        })
    }
    pub fn __purust_borrow_compare1(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Eq10_compare1(r) => r.compare1.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("compare1").unwrap(),
            Value::DynamicRecord(r) => r.get("compare1").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("compare1").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "compare1").expect("Missing record field"),
            _ => panic!("Expected record with field compare1"),
        })
    }
    pub fn __purust_borrow_compareRecord(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_EqRecord0_compareRecord(r) => r.compareRecord.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("compareRecord").unwrap(),
            Value::DynamicRecord(r) => r.get("compareRecord").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("compareRecord").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "compareRecord").expect("Missing record field"),
            _ => panic!("Expected record with field compareRecord"),
        })
    }
    pub fn __purust_borrow_compose(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_compose(r) => r.compose.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("compose").unwrap(),
            Value::DynamicRecord(r) => r.get("compose").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("compose").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "compose").expect("Missing record field"),
            _ => panic!("Expected record with field compose"),
        })
    }
    pub fn __purust_borrow_conj(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_conj_disj_ff_implies_not_tt(r) => r.conj.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("conj").unwrap(),
            Value::DynamicRecord(r) => r.get("conj").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("conj").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "conj").expect("Missing record field"),
            _ => panic!("Expected record with field conj"),
        })
    }
    pub fn __purust_borrow_conjRecord(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_conjRecord_disjRecord_ffRecord_impliesRecord_notRecord_ttRecord(r) => r.conjRecord.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("conjRecord").unwrap(),
            Value::DynamicRecord(r) => r.get("conjRecord").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("conjRecord").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "conjRecord").expect("Missing record field"),
            _ => panic!("Expected record with field conjRecord"),
        })
    }
    pub fn __purust_borrow_defer(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_defer(r) => r.defer.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("defer").unwrap(),
            Value::DynamicRecord(r) => r.get("defer").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("defer").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "defer").expect("Missing record field"),
            _ => panic!("Expected record with field defer"),
        })
    }
    pub fn __purust_borrow_degree(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_CommutativeRing0_degree_div_mod_kw(r) => r.degree.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("degree").unwrap(),
            Value::DynamicRecord(r) => r.get("degree").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("degree").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "degree").expect("Missing record field"),
            _ => panic!("Expected record with field degree"),
        })
    }
    pub fn __purust_borrow_discard(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_discard(r) => r.discard.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("discard").unwrap(),
            Value::DynamicRecord(r) => r.get("discard").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("discard").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "discard").expect("Missing record field"),
            _ => panic!("Expected record with field discard"),
        })
    }
    pub fn __purust_borrow_disj(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_conj_disj_ff_implies_not_tt(r) => r.disj.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("disj").unwrap(),
            Value::DynamicRecord(r) => r.get("disj").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("disj").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "disj").expect("Missing record field"),
            _ => panic!("Expected record with field disj"),
        })
    }
    pub fn __purust_borrow_disjRecord(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_conjRecord_disjRecord_ffRecord_impliesRecord_notRecord_ttRecord(r) => r.disjRecord.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("disjRecord").unwrap(),
            Value::DynamicRecord(r) => r.get("disjRecord").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("disjRecord").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "disjRecord").expect("Missing record field"),
            _ => panic!("Expected record with field disjRecord"),
        })
    }
    pub fn __purust_borrow_div(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_CommutativeRing0_degree_div_mod_kw(r) => r.div.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("div").unwrap(),
            Value::DynamicRecord(r) => r.get("div").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("div").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "div").expect("Missing record field"),
            _ => panic!("Expected record with field div"),
        })
    }
    pub fn __purust_borrow_elem(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_elem_pos(r) => r.elem.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("elem").unwrap(),
            Value::DynamicRecord(r) => r.get("elem").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("elem").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "elem").expect("Missing record field"),
            _ => panic!("Expected record with field elem"),
        })
    }
    pub fn __purust_borrow_empty(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Alt0_empty(r) => r.empty.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("empty").unwrap(),
            Value::DynamicRecord(r) => r.get("empty").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("empty").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "empty").expect("Missing record field"),
            _ => panic!("Expected record with field empty"),
        })
    }
    pub fn __purust_borrow_eq(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_eq(r) => r.eq.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("eq").unwrap(),
            Value::DynamicRecord(r) => r.get("eq").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("eq").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "eq").expect("Missing record field"),
            _ => panic!("Expected record with field eq"),
        })
    }
    pub fn __purust_borrow_eq1(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_eq1(r) => r.eq1.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("eq1").unwrap(),
            Value::DynamicRecord(r) => r.get("eq1").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("eq1").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "eq1").expect("Missing record field"),
            _ => panic!("Expected record with field eq1"),
        })
    }
    pub fn __purust_borrow_eqRecord(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_eqRecord(r) => r.eqRecord.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("eqRecord").unwrap(),
            Value::DynamicRecord(r) => r.get("eqRecord").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("eqRecord").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "eqRecord").expect("Missing record field"),
            _ => panic!("Expected record with field eqRecord"),
        })
    }
    pub fn __purust_borrow_extend(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Functor0_extend(r) => r.extend.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("extend").unwrap(),
            Value::DynamicRecord(r) => r.get("extend").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("extend").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "extend").expect("Missing record field"),
            _ => panic!("Expected record with field extend"),
        })
    }
    pub fn __purust_borrow_extract(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Extend0_extract(r) => r.extract.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("extract").unwrap(),
            Value::DynamicRecord(r) => r.get("extract").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("extract").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "extract").expect("Missing record field"),
            _ => panic!("Expected record with field extract"),
        })
    }
    pub fn __purust_borrow_ff(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_conj_disj_ff_implies_not_tt(r) => r.ff.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("ff").unwrap(),
            Value::DynamicRecord(r) => r.get("ff").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("ff").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "ff").expect("Missing record field"),
            _ => panic!("Expected record with field ff"),
        })
    }
    pub fn __purust_borrow_ffRecord(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_conjRecord_disjRecord_ffRecord_impliesRecord_notRecord_ttRecord(r) => r.ffRecord.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("ffRecord").unwrap(),
            Value::DynamicRecord(r) => r.get("ffRecord").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("ffRecord").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "ffRecord").expect("Missing record field"),
            _ => panic!("Expected record with field ffRecord"),
        })
    }
    pub fn __purust_borrow_foldMap(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_foldMap_foldl_foldr(r) => r.foldMap.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("foldMap").unwrap(),
            Value::DynamicRecord(r) => r.get("foldMap").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("foldMap").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "foldMap").expect("Missing record field"),
            _ => panic!("Expected record with field foldMap"),
        })
    }
    pub fn __purust_borrow_foldMap1(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Foldable0_foldMap1_foldl1_foldr1(r) => r.foldMap1.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("foldMap1").unwrap(),
            Value::DynamicRecord(r) => r.get("foldMap1").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("foldMap1").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "foldMap1").expect("Missing record field"),
            _ => panic!("Expected record with field foldMap1"),
        })
    }
    pub fn __purust_borrow_foldMapWithIndex(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Foldable0_foldMapWithIndex_foldlWithIndex_foldrWithIndex(r) => r.foldMapWithIndex.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("foldMapWithIndex").unwrap(),
            Value::DynamicRecord(r) => r.get("foldMapWithIndex").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("foldMapWithIndex").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "foldMapWithIndex").expect("Missing record field"),
            _ => panic!("Expected record with field foldMapWithIndex"),
        })
    }
    pub fn __purust_borrow_foldl(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_foldMap_foldl_foldr(r) => r.foldl.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("foldl").unwrap(),
            Value::DynamicRecord(r) => r.get("foldl").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("foldl").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "foldl").expect("Missing record field"),
            _ => panic!("Expected record with field foldl"),
        })
    }
    pub fn __purust_borrow_foldl1(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Foldable0_foldMap1_foldl1_foldr1(r) => r.foldl1.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("foldl1").unwrap(),
            Value::DynamicRecord(r) => r.get("foldl1").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("foldl1").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "foldl1").expect("Missing record field"),
            _ => panic!("Expected record with field foldl1"),
        })
    }
    pub fn __purust_borrow_foldlWithIndex(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Foldable0_foldMapWithIndex_foldlWithIndex_foldrWithIndex(r) => r.foldlWithIndex.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("foldlWithIndex").unwrap(),
            Value::DynamicRecord(r) => r.get("foldlWithIndex").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("foldlWithIndex").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "foldlWithIndex").expect("Missing record field"),
            _ => panic!("Expected record with field foldlWithIndex"),
        })
    }
    pub fn __purust_borrow_foldr(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_foldMap_foldl_foldr(r) => r.foldr.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("foldr").unwrap(),
            Value::DynamicRecord(r) => r.get("foldr").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("foldr").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "foldr").expect("Missing record field"),
            _ => panic!("Expected record with field foldr"),
        })
    }
    pub fn __purust_borrow_foldr1(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Foldable0_foldMap1_foldl1_foldr1(r) => r.foldr1.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("foldr1").unwrap(),
            Value::DynamicRecord(r) => r.get("foldr1").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("foldr1").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "foldr1").expect("Missing record field"),
            _ => panic!("Expected record with field foldr1"),
        })
    }
    pub fn __purust_borrow_foldrWithIndex(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Foldable0_foldMapWithIndex_foldlWithIndex_foldrWithIndex(r) => r.foldrWithIndex.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("foldrWithIndex").unwrap(),
            Value::DynamicRecord(r) => r.get("foldrWithIndex").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("foldrWithIndex").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "foldrWithIndex").expect("Missing record field"),
            _ => panic!("Expected record with field foldrWithIndex"),
        })
    }
    pub fn __purust_borrow_from(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_from_to(r) => r.from.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("from").unwrap(),
            Value::DynamicRecord(r) => r.get("from").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("from").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "from").expect("Missing record field"),
            _ => panic!("Expected record with field from"),
        })
    }
    pub fn __purust_borrow_head(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_head_tail(r) => r.head.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("head").unwrap(),
            Value::DynamicRecord(r) => r.get("head").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("head").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "head").expect("Missing record field"),
            _ => panic!("Expected record with field head"),
        })
    }
    pub fn __purust_borrow_identity(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Semigroupoid0_identity(r) => r.identity.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("identity").unwrap(),
            Value::DynamicRecord(r) => r.get("identity").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("identity").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "identity").expect("Missing record field"),
            _ => panic!("Expected record with field identity"),
        })
    }
    pub fn __purust_borrow_imap(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_imap(r) => r.imap.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("imap").unwrap(),
            Value::DynamicRecord(r) => r.get("imap").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("imap").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "imap").expect("Missing record field"),
            _ => panic!("Expected record with field imap"),
        })
    }
    pub fn __purust_borrow_implies(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_conj_disj_ff_implies_not_tt(r) => r.implies.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("implies").unwrap(),
            Value::DynamicRecord(r) => r.get("implies").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("implies").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "implies").expect("Missing record field"),
            _ => panic!("Expected record with field implies"),
        })
    }
    pub fn __purust_borrow_impliesRecord(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_conjRecord_disjRecord_ffRecord_impliesRecord_notRecord_ttRecord(r) => r.impliesRecord.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("impliesRecord").unwrap(),
            Value::DynamicRecord(r) => r.get("impliesRecord").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("impliesRecord").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "impliesRecord").expect("Missing record field"),
            _ => panic!("Expected record with field impliesRecord"),
        })
    }
    pub fn __purust_borrow_index(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_index_value(r) => r.index.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("index").unwrap(),
            Value::DynamicRecord(r) => r.get("index").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("index").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "index").expect("Missing record field"),
            _ => panic!("Expected record with field index"),
        })
    }
    pub fn __purust_borrow_init(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_acc_init(r) => r.init.as_ref().unwrap(),
            Value::Record_init(r) => r.init.as_ref().unwrap(),
            Value::Record_init_last(r) => r.init.as_ref().unwrap(),
            Value::Record_init_rest(r) => r.init.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("init").unwrap(),
            Value::DynamicRecord(r) => r.get("init").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("init").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "init").expect("Missing record field"),
            _ => panic!("Expected record with field init"),
        })
    }
    pub fn __purust_borrow_last(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_init_last(r) => r.last.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("last").unwrap(),
            Value::DynamicRecord(r) => r.get("last").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("last").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "last").expect("Missing record field"),
            _ => panic!("Expected record with field last"),
        })
    }
    pub fn __purust_borrow_map(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_map(r) => r.map.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("map").unwrap(),
            Value::DynamicRecord(r) => r.get("map").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("map").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "map").expect("Missing record field"),
            _ => panic!("Expected record with field map"),
        })
    }
    pub fn __purust_borrow_mapWithIndex(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Functor0_mapWithIndex(r) => r.mapWithIndex.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("mapWithIndex").unwrap(),
            Value::DynamicRecord(r) => r.get("mapWithIndex").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("mapWithIndex").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "mapWithIndex").expect("Missing record field"),
            _ => panic!("Expected record with field mapWithIndex"),
        })
    }
    pub fn __purust_borrow_mempty(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Semigroup0_mempty(r) => r.mempty.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("mempty").unwrap(),
            Value::DynamicRecord(r) => r.get("mempty").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("mempty").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "mempty").expect("Missing record field"),
            _ => panic!("Expected record with field mempty"),
        })
    }
    pub fn __purust_borrow_memptyRecord(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_SemigroupRecord0_memptyRecord(r) => r.memptyRecord.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("memptyRecord").unwrap(),
            Value::DynamicRecord(r) => r.get("memptyRecord").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("memptyRecord").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "memptyRecord").expect("Missing record field"),
            _ => panic!("Expected record with field memptyRecord"),
        })
    }
    pub fn __purust_borrow_mod_kw(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_CommutativeRing0_degree_div_mod_kw(r) => r.mod_kw.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("mod").unwrap(),
            Value::DynamicRecord(r) => r.get("mod").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("mod").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "mod").expect("Missing record field"),
            _ => panic!("Expected record with field mod_kw"),
        })
    }
    pub fn __purust_borrow_mul(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_add_mul_one_zero(r) => r.mul.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("mul").unwrap(),
            Value::DynamicRecord(r) => r.get("mul").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("mul").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "mul").expect("Missing record field"),
            _ => panic!("Expected record with field mul"),
        })
    }
    pub fn __purust_borrow_mulRecord(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_addRecord_mulRecord_oneRecord_zeroRecord(r) => r.mulRecord.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("mulRecord").unwrap(),
            Value::DynamicRecord(r) => r.get("mulRecord").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("mulRecord").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "mulRecord").expect("Missing record field"),
            _ => panic!("Expected record with field mulRecord"),
        })
    }
    pub fn __purust_borrow_no(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_no_yes(r) => r.no.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("no").unwrap(),
            Value::DynamicRecord(r) => r.get("no").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("no").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "no").expect("Missing record field"),
            _ => panic!("Expected record with field no"),
        })
    }
    pub fn __purust_borrow_not(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_conj_disj_ff_implies_not_tt(r) => r.not.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("not").unwrap(),
            Value::DynamicRecord(r) => r.get("not").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("not").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "not").expect("Missing record field"),
            _ => panic!("Expected record with field not"),
        })
    }
    pub fn __purust_borrow_notRecord(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_conjRecord_disjRecord_ffRecord_impliesRecord_notRecord_ttRecord(r) => r.notRecord.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("notRecord").unwrap(),
            Value::DynamicRecord(r) => r.get("notRecord").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("notRecord").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "notRecord").expect("Missing record field"),
            _ => panic!("Expected record with field notRecord"),
        })
    }
    pub fn __purust_borrow_one(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_add_mul_one_zero(r) => r.one.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("one").unwrap(),
            Value::DynamicRecord(r) => r.get("one").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("one").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "one").expect("Missing record field"),
            _ => panic!("Expected record with field one"),
        })
    }
    pub fn __purust_borrow_oneRecord(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_addRecord_mulRecord_oneRecord_zeroRecord(r) => r.oneRecord.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("oneRecord").unwrap(),
            Value::DynamicRecord(r) => r.get("oneRecord").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("oneRecord").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "oneRecord").expect("Missing record field"),
            _ => panic!("Expected record with field oneRecord"),
        })
    }
    pub fn __purust_borrow_pos(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_elem_pos(r) => r.pos.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("pos").unwrap(),
            Value::DynamicRecord(r) => r.get("pos").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("pos").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "pos").expect("Missing record field"),
            _ => panic!("Expected record with field pos"),
        })
    }
    pub fn __purust_borrow_pure(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Apply0_pure(r) => r.pure.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("pure").unwrap(),
            Value::DynamicRecord(r) => r.get("pure").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("pure").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "pure").expect("Missing record field"),
            _ => panic!("Expected record with field pure"),
        })
    }
    pub fn __purust_borrow_recip(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Ring0_recip(r) => r.recip.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("recip").unwrap(),
            Value::DynamicRecord(r) => r.get("recip").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("recip").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "recip").expect("Missing record field"),
            _ => panic!("Expected record with field recip"),
        })
    }
    pub fn __purust_borrow_reflectSymbol(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_reflectSymbol(r) => r.reflectSymbol.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("reflectSymbol").unwrap(),
            Value::DynamicRecord(r) => r.get("reflectSymbol").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("reflectSymbol").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "reflectSymbol").expect("Missing record field"),
            _ => panic!("Expected record with field reflectSymbol"),
        })
    }
    pub fn __purust_borrow_rest(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_init_rest(r) => r.rest.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("rest").unwrap(),
            Value::DynamicRecord(r) => r.get("rest").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("rest").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "rest").expect("Missing record field"),
            _ => panic!("Expected record with field rest"),
        })
    }
    pub fn __purust_borrow_sequence(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Foldable1_Functor0_sequence_traverse(r) => r.sequence.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("sequence").unwrap(),
            Value::DynamicRecord(r) => r.get("sequence").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("sequence").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "sequence").expect("Missing record field"),
            _ => panic!("Expected record with field sequence"),
        })
    }
    pub fn __purust_borrow_sequence1(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Foldable10_Traversable1_sequence1_traverse1(r) => r.sequence1.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("sequence1").unwrap(),
            Value::DynamicRecord(r) => r.get("sequence1").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("sequence1").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "sequence1").expect("Missing record field"),
            _ => panic!("Expected record with field sequence1"),
        })
    }
    pub fn __purust_borrow_show(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_show(r) => r.show.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("show").unwrap(),
            Value::DynamicRecord(r) => r.get("show").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("show").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "show").expect("Missing record field"),
            _ => panic!("Expected record with field show"),
        })
    }
    pub fn __purust_borrow_showRecordFields(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_showRecordFields(r) => r.showRecordFields.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("showRecordFields").unwrap(),
            Value::DynamicRecord(r) => r.get("showRecordFields").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("showRecordFields").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "showRecordFields").expect("Missing record field"),
            _ => panic!("Expected record with field showRecordFields"),
        })
    }
    pub fn __purust_borrow_state(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_state_value(r) => r.state.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("state").unwrap(),
            Value::DynamicRecord(r) => r.get("state").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("state").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "state").expect("Missing record field"),
            _ => panic!("Expected record with field state"),
        })
    }
    pub fn __purust_borrow_sub(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Semiring0_sub(r) => r.sub.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("sub").unwrap(),
            Value::DynamicRecord(r) => r.get("sub").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("sub").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "sub").expect("Missing record field"),
            _ => panic!("Expected record with field sub"),
        })
    }
    pub fn __purust_borrow_subRecord(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_SemiringRecord0_subRecord(r) => r.subRecord.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("subRecord").unwrap(),
            Value::DynamicRecord(r) => r.get("subRecord").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("subRecord").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "subRecord").expect("Missing record field"),
            _ => panic!("Expected record with field subRecord"),
        })
    }
    pub fn __purust_borrow_tail(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_head_tail(r) => r.tail.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("tail").unwrap(),
            Value::DynamicRecord(r) => r.get("tail").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("tail").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "tail").expect("Missing record field"),
            _ => panic!("Expected record with field tail"),
        })
    }
    pub fn __purust_borrow_tailRecM(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Monad0_tailRecM(r) => r.tailRecM.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("tailRecM").unwrap(),
            Value::DynamicRecord(r) => r.get("tailRecM").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("tailRecM").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "tailRecM").expect("Missing record field"),
            _ => panic!("Expected record with field tailRecM"),
        })
    }
    pub fn __purust_borrow_to(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_from_to(r) => r.to.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("to").unwrap(),
            Value::DynamicRecord(r) => r.get("to").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("to").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "to").expect("Missing record field"),
            _ => panic!("Expected record with field to"),
        })
    }
    pub fn __purust_borrow_top(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Ord0_bottom_top(r) => r.top.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("top").unwrap(),
            Value::DynamicRecord(r) => r.get("top").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("top").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "top").expect("Missing record field"),
            _ => panic!("Expected record with field top"),
        })
    }
    pub fn __purust_borrow_topRecord(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_OrdRecord0_bottomRecord_topRecord(r) => r.topRecord.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("topRecord").unwrap(),
            Value::DynamicRecord(r) => r.get("topRecord").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("topRecord").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "topRecord").expect("Missing record field"),
            _ => panic!("Expected record with field topRecord"),
        })
    }
    pub fn __purust_borrow_traverse(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Foldable1_Functor0_sequence_traverse(r) => r.traverse.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("traverse").unwrap(),
            Value::DynamicRecord(r) => r.get("traverse").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("traverse").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "traverse").expect("Missing record field"),
            _ => panic!("Expected record with field traverse"),
        })
    }
    pub fn __purust_borrow_traverse1(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Foldable10_Traversable1_sequence1_traverse1(r) => r.traverse1.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("traverse1").unwrap(),
            Value::DynamicRecord(r) => r.get("traverse1").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("traverse1").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "traverse1").expect("Missing record field"),
            _ => panic!("Expected record with field traverse1"),
        })
    }
    pub fn __purust_borrow_traverseWithIndex(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_FoldableWithIndex1_FunctorWithIndex0_Traversable2_traverseWithIndex(r) => r.traverseWithIndex.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("traverseWithIndex").unwrap(),
            Value::DynamicRecord(r) => r.get("traverseWithIndex").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("traverseWithIndex").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "traverseWithIndex").expect("Missing record field"),
            _ => panic!("Expected record with field traverseWithIndex"),
        })
    }
    pub fn __purust_borrow_tt(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_conj_disj_ff_implies_not_tt(r) => r.tt.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("tt").unwrap(),
            Value::DynamicRecord(r) => r.get("tt").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("tt").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "tt").expect("Missing record field"),
            _ => panic!("Expected record with field tt"),
        })
    }
    pub fn __purust_borrow_ttRecord(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_conjRecord_disjRecord_ffRecord_impliesRecord_notRecord_ttRecord(r) => r.ttRecord.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("ttRecord").unwrap(),
            Value::DynamicRecord(r) => r.get("ttRecord").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("ttRecord").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "ttRecord").expect("Missing record field"),
            _ => panic!("Expected record with field ttRecord"),
        })
    }
    pub fn __purust_borrow_unfoldr(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_Unfoldable10_unfoldr(r) => r.unfoldr.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("unfoldr").unwrap(),
            Value::DynamicRecord(r) => r.get("unfoldr").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("unfoldr").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "unfoldr").expect("Missing record field"),
            _ => panic!("Expected record with field unfoldr"),
        })
    }
    pub fn __purust_borrow_unfoldr1(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_unfoldr1(r) => r.unfoldr1.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("unfoldr1").unwrap(),
            Value::DynamicRecord(r) => r.get("unfoldr1").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("unfoldr1").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "unfoldr1").expect("Missing record field"),
            _ => panic!("Expected record with field unfoldr1"),
        })
    }
    pub fn __purust_borrow_value(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_accum_value(r) => r.value.as_ref().unwrap(),
            Value::Record_index_value(r) => r.value.as_ref().unwrap(),
            Value::Record_state_value(r) => r.value.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("value").unwrap(),
            Value::DynamicRecord(r) => r.get("value").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("value").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "value").expect("Missing record field"),
            _ => panic!("Expected record with field value"),
        })
    }
    pub fn __purust_borrow_yes(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_no_yes(r) => r.yes.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("yes").unwrap(),
            Value::DynamicRecord(r) => r.get("yes").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("yes").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "yes").expect("Missing record field"),
            _ => panic!("Expected record with field yes"),
        })
    }
    pub fn __purust_borrow_zero(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_add_mul_one_zero(r) => r.zero.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("zero").unwrap(),
            Value::DynamicRecord(r) => r.get("zero").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("zero").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "zero").expect("Missing record field"),
            _ => panic!("Expected record with field zero"),
        })
    }
    pub fn __purust_borrow_zeroRecord(&self) -> std::borrow::Cow<'_, UnknownType> {
        std::borrow::Cow::Borrowed(match self.resolve() {
            Value::Record_addRecord_mulRecord_oneRecord_zeroRecord(r) => r.zeroRecord.as_ref().unwrap(),
            Value::Record_a(r) => r.get_field("zeroRecord").unwrap(),
            Value::DynamicRecord(r) => r.get("zeroRecord").expect("Missing record field"),
            Value::NativeRecord(r) => return r.get("zeroRecord").expect("Missing record field"),
            Value::NativeElement(r, index) => return r.field(*index, "zeroRecord").expect("Missing record field"),
            _ => panic!("Expected record with field zeroRecord"),
        })
    }
    pub fn set_Alt0(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Alt0_empty(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.Alt0 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("Alt0", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("Alt0".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("Alt0", val); },
            _ => panic!("Expected record with field Alt0"),
        }
    }
    pub fn set_Alternative1(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Alternative1_Monad0(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.Alternative1 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("Alternative1", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("Alternative1".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("Alternative1", val); },
            _ => panic!("Expected record with field Alternative1"),
        }
    }
    pub fn set_Applicative0(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Applicative0_Bind1(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.Applicative0 = Some(val);
            },
            Value::Record_Applicative0_Plus1(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.Applicative0 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("Applicative0", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("Applicative0".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("Applicative0", val); },
            _ => panic!("Expected record with field Applicative0"),
        }
    }
    pub fn set_Apply0(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Apply0_bind(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.Apply0 = Some(val);
            },
            Value::Record_Apply0_pure(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.Apply0 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("Apply0", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("Apply0".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("Apply0", val); },
            _ => panic!("Expected record with field Apply0"),
        }
    }
    pub fn set_Bind1(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Applicative0_Bind1(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.Bind1 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("Bind1", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("Bind1".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("Bind1", val); },
            _ => panic!("Expected record with field Bind1"),
        }
    }
    pub fn set_Coercible0(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Coercible0(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.Coercible0 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("Coercible0", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("Coercible0".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("Coercible0", val); },
            _ => panic!("Expected record with field Coercible0"),
        }
    }
    pub fn set_CommutativeRing0(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_CommutativeRing0_degree_div_mod_kw(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.CommutativeRing0 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("CommutativeRing0", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("CommutativeRing0".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("CommutativeRing0", val); },
            _ => panic!("Expected record with field CommutativeRing0"),
        }
    }
    pub fn set_DivisionRing1(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_DivisionRing1_EuclideanRing0(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.DivisionRing1 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("DivisionRing1", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("DivisionRing1".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("DivisionRing1", val); },
            _ => panic!("Expected record with field DivisionRing1"),
        }
    }
    pub fn set_Eq0(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Eq0_compare(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.Eq0 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("Eq0", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("Eq0".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("Eq0", val); },
            _ => panic!("Expected record with field Eq0"),
        }
    }
    pub fn set_Eq10(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Eq10_compare1(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.Eq10 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("Eq10", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("Eq10".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("Eq10", val); },
            _ => panic!("Expected record with field Eq10"),
        }
    }
    pub fn set_EqRecord0(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_EqRecord0_compareRecord(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.EqRecord0 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("EqRecord0", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("EqRecord0".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("EqRecord0", val); },
            _ => panic!("Expected record with field EqRecord0"),
        }
    }
    pub fn set_EuclideanRing0(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_DivisionRing1_EuclideanRing0(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.EuclideanRing0 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("EuclideanRing0", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("EuclideanRing0".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("EuclideanRing0", val); },
            _ => panic!("Expected record with field EuclideanRing0"),
        }
    }
    pub fn set_Extend0(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Extend0_extract(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.Extend0 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("Extend0", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("Extend0".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("Extend0", val); },
            _ => panic!("Expected record with field Extend0"),
        }
    }
    pub fn set_Foldable0(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Foldable0_foldMap1_foldl1_foldr1(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.Foldable0 = Some(val);
            },
            Value::Record_Foldable0_foldMapWithIndex_foldlWithIndex_foldrWithIndex(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.Foldable0 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("Foldable0", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("Foldable0".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("Foldable0", val); },
            _ => panic!("Expected record with field Foldable0"),
        }
    }
    pub fn set_Foldable1(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Foldable1_Functor0_sequence_traverse(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.Foldable1 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("Foldable1", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("Foldable1".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("Foldable1", val); },
            _ => panic!("Expected record with field Foldable1"),
        }
    }
    pub fn set_Foldable10(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Foldable10_Traversable1_sequence1_traverse1(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.Foldable10 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("Foldable10", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("Foldable10".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("Foldable10", val); },
            _ => panic!("Expected record with field Foldable10"),
        }
    }
    pub fn set_FoldableWithIndex1(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_FoldableWithIndex1_FunctorWithIndex0_Traversable2_traverseWithIndex(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.FoldableWithIndex1 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("FoldableWithIndex1", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("FoldableWithIndex1".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("FoldableWithIndex1", val); },
            _ => panic!("Expected record with field FoldableWithIndex1"),
        }
    }
    pub fn set_Functor0(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Foldable1_Functor0_sequence_traverse(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.Functor0 = Some(val);
            },
            Value::Record_Functor0_alt(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.Functor0 = Some(val);
            },
            Value::Record_Functor0_apply(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.Functor0 = Some(val);
            },
            Value::Record_Functor0_extend(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.Functor0 = Some(val);
            },
            Value::Record_Functor0_mapWithIndex(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.Functor0 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("Functor0", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("Functor0".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("Functor0", val); },
            _ => panic!("Expected record with field Functor0"),
        }
    }
    pub fn set_FunctorWithIndex0(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_FoldableWithIndex1_FunctorWithIndex0_Traversable2_traverseWithIndex(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.FunctorWithIndex0 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("FunctorWithIndex0", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("FunctorWithIndex0".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("FunctorWithIndex0", val); },
            _ => panic!("Expected record with field FunctorWithIndex0"),
        }
    }
    pub fn set_HeytingAlgebra0(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_HeytingAlgebra0(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.HeytingAlgebra0 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("HeytingAlgebra0", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("HeytingAlgebra0".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("HeytingAlgebra0", val); },
            _ => panic!("Expected record with field HeytingAlgebra0"),
        }
    }
    pub fn set_HeytingAlgebraRecord0(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_HeytingAlgebraRecord0(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.HeytingAlgebraRecord0 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("HeytingAlgebraRecord0", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("HeytingAlgebraRecord0".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("HeytingAlgebraRecord0", val); },
            _ => panic!("Expected record with field HeytingAlgebraRecord0"),
        }
    }
    pub fn set_Monad0(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Alternative1_Monad0(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.Monad0 = Some(val);
            },
            Value::Record_Monad0_tailRecM(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.Monad0 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("Monad0", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("Monad0".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("Monad0", val); },
            _ => panic!("Expected record with field Monad0"),
        }
    }
    pub fn set_Ord0(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Ord0_bottom_top(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.Ord0 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("Ord0", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("Ord0".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("Ord0", val); },
            _ => panic!("Expected record with field Ord0"),
        }
    }
    pub fn set_OrdRecord0(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_OrdRecord0_bottomRecord_topRecord(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.OrdRecord0 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("OrdRecord0", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("OrdRecord0".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("OrdRecord0", val); },
            _ => panic!("Expected record with field OrdRecord0"),
        }
    }
    pub fn set_Plus1(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Applicative0_Plus1(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.Plus1 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("Plus1", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("Plus1".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("Plus1", val); },
            _ => panic!("Expected record with field Plus1"),
        }
    }
    pub fn set_Ring0(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Ring0(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.Ring0 = Some(val);
            },
            Value::Record_Ring0_recip(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.Ring0 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("Ring0", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("Ring0".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("Ring0", val); },
            _ => panic!("Expected record with field Ring0"),
        }
    }
    pub fn set_RingRecord0(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_RingRecord0(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.RingRecord0 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("RingRecord0", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("RingRecord0".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("RingRecord0", val); },
            _ => panic!("Expected record with field RingRecord0"),
        }
    }
    pub fn set_Semigroup0(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Semigroup0_mempty(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.Semigroup0 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("Semigroup0", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("Semigroup0".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("Semigroup0", val); },
            _ => panic!("Expected record with field Semigroup0"),
        }
    }
    pub fn set_SemigroupRecord0(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_SemigroupRecord0_memptyRecord(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.SemigroupRecord0 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("SemigroupRecord0", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("SemigroupRecord0".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("SemigroupRecord0", val); },
            _ => panic!("Expected record with field SemigroupRecord0"),
        }
    }
    pub fn set_Semigroupoid0(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Semigroupoid0_identity(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.Semigroupoid0 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("Semigroupoid0", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("Semigroupoid0".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("Semigroupoid0", val); },
            _ => panic!("Expected record with field Semigroupoid0"),
        }
    }
    pub fn set_Semiring0(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Semiring0_sub(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.Semiring0 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("Semiring0", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("Semiring0".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("Semiring0", val); },
            _ => panic!("Expected record with field Semiring0"),
        }
    }
    pub fn set_SemiringRecord0(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_SemiringRecord0_subRecord(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.SemiringRecord0 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("SemiringRecord0", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("SemiringRecord0".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("SemiringRecord0", val); },
            _ => panic!("Expected record with field SemiringRecord0"),
        }
    }
    pub fn set_Traversable1(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Foldable10_Traversable1_sequence1_traverse1(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.Traversable1 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("Traversable1", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("Traversable1".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("Traversable1", val); },
            _ => panic!("Expected record with field Traversable1"),
        }
    }
    pub fn set_Traversable2(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_FoldableWithIndex1_FunctorWithIndex0_Traversable2_traverseWithIndex(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.Traversable2 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("Traversable2", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("Traversable2".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("Traversable2", val); },
            _ => panic!("Expected record with field Traversable2"),
        }
    }
    pub fn set_Unfoldable10(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Unfoldable10_unfoldr(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.Unfoldable10 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("Unfoldable10", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("Unfoldable10".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("Unfoldable10", val); },
            _ => panic!("Expected record with field Unfoldable10"),
        }
    }
    pub fn set_a(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_a_b(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.a = Some(val);
            },
            Value::Record_a_b_c(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.a = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("a", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("a".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("a", val); },
            _ => panic!("Expected record with field a"),
        }
    }
    pub fn set_acc(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_acc(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.acc = Some(val);
            },
            Value::Record_acc_init(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.acc = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("acc", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("acc".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("acc", val); },
            _ => panic!("Expected record with field acc"),
        }
    }
    pub fn set_accum(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_accum_value(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.accum = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("accum", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("accum".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("accum", val); },
            _ => panic!("Expected record with field accum"),
        }
    }
    pub fn set_add(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_add_mul_one_zero(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.add = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("add", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("add".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("add", val); },
            _ => panic!("Expected record with field add"),
        }
    }
    pub fn set_addRecord(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_addRecord_mulRecord_oneRecord_zeroRecord(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.addRecord = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("addRecord", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("addRecord".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("addRecord", val); },
            _ => panic!("Expected record with field addRecord"),
        }
    }
    pub fn set_after(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_after_before(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.after = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("after", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("after".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("after", val); },
            _ => panic!("Expected record with field after"),
        }
    }
    pub fn set_alt(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Functor0_alt(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.alt = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("alt", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("alt".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("alt", val); },
            _ => panic!("Expected record with field alt"),
        }
    }
    pub fn set_append(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_append(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.append = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("append", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("append".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("append", val); },
            _ => panic!("Expected record with field append"),
        }
    }
    pub fn set_appendRecord(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_appendRecord(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.appendRecord = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("appendRecord", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("appendRecord".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("appendRecord", val); },
            _ => panic!("Expected record with field appendRecord"),
        }
    }
    pub fn set_apply(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Functor0_apply(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.apply = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("apply", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("apply".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("apply", val); },
            _ => panic!("Expected record with field apply"),
        }
    }
    pub fn set_b(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_a_b(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.b = Some(val);
            },
            Value::Record_a_b_c(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.b = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("b", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("b".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("b", val); },
            _ => panic!("Expected record with field b"),
        }
    }
    pub fn set_before(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_after_before(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.before = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("before", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("before".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("before", val); },
            _ => panic!("Expected record with field before"),
        }
    }
    pub fn set_bimap(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_bimap(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.bimap = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("bimap", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("bimap".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("bimap", val); },
            _ => panic!("Expected record with field bimap"),
        }
    }
    pub fn set_bind(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Apply0_bind(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.bind = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("bind", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("bind".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("bind", val); },
            _ => panic!("Expected record with field bind"),
        }
    }
    pub fn set_bottom(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Ord0_bottom_top(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.bottom = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("bottom", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("bottom".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("bottom", val); },
            _ => panic!("Expected record with field bottom"),
        }
    }
    pub fn set_bottomRecord(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_OrdRecord0_bottomRecord_topRecord(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.bottomRecord = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("bottomRecord", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("bottomRecord".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("bottomRecord", val); },
            _ => panic!("Expected record with field bottomRecord"),
        }
    }
    pub fn set_c(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_a_b_c(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.c = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("c", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("c".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("c", val); },
            _ => panic!("Expected record with field c"),
        }
    }
    pub fn set_compare(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Eq0_compare(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.compare = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("compare", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("compare".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("compare", val); },
            _ => panic!("Expected record with field compare"),
        }
    }
    pub fn set_compare1(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Eq10_compare1(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.compare1 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("compare1", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("compare1".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("compare1", val); },
            _ => panic!("Expected record with field compare1"),
        }
    }
    pub fn set_compareRecord(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_EqRecord0_compareRecord(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.compareRecord = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("compareRecord", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("compareRecord".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("compareRecord", val); },
            _ => panic!("Expected record with field compareRecord"),
        }
    }
    pub fn set_compose(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_compose(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.compose = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("compose", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("compose".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("compose", val); },
            _ => panic!("Expected record with field compose"),
        }
    }
    pub fn set_conj(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_conj_disj_ff_implies_not_tt(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.conj = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("conj", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("conj".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("conj", val); },
            _ => panic!("Expected record with field conj"),
        }
    }
    pub fn set_conjRecord(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_conjRecord_disjRecord_ffRecord_impliesRecord_notRecord_ttRecord(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.conjRecord = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("conjRecord", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("conjRecord".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("conjRecord", val); },
            _ => panic!("Expected record with field conjRecord"),
        }
    }
    pub fn set_defer(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_defer(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.defer = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("defer", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("defer".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("defer", val); },
            _ => panic!("Expected record with field defer"),
        }
    }
    pub fn set_degree(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_CommutativeRing0_degree_div_mod_kw(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.degree = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("degree", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("degree".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("degree", val); },
            _ => panic!("Expected record with field degree"),
        }
    }
    pub fn set_discard(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_discard(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.discard = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("discard", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("discard".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("discard", val); },
            _ => panic!("Expected record with field discard"),
        }
    }
    pub fn set_disj(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_conj_disj_ff_implies_not_tt(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.disj = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("disj", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("disj".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("disj", val); },
            _ => panic!("Expected record with field disj"),
        }
    }
    pub fn set_disjRecord(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_conjRecord_disjRecord_ffRecord_impliesRecord_notRecord_ttRecord(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.disjRecord = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("disjRecord", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("disjRecord".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("disjRecord", val); },
            _ => panic!("Expected record with field disjRecord"),
        }
    }
    pub fn set_div(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_CommutativeRing0_degree_div_mod_kw(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.div = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("div", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("div".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("div", val); },
            _ => panic!("Expected record with field div"),
        }
    }
    pub fn set_elem(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_elem_pos(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.elem = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("elem", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("elem".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("elem", val); },
            _ => panic!("Expected record with field elem"),
        }
    }
    pub fn set_empty(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Alt0_empty(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.empty = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("empty", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("empty".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("empty", val); },
            _ => panic!("Expected record with field empty"),
        }
    }
    pub fn set_eq(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_eq(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.eq = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("eq", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("eq".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("eq", val); },
            _ => panic!("Expected record with field eq"),
        }
    }
    pub fn set_eq1(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_eq1(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.eq1 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("eq1", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("eq1".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("eq1", val); },
            _ => panic!("Expected record with field eq1"),
        }
    }
    pub fn set_eqRecord(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_eqRecord(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.eqRecord = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("eqRecord", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("eqRecord".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("eqRecord", val); },
            _ => panic!("Expected record with field eqRecord"),
        }
    }
    pub fn set_extend(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Functor0_extend(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.extend = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("extend", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("extend".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("extend", val); },
            _ => panic!("Expected record with field extend"),
        }
    }
    pub fn set_extract(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Extend0_extract(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.extract = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("extract", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("extract".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("extract", val); },
            _ => panic!("Expected record with field extract"),
        }
    }
    pub fn set_ff(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_conj_disj_ff_implies_not_tt(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.ff = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("ff", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("ff".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("ff", val); },
            _ => panic!("Expected record with field ff"),
        }
    }
    pub fn set_ffRecord(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_conjRecord_disjRecord_ffRecord_impliesRecord_notRecord_ttRecord(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.ffRecord = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("ffRecord", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("ffRecord".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("ffRecord", val); },
            _ => panic!("Expected record with field ffRecord"),
        }
    }
    pub fn set_foldMap(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_foldMap_foldl_foldr(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.foldMap = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("foldMap", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("foldMap".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("foldMap", val); },
            _ => panic!("Expected record with field foldMap"),
        }
    }
    pub fn set_foldMap1(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Foldable0_foldMap1_foldl1_foldr1(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.foldMap1 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("foldMap1", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("foldMap1".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("foldMap1", val); },
            _ => panic!("Expected record with field foldMap1"),
        }
    }
    pub fn set_foldMapWithIndex(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Foldable0_foldMapWithIndex_foldlWithIndex_foldrWithIndex(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.foldMapWithIndex = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("foldMapWithIndex", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("foldMapWithIndex".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("foldMapWithIndex", val); },
            _ => panic!("Expected record with field foldMapWithIndex"),
        }
    }
    pub fn set_foldl(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_foldMap_foldl_foldr(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.foldl = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("foldl", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("foldl".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("foldl", val); },
            _ => panic!("Expected record with field foldl"),
        }
    }
    pub fn set_foldl1(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Foldable0_foldMap1_foldl1_foldr1(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.foldl1 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("foldl1", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("foldl1".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("foldl1", val); },
            _ => panic!("Expected record with field foldl1"),
        }
    }
    pub fn set_foldlWithIndex(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Foldable0_foldMapWithIndex_foldlWithIndex_foldrWithIndex(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.foldlWithIndex = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("foldlWithIndex", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("foldlWithIndex".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("foldlWithIndex", val); },
            _ => panic!("Expected record with field foldlWithIndex"),
        }
    }
    pub fn set_foldr(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_foldMap_foldl_foldr(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.foldr = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("foldr", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("foldr".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("foldr", val); },
            _ => panic!("Expected record with field foldr"),
        }
    }
    pub fn set_foldr1(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Foldable0_foldMap1_foldl1_foldr1(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.foldr1 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("foldr1", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("foldr1".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("foldr1", val); },
            _ => panic!("Expected record with field foldr1"),
        }
    }
    pub fn set_foldrWithIndex(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Foldable0_foldMapWithIndex_foldlWithIndex_foldrWithIndex(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.foldrWithIndex = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("foldrWithIndex", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("foldrWithIndex".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("foldrWithIndex", val); },
            _ => panic!("Expected record with field foldrWithIndex"),
        }
    }
    pub fn set_from(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_from_to(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.from = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("from", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("from".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("from", val); },
            _ => panic!("Expected record with field from"),
        }
    }
    pub fn set_head(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_head_tail(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.head = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("head", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("head".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("head", val); },
            _ => panic!("Expected record with field head"),
        }
    }
    pub fn set_identity(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Semigroupoid0_identity(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.identity = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("identity", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("identity".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("identity", val); },
            _ => panic!("Expected record with field identity"),
        }
    }
    pub fn set_imap(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_imap(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.imap = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("imap", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("imap".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("imap", val); },
            _ => panic!("Expected record with field imap"),
        }
    }
    pub fn set_implies(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_conj_disj_ff_implies_not_tt(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.implies = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("implies", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("implies".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("implies", val); },
            _ => panic!("Expected record with field implies"),
        }
    }
    pub fn set_impliesRecord(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_conjRecord_disjRecord_ffRecord_impliesRecord_notRecord_ttRecord(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.impliesRecord = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("impliesRecord", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("impliesRecord".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("impliesRecord", val); },
            _ => panic!("Expected record with field impliesRecord"),
        }
    }
    pub fn set_index(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_index_value(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.index = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("index", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("index".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("index", val); },
            _ => panic!("Expected record with field index"),
        }
    }
    pub fn set_init(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_acc_init(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.init = Some(val);
            },
            Value::Record_init(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.init = Some(val);
            },
            Value::Record_init_last(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.init = Some(val);
            },
            Value::Record_init_rest(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.init = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("init", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("init".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("init", val); },
            _ => panic!("Expected record with field init"),
        }
    }
    pub fn set_last(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_init_last(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.last = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("last", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("last".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("last", val); },
            _ => panic!("Expected record with field last"),
        }
    }
    pub fn set_map(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_map(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.map = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("map", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("map".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("map", val); },
            _ => panic!("Expected record with field map"),
        }
    }
    pub fn set_mapWithIndex(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Functor0_mapWithIndex(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.mapWithIndex = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("mapWithIndex", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("mapWithIndex".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("mapWithIndex", val); },
            _ => panic!("Expected record with field mapWithIndex"),
        }
    }
    pub fn set_mempty(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Semigroup0_mempty(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.mempty = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("mempty", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("mempty".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("mempty", val); },
            _ => panic!("Expected record with field mempty"),
        }
    }
    pub fn set_memptyRecord(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_SemigroupRecord0_memptyRecord(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.memptyRecord = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("memptyRecord", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("memptyRecord".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("memptyRecord", val); },
            _ => panic!("Expected record with field memptyRecord"),
        }
    }
    pub fn set_mod_kw(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_CommutativeRing0_degree_div_mod_kw(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.mod_kw = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("mod", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("mod".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("mod", val); },
            _ => panic!("Expected record with field mod_kw"),
        }
    }
    pub fn set_mul(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_add_mul_one_zero(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.mul = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("mul", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("mul".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("mul", val); },
            _ => panic!("Expected record with field mul"),
        }
    }
    pub fn set_mulRecord(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_addRecord_mulRecord_oneRecord_zeroRecord(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.mulRecord = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("mulRecord", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("mulRecord".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("mulRecord", val); },
            _ => panic!("Expected record with field mulRecord"),
        }
    }
    pub fn set_no(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_no_yes(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.no = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("no", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("no".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("no", val); },
            _ => panic!("Expected record with field no"),
        }
    }
    pub fn set_not(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_conj_disj_ff_implies_not_tt(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.not = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("not", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("not".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("not", val); },
            _ => panic!("Expected record with field not"),
        }
    }
    pub fn set_notRecord(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_conjRecord_disjRecord_ffRecord_impliesRecord_notRecord_ttRecord(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.notRecord = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("notRecord", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("notRecord".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("notRecord", val); },
            _ => panic!("Expected record with field notRecord"),
        }
    }
    pub fn set_one(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_add_mul_one_zero(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.one = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("one", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("one".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("one", val); },
            _ => panic!("Expected record with field one"),
        }
    }
    pub fn set_oneRecord(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_addRecord_mulRecord_oneRecord_zeroRecord(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.oneRecord = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("oneRecord", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("oneRecord".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("oneRecord", val); },
            _ => panic!("Expected record with field oneRecord"),
        }
    }
    pub fn set_pos(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_elem_pos(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.pos = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("pos", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("pos".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("pos", val); },
            _ => panic!("Expected record with field pos"),
        }
    }
    pub fn set_pure(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Apply0_pure(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.pure = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("pure", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("pure".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("pure", val); },
            _ => panic!("Expected record with field pure"),
        }
    }
    pub fn set_recip(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Ring0_recip(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.recip = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("recip", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("recip".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("recip", val); },
            _ => panic!("Expected record with field recip"),
        }
    }
    pub fn set_reflectSymbol(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_reflectSymbol(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.reflectSymbol = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("reflectSymbol", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("reflectSymbol".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("reflectSymbol", val); },
            _ => panic!("Expected record with field reflectSymbol"),
        }
    }
    pub fn set_rest(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_init_rest(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.rest = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("rest", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("rest".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("rest", val); },
            _ => panic!("Expected record with field rest"),
        }
    }
    pub fn set_sequence(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Foldable1_Functor0_sequence_traverse(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.sequence = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("sequence", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("sequence".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("sequence", val); },
            _ => panic!("Expected record with field sequence"),
        }
    }
    pub fn set_sequence1(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Foldable10_Traversable1_sequence1_traverse1(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.sequence1 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("sequence1", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("sequence1".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("sequence1", val); },
            _ => panic!("Expected record with field sequence1"),
        }
    }
    pub fn set_show(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_show(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.show = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("show", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("show".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("show", val); },
            _ => panic!("Expected record with field show"),
        }
    }
    pub fn set_showRecordFields(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_showRecordFields(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.showRecordFields = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("showRecordFields", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("showRecordFields".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("showRecordFields", val); },
            _ => panic!("Expected record with field showRecordFields"),
        }
    }
    pub fn set_state(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_state_value(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.state = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("state", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("state".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("state", val); },
            _ => panic!("Expected record with field state"),
        }
    }
    pub fn set_sub(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Semiring0_sub(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.sub = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("sub", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("sub".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("sub", val); },
            _ => panic!("Expected record with field sub"),
        }
    }
    pub fn set_subRecord(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_SemiringRecord0_subRecord(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.subRecord = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("subRecord", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("subRecord".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("subRecord", val); },
            _ => panic!("Expected record with field subRecord"),
        }
    }
    pub fn set_tail(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_head_tail(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.tail = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("tail", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("tail".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("tail", val); },
            _ => panic!("Expected record with field tail"),
        }
    }
    pub fn set_tailRecM(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Monad0_tailRecM(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.tailRecM = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("tailRecM", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("tailRecM".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("tailRecM", val); },
            _ => panic!("Expected record with field tailRecM"),
        }
    }
    pub fn set_to(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_from_to(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.to = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("to", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("to".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("to", val); },
            _ => panic!("Expected record with field to"),
        }
    }
    pub fn set_top(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Ord0_bottom_top(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.top = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("top", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("top".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("top", val); },
            _ => panic!("Expected record with field top"),
        }
    }
    pub fn set_topRecord(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_OrdRecord0_bottomRecord_topRecord(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.topRecord = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("topRecord", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("topRecord".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("topRecord", val); },
            _ => panic!("Expected record with field topRecord"),
        }
    }
    pub fn set_traverse(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Foldable1_Functor0_sequence_traverse(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.traverse = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("traverse", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("traverse".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("traverse", val); },
            _ => panic!("Expected record with field traverse"),
        }
    }
    pub fn set_traverse1(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Foldable10_Traversable1_sequence1_traverse1(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.traverse1 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("traverse1", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("traverse1".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("traverse1", val); },
            _ => panic!("Expected record with field traverse1"),
        }
    }
    pub fn set_traverseWithIndex(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_FoldableWithIndex1_FunctorWithIndex0_Traversable2_traverseWithIndex(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.traverseWithIndex = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("traverseWithIndex", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("traverseWithIndex".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("traverseWithIndex", val); },
            _ => panic!("Expected record with field traverseWithIndex"),
        }
    }
    pub fn set_tt(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_conj_disj_ff_implies_not_tt(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.tt = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("tt", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("tt".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("tt", val); },
            _ => panic!("Expected record with field tt"),
        }
    }
    pub fn set_ttRecord(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_conjRecord_disjRecord_ffRecord_impliesRecord_notRecord_ttRecord(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.ttRecord = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("ttRecord", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("ttRecord".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("ttRecord", val); },
            _ => panic!("Expected record with field ttRecord"),
        }
    }
    pub fn set_unfoldr(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_Unfoldable10_unfoldr(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.unfoldr = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("unfoldr", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("unfoldr".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("unfoldr", val); },
            _ => panic!("Expected record with field unfoldr"),
        }
    }
    pub fn set_unfoldr1(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_unfoldr1(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.unfoldr1 = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("unfoldr1", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("unfoldr1".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("unfoldr1", val); },
            _ => panic!("Expected record with field unfoldr1"),
        }
    }
    pub fn set_value(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_accum_value(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.value = Some(val);
            },
            Value::Record_index_value(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.value = Some(val);
            },
            Value::Record_state_value(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.value = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("value", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("value".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("value", val); },
            _ => panic!("Expected record with field value"),
        }
    }
    pub fn set_yes(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_no_yes(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.yes = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("yes", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("yes".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("yes", val); },
            _ => panic!("Expected record with field yes"),
        }
    }
    pub fn set_zero(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_add_mul_one_zero(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.zero = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("zero", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("zero".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("zero", val); },
            _ => panic!("Expected record with field zero"),
        }
    }
    pub fn set_zeroRecord(&mut self, val: UnknownType) {
        if matches!(self, Value::Thunk(_)) { *self = self.resolve().clone(); }
        match self {
            Value::Record_addRecord_mulRecord_oneRecord_zeroRecord(r) => {
                let mut mut_r = perceus_ptr::PerceusPtr::make_mut(r);
                mut_r.zeroRecord = Some(val);
            },
            Value::Record_a(r) => {
                perceus_ptr::PerceusPtr::make_mut(r).set_field("zeroRecord", val);
            },
            Value::DynamicRecord(r) => { perceus_ptr::PerceusPtr::make_mut(r).insert("zeroRecord".to_owned(), val); },
            Value::NativeRecord(_) | Value::NativeElement(_, _) => { *self = self.clone().__purust_set_field("zeroRecord", val); },
            _ => panic!("Expected record with field zeroRecord"),
        }
    }
}

pub type UnknownType = Value;


// Internal strings store one Rust scalar per UTF-16 code unit, in code-unit
// order. Scalars >= D800 are shifted past Rust's surrogate hole.
#[inline]
pub fn purust_char_from_code_unit(unit: u16) -> char {
    let value = unit as u32;
    char::from_u32(if value < 0xd800 { value } else { value + 0x800 }).unwrap()
}

#[inline]
pub fn purust_char_to_code_unit(value: char) -> u16 {
    let value = value as u32;
    assert!(value <= 0x107ff, "Expected an encoded UTF-16 code unit");
    (if value < 0xd800 { value } else { value - 0x800 }) as u16
}

pub fn purust_string_from_utf16(units: &[u16]) -> String {
    units.iter().copied().map(purust_char_from_code_unit).collect()
}

pub fn purust_string_to_utf16(value: &str) -> Vec<u16> {
    value.chars().map(purust_char_to_code_unit).collect()
}

pub fn purust_string_from_utf8(value: &str) -> String {
    if value.is_ascii() { return value.to_owned(); }
    value.encode_utf16().map(purust_char_from_code_unit).collect()
}

pub fn purust_string_to_utf8_lossy(value: &str) -> std::string::String {
    if value.is_ascii() { return value.to_owned(); }
    std::string::String::from_utf16_lossy(&purust_string_to_utf16(value))
}

pub mod module_values {
    use std::collections::HashMap;
    use std::panic::{catch_unwind, resume_unwind, AssertUnwindSafe};
    use std::sync::{Condvar, Mutex, OnceLock};
    use std::thread::{self, ThreadId};

    enum State { Empty, Running(ThreadId), Ready, Poisoned }
    struct Wait { owner: ThreadId, cell: usize }
    static WAITS: OnceLock<Mutex<HashMap<ThreadId, Wait>>> = OnceLock::new();

    fn waits() -> &'static Mutex<HashMap<ThreadId, Wait>> {
        WAITS.get_or_init(|| Mutex::new(HashMap::new()))
    }

    struct Waiting { thread: ThreadId }
    impl Waiting {
        // Called with this cell's state locked, so its owner cannot complete
        // between registering the edge and entering the condition-variable wait.
        fn enter(thread: ThreadId, owner: ThreadId, cell: usize) -> Option<Self> {
            let mut graph = waits().lock().unwrap();
            let mut next = owner;
            loop {
                if next == thread { return None; }
                match graph.get(&next) {
                    Some(wait) => next = wait.owner,
                    None => break,
                }
            }
            graph.insert(thread, Wait { owner, cell });
            Some(Self { thread })
        }
    }
    impl Drop for Waiting {
        fn drop(&mut self) { waits().lock().unwrap().remove(&self.thread); }
    }

    pub struct Cell<T> {
        value: OnceLock<T>,
        state: Mutex<State>,
        ready: Condvar,
    }
    impl<T> Cell<T> {
        pub const fn new() -> Self {
            Self { value: OnceLock::new(), state: Mutex::new(State::Empty), ready: Condvar::new() }
        }

        pub fn get_or_init(&self, name: &'static str, init: impl FnOnce() -> T) -> &T {
            if let Some(value) = self.value.get() { return value; }
            let current = thread::current().id();
            let key = self as *const Self as usize;
            let mut state = self.state.lock().unwrap();
            loop {
                match *state {
                    State::Ready => return self.value.get().unwrap(),
                    State::Poisoned => {
                        drop(state);
                        panic!("module value initialization previously failed: {}", name);
                    }
                    State::Running(owner) => {
                        let waiting = match Waiting::enter(current, owner, key) {
                            Some(waiting) => waiting,
                            None => {
                                drop(state);
                                panic!("cyclic module value initialization: {}", name);
                            }
                        };
                        state = self.ready.wait(state).unwrap();
                        drop(waiting);
                    }
                    State::Empty => { *state = State::Running(current); break; }
                }
            }
            drop(state);
            // No state/graph mutex is held while executing user code, cloning
            // its result, or unwinding its destructors. Failure is permanent:
            // callers never silently replay a partially executed initializer.
            let outcome = catch_unwind(AssertUnwindSafe(init));
            let failure = match outcome {
                Ok(value) => {
                    assert!(self.value.set(value).is_ok(), "module value initialized twice");
                    None
                }
                Err(error) => Some(error),
            };
            let mut state = self.state.lock().unwrap();
            *state = if failure.is_some() { State::Poisoned } else { State::Ready };
            // Remove completed dependencies before this owner can start another
            // initialization. Otherwise stale wait edges could report a cycle.
            waits().lock().unwrap().retain(|_, wait| wait.cell != key);
            self.ready.notify_all();
            drop(state);
            if let Some(error) = failure { resume_unwind(error); }
            self.value.get().unwrap()
        }
    }
}

// A concrete record owns its complete fields before entering UnknownType.
// Primitive projections copy scalars; compound values retain eager shared
// carriers. No deferred record/array construction or materialization cache.
pub trait NativeRecord: std::any::Any + 'static {
    fn get(&self, name: &str) -> Option<std::borrow::Cow<'_, Value>>;
    fn keys(&self) -> &'static [&'static str];
    fn fields(&self) -> RecordFields {
        let mut fields = RecordFields::with_capacity(self.keys().len());
        for &key in self.keys() {
            fields.push(key, self.get(key).expect("native record key").into_owned());
        }
        fields
    }
}

// Own properties retain insertion order. Enumeration puts array indices first,
// as JS Object.keys does; replacing a value never moves its property. Keys are
// shared: construction plans and repeated record shapes reuse one allocation.
#[derive(Clone, Default)]
pub struct RecordFields(Vec<(std::rc::Rc<str>, Value)>);

impl RecordFields {
    pub fn new() -> Self { Self::default() }
    pub fn with_capacity(capacity: usize) -> Self { Self(Vec::with_capacity(capacity)) }
    // The caller guarantees the name is absent; used by native construction
    // plans whose rows are duplicate-free.
    pub fn push(&mut self, name: impl Into<std::rc::Rc<str>>, value: Value) { self.0.push((name.into(), value)); }
    pub fn get(&self, name: &str) -> Option<&Value> {
        self.0.iter().find(|(key, _)| &**key == name).map(|(_, value)| value)
    }
    pub fn insert(&mut self, name: String, value: Value) -> Option<Value> {
        self.insert_shared(std::rc::Rc::from(name), value)
    }
    pub fn insert_shared(&mut self, name: std::rc::Rc<str>, value: Value) -> Option<Value> {
        if let Some((_, old)) = self.0.iter_mut().find(|(key, _)| **key == *name) {
            return Some(std::mem::replace(old, value));
        }
        self.0.push((name, value));
        None
    }
    pub fn remove(&mut self, name: &str) -> Option<Value> {
        self.0.iter().position(|(key, _)| &**key == name).map(|i| self.0.remove(i).1)
    }
    // Keep the internal order. Used where enumeration order is irrelevant.
    pub fn into_entries(self) -> Vec<(String, Value)> {
        self.0.into_iter().map(|(key, value)| (key.to_string(), value)).collect()
    }
    pub fn into_entries_shared(self) -> Vec<(std::rc::Rc<str>, Value)> { self.0 }
    pub fn entries_unsorted(&self) -> Vec<(String, Value)> {
        self.0.iter().map(|(key, value)| (key.to_string(), value.clone())).collect()
    }
    pub fn entries_unsorted_shared(&self) -> Vec<(std::rc::Rc<str>, Value)> { self.0.clone() }
    pub fn entries(&self) -> Vec<(String, Value)> {
        let mut entries: Vec<(String, Value)> = self
            .0
            .iter()
            .map(|(key, value)| (key.to_string(), value.clone()))
            .collect();
        entries.sort_by_key(|(key, _)| {
            key.parse::<u32>().ok().filter(|n| *n != u32::MAX && n.to_string() == *key)
                .map(|n| (0, n)).unwrap_or((1, 0))
        });
        entries
    }
}

// Shared mutable own-property storage used by native object FFI. Keeping the
// carrier here lets Foreign readers inspect it without a library dependency cycle.
pub struct SharedRecord(std::sync::Mutex<RecordFields>);
impl SharedRecord {
    pub fn empty() -> Self { Self(std::sync::Mutex::new(RecordFields::new())) }
    pub fn from_entries(entries: Vec<(String, Value)>) -> Self {
        let mut fields = RecordFields::new();
        for (key, value) in entries { fields.insert(key, value); }
        Self(std::sync::Mutex::new(fields))
    }
    pub fn from_entries_shared(entries: Vec<(std::rc::Rc<str>, Value)>) -> Self {
        let mut fields = RecordFields::new();
        for (key, value) in entries { fields.insert_shared(key, value); }
        Self(std::sync::Mutex::new(fields))
    }
    pub fn snapshot(&self) -> Self { Self(std::sync::Mutex::new(self.lock().clone())) }
    pub fn get(&self, key: &str) -> Option<Value> { self.lock().get(key).cloned() }
    // Snapshot selected fields under one lock. Generated read-only decoders
    // release it before descending into children, including aliased objects.
    pub fn get_many<const N: usize>(&self, keys: [&str; N]) -> [Option<Value>; N] {
        let fields = self.lock();
        std::array::from_fn(|index| fields.get(keys[index]).cloned())
    }
    pub fn entries(&self) -> Vec<(String, Value)> { self.lock().entries() }
    pub fn entries_unsorted(&self) -> Vec<(String, Value)> { self.lock().entries_unsorted() }
    pub fn entries_unsorted_shared(&self) -> Vec<(std::rc::Rc<str>, Value)> { self.lock().entries_unsorted_shared() }
    pub fn insert(&self, key: String, value: Value) -> Option<Value> { self.lock().insert(key, value) }
    pub fn remove(&self, key: &str) -> Option<Value> { self.lock().remove(key) }
    fn lock(&self) -> std::sync::MutexGuard<'_, RecordFields> {
        self.0.lock().unwrap_or_else(|poisoned| poisoned.into_inner())
    }
}

impl Value {
    // Immutable PureScript records can enter Foreign.Object through Foreign
    // readers. Keep existing object handles shared; materialize own fields
    // only when crossing from a native immutable record representation.
    pub fn __purust_foreign_object(&self) -> std::rc::Rc<SharedRecord> {
        if let Value::Class(native) = self.resolve() {
            return native.downcast_ref::<std::rc::Rc<SharedRecord>>()
                .expect("Expected a Foreign.Object handle").clone();
        }
        let fields = self.__purust_record_fields().expect("Expected an object or record");
        std::rc::Rc::new(SharedRecord::from_entries(fields.entries()))
    }
}

// All elements are constructed eagerly in a concrete Vec. Escaping elements
// carry an owning reference to that Vec and an index, not a borrowed cursor or
// a deferred decoding closure. Neither indexing nor cloning a record/class
// element allocates a per-element wrapper.
pub enum NativeItem<'a> {
    Scalar(Value),
    Record(&'a dyn NativeRecord),
    Class(&'a dyn std::any::Any),
}

pub trait NativeArray: std::any::Any + 'static {
    fn len(&self) -> usize;
    fn item(&self, index: usize) -> NativeItem<'_>;
    fn field(&self, index: usize, name: &str) -> Option<std::borrow::Cow<'_, Value>> {
        match self.item(index) { NativeItem::Record(value) => value.get(name), _ => panic!("Expected record") }
    }
}

// A thin shared owner keeps (owner, index) within 16 bytes, so adding an
// element view does not enlarge every Value (including the input JSON DOM).
// Scalar Vecs live directly here. A generated record/class Vec needs one
// extra type-erasure box per array, never one box per element.
pub enum NativeArrayOwner {
    Empty,
    Numbers(Vec<f64>),
    Booleans(Vec<bool>),
    Strings(Vec<String>),
    // Only record/class vectors enter this branch. Cache the length beside
    // the erased vector so indexing needs no virtual call or temporary item.
    Elements { values: Box<dyn NativeArray>, len: usize },
}
impl NativeArrayOwner {
    pub fn len(&self) -> usize {
        match self { Self::Empty => 0, Self::Numbers(v) => v.len(), Self::Booleans(v) => v.len(), Self::Strings(v) => v.len(), Self::Elements { len, .. } => *len }
    }
    pub fn item(&self, index: usize) -> NativeItem<'_> {
        match self {
            Self::Empty => panic!("Array index out of bounds"),
            Self::Numbers(v) => NativeItem::Scalar(Value::Number(v[index])),
            Self::Booleans(v) => NativeItem::Scalar(Value::Bool(v[index])),
            Self::Strings(v) => NativeItem::Scalar(Value::String(v[index].clone())),
            Self::Elements { values, .. } => values.item(index),
        }
    }
    pub fn record(&self, index: usize) -> Option<&dyn NativeRecord> {
        match self.item(index) { NativeItem::Record(value) => Some(value), _ => None }
    }
    pub fn field(&self, index: usize, name: &str) -> Option<std::borrow::Cow<'_, Value>> {
        match self { Self::Elements { values, .. } => values.field(index, name), _ => panic!("Expected record") }
    }
    pub fn class(&self, index: usize) -> &dyn std::any::Any {
        match self.item(index) { NativeItem::Class(value) => value, _ => panic!("Expected Class element") }
    }
}

pub struct NativeRecords<T: NativeRecord>(pub Vec<T>);
impl<T: NativeRecord> From<NativeRecords<T>> for NativeArrayOwner {
    fn from(value: NativeRecords<T>) -> Self { if value.0.is_empty() { Self::Empty } else { let len = value.0.len(); Self::Elements { values: Box::new(value), len } } }
}
impl<T: NativeRecord> NativeArray for NativeRecords<T> {
    fn len(&self) -> usize { self.0.len() }
    fn item(&self, index: usize) -> NativeItem<'_> { NativeItem::Record(&self.0[index]) }
    // One virtual call projects directly from the concrete element. Returning
    // a dyn NativeRecord first would require another virtual call per field.
    fn field(&self, index: usize, name: &str) -> Option<std::borrow::Cow<'_, Value>> { self.0[index].get(name) }
}

pub struct NativeClasses<T>(pub Vec<T>);
impl<T: std::any::Any + 'static> From<NativeClasses<T>> for NativeArrayOwner {
    fn from(value: NativeClasses<T>) -> Self { if value.0.is_empty() { Self::Empty } else { let len = value.0.len(); Self::Elements { values: Box::new(value), len } } }
}
impl<T: std::any::Any + 'static> NativeArray for NativeClasses<T> {
    fn len(&self) -> usize { self.0.len() }
    fn item(&self, index: usize) -> NativeItem<'_> { NativeItem::Class(&self.0[index]) }
}

pub trait NativeScalar: Clone + 'static { fn value(&self) -> Value; }
impl NativeScalar for f64 { fn value(&self) -> Value { Value::Number(*self) } }
impl NativeScalar for bool { fn value(&self) -> Value { Value::Bool(*self) } }
impl NativeScalar for String { fn value(&self) -> Value { Value::String(self.clone()) } }
pub struct NativeScalars<T: NativeScalar>(pub Vec<T>);
impl From<NativeScalars<f64>> for NativeArrayOwner {
    fn from(value: NativeScalars<f64>) -> Self { Self::Numbers(value.0) }
}
impl From<NativeScalars<bool>> for NativeArrayOwner {
    fn from(value: NativeScalars<bool>) -> Self { Self::Booleans(value.0) }
}
impl From<NativeScalars<String>> for NativeArrayOwner {
    fn from(value: NativeScalars<String>) -> Self { Self::Strings(value.0) }
}
impl<T: NativeScalar> NativeArray for NativeScalars<T> {
    fn len(&self) -> usize { self.0.len() }
    fn item(&self, index: usize) -> NativeItem<'_> { NativeItem::Scalar(self.0[index].value()) }
}

#[inline]
pub fn native_array_item(owner: &std::rc::Rc<NativeArrayOwner>, index: usize) -> Value {
    match owner.as_ref() {
        NativeArrayOwner::Elements { len, .. } => {
            assert!(index < *len, "Array index out of bounds");
            Value::NativeElement(owner.clone(), index)
        }
        _ => match owner.item(index) {
            NativeItem::Scalar(value) => value,
            _ => unreachable!("record/class vectors have an erased owner"),
        },
    }
}

// The common FFI traversal view preserves the backing representation. Only
// callers explicitly requesting unwrap_array allocate a Vec of Value views.
pub struct ArrayItems { value: IntItems, front: usize, back: usize }
impl std::iter::Iterator for ArrayItems {
    type Item = Value;
    #[inline]
    fn next(&mut self) -> Option<Value> {
        if self.front == self.back { return None; }
        let value = self.value.raw(self.front);
        self.front += 1;
        Some(value)
    }
    #[inline]
    fn size_hint(&self) -> (usize, Option<usize>) {
        let length = self.back - self.front;
        (length, Some(length))
    }
}
impl std::iter::DoubleEndedIterator for ArrayItems {
    #[inline]
    fn next_back(&mut self) -> Option<Value> {
        if self.front == self.back { return None; }
        self.back -= 1;
        Some(self.value.raw(self.back))
    }
}
impl std::iter::ExactSizeIterator for ArrayItems {}
impl Value {
    #[inline]
    pub fn array_iter(&self) -> ArrayItems {
        let value = IntItems::from(self);
        let back = value.len();
        ArrayItems { value, front: 0, back }
    }
}
pub fn mk_unit(_val: ()) -> UnknownType { Value::Unit }
    #[inline(always)]
pub fn mk_int(val: i64) -> UnknownType { Value::Int(val) }
    #[inline(always)]
pub fn mk_bool(val: bool) -> UnknownType { Value::Bool(val) }
    #[inline(always)]
pub fn mk_number(val: f64) -> UnknownType { Value::Number(val) }
pub fn mk_string(val: &str) -> UnknownType { Value::String(val.to_string()) }
pub fn mk_char(val: char) -> UnknownType { Value::Char(val) }
    #[inline(always)]
pub fn mk_array(val: Vec<UnknownType>) -> UnknownType { Value::Array(std::rc::Rc::new(val)) }

    #[inline(always)]
pub fn mk_int_array(val: Vec<i64>) -> UnknownType { Value::IntArray(std::rc::Rc::new(val)) }

pub trait Repr: Sized + Clone {
    fn from_value(value: &Value) -> Self;
    fn from_owned(value: Value) -> Self { Self::from_value(&value) }
    fn from_int(value: i64) -> Self;
    fn into_value(self) -> Value;
}
impl Repr for Value {
    #[inline(always)]
    fn from_value(value: &Value) -> Value { value.clone() }
    fn from_owned(value: Value) -> Value { value }
    #[inline(always)]
    fn from_int(value: i64) -> Value { Value::Int(value) }
    #[inline(always)]
    fn into_value(self) -> Value { self }
}
impl Repr for i64 {
    #[inline(always)]
    fn from_value(value: &Value) -> i64 { value.unwrap_int() }
    #[inline(always)]
    fn from_int(value: i64) -> i64 { value }
    #[inline(always)]
    fn into_value(self) -> Value { mk_int(self) }
}
impl Repr for f64 {
    #[inline(always)]
    fn from_value(value: &Value) -> f64 { value.unwrap_number() }
    #[inline(always)]
    fn from_int(value: i64) -> f64 { value as f64 }
    #[inline(always)]
    fn into_value(self) -> Value { mk_number(self) }
}
impl Repr for bool {
    #[inline(always)]
    fn from_value(value: &Value) -> bool { value.unwrap_bool() }
    #[inline(always)]
    fn from_int(value: i64) -> bool { value != 0 }
    #[inline(always)]
    fn into_value(self) -> Value { mk_bool(self) }
}
impl Repr for char {
    #[inline(always)]
    fn from_value(value: &Value) -> char { value.unwrap_char() }
    #[inline(always)]
    fn from_int(value: i64) -> char { std::char::from_u32(value as u32).unwrap_or('\0') }
    #[inline(always)]
    fn into_value(self) -> Value { mk_char(self) }
}

pub enum IntItems {
    Boxed(std::rc::Rc<Vec<UnknownType>>),
    Ints(std::rc::Rc<Vec<i64>>),
    Native(std::rc::Rc<NativeArrayOwner>),
}
impl IntItems {
    #[inline]
    pub fn from(xs: &Value) -> IntItems {
        match xs.resolve() {
            Value::Array(v) => IntItems::Boxed(v.clone()),
            Value::IntArray(v) => IntItems::Ints(v.clone()),
            Value::NativeArray(v) => IntItems::Native(v.clone()),
            _ => panic!("Expected Array"),
        }
    }
    #[inline]
    pub fn len(&self) -> usize {
        match self { IntItems::Boxed(v) => v.len(), IntItems::Ints(v) => v.len(), IntItems::Native(v) => v.len() }
    }
    #[inline]
    pub fn raw(&self, index: usize) -> UnknownType {
        match self { IntItems::Boxed(v) => v[index].clone(), IntItems::Ints(v) => Value::Int(v[index]), IntItems::Native(v) => native_array_item(v, index) }
    }
    pub fn item<A: Repr>(&self, index: usize) -> A {
        match self { IntItems::Boxed(v) => A::from_value(&v[index]), IntItems::Ints(v) => A::from_int(v[index]), IntItems::Native(v) => A::from_owned(native_array_item(v, index)) }
    }
    pub fn int_at(&self, index: usize) -> i64 {
        match self { IntItems::Boxed(v) => v[index].unwrap_int(), IntItems::Ints(v) => v[index], IntItems::Native(v) => native_array_item(v, index).unwrap_int() }
    }
}

#[derive(Clone, Default)]
pub struct Thunk {
    pub value: std::sync::OnceLock<Value>,
}

#[derive(Clone, Default)]
pub struct Record_a {
    pub tag: &'static str,
    pub vals: Option<std::rc::Rc<Vec<UnknownType>>>,
    pub call: Option<Func1<UnknownType, UnknownType>>,
    pub fields: Vec<(String, UnknownType)>,
}

impl Record_a {
    #[inline(always)]
    pub fn get_field(&self, name: &str) -> Option<&UnknownType> {
        self.fields.iter().find(|(key, _)| key == name).map(|(_, value)| value)
    }
    #[inline(always)]
    pub fn set_field(&mut self, name: &str, value: UnknownType) {
        match self.fields.iter_mut().find(|(key, _)| key == name) {
            Some(slot) => slot.1 = value,
            None => self.fields.push((name.to_owned(), value)),
        }
    }
    #[inline(always)]
    pub fn from_fields(fields: Vec<(&str, UnknownType)>) -> Self {
        let mut record = Self::default();
        for (name, value) in fields {
            record.set_field(name, value);
        }
        record
    }
}

#[derive(Clone, Default)]
pub struct Record_Alt0_empty {
    pub empty: Option<UnknownType>,
    pub Alt0: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_Alternative1_Monad0 {
    pub Monad0: Option<UnknownType>,
    pub Alternative1: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_Applicative0_Bind1 {
    pub Applicative0: Option<UnknownType>,
    pub Bind1: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_Applicative0_Plus1 {
    pub Applicative0: Option<UnknownType>,
    pub Plus1: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_Apply0_bind {
    pub bind: Option<UnknownType>,
    pub Apply0: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_Apply0_pure {
    pub pure: Option<UnknownType>,
    pub Apply0: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_Coercible0 {
    pub Coercible0: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_CommutativeRing0_degree_div_mod_kw {
    pub degree: Option<UnknownType>,
    pub div: Option<UnknownType>,
    pub mod_kw: Option<UnknownType>,
    pub CommutativeRing0: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_DivisionRing1_EuclideanRing0 {
    pub EuclideanRing0: Option<UnknownType>,
    pub DivisionRing1: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_Eq0_compare {
    pub compare: Option<UnknownType>,
    pub Eq0: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_Eq10_compare1 {
    pub compare1: Option<UnknownType>,
    pub Eq10: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_EqRecord0_compareRecord {
    pub compareRecord: Option<UnknownType>,
    pub EqRecord0: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_Extend0_extract {
    pub extract: Option<UnknownType>,
    pub Extend0: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_Foldable0_foldMap1_foldl1_foldr1 {
    pub Foldable0: Option<UnknownType>,
    pub foldMap1: Option<UnknownType>,
    pub foldl1: Option<UnknownType>,
    pub foldr1: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_Foldable0_foldMapWithIndex_foldlWithIndex_foldrWithIndex {
    pub foldrWithIndex: Option<UnknownType>,
    pub foldlWithIndex: Option<UnknownType>,
    pub foldMapWithIndex: Option<UnknownType>,
    pub Foldable0: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_Foldable1_Functor0_sequence_traverse {
    pub traverse: Option<UnknownType>,
    pub sequence: Option<UnknownType>,
    pub Functor0: Option<UnknownType>,
    pub Foldable1: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_Foldable10_Traversable1_sequence1_traverse1 {
    pub traverse1: Option<UnknownType>,
    pub sequence1: Option<UnknownType>,
    pub Foldable10: Option<UnknownType>,
    pub Traversable1: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_FoldableWithIndex1_FunctorWithIndex0_Traversable2_traverseWithIndex {
    pub traverseWithIndex: Option<UnknownType>,
    pub FunctorWithIndex0: Option<UnknownType>,
    pub FoldableWithIndex1: Option<UnknownType>,
    pub Traversable2: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_Functor0_alt {
    pub alt: Option<UnknownType>,
    pub Functor0: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_Functor0_apply {
    pub apply: Option<UnknownType>,
    pub Functor0: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_Functor0_extend {
    pub extend: Option<UnknownType>,
    pub Functor0: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_Functor0_mapWithIndex {
    pub mapWithIndex: Option<UnknownType>,
    pub Functor0: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_HeytingAlgebra0 {
    pub HeytingAlgebra0: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_HeytingAlgebraRecord0 {
    pub HeytingAlgebraRecord0: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_Monad0_tailRecM {
    pub tailRecM: Option<UnknownType>,
    pub Monad0: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_Ord0_bottom_top {
    pub Ord0: Option<UnknownType>,
    pub bottom: Option<UnknownType>,
    pub top: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_OrdRecord0_bottomRecord_topRecord {
    pub topRecord: Option<UnknownType>,
    pub bottomRecord: Option<UnknownType>,
    pub OrdRecord0: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_Ring0 {
    pub Ring0: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_Ring0_recip {
    pub recip: Option<UnknownType>,
    pub Ring0: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_RingRecord0 {
    pub RingRecord0: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_Semigroup0_mempty {
    pub mempty: Option<UnknownType>,
    pub Semigroup0: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_SemigroupRecord0_memptyRecord {
    pub memptyRecord: Option<UnknownType>,
    pub SemigroupRecord0: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_Semigroupoid0_identity {
    pub identity: Option<UnknownType>,
    pub Semigroupoid0: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_Semiring0_sub {
    pub sub: Option<UnknownType>,
    pub Semiring0: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_SemiringRecord0_subRecord {
    pub subRecord: Option<UnknownType>,
    pub SemiringRecord0: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_Unfoldable10_unfoldr {
    pub unfoldr: Option<UnknownType>,
    pub Unfoldable10: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_a_b {
    pub a: Option<UnknownType>,
    pub b: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_a_b_c {
    pub a: Option<UnknownType>,
    pub b: Option<UnknownType>,
    pub c: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_acc {
    pub acc: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_acc_init {
    pub init: Option<UnknownType>,
    pub acc: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_accum_value {
    pub accum: Option<UnknownType>,
    pub value: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_add_mul_one_zero {
    pub add: Option<UnknownType>,
    pub mul: Option<UnknownType>,
    pub one: Option<UnknownType>,
    pub zero: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_addRecord_mulRecord_oneRecord_zeroRecord {
    pub addRecord: Option<UnknownType>,
    pub mulRecord: Option<UnknownType>,
    pub oneRecord: Option<UnknownType>,
    pub zeroRecord: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_after_before {
    pub before: Option<UnknownType>,
    pub after: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_append {
    pub append: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_appendRecord {
    pub appendRecord: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_bimap {
    pub bimap: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_compose {
    pub compose: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_conj_disj_ff_implies_not_tt {
    pub conj: Option<UnknownType>,
    pub disj: Option<UnknownType>,
    pub ff: Option<UnknownType>,
    pub implies: Option<UnknownType>,
    pub not: Option<UnknownType>,
    pub tt: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_conjRecord_disjRecord_ffRecord_impliesRecord_notRecord_ttRecord {
    pub conjRecord: Option<UnknownType>,
    pub disjRecord: Option<UnknownType>,
    pub ffRecord: Option<UnknownType>,
    pub impliesRecord: Option<UnknownType>,
    pub notRecord: Option<UnknownType>,
    pub ttRecord: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_defer {
    pub defer: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_discard {
    pub discard: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_elem_pos {
    pub elem: Option<UnknownType>,
    pub pos: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_eq {
    pub eq: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_eq1 {
    pub eq1: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_eqRecord {
    pub eqRecord: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_foldMap_foldl_foldr {
    pub foldMap: Option<UnknownType>,
    pub foldl: Option<UnknownType>,
    pub foldr: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_from_to {
    pub to: Option<UnknownType>,
    pub from: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_head_tail {
    pub head: Option<UnknownType>,
    pub tail: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_imap {
    pub imap: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_index_value {
    pub index: Option<UnknownType>,
    pub value: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_init {
    pub init: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_init_last {
    pub init: Option<UnknownType>,
    pub last: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_init_rest {
    pub init: Option<UnknownType>,
    pub rest: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_map {
    pub map: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_no_yes {
    pub yes: Option<UnknownType>,
    pub no: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_reflectSymbol {
    pub reflectSymbol: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_show {
    pub show: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_showRecordFields {
    pub showRecordFields: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_state_value {
    pub state: Option<UnknownType>,
    pub value: Option<UnknownType>,
}

#[derive(Clone, Default)]
pub struct Record_unfoldr1 {
    pub unfoldr1: Option<UnknownType>,
}



#[derive(Clone)]
pub enum Func1<T1, R> {
    Static(fn(T1) -> R),
    Shared(std::rc::Rc<dyn Fn(T1) -> R>),
}

impl<T1: 'static, R: 'static> std::ops::Deref for Func1<T1, R> {
    type Target = dyn Fn(T1) -> R;
    #[inline(always)]
    fn deref(&self) -> &Self::Target {
        match self {
            Func1::Static(f) => f,
            Func1::Shared(rc) => rc.as_ref(),
        }
    }
}

#[derive(Clone)]
pub enum Func2<T1, T2, R> {
    Static(fn(T1, T2) -> R),
    Shared(std::rc::Rc<dyn Fn(T1, T2) -> R>),
}

impl<T1: 'static, T2: 'static, R: 'static> std::ops::Deref for Func2<T1, T2, R> {
    type Target = dyn Fn(T1, T2) -> R;
    #[inline(always)]
    fn deref(&self) -> &Self::Target {
        match self {
            Func2::Static(f) => f,
            Func2::Shared(rc) => rc.as_ref(),
        }
    }
}

#[derive(Clone)]
pub enum Func3<T1, T2, T3, R> {
    Static(fn(T1, T2, T3) -> R),
    Shared(std::rc::Rc<dyn Fn(T1, T2, T3) -> R>),
}

impl<T1: 'static, T2: 'static, T3: 'static, R: 'static> std::ops::Deref for Func3<T1, T2, T3, R> {
    type Target = dyn Fn(T1, T2, T3) -> R;
    #[inline(always)]
    fn deref(&self) -> &Self::Target {
        match self {
            Func3::Static(f) => f,
            Func3::Shared(rc) => rc.as_ref(),
        }
    }
}

#[derive(Clone)]
pub enum Func4<T1, T2, T3, T4, R> {
    Static(fn(T1, T2, T3, T4) -> R),
    Shared(std::rc::Rc<dyn Fn(T1, T2, T3, T4) -> R>),
}

impl<T1: 'static, T2: 'static, T3: 'static, T4: 'static, R: 'static> std::ops::Deref for Func4<T1, T2, T3, T4, R> {
    type Target = dyn Fn(T1, T2, T3, T4) -> R;
    #[inline(always)]
    fn deref(&self) -> &Self::Target {
        match self {
            Func4::Static(f) => f,
            Func4::Shared(rc) => rc.as_ref(),
        }
    }
}

#[derive(Clone)]
pub enum Func5<T1, T2, T3, T4, T5, R> {
    Static(fn(T1, T2, T3, T4, T5) -> R),
    Shared(std::rc::Rc<dyn Fn(T1, T2, T3, T4, T5) -> R>),
}

impl<T1: 'static, T2: 'static, T3: 'static, T4: 'static, T5: 'static, R: 'static> std::ops::Deref for Func5<T1, T2, T3, T4, T5, R> {
    type Target = dyn Fn(T1, T2, T3, T4, T5) -> R;
    #[inline(always)]
    fn deref(&self) -> &Self::Target {
        match self {
            Func5::Static(f) => f,
            Func5::Shared(rc) => rc.as_ref(),
        }
    }
}

#[derive(Clone)]
pub enum Func6<T1, T2, T3, T4, T5, T6, R> {
    Static(fn(T1, T2, T3, T4, T5, T6) -> R),
    Shared(std::rc::Rc<dyn Fn(T1, T2, T3, T4, T5, T6) -> R>),
}

impl<T1: 'static, T2: 'static, T3: 'static, T4: 'static, T5: 'static, T6: 'static, R: 'static> std::ops::Deref for Func6<T1, T2, T3, T4, T5, T6, R> {
    type Target = dyn Fn(T1, T2, T3, T4, T5, T6) -> R;
    #[inline(always)]
    fn deref(&self) -> &Self::Target {
        match self {
            Func6::Static(f) => f,
            Func6::Shared(rc) => rc.as_ref(),
        }
    }
}

#[derive(Clone)]
pub enum Func7<T1, T2, T3, T4, T5, T6, T7, R> {
    Static(fn(T1, T2, T3, T4, T5, T6, T7) -> R),
    Shared(std::rc::Rc<dyn Fn(T1, T2, T3, T4, T5, T6, T7) -> R>),
}

impl<T1: 'static, T2: 'static, T3: 'static, T4: 'static, T5: 'static, T6: 'static, T7: 'static, R: 'static> std::ops::Deref for Func7<T1, T2, T3, T4, T5, T6, T7, R> {
    type Target = dyn Fn(T1, T2, T3, T4, T5, T6, T7) -> R;
    #[inline(always)]
    fn deref(&self) -> &Self::Target {
        match self {
            Func7::Static(f) => f,
            Func7::Shared(rc) => rc.as_ref(),
        }
    }
}

#[derive(Clone)]
pub enum Func8<T1, T2, T3, T4, T5, T6, T7, T8, R> {
    Static(fn(T1, T2, T3, T4, T5, T6, T7, T8) -> R),
    Shared(std::rc::Rc<dyn Fn(T1, T2, T3, T4, T5, T6, T7, T8) -> R>),
}

impl<T1: 'static, T2: 'static, T3: 'static, T4: 'static, T5: 'static, T6: 'static, T7: 'static, T8: 'static, R: 'static> std::ops::Deref for Func8<T1, T2, T3, T4, T5, T6, T7, T8, R> {
    type Target = dyn Fn(T1, T2, T3, T4, T5, T6, T7, T8) -> R;
    #[inline(always)]
    fn deref(&self) -> &Self::Target {
        match self {
            Func8::Static(f) => f,
            Func8::Shared(rc) => rc.as_ref(),
        }
    }
}

#[derive(Clone)]
pub enum Func9<T1, T2, T3, T4, T5, T6, T7, T8, T9, R> {
    Static(fn(T1, T2, T3, T4, T5, T6, T7, T8, T9) -> R),
    Shared(std::rc::Rc<dyn Fn(T1, T2, T3, T4, T5, T6, T7, T8, T9) -> R>),
}

impl<T1: 'static, T2: 'static, T3: 'static, T4: 'static, T5: 'static, T6: 'static, T7: 'static, T8: 'static, T9: 'static, R: 'static> std::ops::Deref for Func9<T1, T2, T3, T4, T5, T6, T7, T8, T9, R> {
    type Target = dyn Fn(T1, T2, T3, T4, T5, T6, T7, T8, T9) -> R;
    #[inline(always)]
    fn deref(&self) -> &Self::Target {
        match self {
            Func9::Static(f) => f,
            Func9::Shared(rc) => rc.as_ref(),
        }
    }
}

#[derive(Clone)]
pub enum Func10<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, R> {
    Static(fn(T1, T2, T3, T4, T5, T6, T7, T8, T9, T10) -> R),
    Shared(std::rc::Rc<dyn Fn(T1, T2, T3, T4, T5, T6, T7, T8, T9, T10) -> R>),
}

impl<T1: 'static, T2: 'static, T3: 'static, T4: 'static, T5: 'static, T6: 'static, T7: 'static, T8: 'static, T9: 'static, T10: 'static, R: 'static> std::ops::Deref for Func10<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, R> {
    type Target = dyn Fn(T1, T2, T3, T4, T5, T6, T7, T8, T9, T10) -> R;
    #[inline(always)]
    fn deref(&self) -> &Self::Target {
        match self {
            Func10::Static(f) => f,
            Func10::Shared(rc) => rc.as_ref(),
        }
    }
}

#[derive(Clone)]
pub enum Func11<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, R> {
    Static(fn(T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11) -> R),
    Shared(std::rc::Rc<dyn Fn(T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11) -> R>),
}

impl<T1: 'static, T2: 'static, T3: 'static, T4: 'static, T5: 'static, T6: 'static, T7: 'static, T8: 'static, T9: 'static, T10: 'static, T11: 'static, R: 'static> std::ops::Deref for Func11<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, R> {
    type Target = dyn Fn(T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11) -> R;
    #[inline(always)]
    fn deref(&self) -> &Self::Target {
        match self {
            Func11::Static(f) => f,
            Func11::Shared(rc) => rc.as_ref(),
        }
    }
}

#[derive(Clone)]
pub enum Func12<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, R> {
    Static(fn(T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12) -> R),
    Shared(std::rc::Rc<dyn Fn(T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12) -> R>),
}

impl<T1: 'static, T2: 'static, T3: 'static, T4: 'static, T5: 'static, T6: 'static, T7: 'static, T8: 'static, T9: 'static, T10: 'static, T11: 'static, T12: 'static, R: 'static> std::ops::Deref for Func12<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, R> {
    type Target = dyn Fn(T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12) -> R;
    #[inline(always)]
    fn deref(&self) -> &Self::Target {
        match self {
            Func12::Static(f) => f,
            Func12::Shared(rc) => rc.as_ref(),
        }
    }
}



pub mod typed {
    use crate::*;
    #[inline(always)]
    pub fn foldl<A: Repr, B: Repr, F: FnMut(B, A) -> B>(xs: Value, init: B, mut f: F) -> B {
        let items = IntItems::from(&xs);
        let mut acc = init;
        for i in 0..items.len() { acc = f(acc, items.item::<A>(i)); }
        acc
    }
    #[inline(always)]
    pub fn foldr<A: Repr, B: Repr, F: FnMut(A, B) -> B>(xs: Value, init: B, mut f: F) -> B {
        let items = IntItems::from(&xs);
        let mut acc = init;
        for i in (0..items.len()).rev() { acc = f(items.item::<A>(i), acc); }
        acc
    }
    #[inline(always)]
    pub fn filter<A: Repr, P: FnMut(A) -> bool>(xs: Value, mut p: P) -> Value {
        let items = IntItems::from(&xs);
        let mut result = Vec::with_capacity(items.len());
        for i in 0..items.len() {
            let value = items.item::<A>(i);
            if p(value.clone()) { result.push(items.raw(i)); }
        }
        mk_array(result)
    }
    #[inline(always)]
    pub fn length_range(start: i64, end: i64) -> i64 {
        if start <= end { end.wrapping_sub(start).wrapping_add(1) } else { start.wrapping_sub(end).wrapping_add(1) }
    }
    #[inline(always)]
    pub fn filter_range<A: Repr, P: FnMut(A) -> bool>(start: i64, end: i64, mut p: P) -> Value {
        let mut result: Vec<UnknownType> = Vec::new();
        if start <= end {
            let mut i = start;
            while i < end { if p(A::from_int(i)) { result.push(Value::Int(i)); } i += 1; }
            if p(A::from_int(end)) { result.push(Value::Int(end)); }
        } else {
            let mut i = start;
            while i > end { if p(A::from_int(i)) { result.push(Value::Int(i)); } i -= 1; }
            if p(A::from_int(end)) { result.push(Value::Int(end)); }
        }
        mk_array(result)
    }
    #[inline(always)]
    pub fn foldl_range<A: Repr, B: Repr, F: FnMut(B, A) -> B>(start: i64, end: i64, init: B, mut f: F) -> B {
        let mut acc = init;
        if start <= end {
            let mut i = start;
            while i < end { acc = f(acc, A::from_int(i)); i += 1; }
            f(acc, A::from_int(end))
        } else {
            let mut i = start;
            while i > end { acc = f(acc, A::from_int(i)); i -= 1; }
            f(acc, A::from_int(end))
        }
    }
    #[inline(always)]
    pub fn foldl_filter<A: Repr, B: Repr, P: FnMut(A) -> bool, F: FnMut(B, A) -> B>(xs: Value, init: B, mut p: P, mut f: F) -> B {
        let items = IntItems::from(&xs);
        let mut acc = init;
        for i in 0..items.len() {
            let value = items.item::<A>(i);
            if p(value.clone()) { acc = f(acc, value); }
        }
        acc
    }
    #[inline(always)]
    pub fn foldl_filter_range<A: Repr, B: Repr, P: FnMut(A) -> bool, F: FnMut(B, A) -> B>(start: i64, end: i64, init: B, mut p: P, mut f: F) -> B {
        let mut acc = init;
        if start <= end {
            let mut i = start;
            while i < end { let value = A::from_int(i); if p(value.clone()) { acc = f(acc, value); } i += 1; }
            let value = A::from_int(end); if p(value.clone()) { acc = f(acc, value); }
            acc
        } else {
            let mut i = start;
            while i > end { let value = A::from_int(i); if p(value.clone()) { acc = f(acc, value); } i -= 1; }
            let value = A::from_int(end); if p(value.clone()) { acc = f(acc, value); }
            acc
        }
    }
    #[inline(always)]
    pub fn sum_range(start: i64, end: i64, init: i64) -> i64 {
        let mut a0 = init; let mut a1 = 0i64; let mut a2 = 0i64; let mut a3 = 0i64;
        let mut i = start;
        if start <= end {
            while i + 3 <= end { a0 += i; a1 += i + 1; a2 += i + 2; a3 += i + 3; i += 4; }
            while i <= end { a0 += i; i += 1; }
        } else {
            while i - 3 >= end { a0 += i; a1 += i - 1; a2 += i - 2; a3 += i - 3; i -= 4; }
            while i >= end { a0 += i; i -= 1; }
        }
        (a0 + a1) + (a2 + a3)
    }
    #[inline(always)]
    pub fn sum_filter_range<P: FnMut(i64) -> bool>(start: i64, end: i64, init: i64, mut p: P) -> i64 {
        let mut a0 = init; let mut a1 = 0i64; let mut a2 = 0i64; let mut a3 = 0i64;
        let mut i = start;
        if start <= end {
            while i + 3 <= end {
                if p(i) { a0 += i; } if p(i + 1) { a1 += i + 1; }
                if p(i + 2) { a2 += i + 2; } if p(i + 3) { a3 += i + 3; }
                i += 4;
            }
            while i <= end { if p(i) { a0 += i; } i += 1; }
        } else {
            while i - 3 >= end {
                if p(i) { a0 += i; } if p(i - 1) { a1 += i - 1; }
                if p(i - 2) { a2 += i - 2; } if p(i - 3) { a3 += i - 3; }
                i -= 4;
            }
            while i >= end { if p(i) { a0 += i; } i -= 1; }
        }
        (a0 + a1) + (a2 + a3)
    }
    #[inline(always)]
    pub fn product_range(start: i64, end: i64, init: i64) -> i64 {
        let mut a0 = init; let mut a1 = 1i64; let mut a2 = 1i64; let mut a3 = 1i64;
        let mut i = start;
        if start <= end {
            while i + 3 <= end { a0 *= i; a1 *= i + 1; a2 *= i + 2; a3 *= i + 3; i += 4; }
            while i <= end { a0 *= i; i += 1; }
        } else {
            while i - 3 >= end { a0 *= i; a1 *= i - 1; a2 *= i - 2; a3 *= i - 3; i -= 4; }
            while i >= end { a0 *= i; i -= 1; }
        }
        (a0 * a1) * (a2 * a3)
    }
    #[inline(always)]
    pub fn product_filter_range<P: FnMut(i64) -> bool>(start: i64, end: i64, init: i64, mut p: P) -> i64 {
        let mut a0 = init; let mut a1 = 1i64; let mut a2 = 1i64; let mut a3 = 1i64;
        let mut i = start;
        if start <= end {
            while i + 3 <= end {
                if p(i) { a0 *= i; } if p(i + 1) { a1 *= i + 1; }
                if p(i + 2) { a2 *= i + 2; } if p(i + 3) { a3 *= i + 3; }
                i += 4;
            }
            while i <= end { if p(i) { a0 *= i; } i += 1; }
        } else {
            while i - 3 >= end {
                if p(i) { a0 *= i; } if p(i - 1) { a1 *= i - 1; }
                if p(i - 2) { a2 *= i - 2; } if p(i - 3) { a3 *= i - 3; }
                i -= 4;
            }
            while i >= end { if p(i) { a0 *= i; } i -= 1; }
        }
        (a0 * a1) * (a2 * a3)
    }
    #[inline(always)]
    pub fn count_filter_array<A: Repr, P: FnMut(A) -> bool>(xs: Value, mut p: P) -> i64 {
        let items = IntItems::from(&xs);
        let mut count = 0i64;
        for i in 0..items.len() { if p(items.item::<A>(i)) { count += 1; } }
        count
    }
    #[inline(always)]
    pub fn count_filter_range<A: Repr, P: FnMut(A) -> bool>(start: i64, end: i64, mut p: P) -> i64 {
        let mut count = 0i64;
        if start <= end {
            let mut i = start;
            while i < end { if p(A::from_int(i)) { count += 1; } i += 1; }
            if p(A::from_int(end)) { count += 1; }
        } else {
            let mut i = start;
            while i > end { if p(A::from_int(i)) { count += 1; } i -= 1; }
            if p(A::from_int(end)) { count += 1; }
        }
        count
    }
    #[inline(always)]
    pub fn sum_array(xs: Value, init: i64) -> i64 {
        let items = IntItems::from(&xs);
        let mut a0 = init; let mut a1 = 0i64; let mut a2 = 0i64; let mut a3 = 0i64;
        let mut i = 0usize;
        while i + 4 <= items.len() {
            a0 += items.int_at(i); a1 += items.int_at(i + 1);
            a2 += items.int_at(i + 2); a3 += items.int_at(i + 3);
            i += 4;
        }
        while i < items.len() { a0 += items.int_at(i); i += 1; }
        (a0 + a1) + (a2 + a3)
    }
    #[inline(always)]
    pub fn product_array(xs: Value, init: i64) -> i64 {
        let items = IntItems::from(&xs);
        let mut a0 = init; let mut a1 = 1i64; let mut a2 = 1i64; let mut a3 = 1i64;
        let mut i = 0usize;
        while i + 4 <= items.len() {
            a0 *= items.int_at(i); a1 *= items.int_at(i + 1);
            a2 *= items.int_at(i + 2); a3 *= items.int_at(i + 3);
            i += 4;
        }
        while i < items.len() { a0 *= items.int_at(i); i += 1; }
        (a0 * a1) * (a2 * a3)
    }
    #[inline(always)]
    pub fn sum_filter_array<P: FnMut(i64) -> bool>(xs: Value, init: i64, mut p: P) -> i64 {
        let items = IntItems::from(&xs);
        let mut a0 = init; let mut a1 = 0i64; let mut a2 = 0i64; let mut a3 = 0i64;
        let mut i = 0usize;
        while i + 4 <= items.len() {
            let v0 = items.int_at(i); if p(v0) { a0 += v0; }
            let v1 = items.int_at(i + 1); if p(v1) { a1 += v1; }
            let v2 = items.int_at(i + 2); if p(v2) { a2 += v2; }
            let v3 = items.int_at(i + 3); if p(v3) { a3 += v3; }
            i += 4;
        }
        while i < items.len() { let v = items.int_at(i); if p(v) { a0 += v; } i += 1; }
        (a0 + a1) + (a2 + a3)
    }
    #[inline(always)]
    pub fn product_filter_array<P: FnMut(i64) -> bool>(xs: Value, init: i64, mut p: P) -> i64 {
        let items = IntItems::from(&xs);
        let mut a0 = init; let mut a1 = 1i64; let mut a2 = 1i64; let mut a3 = 1i64;
        let mut i = 0usize;
        while i + 4 <= items.len() {
            let v0 = items.int_at(i); if p(v0) { a0 *= v0; }
            let v1 = items.int_at(i + 1); if p(v1) { a1 *= v1; }
            let v2 = items.int_at(i + 2); if p(v2) { a2 *= v2; }
            let v3 = items.int_at(i + 3); if p(v3) { a3 *= v3; }
            i += 4;
        }
        while i < items.len() { let v = items.int_at(i); if p(v) { a0 *= v; } i += 1; }
        (a0 * a1) * (a2 * a3)
    }
    #[inline(always)]
    pub fn any_array<A: Repr, P: FnMut(A) -> bool>(xs: Value, mut p: P) -> bool {
        let items = IntItems::from(&xs);
        for i in 0..items.len() { if p(items.item::<A>(i)) { return true; } }
        false
    }
    #[inline(always)]
    pub fn all_array<A: Repr, P: FnMut(A) -> bool>(xs: Value, mut p: P) -> bool {
        let items = IntItems::from(&xs);
        for i in 0..items.len() { if !p(items.item::<A>(i)) { return false; } }
        true
    }
    #[inline(always)]
    pub fn any_range<A: Repr, P: FnMut(A) -> bool>(start: i64, end: i64, mut p: P) -> bool {
        if start <= end {
            let mut i = start;
            while i < end { if p(A::from_int(i)) { return true; } i += 1; }
            p(A::from_int(end))
        } else {
            let mut i = start;
            while i > end { if p(A::from_int(i)) { return true; } i -= 1; }
            p(A::from_int(end))
        }
    }
    #[inline(always)]
    pub fn all_range<A: Repr, P: FnMut(A) -> bool>(start: i64, end: i64, mut p: P) -> bool {
        if start <= end {
            let mut i = start;
            while i < end { if !p(A::from_int(i)) { return false; } i += 1; }
            p(A::from_int(end))
        } else {
            let mut i = start;
            while i > end { if !p(A::from_int(i)) { return false; } i -= 1; }
            p(A::from_int(end))
        }
    }
    #[inline(always)]
    pub fn foldl_replicate<A: Repr, B: Repr, F: FnMut(B, A) -> B>(count: i64, value: Value, init: B, mut f: F) -> B {
        let item = A::from_value(&value);
        let mut acc = init;
        let mut i = 0i64;
        while i < count { acc = f(acc, item.clone()); i += 1; }
        acc
    }
    #[inline(always)]
    pub fn filter_replicate<A: Repr, P: FnMut(A) -> bool>(count: i64, value: Value, mut p: P) -> Value {
        if count > 0 && p(A::from_value(&value)) { mk_array(vec![value; count as usize]) } else { mk_array(Vec::new()) }
    }
}

pub mod microtasks {
// Promise reactions run at a checkpoint, never on the resolving worker's stack.
// Synchronous Aff turns may run concurrently; a checkpoint waits until they end.
use std::rc::Rc;
use std::collections::VecDeque;
use std::sync::{Condvar, Mutex};

type Job = Box<dyn FnOnce() + 'static>;
struct State {
    jobs: VecDeque<Job>,
    checks: VecDeque<Job>,
    turns: usize,
    draining: bool,
}
pub struct Queue {
    state: Mutex<State>,
    idle: Condvar,
    wake: Box<dyn Fn() + 'static>,
}
thread_local! {
    static CURRENT: std::cell::RefCell<Option<Rc<Queue>>> = const { std::cell::RefCell::new(None) };
    static TURN: std::cell::RefCell<Option<Rc<Queue>>> = const { std::cell::RefCell::new(None) };
}
pub struct Scope(Option<Rc<Queue>>);
impl Scope {
    pub fn enter(queue: Rc<Queue>) -> Self {
        Self(CURRENT.with(|current| current.replace(Some(queue))))
    }
}
impl Drop for Scope {
    fn drop(&mut self) { CURRENT.with(|current| current.replace(self.0.take())); }
}
pub fn current() -> Rc<Queue> {
    CURRENT.with(|current| current.borrow().clone()).expect("Promise requires a purust microtask scope")
}
struct Turn {
    queue: Rc<Queue>,
    previous: Option<Rc<Queue>>,
    checkpoint: bool,
}
impl Drop for Turn {
    fn drop(&mut self) {
        TURN.with(|current| current.replace(self.previous.take()));
        let mut state = self.queue.state.lock().unwrap();
        if self.checkpoint { state.draining = false; } else { state.turns -= 1; }
        let wake = (!state.jobs.is_empty() || !state.checks.is_empty()) && state.turns == 0;
        drop(state);
        self.queue.idle.notify_all();
        if wake { (self.queue.wake)(); }
    }
}
impl Queue {
    pub fn new(wake: impl Fn() + 'static) -> Rc<Self> {
        Rc::new(Self { state: Mutex::new(State { jobs: VecDeque::new(), checks: VecDeque::new(), turns: 0, draining: false }),
            idle: Condvar::new(), wake: Box::new(wake) })
    }
    pub fn enqueue(&self, job: impl FnOnce() + 'static) {
        self.state.lock().unwrap().jobs.push_back(Box::new(job));
        (self.wake)();
    }
    pub fn after_checkpoint(&self, check: impl FnOnce() + 'static) {
        self.state.lock().unwrap().checks.push_back(Box::new(check));
        (self.wake)();
    }
    pub fn turn<R>(self: &Rc<Self>, action: impl FnOnce() -> R) -> R {
        let _scope = Scope::enter(self.clone());
        if TURN.with(|current| current.borrow().as_ref().is_some_and(|queue| Rc::ptr_eq(queue, self))) {
            return action();
        }
        let mut state = self.state.lock().unwrap();
        while state.draining { state = self.idle.wait(state).unwrap(); }
        state.turns += 1;
        drop(state);
        let _turn = Turn { queue: self.clone(), checkpoint: false,
            previous: TURN.with(|current| current.replace(Some(self.clone()))) };
        action()
    }
    // A busy turn wakes the executor on exit. Do not block the executor here.
    pub fn drain(self: &Rc<Self>) {
        let mut state = self.state.lock().unwrap();
        if state.draining || state.turns != 0 || (state.jobs.is_empty() && state.checks.is_empty()) { return; }
        state.draining = true;
        drop(state);
        let _scope = Scope::enter(self.clone());
        let _turn = Turn { queue: self.clone(), checkpoint: true,
            previous: TURN.with(|current| current.replace(Some(self.clone()))) };
        loop {
            let job = {
                let mut state = self.state.lock().unwrap();
                state.jobs.pop_front().or_else(|| state.checks.pop_front())
            };
            match job { Some(job) => job(), None => break }
        }
    }
    pub fn has_jobs(&self) -> bool {
        let state = self.state.lock().unwrap();
        !state.jobs.is_empty() || !state.checks.is_empty()
    }
}
pub fn run_main<R>(main: impl FnOnce() -> R) -> R {
    let queue = Queue::new(|| {});
    let result = queue.turn(main);
    queue.drain();
    result
}

// ---------------------------------------------------------------------------
// Process exit code and uncaught exceptions
// ---------------------------------------------------------------------------

const EXIT_CODE_UNSET: i32 = i32::MIN;
static EXIT_CODE: std::sync::atomic::AtomicI32 =
    std::sync::atomic::AtomicI32::new(EXIT_CODE_UNSET);

/// `process.exitCode = n`: honoured when the program finishes on its own.
pub fn set_exit_code(code: i32) {
    EXIT_CODE.store(code, std::sync::atomic::Ordering::SeqCst);
}

pub fn exit_code() -> Option<i32> {
    let code = EXIT_CODE.load(std::sync::atomic::Ordering::SeqCst);
    if code == EXIT_CODE_UNSET { None } else { Some(code) }
}

/// Flushes the stdio buffers and terminates with the stored exit code.
pub fn finish_process() -> ! {
    use std::io::Write;
    let _ = std::io::stdout().flush();
    let _ = std::io::stderr().flush();
    std::process::exit(exit_code().unwrap_or(0));
}

thread_local! {
    static UNCAUGHT_HANDLER: std::cell::RefCell<Option<Box<dyn Fn()>>> = const { std::cell::RefCell::new(None) };
}

/// `process.setUncaughtExceptionCaptureCallback`: the handler runs when an
/// exception escapes the program, before the runtime re-raises it.
pub fn set_uncaught_handler(handler: Option<Box<dyn Fn()>>) {
    UNCAUGHT_HANDLER.with(|current| *current.borrow_mut() = handler);
}

/// Catches an exception that escaped the program and gives the capture
/// callback a chance to run. A callback that returns cannot resume the
/// interrupted computation, so the exception is re-raised and the runtime
/// keeps its non-zero status; a callback that terminates picks the status.
pub fn run_program_guarded<R>(main: impl FnOnce() -> R) -> R {
    match std::panic::catch_unwind(std::panic::AssertUnwindSafe(main)) {
        Ok(value) => value,
        Err(payload) => {
            let handler = UNCAUGHT_HANDLER.with(|current| current.borrow_mut().take());
            if let Some(handler) = handler {
                handler();
            }
            std::panic::resume_unwind(payload);
        }
    }
}

}
