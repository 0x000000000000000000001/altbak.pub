// Native imperative reference. Fixtures are prepared by the factory Effect.
// Every returned action computes and consumes a fresh result; no result is cached.
// The action count matches the fixture size supplied by the PureScript wrapper.
// Private names are module-prefixed because the Go FFI linker merges their scope.
package Test_AppBankLedger2000FFICheatcode

import (
	"strconv"
)

type m38imp_Tx struct {
	kind uint8
	src  string
	dst  string
	amt  int32
}

type m38imp_Pair struct {
	name string
	bal  int32
}

func m38imp_hashStr(s string) uint32 {
	var h uint32 = 2166136261
	for i := 0; i < len(s); i++ {
		h ^= uint32(s[i])
		h *= 16777619
	}
	return h
}

func m38imp_htGetOrIns(keys *[256]string, vals *[256]int32, name string, insertIfMissing bool) int {
	s := m38imp_hashStr(name) & 255
	for keys[s] != "" {
		if keys[s] == name {
			return int(s)
		}
		s = (s + 1) & 255
	}
	if !insertIfMissing {
		return -1
	}
	keys[s] = name
	vals[s] = 0
	return int(s)
}

func MakeAction(n int) func() func(int) int {
	return func() func(int) int {
		names := make([]string, 64)
		for i := 0; i < 64; i++ {
			names[i] = "acct_" + strconv.Itoa(i)
		}
		txs := make([]m38imp_Tx, n)
		for i := 0; i < n; i++ {
			if i < 64 {
				txs[i] = m38imp_Tx{kind: 0, src: names[i], amt: int32(500 + (i*37)%500)}
			} else if i%5 == 0 {
				txs[i] = m38imp_Tx{kind: 0, src: names[(i*7)%64], amt: int32(50 + (i*13)%200)}
			} else if i%5 == 1 {
				txs[i] = m38imp_Tx{kind: 1, src: names[(i*11)%64], amt: int32(30 + (i*17)%300)}
			} else {
				txs[i] = m38imp_Tx{
					kind: 2,
					src:  names[(i*13+3)%64],
					dst:  names[(i*29+7)%64],
					amt:  int32(20 + (i*19)%180),
				}
			}
		}
		return func(count int) int {
			var keys [256]string
			var vals [256]int32
			rej, fees := 0, 0
			for i := 0; i < count; i++ {
				tx := txs[i]
				if tx.kind == 0 {
					s := m38imp_htGetOrIns(&keys, &vals, tx.src, true)
					vals[s] += tx.amt
				} else if tx.kind == 1 {
					s := m38imp_htGetOrIns(&keys, &vals, tx.src, false)
					var cur int32
					if s >= 0 {
						cur = vals[s]
					}
					if cur < tx.amt {
						rej++
					} else {
						if s < 0 {
							s = m38imp_htGetOrIns(&keys, &vals, tx.src, true)
						}
						vals[s] = cur - tx.amt
					}
				} else {
					fee := tx.amt / 50
					if fee < 1 {
						fee = 1
					}
					ss := m38imp_htGetOrIns(&keys, &vals, tx.src, false)
					var curS int32
					if ss >= 0 {
						curS = vals[ss]
					}
					if tx.src == tx.dst || curS < tx.amt+fee {
						rej++
					} else {
						if ss < 0 {
							ss = m38imp_htGetOrIns(&keys, &vals, tx.src, true)
						}
						sd := m38imp_htGetOrIns(&keys, &vals, tx.dst, true)
						vals[ss] -= tx.amt + fee
						vals[sd] += tx.amt
						fees = (fees + int(fee)) % 1000003
					}
				}
			}
			var listBuf [128]m38imp_Pair
			list := listBuf[:0]
			for i := 0; i < 256; i++ {
				if keys[i] != "" {
					list = append(list, m38imp_Pair{name: keys[i], bal: vals[i]})
				}
			}
			for i := 1; i < len(list); i++ {
				cur := list[i]
				j := i - 1
				for j >= 0 && list[j].name > cur.name {
					list[j+1] = list[j]
					j--
				}
				list[j+1] = cur
			}
			bsum := 0
			for i := range list {
				bsum = (bsum*3 + int(list[i].bal)) % 1000003
			}
			return (bsum + fees*7 + rej*19) % 1000003
		}
	}
}
