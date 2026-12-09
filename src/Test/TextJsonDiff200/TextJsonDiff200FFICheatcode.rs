// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_text_json_diff_200_ffi_cheatcode {
    #[derive(Clone)]
    pub enum JVal {
        Null,
        Bool(bool),
        Int(i32),
        Str(&'static str),
        Obj(Vec<(&'static str, JVal)>),
    }

    enum JPatch<'a> {
        Add,
        Rem,
        Chg(&'a JVal),
        Nest(usize, usize),
    }

    fn make_jobj(variant: i32, i: i32) -> JVal {
        let meta = vec![
            (
                "tag",
                JVal::Str(if variant == 1 && i % 6 == 0 {
                    "new"
                } else {
                    "old"
                }),
            ),
            (
                "ver",
                JVal::Int(1 + if variant == 1 && i % 4 == 0 { 1 } else { 0 }),
            ),
        ];
        let mut top = Vec::with_capacity(6);
        if variant == 1 && i % 13 == 0 {
            top.push(("extra", JVal::Int(i + 1)));
        }
        top.push((
            "flag",
            JVal::Bool((i + variant * if i % 9 == 0 { 1 } else { 0 }) % 2 == 0),
        ));
        top.push(("id", JVal::Int(i)));
        if variant == 0 && i % 11 == 0 {
            top.push(("legacy", JVal::Null));
        }
        top.push(("meta", JVal::Obj(meta)));
        top.push((
            "score",
            JVal::Int((i * 13 + variant * if i % 5 == 0 { 7 } else { 0 }) % 500),
        ));
        JVal::Obj(top)
    }

    fn jval_eq(a: &JVal, b: &JVal) -> bool {
        match (a, b) {
            (JVal::Null, JVal::Null) => true,
            (JVal::Bool(x), JVal::Bool(y)) => x == y,
            (JVal::Int(x), JVal::Int(y)) => x == y,
            (JVal::Str(x), JVal::Str(y)) => x == y,
            (JVal::Obj(fa), JVal::Obj(fb)) => {
                if fa.len() != fb.len() {
                    return false;
                }
                for i in 0..fa.len() {
                    if fa[i].0 != fb[i].0 || !jval_eq(&fa[i].1, &fb[i].1) {
                        return false;
                    }
                }
                true
            }
            _ => false,
        }
    }

    #[inline(always)]
    fn jobj_lookup<'a>(fields: &'a [(&'static str, JVal)], key: &str) -> Option<&'a JVal> {
        let mut lo = 0_usize;
        let mut hi = fields.len();
        while lo < hi {
            let mid = (lo + hi) >> 1;
            match fields[mid].0.cmp(key) {
                std::cmp::Ordering::Equal => return Some(&fields[mid].1),
                std::cmp::Ordering::Less => lo = mid + 1,
                std::cmp::Ordering::Greater => hi = mid,
            }
        }
        None
    }

    fn jdiff_obj<'a>(
        a: &'a [(&'static str, JVal)],
        b: &'a [(&'static str, JVal)],
        pool: &mut Vec<JPatch<'a>>,
    ) -> (usize, usize) {
        let mut local: Vec<JPatch<'a>> = Vec::with_capacity(a.len() + b.len());
        for &(k, ref va) in a {
            match jobj_lookup(b, k) {
                None => local.push(JPatch::Rem),
                Some(vb) => {
                    if !jval_eq(va, vb) {
                        match (va, vb) {
                            (JVal::Obj(fa), JVal::Obj(fb)) => {
                                let (start, len) = jdiff_obj(fa, fb, pool);
                                if len > 0 {
                                    local.push(JPatch::Nest(start, len));
                                }
                            }
                            _ => local.push(JPatch::Chg(vb)),
                        }
                    }
                }
            }
        }
        for &(k, _) in b {
            if jobj_lookup(a, k).is_none() {
                local.push(JPatch::Add);
            }
        }
        let start = pool.len();
        let len = local.len();
        pool.extend(local);
        (start, len)
    }

    fn score_patch(pool: &[JPatch<'_>], idx: usize) -> i64 {
        match pool[idx] {
            JPatch::Add => 3,
            JPatch::Rem => 5,
            JPatch::Chg(v) => match *v {
                JVal::Int(n) => 7 + (n as i64).rem_euclid(19),
                JVal::Bool(b) => {
                    if b {
                        11
                    } else {
                        13
                    }
                }
                _ => 17,
            },
            JPatch::Nest(start, len) => {
                let mut acc: i64 = 1;
                for i in start..(start + len) {
                    acc = (acc * 3 + score_patch(pool, i)) % 1_000_003;
                }
                acc
            }
        }
    }

    pub fn build_pairs(n: usize) -> (Vec<JVal>, Vec<JVal>) {
        let mut lefts = Vec::with_capacity(n);
        let mut rights = Vec::with_capacity(n);
        for i in 0..n {
            lefts.push(make_jobj(0, i as i32));
            rights.push(make_jobj(1, i as i32));
        }
        (lefts, rights)
    }

    pub fn run(lefts: &[JVal], rights: &[JVal]) -> i64 {
        let mut pool: Vec<JPatch<'_>> = Vec::with_capacity(32);
        let mut total: i64 = 0;
        for i in 0..lefts.len() {
            pool.clear();
            if let (JVal::Obj(fa), JVal::Obj(fb)) = (&lefts[i], &rights[i]) {
                let (start, len) = jdiff_obj(fa, fb, &mut pool);
                for k in start..(start + len) {
                    total = (total * 7 + score_patch(&pool, k)) % 1_000_003;
                }
            }
        }
        total
    }
}

pub fn Test_TextJsonDiff200FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let (lefts, rights) =
            test_text_json_diff_200_ffi_cheatcode::build_pairs(n.max(0) as usize);
        let lefts = std::rc::Rc::new(lefts);
        let rights = std::rc::Rc::new(rights);
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(lefts.len());
            test_text_json_diff_200_ffi_cheatcode::run(&lefts[..k], &rights[..k])
        }));
        let action_dyn = action.clone();
        purust_core::Value::mk_typed_func::<purust_core::Func1<i64, i64>>(
            purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(
                move |c: crate::UnknownType| crate::mk_int(action_dyn(c.unwrap_int())),
            ))),
            action,
        )
    })))
}
