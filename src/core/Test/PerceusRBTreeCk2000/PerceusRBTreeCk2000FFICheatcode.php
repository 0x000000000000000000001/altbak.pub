<?php
// Imperative native PHP implementation; preparation is outside the timed action.

if (!\class_exists(M01ImpArena::class, false)) {
    final class M01ImpArena {
        public array $color = [1];
        public array $left = [0];
        public array $key = [0];
        public array $val = [0];
        public array $right = [0];
        public int $len = 1;

        public function reset(): void {
            $this->len = 1;
        }

        private function alloc(int $c, int $l, int $k, int $v, int $r): int {
            $id = $this->len++;
            $this->color[$id] = $c;
            $this->left[$id] = $l;
            $this->key[$id] = $k;
            $this->val[$id] = $v;
            $this->right[$id] = $r;
            return $id;
        }

        private function balance1(int $kv, int $vv, int $t, int $x): int {
            if ($x === 0) {
                return 0;
            }
            $xl = $this->left[$x];
            $xr = $this->right[$x];
            $xk = $this->key[$x];
            $xv = $this->val[$x];
            if ($xl !== 0 && $this->color[$xl] === 0) {
                $lNew = $this->alloc(1, $this->left[$xl], $this->key[$xl], $this->val[$xl], $this->right[$xl]);
                $rNew = $this->alloc(1, $xr, $kv, $vv, $t);
                return $this->alloc(0, $lNew, $xk, $xv, $rNew);
            }
            if ($xr !== 0 && $this->color[$xr] === 0) {
                $lNew = $this->alloc(1, $xl, $xk, $xv, $this->left[$xr]);
                $rNew = $this->alloc(1, $this->right[$xr], $kv, $vv, $t);
                return $this->alloc(0, $lNew, $this->key[$xr], $this->val[$xr], $rNew);
            }
            $lNew = $this->alloc(0, $xl, $xk, $xv, $xr);
            return $this->alloc(1, $lNew, $kv, $vv, $t);
        }

        private function balance2(int $t, int $kv, int $vv, int $x): int {
            if ($x === 0) {
                return 0;
            }
            $xl = $this->left[$x];
            $xr = $this->right[$x];
            $xk = $this->key[$x];
            $xv = $this->val[$x];
            if ($xl !== 0 && $this->color[$xl] === 0) {
                $lNew = $this->alloc(1, $t, $kv, $vv, $this->left[$xl]);
                $rNew = $this->alloc(1, $this->right[$xl], $xk, $xv, $xr);
                return $this->alloc(0, $lNew, $this->key[$xl], $this->val[$xl], $rNew);
            }
            if ($xr !== 0 && $this->color[$xr] === 0) {
                $lNew = $this->alloc(1, $t, $kv, $vv, $xl);
                $rNew = $this->alloc(1, $this->left[$xr], $this->key[$xr], $this->val[$xr], $this->right[$xr]);
                return $this->alloc(0, $lNew, $xk, $xv, $rNew);
            }
            $rNew = $this->alloc(0, $xl, $xk, $xv, $xr);
            return $this->alloc(1, $t, $kv, $vv, $rNew);
        }

        private function ins(int $t, int $kx, int $vx): int {
            if ($t === 0) {
                return $this->alloc(0, 0, $kx, $vx, 0);
            }
            $tc = $this->color[$t];
            $tl = $this->left[$t];
            $tk = $this->key[$t];
            $tv = $this->val[$t];
            $tr = $this->right[$t];
            if ($tc === 0) {
                if ($kx < $tk) {
                    return $this->alloc(0, $this->ins($tl, $kx, $vx), $tk, $tv, $tr);
                }
                if ($tk < $kx) {
                    return $this->alloc(0, $tl, $tk, $tv, $this->ins($tr, $kx, $vx));
                }
                return $this->alloc(0, $tl, $kx, $vx, $tr);
            }
            if ($kx < $tk) {
                if ($tl !== 0 && $this->color[$tl] === 0) {
                    return $this->balance1($tk, $tv, $tr, $this->ins($tl, $kx, $vx));
                }
                return $this->alloc(1, $this->ins($tl, $kx, $vx), $tk, $tv, $tr);
            }
            if ($tk < $kx) {
                if ($tr !== 0 && $this->color[$tr] === 0) {
                    return $this->balance2($tl, $tk, $tv, $this->ins($tr, $kx, $vx));
                }
                return $this->alloc(1, $tl, $tk, $tv, $this->ins($tr, $kx, $vx));
            }
            return $this->alloc(1, $tl, $kx, $vx, $tr);
        }

        public function insert(int $t, int $k, int $v): int {
            $wasRed = $t !== 0 && $this->color[$t] === 0;
            $res = $this->ins($t, $k, $v);
            if ($wasRed && $res !== 0) {
                return $this->alloc(1, $this->left[$res], $this->key[$res], $this->val[$res], $this->right[$res]);
            }
            return $res;
        }

        public function run(int $count): int {
            $this->len = 1;
            $snaps = [];
            $t = 0;
            for ($i = 0; $i < $count; $i++) {
                $key = ($i * 37 + 13) % $count;
                $val = ($i * 7 + 1) % 997;
                $t = $this->insert($t, $key, $val);
                if ($i % 5 === 0) {
                    $snaps[] = $t;
                }
            }
            $snaps[] = $t;
            $keys = $this->key;
            $vals = $this->val;
            $lefts = $this->left;
            $rights = $this->right;
            $total = 0;
            for ($s = \count($snaps) - 1; $s >= 0; $s--) {
                $tr = $snaps[$s];
                $acc = 0;
                for ($i = 12; $i > 0; $i--) {
                    $k = ($i * 167) % 2000;
                    $cur = $tr;
                    $found = 0;
                    while ($cur !== 0) {
                        $ck = $keys[$cur];
                        if ($k < $ck) {
                            $cur = $lefts[$cur];
                        } elseif ($ck < $k) {
                            $cur = $rights[$cur];
                        } else {
                            $found = $vals[$cur];
                            break;
                        }
                    }
                    $acc = ($acc + $found) % 1000003;
                }
                $total = ($total * 3 + $acc) % 1000003;
            }
            return $total;
        }
    }
}

$makeAction = function ($size) {
    return function () use ($size) {
        $arena = new M01ImpArena();
        return function ($count) use ($arena) {
            return $arena->run($count);
        };
    };
};

$exports['makeAction'] = $makeAction;
return $exports;
