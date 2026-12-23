// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_MtlTaglessAppM2000FFICheatcode

type mtlcc_config struct {
	mul   int
	bias  int
	limit int
}

type mtlcc_state struct {
	balance int
	feeAcc  int
	txCount int
	streak  int
}

func MakeAction(_ int) func() func(int) int {
	cfg0 := mtlcc_config{mul: 17, bias: 31, limit: 650}
	st0 := mtlcc_state{balance: 100, feeAcc: 0, txCount: 0, streak: 1}
	return func() func(int) int {
		return func(n int) int {
			cfg := cfg0
			st := st0
			for i := 0; i < n; i++ {
				amount := (i*cfg.mul + cfg.bias + st.txCount*7) % 1009
				fee := (amount + st.streak*3) % 41
				if amount > cfg.limit && i%5 == 0 {
					code := (amount - cfg.limit) % 251
					st.feeAcc = (st.feeAcc + code + 1) % 1000003
					st.streak = 0
				} else {
					st.balance = (st.balance + amount) % 1000003
					st.feeAcc = (st.feeAcc + fee) % 1000003
					st.txCount++
					if i%3 == 0 {
						bonus := (st.streak*cfg.mul + fee + cfg.bias) % 97
						st.balance = (st.balance + bonus) % 1000003
						st.streak++
					}
				}
			}
			return (st.balance + st.feeAcc*3 + st.txCount*7 + st.streak*13) % 1000003
		}
	}
}
