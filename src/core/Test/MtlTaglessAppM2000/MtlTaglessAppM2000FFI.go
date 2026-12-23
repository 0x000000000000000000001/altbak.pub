// Native functional reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_MtlTaglessAppM2000FFI

type mtlfp_config struct {
	mul   int
	bias  int
	limit int
}

type mtlfp_state struct {
	balance int
	feeAcc  int
	txCount int
	streak  int
}

type mtlfp_result[A any] struct {
	ok    bool
	err   int
	val   A
	state mtlfp_state
}

type mtlfp_appm[A any] func(mtlfp_config, mtlfp_state) mtlfp_result[A]

func mtlfp_pure[A any](a A) mtlfp_appm[A] {
	return func(_ mtlfp_config, st mtlfp_state) mtlfp_result[A] {
		return mtlfp_result[A]{ok: true, val: a, state: st}
	}
}

func mtlfp_bind[A, B any](m mtlfp_appm[A], f func(A) mtlfp_appm[B]) mtlfp_appm[B] {
	return func(cfg mtlfp_config, st mtlfp_state) mtlfp_result[B] {
		r := m(cfg, st)
		if !r.ok {
			return mtlfp_result[B]{ok: false, err: r.err}
		}
		return f(r.val)(cfg, r.state)
	}
}

func mtlfp_ask() mtlfp_appm[mtlfp_config] {
	return func(cfg mtlfp_config, st mtlfp_state) mtlfp_result[mtlfp_config] {
		return mtlfp_result[mtlfp_config]{ok: true, val: cfg, state: st}
	}
}

func mtlfp_get() mtlfp_appm[mtlfp_state] {
	return func(_ mtlfp_config, st mtlfp_state) mtlfp_result[mtlfp_state] {
		return mtlfp_result[mtlfp_state]{ok: true, val: st, state: st}
	}
}

func mtlfp_put(next mtlfp_state) mtlfp_appm[struct{}] {
	return func(_ mtlfp_config, _ mtlfp_state) mtlfp_result[struct{}] {
		return mtlfp_result[struct{}]{ok: true, state: next}
	}
}

func mtlfp_modify(f func(mtlfp_state) mtlfp_state) mtlfp_appm[struct{}] {
	return func(_ mtlfp_config, st mtlfp_state) mtlfp_result[struct{}] {
		return mtlfp_result[struct{}]{ok: true, state: f(st)}
	}
}

func mtlfp_fail(e int) mtlfp_appm[struct{}] {
	return func(_ mtlfp_config, _ mtlfp_state) mtlfp_result[struct{}] {
		return mtlfp_result[struct{}]{ok: false, err: e}
	}
}

func mtlfp_catch[A any](m mtlfp_appm[A], handler func(int) mtlfp_appm[A]) mtlfp_appm[A] {
	return func(cfg mtlfp_config, st mtlfp_state) mtlfp_result[A] {
		r := m(cfg, st)
		if r.ok {
			return r
		}
		return handler(r.err)(cfg, st)
	}
}

func mtlfp_applyBonus(delta int) mtlfp_appm[struct{}] {
	return mtlfp_bind(mtlfp_ask(), func(cfg mtlfp_config) mtlfp_appm[struct{}] {
		return mtlfp_bind(mtlfp_get(), func(st mtlfp_state) mtlfp_appm[struct{}] {
			bonus := (st.streak*cfg.mul + delta + cfg.bias) % 97
			next := st
			next.balance = (st.balance + bonus) % 1000003
			next.streak = st.streak + 1
			return mtlfp_put(next)
		})
	})
}

func mtlfp_stepTx(i int) mtlfp_appm[struct{}] {
	return mtlfp_bind(mtlfp_ask(), func(cfg mtlfp_config) mtlfp_appm[struct{}] {
		return mtlfp_bind(mtlfp_get(), func(st mtlfp_state) mtlfp_appm[struct{}] {
			amount := (i*cfg.mul + cfg.bias + st.txCount*7) % 1009
			fee := (amount + st.streak*3) % 41
			return mtlfp_bind(mtlfp_modify(func(s mtlfp_state) mtlfp_state {
				return mtlfp_state{
					balance: (s.balance + amount) % 1000003,
					feeAcc:  (s.feeAcc + fee) % 1000003,
					txCount: s.txCount + 1,
					streak:  s.streak,
				}
			}), func(_ struct{}) mtlfp_appm[struct{}] {
				if amount > cfg.limit && i%5 == 0 {
					return mtlfp_fail((amount - cfg.limit) % 251)
				}
				if i%3 == 0 {
					return mtlfp_applyBonus(fee)
				}
				return mtlfp_pure(struct{}{})
			})
		})
	})
}

func MakeAction(_ int) func() func(int) int {
	cfg0 := mtlfp_config{mul: 17, bias: 31, limit: 650}
	st0 := mtlfp_state{balance: 100, feeAcc: 0, txCount: 0, streak: 1}
	return func() func(int) int {
		return func(n int) int {
			st := st0
			for i := 0; i < n; i++ {
				act := mtlfp_catch(mtlfp_stepTx(i), func(code int) mtlfp_appm[struct{}] {
					return mtlfp_modify(func(s mtlfp_state) mtlfp_state {
						return mtlfp_state{
							balance: s.balance,
							feeAcc:  (s.feeAcc + code + 1) % 1000003,
							txCount: s.txCount,
							streak:  0,
						}
					})
				})
				r := act(cfg0, st)
				if !r.ok {
					return r.err
				}
				st = r.state
			}
			return (st.balance + st.feeAcc*3 + st.txCount*7 + st.streak*13) % 1000003
		}
	}
}
