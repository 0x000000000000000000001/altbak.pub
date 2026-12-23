// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.

mod test_app_bank_ledger_2000_ffi_cheatcode {
    pub struct BankTx {
        kind: u8,
        src: String,
        dst: String,
        amt: i32,
    }

    #[inline(always)]
    fn hash_str(s: &str) -> u32 {
        let mut h: u32 = 2166136261;
        for &b in s.as_bytes() {
            h ^= b as u32;
            h = h.wrapping_mul(16777619);
        }
        h
    }

    #[inline(always)]
    fn ht_get_or_ins<'a>(
        keys: &mut [Option<&'a str>; 256],
        vals: &mut [i32; 256],
        name: &'a str,
        insert_if_missing: bool,
    ) -> Option<usize> {
        let mut s = (hash_str(name) & 255) as usize;
        while let Some(k) = keys[s] {
            if k == name {
                return Some(s);
            }
            s = (s + 1) & 255;
        }
        if !insert_if_missing {
            return None;
        }
        keys[s] = Some(name);
        vals[s] = 0;
        Some(s)
    }

    pub fn build_txs(n: usize) -> Vec<BankTx> {
        let names: Vec<String> = (0..64).map(|i| format!("acct_{i}")).collect();
        let mut txs = Vec::with_capacity(n);
        for i in 0..n {
            let ii = i as i32;
            if ii < 64 {
                txs.push(BankTx {
                    kind: 0,
                    src: names[i].clone(),
                    dst: String::new(),
                    amt: 500 + (ii * 37) % 500,
                });
            } else if ii % 5 == 0 {
                txs.push(BankTx {
                    kind: 0,
                    src: names[((ii * 7) % 64) as usize].clone(),
                    dst: String::new(),
                    amt: 50 + (ii * 13) % 200,
                });
            } else if ii % 5 == 1 {
                txs.push(BankTx {
                    kind: 1,
                    src: names[((ii * 11) % 64) as usize].clone(),
                    dst: String::new(),
                    amt: 30 + (ii * 17) % 300,
                });
            } else {
                txs.push(BankTx {
                    kind: 2,
                    src: names[((ii * 13 + 3) % 64) as usize].clone(),
                    dst: names[((ii * 29 + 7) % 64) as usize].clone(),
                    amt: 20 + (ii * 19) % 180,
                });
            }
        }
        txs
    }

    pub fn run(txs: &[BankTx]) -> i64 {
        let mut keys: [Option<&str>; 256] = [None; 256];
        let mut vals = [0_i32; 256];
        let mut rej: i64 = 0;
        let mut fees: i64 = 0;

        for tx in txs {
            let src = tx.src.as_str();
            if tx.kind == 0 {
                let s = ht_get_or_ins(&mut keys, &mut vals, src, true).unwrap();
                vals[s] += tx.amt;
            } else if tx.kind == 1 {
                let s = ht_get_or_ins(&mut keys, &mut vals, src, false);
                let cur = s.map_or(0, |idx| vals[idx]);
                if cur < tx.amt {
                    rej += 1;
                } else {
                    let si = s.unwrap_or_else(|| {
                        ht_get_or_ins(&mut keys, &mut vals, src, true).unwrap()
                    });
                    vals[si] = cur - tx.amt;
                }
            } else {
                let dst = tx.dst.as_str();
                let fee = (tx.amt / 50).max(1);
                let ss = ht_get_or_ins(&mut keys, &mut vals, src, false);
                let cur_s = ss.map_or(0, |idx| vals[idx]);
                if src == dst || cur_s < tx.amt + fee {
                    rej += 1;
                } else {
                    let s_idx = ss.unwrap();
                    let d_idx = ht_get_or_ins(&mut keys, &mut vals, dst, true).unwrap();
                    vals[s_idx] -= tx.amt + fee;
                    vals[d_idx] += tx.amt;
                    fees = (fees + fee as i64) % 1_000_003;
                }
            }
        }

        let mut list: Vec<(&str, i32)> = Vec::with_capacity(64);
        for i in 0..256 {
            if let Some(k) = keys[i] {
                list.push((k, vals[i]));
            }
        }
        list.sort_unstable_by(|a, b| a.0.cmp(b.0));
        let mut bsum: i64 = 0;
        for &(_, bal) in &list {
            bsum = (bsum * 3 + bal as i64) % 1_000_003;
        }
        (bsum + fees * 7 + rej * 19) % 1_000_003
    }
}

pub fn Test_AppBankLedger2000FFICheatcode_makeAction(n: i64) -> crate::UnknownType {
    purust_core::Value::Func1(purust_core::Func1::Shared(std::rc::Rc::new(move |_| {
        let txs = std::rc::Rc::new(test_app_bank_ledger_2000_ffi_cheatcode::build_txs(
            n.max(0) as usize,
        ));
        let action = purust_core::Func1::Shared(std::rc::Rc::new(move |count: i64| -> i64 {
            let k = (count.max(0) as usize).min(txs.len());
            test_app_bank_ledger_2000_ffi_cheatcode::run(&txs[..k])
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
