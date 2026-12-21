// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod imp_list_sort_guard_struct {
    pub(super) struct Item {
        pub(super) id: i64,
        #[allow(dead_code)]
        pub(super) name: String,
        pub(super) weight: i64,
        pub(super) tag: i64,
        pub(super) deps: Vec<usize>,
    }

    enum Frame<'a> {
        Emit(&'a Item),
        Visit(usize),
    }

    pub(super) fn build_items(size: usize) -> Vec<Item> {
        let mut items = Vec::with_capacity(size);
        for i in 0..size {
            let deps = if i == 0 {
                Vec::new()
            } else if i == 1 {
                vec![0]
            } else if i < 5 {
                vec![i - 1, i - 2]
            } else {
                vec![i - 1, i - 2, (i * 7) % i, (i * 13 + 1) % i]
            };
            let ii = i as i64;
            items.push(Item {
                id: ii,
                name: format!("mod_{ii}"),
                weight: (ii * 17 + 3) % 97,
                tag: ii % 7,
                deps,
            });
        }
        items
    }

    pub(super) fn run(items: &[Item], count: usize) -> i64 {
        let k = count.min(items.len());
        let mut visited = vec![false; k];
        let mut stk: Vec<Frame<'_>> = Vec::with_capacity(k * 2);
        for i in (0..k).rev() {
            stk.push(Frame::Visit(i));
        }
        let mut acc = 0_i64;
        while let Some(top) = stk.pop() {
            match top {
                Frame::Emit(it) => {
                    acc = (acc * 31 + it.id * 7 + it.weight + it.tag) % 1_000_003;
                }
                Frame::Visit(key) => {
                    if key < k && !visited[key] {
                        visited[key] = true;
                        let it = &items[key];
                        stk.push(Frame::Emit(it));
                        for &dep in it.deps.iter().rev() {
                            stk.push(Frame::Visit(dep));
                        }
                    }
                }
            }
        }
        acc
    }
}

pub fn Test_ListSortGuardStruct1000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let items = std::rc::Rc::new(imp_list_sort_guard_struct::build_items(n.max(0) as usize));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            imp_list_sort_guard_struct::run(&items, count.max(0) as usize)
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
