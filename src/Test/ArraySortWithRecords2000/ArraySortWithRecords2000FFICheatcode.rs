// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod imp_array_sort_with_records {
    pub(super) struct OwnedItem {
        pub(super) id: i64,
        pub(super) score: i64,
        pub(super) tag: String,
    }

    #[derive(Clone, Copy)]
    struct ItemRef<'a> {
        id: i64,
        score: i64,
        #[allow(dead_code)]
        tag: &'a str,
    }

    pub(super) fn build_items(size: usize) -> Vec<OwnedItem> {
        let mut items = Vec::with_capacity(size);
        for i in 0..size {
            let ii = i as i64;
            items.push(OwnedItem {
                id: ii,
                score: (ii * 97 + 31) % 503,
                tag: format!("item_{}", ii % 17),
            });
        }
        items
    }

    pub(super) fn run(items: &[OwnedItem], count: usize) -> i64 {
        let k = count.min(items.len());
        let mut out = Vec::with_capacity(k);
        for i in 0..k {
            let r = &items[i];
            out.push(ItemRef {
                id: r.id,
                score: r.score,
                tag: r.tag.as_str(),
            });
        }
        out.sort_by_key(|r| r.score);
        let mut acc = 0_i64;
        for (i, r) in out.iter().enumerate() {
            acc = (acc + ((i as i64) + 1) * (r.score + 1) + r.id) % 1_000_003;
        }
        acc
    }
}

pub fn Test_ArraySortWithRecords2000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let items = std::rc::Rc::new(imp_array_sort_with_records::build_items(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            imp_array_sort_with_records::run(&items, count.max(0) as usize)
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
