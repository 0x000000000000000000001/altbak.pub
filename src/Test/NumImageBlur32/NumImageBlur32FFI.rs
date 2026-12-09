// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_num_image_blur_32_ffi {
    pub fn build_image(sz: usize) -> Vec<i32> {
        (0..(sz * sz))
            .map(|i| ((i as i32) * 53 + 17).rem_euclid(256))
            .collect()
    }

    pub fn run(sz: usize, img: &[i32]) -> i64 {
        if sz < 3 || img.len() < sz * sz {
            return 0;
        }
        let blur: Vec<i32> = (0..(sz * sz))
            .map(|idx| {
                let y = idx / sz;
                let x = idx % sz;
                if y == 0 || y + 1 >= sz || x == 0 || x + 1 >= sz {
                    0
                } else {
                    let r0 = (y - 1) * sz;
                    let r1 = y * sz;
                    let r2 = (y + 1) * sz;
                    (img[r0 + x - 1]
                        + img[r0 + x] * 2
                        + img[r0 + x + 1]
                        + img[r1 + x - 1] * 2
                        + img[r1 + x] * 4
                        + img[r1 + x + 1] * 2
                        + img[r2 + x - 1]
                        + img[r2 + x] * 2
                        + img[r2 + x + 1])
                        / 16
                }
            })
            .collect();

        (1..(sz - 1)).fold(0_i64, |acc_y, y| {
            let r0 = (y - 1) * sz;
            let r1 = y * sz;
            let r2 = (y + 1) * sz;
            (1..(sz - 1)).fold(acc_y, |acc, x| {
                let gx = (blur[r0 + x + 1] + blur[r1 + x + 1] * 2 + blur[r2 + x + 1])
                    - (blur[r0 + x - 1] + blur[r1 + x - 1] * 2 + blur[r2 + x - 1]);
                let gy = (blur[r2 + x - 1] + blur[r2 + x] * 2 + blur[r2 + x + 1])
                    - (blur[r0 + x - 1] + blur[r0 + x] * 2 + blur[r0 + x + 1]);
                let mag = (gx.abs() + gy.abs()) as i64;
                (acc * 3 + mag).rem_euclid(1_000_003)
            })
        })
    }
}

pub fn Test_NumImageBlur32FFI_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let sz0 = n.max(0) as usize;
        let img = std::rc::Rc::new(test_num_image_blur_32_ffi::build_image(sz0));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let sz = (count.max(0) as usize).min(sz0);
            test_num_image_blur_32_ffi::run(sz, &img)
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
