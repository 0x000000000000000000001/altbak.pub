// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_bits_bloom_filter_5000_ffi {
    use std::rc::Rc;

    // Persistent 2-level immutable 16384-bit array: 32 blocks x 32 u16 words = 1024 words.
    #[derive(Clone)]
    struct PersistentBits {
        blocks: Rc<[Rc<[u16; 32]>; 32]>,
    }

    impl PersistentBits {
        fn empty() -> Self {
            let zero_block = Rc::new([0_u16; 32]);
            let blocks = std::array::from_fn(|_| zero_block.clone());
            PersistentBits {
                blocks: Rc::new(blocks),
            }
        }

        fn set_bit(&self, pos: i32) -> Self {
            let w_idx = ((pos as u32) >> 4) as usize;
            let mask = 1_u16 << (pos & 15);
            let bi = w_idx >> 5;
            let wi = w_idx & 31;
            let cur = self.blocks[bi][wi];
            if (cur & mask) != 0 {
                return self.clone();
            }
            let mut new_block = *self.blocks[bi];
            new_block[wi] = cur | mask;
            let mut new_blocks = (*self.blocks).clone();
            new_blocks[bi] = Rc::new(new_block);
            PersistentBits {
                blocks: Rc::new(new_blocks),
            }
        }

        fn get_bit(&self, pos: i32) -> bool {
            let w_idx = ((pos as u32) >> 4) as usize;
            let mask = 1_u16 << (pos & 15);
            (self.blocks[w_idx >> 5][w_idx & 31] & mask) != 0
        }
    }

    fn h1(x: i32) -> i32 {
        (x.wrapping_mul(26543).wrapping_add(17) ^ ((x as u32) >> 4) as i32).rem_euclid(16384)
    }

    fn h2(x: i32) -> i32 {
        (x.wrapping_mul(15973).wrapping_add(97) ^ ((x as u32) >> 6) as i32).rem_euclid(16384)
    }

    fn h3(x: i32) -> i32 {
        (x.wrapping_mul(31337).wrapping_add(53) ^ ((x as u32) >> 3) as i32).rem_euclid(16384)
    }

    pub fn run(n: i32) -> i64 {
        let bits = (0..n).fold(PersistentBits::empty(), |bs, i| {
            let key = i * 2;
            bs.set_bit(h1(key)).set_bit(h2(key)).set_bit(h3(key))
        });
        (0..(n * 2)).fold(0_i64, |hits, i| {
            if bits.get_bit(h1(i)) && bits.get_bit(h2(i)) && bits.get_bit(h3(i)) {
                hits + 1
            } else {
                hits
            }
        })
    }
}

pub fn Test_BitsBloomFilter5000FFI_makeAction(_n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            test_bits_bloom_filter_5000_ffi::run(count.max(0) as i32)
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
