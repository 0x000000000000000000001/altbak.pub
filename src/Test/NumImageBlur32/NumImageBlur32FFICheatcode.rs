// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_num_image_blur_32_ffi_cheatcode {
    pub fn build_image(sz: usize) -> Vec<i32> {
        let total = sz * sz;
        let mut img = Vec::with_capacity(total);
        for i in 0..total {
            img.push(((i as i32) * 53 + 17).rem_euclid(256));
        }
        img
    }

    pub fn run(sz: usize, src: &[i32]) -> i64 {
        if sz < 3 || src.len() < sz * sz {
            return 0;
        }
        let mut blur = vec![0_i32; sz * sz];
        for y in 1..(sz - 1) {
            let r0 = (y - 1) * sz;
            let r1 = y * sz;
            let r2 = (y + 1) * sz;
            for x in 1..(sz - 1) {
                blur[r1 + x] = (src[r0 + x - 1]
                    + src[r0 + x] * 2
                    + src[r0 + x + 1]
                    + src[r1 + x - 1] * 2
                    + src[r1 + x] * 4
                    + src[r1 + x + 1] * 2
                    + src[r2 + x - 1]
                    + src[r2 + x] * 2
                    + src[r2 + x + 1])
                    / 16;
            }
        }
        let mut acc: i64 = 0;
        for y in 1..(sz - 1) {
            let r0 = (y - 1) * sz;
            let r1 = y * sz;
            let r2 = (y + 1) * sz;
            for x in 1..(sz - 1) {
                let gx = (blur[r0 + x + 1] + blur[r1 + x + 1] * 2 + blur[r2 + x + 1])
                    - (blur[r0 + x - 1] + blur[r1 + x - 1] * 2 + blur[r2 + x - 1]);
                let gy = (blur[r2 + x - 1] + blur[r2 + x] * 2 + blur[r2 + x + 1])
                    - (blur[r0 + x - 1] + blur[r0 + x] * 2 + blur[r0 + x + 1]);
                let mag = (gx.abs() + gy.abs()) as i64;
                acc = (acc * 3 + mag) % 1_000_003;
            }
        }
        acc
    }
}

pub fn Test_NumImageBlur32FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let sz0 = n.max(0) as usize;
        let img = std::rc::Rc::new(test_num_image_blur_32_ffi_cheatcode::build_image(sz0));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let sz = (count.max(0) as usize).min(sz0);
            test_num_image_blur_32_ffi_cheatcode::run(sz, &img)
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
